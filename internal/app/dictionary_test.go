package app

import (
	"bytes"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

// dictTestServer is a server with a saved SQLite connection open as session d1.
func dictTestServer(t *testing.T) (*server, int64, *sql.DB) {
	t.Helper()
	s := newTestServer(t)
	path := filepath.Join(t.TempDir(), "shop.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	for _, q := range []string{
		`CREATE TABLE ACO (ACO_COD TEXT PRIMARY KEY, ACO_DESC TEXT, ACO_APP TEXT)`,
		`CREATE TABLE COL (COL_COL TEXT)`,
		`CREATE TABLE "Mixed" ("lowerCol" INTEGER)`,
		`CREATE VIEW V_ACO AS SELECT ACO_COD FROM ACO`,
		`INSERT INTO ACO VALUES ('X', 'an x', 'app')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	id, box, err := s.store.SaveLocked(SavedConn{Name: "shop", ConnParams: ConnParams{Engine: EngineSQLite, Database: path, Username: "sysdba", Password: "s3cret-pw"}}, "lock-pw-1", nil)
	if err != nil {
		t.Fatal(err)
	}
	s.sessions["d1"] = &session{engine: EngineSQLite, label: "shop", db: db, savedID: id, connBox: box}
	return s, id, db
}

type dictCall struct {
	s *server
	t *testing.T
}

func (c dictCall) do(method, target string, body any) (int, map[string]any, string) {
	c.t.Helper()
	var rd *bytes.Reader
	switch b := body.(type) {
	case nil:
		rd = bytes.NewReader(nil)
	case string:
		rd = bytes.NewReader([]byte(b))
	default:
		j, _ := json.Marshal(b)
		rd = bytes.NewReader(j)
	}
	req := jsonReq(method, target, rd)
	rec := httptest.NewRecorder()
	path := strings.SplitN(target, "?", 2)[0]
	switch method + " " + path {
	case "GET /api/dictionary":
		c.s.handleGetDictionary(rec, req)
	case "PUT /api/dictionary":
		c.s.handlePutDictionary(rec, req)
	case "DELETE /api/dictionary":
		c.s.handleDeleteDictionary(rec, req)
	case "POST /api/dictionary/validate":
		c.s.handleValidateDictionary(rec, req)
	case "POST /api/dictionary/import":
		c.s.handleImportDictionary(rec, req)
	case "POST /api/dictionary/generate":
		c.s.handleGenerateDictionary(rec, req)
	case "GET /api/dictionary/export":
		c.s.handleExportDictionary(rec, req)
	case "PATCH /api/dictionary/entry":
		c.s.handleDictionaryEntry(rec, req)
	case "PUT /api/dictionary/use":
		c.s.handleUseDictionary(rec, req)
	default:
		c.t.Fatalf("no route %s %s", method, path)
	}
	var out map[string]any
	json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out, rec.Body.String()
}

func names(out map[string]any) map[string]string {
	m := map[string]string{}
	tables, _ := out["tables"].([]any)
	for _, t := range tables {
		tm := t.(map[string]any)
		m[tm["name"].(string)] = tm["value"].(string)
		for _, c := range tm["dict"].([]any) {
			cm := c.(map[string]any)
			m[tm["name"].(string)+"."+cm["colname"].(string)] = cm["value"].(string)
		}
	}
	return m
}

func TestDictionaryExportEditImport(t *testing.T) {
	s, id, db := dictTestServer(t)
	c := dictCall{s, t}

	code, out, _ := c.do("GET", "/api/dictionary?session=d1&schema=1", nil)
	if code != 200 || out["exists"] != false || len(out["schema"].([]any)) != 4 {
		t.Fatalf("get with none: %d %v", code, out)
	}
	if code, _, _ := c.do("GET", "/api/dictionary?session=nope", nil); code != 401 {
		t.Errorf("without an open connection: %d", code)
	}

	// Export with none: generated, every table and view, original names, no credentials.
	code, _, body := c.do("GET", "/api/dictionary/export?session=d1", nil)
	if code != 200 {
		t.Fatalf("export: %d %s", code, body)
	}
	var f dictFile
	if err := json.Unmarshal([]byte(body), &f); err != nil {
		t.Fatal(err)
	}
	if f.Database == nil || f.Database.Driver != "sqlite" || f.Database.User != "" || f.Database.Password != "" || strings.Contains(body, "s3cret") {
		t.Errorf("export without credentials: %+v", f.Database)
	}
	if len(f.Tables) != 4 || f.Tables[0].Name != "ACO" || f.Tables[0].Value != "ACO" || len(f.Tables[0].Dict) != 3 || f.Tables[0].Dict[1].ColName != "ACO_DESC" {
		t.Fatalf("generated: %+v", f.Tables)
	}
	_, _, withCreds := c.do("GET", "/api/dictionary/export?session=d1&credentials=1", nil)
	var f2 dictFile
	json.Unmarshal([]byte(withCreds), &f2)
	if pw, _ := base64.StdEncoding.DecodeString(f2.Database.Password); string(pw) != "s3cret-pw" || f2.Database.User != "sysdba" {
		t.Errorf("export with credentials: %+v", f2.Database)
	}
	if code, out, _ := c.do("GET", "/api/dictionary?session=d1", nil); out["exists"] != false {
		t.Errorf("exporting saved a dictionary: %d %v", code, out)
	}

	// Edit the file and import it (with the credentials in it: not applied).
	f2.Tables[0].Value = "ApplicationCodes"
	f2.Tables[0].Dict[0].Value = "ApplicationAccessCode"
	f2.Tables[2].Dict[0].Value = "Lower column" // "Mixed"."lowerCol": case kept
	edited, _ := json.Marshal(f2)
	code, out, body = c.do("POST", "/api/dictionary/import?session=d1", string(edited))
	if code != 200 {
		t.Fatalf("import: %d %s", code, body)
	}
	n := names(out)
	if n["ACO"] != "ApplicationCodes" || n["ACO.ACO_COD"] != "ApplicationAccessCode" || n["Mixed.lowerCol"] != "Lower column" || n["COL"] != "COL" {
		t.Errorf("imported: %v", n)
	}
	if c, _ := s.store.Get(id); c.Database == "" || c.Engine != EngineSQLite {
		t.Error("the import changed the connection")
	}

	// Invalid imports change nothing, and say why.
	bad := map[string]string{
		"not json":        `{"tables": [`,
		"no tables":       `{"database": {}}`,
		"missing value":   `{"tables": [{"name": "ACO", "dict": []}]}`,
		"duplicate table": `{"tables": [{"name": "ACO", "value": "A"}, {"name": "ACO", "value": "B"}]}`,
		"duplicate col":   `{"tables": [{"name": "ACO", "value": "A", "dict": [{"colname": "ACO_COD", "value": "x"}, {"colname": "ACO_COD", "value": "y"}]}]}`,
		"unknown table":   `{"tables": [{"name": "NOPE", "value": "A"}]}`,
		"unknown column":  `{"tables": [{"name": "ACO", "value": "A", "dict": [{"colname": "aco_cod", "value": "x"}]}]}`,
		"wrong type":      `{"tables": [{"name": "ACO", "value": 5}]}`,
	}
	want := map[string]string{"not json": "not valid JSON", "no tables": `"tables" is missing`, "missing value": `"value" is missing`,
		"duplicate table": "twice", "duplicate col": "twice", "unknown table": `no table or view "NOPE"`,
		"unknown column": `did you mean "ACO_COD"`, "wrong type": "must be text"}
	for k, file := range bad {
		code, out, body := c.do("POST", "/api/dictionary/import?session=d1", file)
		if code != 400 || !strings.Contains(strings.ReplaceAll(body, `\"`, `"`), want[k]) || out["report"] == nil {
			t.Errorf("%s: %d %s", k, code, body)
		}
	}
	_, out, _ = c.do("GET", "/api/dictionary?session=d1", nil)
	if names(out)["ACO"] != "ApplicationCodes" {
		t.Errorf("an invalid import changed the dictionary: %v", names(out))
	}
	// Validate only: a report, nothing saved.
	_, out, _ = c.do("POST", "/api/dictionary/validate?session=d1", bad["unknown table"])
	if r := out["report"].(map[string]any); r["valid"] != false {
		t.Errorf("validate: %v", out)
	}
	// skipUnknown leaves unknown entries out with a warning.
	code, out, body = c.do("POST", "/api/dictionary/import?session=d1&skipUnknown=1", `{"tables": [{"name": "NOPE", "value": "A"}, {"name": "COL", "value": "Colour", "dict": [{"colname": "COL_COL", "value": "Colour"}]}]}`)
	if code != 200 || names(out)["COL"] != "Colour" || len(out["tables"].([]any)) != 1 {
		t.Errorf("skipUnknown: %d %s", code, body)
	}

	// One entry at a time.
	if code, _, body := c.do("PATCH", "/api/dictionary/entry", map[string]any{"session": "d1", "table": "ACO", "column": "ACO_DESC", "value": "Description"}); code != 200 {
		t.Fatalf("entry: %d %s", code, body)
	}
	if code, _, _ := c.do("PATCH", "/api/dictionary/entry", map[string]any{"session": "d1", "table": "ACO", "column": "NOPE", "value": "x"}); code != 404 {
		t.Errorf("entry for an unknown column: %d", code)
	}
	_, out, _ = c.do("GET", "/api/dictionary?session=d1", nil)
	if n := names(out); n["ACO.ACO_DESC"] != "Description" || n["COL"] != "Colour" {
		t.Errorf("after the entry: %v", n)
	}

	// Generate with keepNames keeps the names and adds the rest; save makes it the dictionary.
	code, out, _ = c.do("POST", "/api/dictionary/generate", map[string]any{"session": "d1", "keepNames": true, "save": true})
	if n := names(out); code != 200 || n["COL"] != "Colour" || n["ACO"] != "ACO" || n["ACO.ACO_DESC"] != "Description" || n["V_ACO.ACO_COD"] != "ACO_COD" {
		t.Errorf("generate keepNames: %d %v", code, n)
	}

	// PUT replaces it as a whole.
	code, out, body = c.do("PUT", "/api/dictionary", map[string]any{"session": "d1", "tables": []map[string]any{{"name": "ACO", "value": "Codes", "dict": []any{}}}})
	if code != 200 || len(out["tables"].([]any)) != 1 {
		t.Errorf("put: %d %s", code, body)
	}

	// The switch: per connection, in the list of connections.
	if code, _, _ := c.do("PUT", "/api/dictionary/use", map[string]any{"session": "d1", "use": true}); code != 200 {
		t.Fatal("use")
	}
	list, _ := s.store.List()
	if len(list) != 1 || !list[0].UseDict {
		t.Errorf("useDict in the list: %+v", list)
	}
	// Saving the connection keeps it unless the save says otherwise.
	save := func(extra map[string]any) {
		body := map[string]any{"id": id, "name": "shop", "engine": "sqlite", "database": list[0].Database, "keepPassword": true, "lockPassword": "lock-pw-1"}
		for k, v := range extra {
			body[k] = v
		}
		b, _ := json.Marshal(body)
		rec := httptest.NewRecorder()
		s.handleSaveConn(rec, jsonReq("POST", "/api/connections", bytes.NewReader(b)))
		if rec.Code != 200 {
			t.Fatalf("save conn: %d %s", rec.Code, rec.Body)
		}
	}
	save(nil)
	if use, _ := s.store.UseDict(id); !use {
		t.Error("a save without useDict turned the switch off")
	}
	save(map[string]any{"useDict": false})
	if use, _ := s.store.UseDict(id); use {
		t.Error("useDict false wasn't saved")
	}

	// A new connection password reseals the dictionary.
	_, oldBox, _ := s.store.Unlock(id, "lock-pw-1")
	c0, _ := s.store.connWithBox(id, oldBox)
	_, newBox, err := s.store.SaveLocked(c0, "lock-pw-2", oldBox)
	if err != nil {
		t.Fatal(err)
	}
	if tables, _, err := s.store.Dictionary(id, newBox); err != nil || len(tables) != 1 || tables[0].Value != "Codes" {
		t.Errorf("after a new password: %v %v", tables, err)
	}
	if _, _, err := s.store.Dictionary(id, oldBox); err == nil {
		t.Error("the old key still opens the dictionary")
	}

	// The database itself was never changed.
	var tabs int
	db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE name IN ('ACO', 'COL', 'Mixed', 'V_ACO')`).Scan(&tabs)
	if tabs != 4 {
		t.Errorf("the database changed: %d", tabs)
	}

	// Deleting the connection deletes its dictionary.
	if err := s.store.Delete(id, newBox); err != nil {
		t.Fatal(err)
	}
	var left int
	s.store.DB().QueryRow(`SELECT COUNT(*) FROM dictionaries`).Scan(&left)
	if left != 0 {
		t.Errorf("%d dictionaries left after deleting the connection", left)
	}
}

// Each connection has its own dictionary.
func TestDictionaryPerConnection(t *testing.T) {
	s, _, db := dictTestServer(t)
	id2, box2, err := s.store.SaveLocked(SavedConn{Name: "shop2", ConnParams: ConnParams{Engine: EngineSQLite, Database: "x.db"}}, "lock-pw-3", nil)
	if err != nil {
		t.Fatal(err)
	}
	s.sessions["d2"] = &session{engine: EngineSQLite, label: "shop2", db: db, savedID: id2, connBox: box2}
	c := dictCall{s, t}
	c.do("PATCH", "/api/dictionary/entry", map[string]any{"session": "d1", "table": "ACO", "value": "One"})
	c.do("PATCH", "/api/dictionary/entry", map[string]any{"session": "d2", "table": "ACO", "value": "Two"})
	_, o1, _ := c.do("GET", "/api/dictionary?session=d1", nil)
	_, o2, _ := c.do("GET", "/api/dictionary?session=d2", nil)
	if names(o1)["ACO"] != "One" || names(o2)["ACO"] != "Two" {
		t.Errorf("%v %v", names(o1), names(o2))
	}
	if _, _, err := s.store.Dictionary(id2, s.sessions["d1"].connBox); err == nil {
		t.Error("one connection's key opened another's dictionary")
	}
}
