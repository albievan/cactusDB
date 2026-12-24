package app

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

// The database dictionary: per saved connection, friendly names for its
// tables (and views) and their columns. Only what is shown changes: queries,
// exports and every other operation keep using the real names, and the
// database itself is never touched (the dictionary lives in cactus.conn.db).
//
// A dictionary is sealed with the connection's own key, like its saved
// queries (resealed when the connection password changes, deleted with the
// connection), so every operation needs the connection open: that is the
// connection's authorization. The Use Dictionary switch is a plain setting of
// the saved connection (connections.use_dict), saved with the connection.
//
// Import and export use this JSON:
//
//	{"database": {"driver", "user", "password" (base64), "port", "host", "dbname"},
//	 "tables": [{"name": "ACO", "value": "ApplicationCodes",
//	             "dict": [{"colname": "ACO_COD", "value": "ApplicationAccessCode"}]}]}
//
// "database" is only written when the export asks for it (credentials only
// on request), and an import never applies it: a dictionary is attached to
// the connection it is imported into.

const (
	maxDictValue   = 200
	maxDictImport  = 64 << 20
	dictSchemaLife = 10 * time.Minute
)

type dictColumn struct {
	ColName string `json:"colname"`
	Value   string `json:"value"`
}

type dictTable struct {
	Name  string       `json:"name"`
	Value string       `json:"value"`
	Dict  []dictColumn `json:"dict"`
}

type dictDatabase struct {
	Driver   string `json:"driver"`
	User     string `json:"user,omitempty"`
	Password string `json:"password,omitempty"` // base64
	Port     int    `json:"port,omitempty"`
	Host     string `json:"host,omitempty"`
	DBName   string `json:"dbname"`
}

type dictFile struct {
	Database *dictDatabase `json:"database,omitempty"`
	Tables   []dictTable   `json:"tables"`
}

// ---- storage ----------------------------------------------------------------------

func (s *Store) migrateDictionaries() error {
	var n int
	if err := s.DB().QueryRow(`SELECT COUNT(*) FROM pragma_table_info('connections') WHERE name = 'use_dict'`).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		if _, err := s.DB().Exec(`ALTER TABLE connections ADD COLUMN use_dict INTEGER NOT NULL DEFAULT 0`); err != nil {
			return err
		}
	}
	_, err := s.DB().Exec(`CREATE TABLE IF NOT EXISTS dictionaries (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		conn_id    INTEGER NOT NULL UNIQUE,
		data       TEXT NOT NULL,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`)
	return err
}

// Dictionary returns a connection's dictionary (nil tables: it has none) and
// when it was last changed.
func (s *Store) Dictionary(connID int64, box *secretBox) ([]dictTable, string, error) {
	var data, updated string
	err := s.DB().QueryRow(`SELECT data, updated_at FROM dictionaries WHERE conn_id = ?`, connID).Scan(&data, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", err
	}
	plain, err := s.openData(box, "dictionary", data)
	if err != nil {
		return nil, "", err
	}
	tables := []dictTable{}
	if err := json.Unmarshal([]byte(plain), &tables); err != nil {
		return nil, "", err
	}
	return tables, updated, nil
}

// SaveDictionary replaces a connection's dictionary.
func (s *Store) SaveDictionary(connID int64, box *secretBox, tables []dictTable) (string, error) {
	if tables == nil {
		tables = []dictTable{}
	}
	b, _ := json.Marshal(tables)
	data := s.sealData(box, "dictionary", string(b))
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.DB().Exec(`INSERT INTO dictionaries (conn_id, data, created_at, updated_at) VALUES (?, ?, ?, ?)
		ON CONFLICT(conn_id) DO UPDATE SET data = excluded.data, updated_at = excluded.updated_at`, connID, data, now, now)
	return now, err
}

// DeleteDictionary removes a connection's dictionary (the switch stays).
func (s *Store) DeleteDictionary(connID int64) error {
	_, err := s.DB().Exec(`DELETE FROM dictionaries WHERE conn_id = ?`, connID)
	return err
}

func (s *Store) SetUseDict(connID int64, use bool) error {
	res, err := s.DB().Exec(`UPDATE connections SET use_dict = ? WHERE id = ?`, use, connID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s *Store) UseDict(connID int64) (bool, error) {
	var use bool
	err := s.DB().QueryRow(`SELECT use_dict FROM connections WHERE id = ?`, connID).Scan(&use)
	return use, err
}

// connWithBox reads a saved connection with its credentials, opened with the
// key of an open session.
func (s *Store) connWithBox(id int64, box *secretBox) (SavedConn, error) {
	c, err := s.Get(id)
	if err != nil {
		return c, err
	}
	if c.Lock == "" || box == nil {
		return c, nil
	}
	var raw SavedConn
	if raw, err = scanConn(s.DB().QueryRow(`SELECT `+connCols+` FROM connections WHERE id = ?`, id)); err != nil {
		return c, err
	}
	if err := s.decrypt(&raw); err != nil {
		return c, err
	}
	if raw.Username, err = box.open("username", raw.Username); err != nil {
		return c, err
	}
	if raw.Password, err = box.open("password", raw.Password); err != nil {
		return c, err
	}
	return raw, nil
}

// ---- the schema -------------------------------------------------------------------

// dictObject is a table (or view) of the database with its columns.
type dictObject struct {
	Name    string   `json:"name"`
	Type    string   `json:"type"`
	Columns []string `json:"columns"`
}

type dictSchema struct {
	at      time.Time
	objects []dictObject
	byName  map[string]int
}

var dictSchemas sync.Map // session id → *dictSchema

func (sc *dictSchema) find(name string) *dictObject {
	if i, ok := sc.byName[name]; ok {
		return &sc.objects[i]
	}
	return nil
}

// schemaFor reads the tables and views of a session's database with their
// columns (kept 10 minutes; refresh reads them again).
func (s *server) schemaFor(ctx context.Context, sid string, ss *session, refresh bool) (*dictSchema, error) {
	if v, ok := dictSchemas.Load(sid); ok && !refresh && time.Since(v.(*dictSchema).at) < dictSchemaLife {
		return v.(*dictSchema), nil
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	groups, err := listObjects(ctx, ss.engine, ss.db)
	if err != nil {
		return nil, fmt.Errorf("reading the tables: %w", err)
	}
	sc := &dictSchema{at: time.Now(), byName: map[string]int{}}
	b := backendOf(ss.db)
	for _, g := range groups {
		if !g.Queryable {
			continue
		}
		for _, name := range g.Items {
			if _, dup := sc.byName[name]; dup {
				continue
			}
			var cols []string
			if b != nil {
				cols = backendColumns(ctx, b, name)
			} else if cols, err = listColumns(ctx, ss.engine, ss.db, name); err != nil {
				if ctx.Err() != nil {
					return nil, fmt.Errorf("reading the columns: %w", ctx.Err())
				}
				cols = nil // one that can't be read: no columns
			}
			if cols == nil {
				cols = []string{}
			}
			sc.byName[name] = len(sc.objects)
			sc.objects = append(sc.objects, dictObject{Name: name, Type: g.Type, Columns: cols})
		}
	}
	dictSchemas.Range(func(k, v any) bool { // forget those of closed sessions
		if time.Since(v.(*dictSchema).at) > dictSchemaLife {
			dictSchemas.Delete(k)
		}
		return true
	})
	dictSchemas.Store(sid, sc)
	return sc, nil
}

// backendColumns are the columns of an object of a database that isn't SQL:
// those of the first rows of its query.
func backendColumns(ctx context.Context, b backend, name string) []string {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	q, err := b.SelectFor(ctx, name)
	if err != nil {
		return nil
	}
	rs, err := b.Query(ctx, q)
	if err != nil {
		return nil
	}
	defer rs.Close()
	return slices.Clone(rs.Columns())
}

// generateDictionary is every table with its columns, each named as it is
// (or as keep names it).
func generateDictionary(sc *dictSchema, keep []dictTable) []dictTable {
	old := map[string]dictTable{}
	for _, t := range keep {
		old[t.Name] = t
	}
	out := make([]dictTable, 0, len(sc.objects))
	for _, o := range sc.objects {
		t := dictTable{Name: o.Name, Value: o.Name, Dict: make([]dictColumn, 0, len(o.Columns))}
		prev, had := old[o.Name]
		if had && prev.Value != "" {
			t.Value = prev.Value
		}
		for _, c := range o.Columns {
			col := dictColumn{ColName: c, Value: c}
			if had {
				for _, pc := range prev.Dict {
					if pc.ColName == c && pc.Value != "" {
						col.Value = pc.Value
					}
				}
			}
			t.Dict = append(t.Dict, col)
		}
		out = append(out, t)
	}
	return out
}

// ---- validating -------------------------------------------------------------------

type dictProblem struct {
	Path    string `json:"path"` // e.g. tables[3].dict[1].colname
	Message string `json:"message"`
}

type dictReport struct {
	Valid    bool          `json:"valid"`
	Errors   []dictProblem `json:"errors"`
	Warnings []dictProblem `json:"warnings"`
	Tables   int           `json:"tables"`
	Columns  int           `json:"columns"`
	Skipped  int           `json:"skipped,omitempty"` // unknown entries left out (skipUnknown)
}

func (r *dictReport) err(path, f string, a ...any) {
	r.Errors = append(r.Errors, dictProblem{path, fmt.Sprintf(f, a...)})
}
func (r *dictReport) warn(path, f string, a ...any) {
	r.Warnings = append(r.Warnings, dictProblem{path, fmt.Sprintf(f, a...)})
}

// jsonType names the JSON type of a raw value, for messages.
func dictType(raw json.RawMessage) string {
	t := bytes.TrimSpace(raw)
	switch {
	case len(t) == 0:
		return "nothing"
	case t[0] == '{':
		return "an object"
	case t[0] == '[':
		return "a list"
	case t[0] == '"':
		return "text"
	case string(t) == "null":
		return "null"
	case string(t) == "true" || string(t) == "false":
		return "true/false"
	default:
		return "a number"
	}
}

// strField reads a required text field of obj.
func strField(rep *dictReport, obj map[string]json.RawMessage, path, key string) (string, bool) {
	raw, ok := obj[key]
	if !ok {
		rep.err(path, "%q is missing", key)
		return "", false
	}
	var v string
	if err := json.Unmarshal(raw, &v); err != nil {
		rep.err(path+"."+key, "%q must be text, not %s", key, dictType(raw))
		return "", false
	}
	return v, true
}

func unknownKeys(rep *dictReport, obj map[string]json.RawMessage, path string, known ...string) {
	for k := range obj {
		if !slices.Contains(known, k) {
			rep.warn(path+"."+k, "%q isn't a dictionary field: ignored", k)
		}
	}
}

func checkValue(rep *dictReport, path, v string) string {
	v = strings.TrimSpace(v)
	if len([]rune(v)) > maxDictValue {
		rep.err(path, "the name is longer than %d characters", maxDictValue)
	}
	if strings.ContainsAny(v, "\r\n\t") {
		rep.err(path, "the name has a line break or tab")
	}
	return v
}

// suggest is a "did you mean" for a name that differs only in case.
func suggest(name string, names []string) string {
	for _, n := range names {
		if strings.EqualFold(n, name) {
			return fmt.Sprintf(" (did you mean %q? names are matched exactly, case included)", n)
		}
	}
	return ""
}

// parseDictionary checks a dictionary file against the database (sc; nil:
// structure only) and returns its tables. Unknown tables and columns are
// errors, or with skipUnknown warnings and left out.
func parseDictionary(b []byte, sc *dictSchema, engine string, skipUnknown bool) ([]dictTable, *dictReport) {
	rep := &dictReport{Errors: []dictProblem{}, Warnings: []dictProblem{}}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(b, &top); err != nil {
		var se *json.SyntaxError
		if errors.As(err, &se) {
			line, col := lineCol(b, se.Offset)
			rep.err("", "not valid JSON: %v (line %d, column %d)", err, line, col)
		} else {
			rep.err("", "not valid JSON: the file must be an object {\"database\": …, \"tables\": […]}")
		}
		return nil, rep
	}
	unknownKeys(rep, top, "", "database", "tables")
	if raw, ok := top["database"]; ok && dictType(raw) != "null" {
		var db map[string]json.RawMessage
		if err := json.Unmarshal(raw, &db); err != nil {
			rep.err("database", "\"database\" must be an object, not %s", dictType(raw))
		} else {
			unknownKeys(rep, db, "database", "driver", "user", "password", "port", "host", "dbname")
			var drv string
			if r, ok := db["driver"]; ok && json.Unmarshal(r, &drv) == nil && drv != "" && engine != "" &&
				!strings.EqualFold(drv, engine) && !strings.EqualFold(dialect(drv), dialect(engine)) {
				rep.warn("database.driver", "the file is of a %s database; this connection is %s", drv, engine)
			}
			if r, ok := db["port"]; ok {
				var p int
				if json.Unmarshal(r, &p) != nil {
					rep.err("database.port", "\"port\" must be a whole number, not %s", dictType(r))
				}
			}
			if r, ok := db["password"]; ok {
				var p string
				if json.Unmarshal(r, &p) != nil {
					rep.err("database.password", "\"password\" must be text (base64)")
				} else if _, err := base64.StdEncoding.DecodeString(p); err != nil && p != "" {
					rep.err("database.password", "\"password\" isn't base64")
				}
			}
			rep.warn("database", "the connection settings in the file are not used: the dictionary is attached to this connection")
		}
	}
	raw, ok := top["tables"]
	if !ok {
		rep.err("", "\"tables\" is missing")
		return nil, rep
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		rep.err("tables", "\"tables\" must be a list, not %s", dictType(raw))
		return nil, rep
	}
	var all []string
	if sc != nil {
		for _, o := range sc.objects {
			all = append(all, o.Name)
		}
	}
	seen := map[string]string{}
	tables := []dictTable{}
	for i, it := range items {
		path := fmt.Sprintf("tables[%d]", i)
		var obj map[string]json.RawMessage
		if err := json.Unmarshal(it, &obj); err != nil {
			rep.err(path, "a table must be an object, not %s", dictType(it))
			continue
		}
		unknownKeys(rep, obj, path, "name", "value", "dict")
		name, okName := strField(rep, obj, path, "name")
		if okName && name == "" {
			rep.err(path+".name", "\"name\" is empty")
			okName = false
		}
		if okName {
			path = fmt.Sprintf("tables[%d] (%s)", i, name)
		}
		value, okVal := strField(rep, obj, path, "value")
		if okVal {
			value = checkValue(rep, path+".value", value)
		}
		if okName {
			if first, dup := seen[name]; dup {
				rep.err(path+".name", "table %q is in the file twice (first at %s)", name, first)
				okName = false
			} else {
				seen[name] = fmt.Sprintf("tables[%d]", i)
			}
		}
		var obj2 *dictObject
		unknown := false
		if okName && sc != nil {
			if obj2 = sc.find(name); obj2 == nil {
				unknown = true
				if skipUnknown {
					rep.warn(path+".name", "there is no table or view %q in this database: left out%s", name, suggest(name, all))
					rep.Skipped++
				} else {
					rep.err(path+".name", "there is no table or view %q in this database%s", name, suggest(name, all))
				}
			}
		}
		t := dictTable{Name: name, Value: value, Dict: []dictColumn{}}
		if rawDict, ok := obj["dict"]; ok && dictType(rawDict) != "null" {
			var cols []json.RawMessage
			if err := json.Unmarshal(rawDict, &cols); err != nil {
				rep.err(path+".dict", "\"dict\" must be a list, not %s", dictType(rawDict))
			}
			seenCol := map[string]int{}
			for j, cr := range cols {
				cpath := fmt.Sprintf("%s.dict[%d]", path, j)
				var cobj map[string]json.RawMessage
				if err := json.Unmarshal(cr, &cobj); err != nil {
					rep.err(cpath, "a column must be an object, not %s", dictType(cr))
					continue
				}
				unknownKeys(rep, cobj, cpath, "colname", "value")
				cn, okC := strField(rep, cobj, cpath, "colname")
				if okC && cn == "" {
					rep.err(cpath+".colname", "\"colname\" is empty")
					okC = false
				}
				cv, okV := strField(rep, cobj, cpath, "value")
				if okV {
					cv = checkValue(rep, cpath+".value", cv)
				}
				if !okC {
					continue
				}
				if first, dup := seenCol[cn]; dup {
					rep.err(cpath+".colname", "column %q of %q is in the file twice (first at dict[%d])", cn, name, first)
					continue
				}
				seenCol[cn] = j
				if obj2 != nil && !slices.Contains(obj2.Columns, cn) {
					if skipUnknown {
						rep.warn(cpath+".colname", "%q has no column %q: left out%s", name, cn, suggest(cn, obj2.Columns))
						rep.Skipped++
						continue
					}
					rep.err(cpath+".colname", "%q has no column %q%s", name, cn, suggest(cn, obj2.Columns))
				}
				t.Dict = append(t.Dict, dictColumn{ColName: cn, Value: cv})
			}
		}
		if okName && !unknown {
			tables = append(tables, t)
			rep.Tables++
			rep.Columns += len(t.Dict)
		}
	}
	rep.Valid = len(rep.Errors) == 0
	return tables, rep
}

func lineCol(b []byte, off int64) (int, int) {
	line, col := 1, 1
	for i := int64(0); i < off && i < int64(len(b)); i++ {
		if b[i] == '\n' {
			line, col = line+1, 1
		} else {
			col++
		}
	}
	return line, col
}

// cleanTables drops empty table and column names that only repeat the
// original (they add nothing), and keeps everything else as given.
func cleanTables(tables []dictTable) []dictTable {
	out := make([]dictTable, 0, len(tables))
	for _, t := range tables {
		t.Value = strings.TrimSpace(t.Value)
		cols := make([]dictColumn, 0, len(t.Dict))
		for _, c := range t.Dict {
			c.Value = strings.TrimSpace(c.Value)
			cols = append(cols, c)
		}
		t.Dict = cols
		out = append(out, t)
	}
	return out
}

// ---- the API ----------------------------------------------------------------------

// dictSession is the open session of a request, opened from a saved
// connection: the dictionary belongs to that connection.
func (s *server) dictSession(w http.ResponseWriter, r *http.Request, sid string) (*session, bool) {
	ss, err := s.session(r, sid)
	if err != nil {
		writeErr(w, 401, err)
		return nil, false
	}
	if ss.savedID == 0 {
		writeErr(w, 400, errors.New("a dictionary belongs to a saved connection: save this connection first"))
		return nil, false
	}
	return ss, true
}

func dictStats(tables []dictTable) (named, cols, namedCols int) {
	for _, t := range tables {
		if t.Value != "" && t.Value != t.Name {
			named++
		}
		for _, c := range t.Dict {
			cols++
			if c.Value != "" && c.Value != c.ColName {
				namedCols++
			}
		}
	}
	return
}

func dictJSON(ss *session, tables []dictTable, updated string, use bool) map[string]any {
	named, cols, namedCols := dictStats(tables)
	return map[string]any{"connection": ss.label, "connId": ss.savedID, "exists": tables != nil, "use": use,
		"updated": updated, "tables": orEmpty(tables), "counts": map[string]int{"tables": len(tables), "namedTables": named,
			"columns": cols, "namedColumns": namedCols}}
}

func orEmpty(t []dictTable) []dictTable {
	if t == nil {
		return []dictTable{}
	}
	return t
}

// GET /api/dictionary?session=…[&schema=1[&refresh=1]]: the dictionary, the
// switch, and with schema=1 the database's tables and columns.
func (s *server) handleGetDictionary(w http.ResponseWriter, r *http.Request) {
	sid := r.URL.Query().Get("session")
	ss, ok := s.dictSession(w, r, sid)
	if !ok {
		return
	}
	tables, updated, err := s.store.Dictionary(ss.savedID, ss.connBox)
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	use, _ := s.store.UseDict(ss.savedID)
	out := dictJSON(ss, tables, updated, use)
	if r.URL.Query().Get("schema") == "1" {
		sc, err := s.schemaFor(r.Context(), sid, ss, r.URL.Query().Get("refresh") == "1")
		if err != nil {
			writeErr(w, 500, err)
			return
		}
		out["schema"] = sc.objects
	}
	writeJSON(w, 200, out)
}

// PUT /api/dictionary {session, tables, skipUnknown}: creates or replaces
// the dictionary, checked against the database first.
func (s *server) handlePutDictionary(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Session     string          `json:"session"`
		Tables      json.RawMessage `json:"tables"`
		SkipUnknown bool            `json:"skipUnknown"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, 400, err)
		return
	}
	ss, ok := s.dictSession(w, r, req.Session)
	if !ok {
		return
	}
	file, _ := json.Marshal(map[string]json.RawMessage{"tables": req.Tables})
	if req.Tables == nil {
		file = []byte(`{}`)
	}
	s.importDictionary(w, r, req.Session, ss, file, req.SkipUnknown, "saved")
}

// importDictionary checks a dictionary file and, when it is valid, makes it
// the connection's dictionary; otherwise the dictionary stays as it was.
func (s *server) importDictionary(w http.ResponseWriter, r *http.Request, sid string, ss *session, file []byte, skipUnknown bool, how string) {
	sc, err := s.schemaFor(r.Context(), sid, ss, false)
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	tables, rep := parseDictionary(file, sc, ss.kind(), skipUnknown)
	if !rep.Valid {
		logAction(r, "[%s] dictionary %s REFUSED: %d error(s)", ss.label, how, len(rep.Errors))
		rb, _ := json.Marshal(rep)
		writeOpaqueErr(w, 400, map[string]string{"report": string(rb)}, fmt.Sprintf("the dictionary has %d error(s): nothing was changed", len(rep.Errors)))
		return
	}
	updated, err := s.store.SaveDictionary(ss.savedID, ss.connBox, cleanTables(tables))
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	logAction(r, "[%s] dictionary %s: %d tables, %d columns", ss.label, how, rep.Tables, rep.Columns)
	s.event(r, "dictionary", false, "[%s] dictionary %s: %d tables, %d columns", ss.label, how, rep.Tables, rep.Columns)
	use, _ := s.store.UseDict(ss.savedID)
	out := dictJSON(ss, tables, updated, use)
	out["report"] = rep
	writeJSON(w, 200, out)
}

// POST /api/dictionary/validate?session=…[&skipUnknown=1] (the file as the
// body): the report of an import, changing nothing.
func (s *server) handleValidateDictionary(w http.ResponseWriter, r *http.Request) {
	sid := r.URL.Query().Get("session")
	ss, ok := s.dictSession(w, r, sid)
	if !ok {
		return
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, maxDictImport))
	if err != nil {
		writeErr(w, 400, err)
		return
	}
	sc, err := s.schemaFor(r.Context(), sid, ss, false)
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	_, rep := parseDictionary(b, sc, ss.kind(), r.URL.Query().Get("skipUnknown") == "1")
	writeJSON(w, 200, map[string]any{"report": rep})
}

// POST /api/dictionary/import?session=…[&skipUnknown=1] (the file as the
// body): validates it and, only when it is valid, replaces the dictionary.
func (s *server) handleImportDictionary(w http.ResponseWriter, r *http.Request) {
	sid := r.URL.Query().Get("session")
	ss, ok := s.dictSession(w, r, sid)
	if !ok {
		return
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, maxDictImport+1))
	if err != nil {
		writeErr(w, 400, err)
		return
	}
	if len(b) > maxDictImport {
		writeErr(w, 400, fmt.Errorf("the file is larger than %d MB", maxDictImport>>20))
		return
	}
	s.importDictionary(w, r, sid, ss, b, r.URL.Query().Get("skipUnknown") == "1", "imported")
}

// POST /api/dictionary/generate {session, save, keepNames, refresh}: a
// dictionary of every table and column of the database, named as they are
// (keepNames: the names of the current dictionary kept). With save it
// becomes the dictionary; otherwise it is only returned.
func (s *server) handleGenerateDictionary(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Session   string `json:"session"`
		Save      bool   `json:"save"`
		KeepNames bool   `json:"keepNames"`
		Refresh   bool   `json:"refresh"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, 400, err)
		return
	}
	ss, ok := s.dictSession(w, r, req.Session)
	if !ok {
		return
	}
	sc, err := s.schemaFor(r.Context(), req.Session, ss, req.Refresh)
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	cur, updated, err := s.store.Dictionary(ss.savedID, ss.connBox)
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	var keep []dictTable
	if req.KeepNames {
		keep = cur
	}
	tables := generateDictionary(sc, keep)
	if req.Save {
		if updated, err = s.store.SaveDictionary(ss.savedID, ss.connBox, tables); err != nil {
			writeErr(w, 500, err)
			return
		}
		logAction(r, "[%s] dictionary generated from the database: %d tables", ss.label, len(tables))
		s.event(r, "dictionary", false, "[%s] dictionary generated from the database: %d tables", ss.label, len(tables))
	}
	use, _ := s.store.UseDict(ss.savedID)
	out := dictJSON(ss, tables, updated, use)
	out["saved"] = req.Save
	if !req.Save {
		out["exists"] = cur != nil
	}
	writeJSON(w, 200, out)
}

// GET /api/dictionary/export?session=…[&credentials=1][&refresh=1]: the
// dictionary as a JSON file with every table and column of the database
// (generated from the database when there is no dictionary yet). The user
// name and password are only in the file with credentials=1.
func (s *server) handleExportDictionary(w http.ResponseWriter, r *http.Request) {
	sid := r.URL.Query().Get("session")
	ss, ok := s.dictSession(w, r, sid)
	if !ok {
		return
	}
	tables, _, err := s.store.Dictionary(ss.savedID, ss.connBox)
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	// Every table and column of the database, to edit: the friendly names
	// given, the real ones elsewhere (and the dictionary's entries for names
	// no longer in the database, kept as they are).
	generated := tables == nil
	sc, err := s.schemaFor(r.Context(), sid, ss, r.URL.Query().Get("refresh") == "1")
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	full := generateDictionary(sc, tables)
	for _, t := range tables {
		if sc.find(t.Name) == nil {
			full = append(full, t)
		}
	}
	tables = full
	c, err := s.store.connWithBox(ss.savedID, ss.connBox)
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	creds := r.URL.Query().Get("credentials") == "1"
	db := &dictDatabase{Driver: c.Engine, Host: c.Host, Port: c.Port, DBName: c.Database}
	if creds {
		db.User, db.Password = c.Username, base64.StdEncoding.EncodeToString([]byte(c.Password))
	}
	b, _ := json.MarshalIndent(dictFile{Database: db, Tables: tables}, "", "  ")
	name := connFolderName(ss.label) + "-dictionary"
	if generated {
		name += "-generated"
	}
	if creds {
		name += "-with-credentials"
	}
	how := "exported"
	if generated {
		how = "exported (generated from the database)"
	}
	logAction(r, "[%s] dictionary %s: %d tables, credentials %s", ss.label, how, len(tables), map[bool]string{true: "included", false: "left out"}[creds])
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+strings.ReplaceAll(name, `"`, "")+`.json"`)
	w.Header().Set("Cache-Control", "no-store")
	w.Write(append(b, '\n'))
}

// PATCH /api/dictionary/entry {session, table, column, value}: the friendly
// name of one table (no column) or one column; value "" removes it (the
// original name is shown again).
func (s *server) handleDictionaryEntry(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Session string `json:"session"`
		Table   string `json:"table"`
		Column  string `json:"column"`
		Value   string `json:"value"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, 400, err)
		return
	}
	ss, ok := s.dictSession(w, r, req.Session)
	if !ok {
		return
	}
	rep := &dictReport{}
	value := checkValue(rep, "value", req.Value)
	if len(rep.Errors) > 0 {
		writeErr(w, 400, errors.New(rep.Errors[0].Message))
		return
	}
	sc, err := s.schemaFor(r.Context(), req.Session, ss, false)
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	o := sc.find(req.Table)
	if o == nil {
		writeErr(w, 404, fmt.Errorf("there is no table or view %q in this database", req.Table))
		return
	}
	if req.Column != "" && !slices.Contains(o.Columns, req.Column) {
		writeErr(w, 404, fmt.Errorf("%q has no column %q", req.Table, req.Column))
		return
	}
	tables, _, err := s.store.Dictionary(ss.savedID, ss.connBox)
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	i := slices.IndexFunc(tables, func(t dictTable) bool { return t.Name == req.Table })
	if i < 0 {
		tables = append(tables, dictTable{Name: req.Table, Value: "", Dict: []dictColumn{}})
		i = len(tables) - 1
	}
	if req.Column == "" {
		tables[i].Value = value
	} else {
		j := slices.IndexFunc(tables[i].Dict, func(c dictColumn) bool { return c.ColName == req.Column })
		if j < 0 {
			tables[i].Dict = append(tables[i].Dict, dictColumn{ColName: req.Column})
			j = len(tables[i].Dict) - 1
		}
		tables[i].Dict[j].Value = value
	}
	updated, err := s.store.SaveDictionary(ss.savedID, ss.connBox, tables)
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	what := req.Table
	if req.Column != "" {
		what += "." + req.Column
	}
	logAction(r, "[%s] dictionary: named %s", ss.label, what)
	writeJSON(w, 200, map[string]any{"ok": true, "updated": updated, "table": req.Table, "column": req.Column, "value": value})
}

// DELETE /api/dictionary?session=…: removes the dictionary.
func (s *server) handleDeleteDictionary(w http.ResponseWriter, r *http.Request) {
	ss, ok := s.dictSession(w, r, r.URL.Query().Get("session"))
	if !ok {
		return
	}
	if err := s.store.DeleteDictionary(ss.savedID); err != nil {
		writeErr(w, 500, err)
		return
	}
	logAction(r, "[%s] dictionary deleted", ss.label)
	s.event(r, "dictionary", false, "[%s] dictionary deleted", ss.label)
	writeJSON(w, 200, map[string]any{"ok": true})
}

// PUT /api/dictionary/use {session, use}: the Use Dictionary switch of the
// session's saved connection.
func (s *server) handleUseDictionary(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Session string `json:"session"`
		Use     bool   `json:"use"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, 400, err)
		return
	}
	ss, ok := s.dictSession(w, r, req.Session)
	if !ok {
		return
	}
	if err := s.store.SetUseDict(ss.savedID, req.Use); err != nil {
		writeErr(w, 500, err)
		return
	}
	logAction(r, "[%s] Use Dictionary %s", ss.label, map[bool]string{true: "on", false: "off"}[req.Use])
	s.notify(r, "connections", 0, "changed Use Dictionary of “%s”", ss.label)
	writeJSON(w, 200, map[string]any{"ok": true, "use": req.Use})
}

func registerDictionary(s *server, mux *http.ServeMux) {
	mux.HandleFunc("GET /api/dictionary", s.handleGetDictionary)
	mux.HandleFunc("PUT /api/dictionary", s.handlePutDictionary)
	mux.HandleFunc("DELETE /api/dictionary", s.handleDeleteDictionary)
	mux.HandleFunc("POST /api/dictionary/validate", s.handleValidateDictionary)
	mux.HandleFunc("POST /api/dictionary/import", s.handleImportDictionary)
	mux.HandleFunc("POST /api/dictionary/generate", s.handleGenerateDictionary)
	mux.HandleFunc("GET /api/dictionary/export", s.handleExportDictionary)
	mux.HandleFunc("PATCH /api/dictionary/entry", s.handleDictionaryEntry)
	mux.HandleFunc("PUT /api/dictionary/use", s.handleUseDictionary)
}
