package app

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// ☰ → Query backups: backups of the Advanced query builder's saved queries,
// per project, by hand or on a schedule, and restoring them.
//
// A backup is a JSON file in <export folder>/projects/<project>/query-backups/
// holding every saved query of the project with its versions exactly as the
// store keeps them: sealed with the project key. So a scheduled backup needs
// no password (the project needn't be open), and the files are as safe as the
// store itself. Restoring needs the project open: its key must open every
// query of the backup, which also proves the backup is the project's.
//
// Restoring changes nothing it can't undo: the project's queries are backed
// up first ("before-restore"), a query that exists is given the backup's
// text as a new version (its history stays), a missing one is added with the
// backup's versions.

const (
	queryBackupFormat = "cactusdb-query-backup"
	queryBackupDir    = "query-backups"
)

type queryBackupVersion struct {
	Version int    `json:"version"`
	Saved   string `json:"saved"`
	Data    string `json:"data"` // sealed with the project key
}

type queryBackupQuery struct {
	ID       int64                `json:"id"`
	Created  string               `json:"created"`
	Updated  string               `json:"updated"`
	Data     string               `json:"data"` // sealed with the project key
	Versions []queryBackupVersion `json:"versions"`
}

type queryBackupFile struct {
	Format        string             `json:"format"`
	FormatVersion int                `json:"formatVersion"`
	App           string             `json:"cactusdb"`
	ProjectID     int64              `json:"projectId"`
	Project       string             `json:"project"`
	Created       string             `json:"created"`
	Reason        string             `json:"reason"` // scheduled, manual, before-restore, uploaded
	Hash          string             `json:"hash"`   // of the queries, to skip a scheduled backup when nothing changed
	Queries       []queryBackupQuery `json:"queries"`
}

// querySchedule is when a project's queries are backed up by themselves.
type querySchedule struct {
	ProjectID int64  `json:"projectId"`
	Every     string `json:"every"`   // off, hour, day, week
	At        string `json:"at"`      // HH:MM, this server's local time (the minute only, for hour)
	Weekday   int    `json:"weekday"` // 0 Sunday … 6 Saturday, for week
	Keep      int    `json:"keep"`    // scheduled backups kept (the oldest are deleted)
	LastRun   string `json:"lastRun"`
	LastFile  string `json:"lastFile"`
	LastError string `json:"lastError"`
	LastHash  string `json:"-"`
	Next      string `json:"next,omitempty"`
}

func (s *Store) migrateQueryBackups() error {
	_, err := s.DB().Exec(`CREATE TABLE IF NOT EXISTS query_backup_schedules (
		project_id INTEGER PRIMARY KEY,
		every      TEXT NOT NULL,
		at         TEXT NOT NULL,
		weekday    INTEGER NOT NULL,
		keep       INTEGER NOT NULL,
		last_run   TEXT NOT NULL DEFAULT '',
		last_file  TEXT NOT NULL DEFAULT '',
		last_error TEXT NOT NULL DEFAULT '',
		last_hash  TEXT NOT NULL DEFAULT ''
	)`)
	return err
}

func (s *Store) querySchedules() (map[int64]*querySchedule, error) {
	rows, err := s.DB().Query(`SELECT project_id, every, at, weekday, keep, last_run, last_file, last_error, last_hash FROM query_backup_schedules`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]*querySchedule{}
	for rows.Next() {
		q := &querySchedule{}
		if err := rows.Scan(&q.ProjectID, &q.Every, &q.At, &q.Weekday, &q.Keep, &q.LastRun, &q.LastFile, &q.LastError, &q.LastHash); err != nil {
			return nil, err
		}
		out[q.ProjectID] = q
	}
	return out, rows.Err()
}

func (s *Store) saveQuerySchedule(q *querySchedule) error {
	_, err := s.DB().Exec(`INSERT INTO query_backup_schedules (project_id, every, at, weekday, keep, last_run, last_file, last_error, last_hash)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(project_id) DO UPDATE SET every = excluded.every, at = excluded.at, weekday = excluded.weekday, keep = excluded.keep,
			last_run = excluded.last_run, last_file = excluded.last_file, last_error = excluded.last_error, last_hash = excluded.last_hash`,
		q.ProjectID, q.Every, q.At, q.Weekday, q.Keep, q.LastRun, q.LastFile, q.LastError, q.LastHash)
	return err
}

var hhmm = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

func (q *querySchedule) check() error {
	switch q.Every {
	case "off", "hour", "day", "week":
	default:
		return fmt.Errorf("every must be off, hour, day or week, not %q", q.Every)
	}
	if !hhmm.MatchString(q.At) {
		return fmt.Errorf("the time must be HH:MM, not %q", q.At)
	}
	if q.Weekday < 0 || q.Weekday > 6 {
		return errors.New("the weekday must be 0 (Sunday) to 6 (Saturday)")
	}
	if q.Keep < 1 || q.Keep > 1000 {
		return errors.New("keep between 1 and 1000 backups")
	}
	return nil
}

// next is the first time after from that the schedule runs (zero when off).
func (q *querySchedule) next(from time.Time) time.Time {
	if q.Every == "off" {
		return time.Time{}
	}
	h, _ := strconv.Atoi(q.At[:2])
	m, _ := strconv.Atoi(q.At[3:])
	from = from.Local()
	switch q.Every {
	case "hour":
		t := time.Date(from.Year(), from.Month(), from.Day(), from.Hour(), m, 0, 0, time.Local)
		if !t.After(from) {
			t = t.Add(time.Hour)
		}
		return t
	case "day":
		t := time.Date(from.Year(), from.Month(), from.Day(), h, m, 0, 0, time.Local)
		if !t.After(from) {
			t = t.AddDate(0, 0, 1)
		}
		return t
	default: // week
		t := time.Date(from.Year(), from.Month(), from.Day(), h, m, 0, 0, time.Local)
		t = t.AddDate(0, 0, (q.Weekday-int(t.Weekday())+7)%7)
		if !t.After(from) {
			t = t.AddDate(0, 0, 7)
		}
		return t
	}
}

// projectQueryRows reads a project's saved queries and their versions as the
// store keeps them (sealed), by id.
func (s *Store) projectQueryRows(pid int64) ([]queryBackupQuery, error) {
	rows, err := s.DB().Query(`SELECT id, created_at, updated_at, data FROM project_queries WHERE project_id = ? ORDER BY id`, pid)
	if err != nil {
		return nil, err
	}
	var out []queryBackupQuery
	for rows.Next() {
		var q queryBackupQuery
		if err := rows.Scan(&q.ID, &q.Created, &q.Updated, &q.Data); err != nil {
			rows.Close()
			return nil, err
		}
		q.Versions = []queryBackupVersion{}
		out = append(out, q)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		vr, err := s.DB().Query(`SELECT version, saved_at, data FROM project_query_versions WHERE query_id = ? ORDER BY version`, out[i].ID)
		if err != nil {
			return nil, err
		}
		for vr.Next() {
			var v queryBackupVersion
			if err := vr.Scan(&v.Version, &v.Saved, &v.Data); err != nil {
				vr.Close()
				return nil, err
			}
			out[i].Versions = append(out[i].Versions, v)
		}
		vr.Close()
	}
	return out, nil
}

func (s *Store) projectName(pid int64) (string, error) {
	var sealed string
	if err := s.DB().QueryRow(`SELECT name FROM projects WHERE id = ?`, pid).Scan(&sealed); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", fmt.Errorf("there is no project %d", pid)
		}
		return "", err
	}
	return s.box.open("projectname", sealed)
}

func queriesHash(qs []queryBackupQuery) string {
	b, _ := json.Marshal(qs)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// queryBackupFolder is where a project's backups are, in the export folder.
func (s *server) queryBackupFolder(project string) string {
	return filepath.Join(s.exportFolder(), projectsSubdir, connFolderName(project), queryBackupDir)
}

// backupProjectQueries writes a backup of a project's queries. With
// skipSame, nothing is written when the queries are the same as at the
// backup whose hash is given (the file name is then "").
func (s *server) backupProjectQueries(pid int64, reason, sameAs string) (string, *queryBackupFile, error) {
	name, err := s.store.projectName(pid)
	if err != nil {
		return "", nil, err
	}
	qs, err := s.store.projectQueryRows(pid)
	if err != nil {
		return "", nil, err
	}
	if qs == nil {
		qs = []queryBackupQuery{}
	}
	f := &queryBackupFile{Format: queryBackupFormat, FormatVersion: 1, App: version, ProjectID: pid, Project: name,
		Created: time.Now().UTC().Format(time.RFC3339), Reason: reason, Hash: queriesHash(qs), Queries: qs}
	if sameAs != "" && f.Hash == sameAs {
		return "", f, nil
	}
	dir := s.queryBackupFolder(name)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", nil, err
	}
	b, _ := json.MarshalIndent(f, "", " ")
	base := "queries-" + time.Now().Format("2006-01-02-150405") + "-" + reason
	file := base + ".json"
	for i := 2; fileExists(filepath.Join(dir, file)); i++ {
		file = fmt.Sprintf("%s-%d.json", base, i)
	}
	if err := os.WriteFile(filepath.Join(dir, file), b, 0o600); err != nil {
		return "", nil, err
	}
	return file, f, nil
}

// queryBackupInfo is a backup in the list: what its file says about itself.
type queryBackupInfo struct {
	File    string `json:"file"`
	Size    int64  `json:"size"`
	Created string `json:"created"`
	Reason  string `json:"reason"`
	Queries int    `json:"queries"`
	Error   string `json:"error,omitempty"`
}

var queryBackupName = regexp.MustCompile(`^[^/\\]+\.json$`)

func readQueryBackup(path string) (*queryBackupFile, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parseQueryBackup(b)
}

func parseQueryBackup(b []byte) (*queryBackupFile, error) {
	var f queryBackupFile
	if err := json.Unmarshal(b, &f); err != nil || f.Format != queryBackupFormat {
		return nil, errors.New("this isn't a cactusdb query backup")
	}
	if f.FormatVersion != 1 {
		return nil, fmt.Errorf("this query backup has format %d, which this cactusdb (%s) can't read: update cactusdb", f.FormatVersion, version)
	}
	return &f, nil
}

func (s *server) queryBackups(project string) []queryBackupInfo {
	dir := s.queryBackupFolder(project)
	entries, _ := os.ReadDir(dir)
	out := []queryBackupInfo{}
	for _, e := range entries {
		if e.IsDir() || !queryBackupName.MatchString(e.Name()) {
			continue
		}
		info := queryBackupInfo{File: e.Name()}
		if st, err := e.Info(); err == nil {
			info.Size = st.Size()
			info.Created = st.ModTime().UTC().Format(time.RFC3339)
		}
		if f, err := readQueryBackup(filepath.Join(dir, e.Name())); err != nil {
			info.Error = err.Error()
		} else {
			info.Created, info.Reason, info.Queries = f.Created, f.Reason, len(f.Queries)
		}
		out = append(out, info)
	}
	slices.SortFunc(out, func(a, b queryBackupInfo) int { return strings.Compare(b.Created, a.Created) })
	return out
}

// pruneQueryBackups deletes the oldest scheduled backups beyond keep; those
// made by hand, before a restore or uploaded stay until deleted.
func (s *server) pruneQueryBackups(project string, keep int) {
	var sched []queryBackupInfo
	for _, b := range s.queryBackups(project) {
		if b.Reason == "scheduled" {
			sched = append(sched, b)
		}
	}
	for _, b := range sched[min(keep, len(sched)):] {
		os.Remove(filepath.Join(s.queryBackupFolder(project), b.File))
	}
}

// ---- the schedule ---------------------------------------------------------------

// runQueryBackupSchedules runs the schedules that are due, every minute.
func (s *server) runQueryBackupSchedules() {
	for {
		time.Sleep(time.Until(time.Now().Truncate(time.Minute).Add(time.Minute)))
		s.queryBackupsDue(time.Now())
	}
}

func (s *server) queryBackupsDue(now time.Time) {
	scheds, err := s.store.querySchedules()
	if err != nil {
		log.Printf("query backups: %v", err)
		return
	}
	for _, q := range scheds {
		if q.Every == "off" {
			continue
		}
		last, err := time.Parse(time.RFC3339, q.LastRun)
		if err != nil {
			last = now.Add(-time.Minute) // never run: from now on
			q.LastRun = last.UTC().Format(time.RFC3339)
		}
		if next := q.next(last); next.IsZero() || now.Before(next) {
			continue
		}
		s.scheduledQueryBackup(q, now)
	}
}

func (s *server) scheduledQueryBackup(q *querySchedule, now time.Time) {
	q.LastRun = now.UTC().Format(time.RFC3339)
	file, f, err := s.backupProjectQueries(q.ProjectID, "scheduled", q.LastHash)
	switch {
	case err != nil:
		q.LastError = err.Error()
		log.Printf("scheduled backup of the queries of project %d FAILED: %v", q.ProjectID, err)
	case file == "":
		q.LastError = "" // nothing changed since the last backup
	default:
		q.LastError, q.LastFile, q.LastHash = "", file, f.Hash
		log.Printf("scheduled backup of the queries of project %q: %s (%d queries)", f.Project, file, len(f.Queries))
		s.pruneQueryBackups(f.Project, q.Keep)
	}
	if err := s.store.saveQuerySchedule(q); err != nil {
		log.Printf("query backups: %v", err)
	}
}

// ---- the API ---------------------------------------------------------------------

func (s *server) queryBackupProject(w http.ResponseWriter, r *http.Request) (int64, string, bool) {
	pid, err := strconv.ParseInt(r.PathValue("project"), 10, 64)
	if err != nil {
		writeErr(w, 400, errors.New("bad project id"))
		return 0, "", false
	}
	name, err := s.store.projectName(pid)
	if err != nil {
		writeErr(w, 404, err)
		return 0, "", false
	}
	return pid, name, true
}

func (s *server) queryBackupPath(w http.ResponseWriter, r *http.Request, project string) (string, bool) {
	file := r.PathValue("file")
	if !queryBackupName.MatchString(file) || filepath.Base(file) != file {
		writeErr(w, 400, errors.New("bad file name"))
		return "", false
	}
	p := filepath.Join(s.queryBackupFolder(project), file)
	if !fileExists(p) {
		writeErr(w, 404, fmt.Errorf("there is no backup %s", file))
		return "", false
	}
	return p, true
}

// GET /api/querybackups: every project with its schedule and backups.
func (s *server) handleQueryBackups(w http.ResponseWriter, r *http.Request) {
	projects, err := s.store.Projects()
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	scheds, err := s.store.querySchedules()
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	conns, _ := s.store.List()
	connName := map[int64]string{}
	for _, c := range conns {
		connName[c.ID] = c.Name
	}
	out := []map[string]any{}
	for _, p := range projects {
		q := scheds[p.ID]
		if q == nil {
			q = &querySchedule{ProjectID: p.ID, Every: "off", At: "02:00", Weekday: 0, Keep: 14}
		}
		sc := *q
		if last, err := time.Parse(time.RFC3339, q.LastRun); err == nil {
			sc.Next = fmtTime(q.next(last))
		} else if q.Every != "off" {
			sc.Next = fmtTime(q.next(time.Now()))
		}
		var dbs []string
		for _, id := range p.ConnIDs {
			if n := connName[id]; n != "" {
				dbs = append(dbs, n)
			}
		}
		out = append(out, map[string]any{"id": p.ID, "name": p.Name, "queries": p.Queries, "databases": dbs,
			"folder": s.queryBackupFolder(p.Name), "schedule": sc, "backups": s.queryBackups(p.Name)})
	}
	_, zone := time.Now().Zone()
	writeJSON(w, 200, map[string]any{"projects": out, "timeZone": time.Local.String(), "utcOffset": zone / 60})
}

func fmtTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// PUT /api/querybackups/{project}/schedule
func (s *server) handleQueryBackupSchedule(w http.ResponseWriter, r *http.Request) {
	pid, name, ok := s.queryBackupProject(w, r)
	if !ok {
		return
	}
	var req querySchedule
	if err := readJSON(r, &req); err != nil {
		writeErr(w, 400, err)
		return
	}
	if err := req.check(); err != nil {
		writeErr(w, 400, err)
		return
	}
	scheds, err := s.store.querySchedules()
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	q := scheds[pid]
	if q == nil {
		q = &querySchedule{ProjectID: pid}
	}
	changed := q.Every != req.Every || q.At != req.At || q.Weekday != req.Weekday
	q.Every, q.At, q.Weekday, q.Keep = req.Every, req.At, req.Weekday, req.Keep
	if changed || q.LastRun == "" {
		q.LastRun = time.Now().UTC().Format(time.RFC3339) // the first backup at the next time it's due
	}
	if err := s.store.saveQuerySchedule(q); err != nil {
		writeErr(w, 500, err)
		return
	}
	if q.Every != "off" {
		s.pruneQueryBackups(name, q.Keep)
	}
	logAction(r, "query backups of project %q: every %s at %s (weekday %d), keep %d", name, q.Every, q.At, q.Weekday, q.Keep)
	writeJSON(w, 200, map[string]any{"ok": true, "next": fmtTime(q.next(time.Now()))})
}

// POST /api/querybackups/{project}/backup: a backup now.
func (s *server) handleQueryBackupNow(w http.ResponseWriter, r *http.Request) {
	pid, name, ok := s.queryBackupProject(w, r)
	if !ok {
		return
	}
	file, f, err := s.backupProjectQueries(pid, "manual", "")
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	logAction(r, "backed up the %d saved queries of project %q to %s", len(f.Queries), name, file)
	writeJSON(w, 200, map[string]any{"file": file, "queries": len(f.Queries)})
}

// GET /api/querybackups/{project}/files/{file}: the backup file.
func (s *server) handleQueryBackupDownload(w http.ResponseWriter, r *http.Request) {
	_, name, ok := s.queryBackupProject(w, r)
	if !ok {
		return
	}
	if p, ok := s.queryBackupPath(w, r, name); ok {
		serveExport(w, r, p)
	}
}

// DELETE /api/querybackups/{project}/files/{file}
func (s *server) handleQueryBackupDelete(w http.ResponseWriter, r *http.Request) {
	_, name, ok := s.queryBackupProject(w, r)
	if !ok {
		return
	}
	p, ok := s.queryBackupPath(w, r, name)
	if !ok {
		return
	}
	if err := os.Remove(p); err != nil {
		writeErr(w, 500, err)
		return
	}
	logAction(r, "deleted the query backup %s of project %q", filepath.Base(p), name)
	writeJSON(w, 200, map[string]any{"ok": true})
}

// POST /api/querybackups/{project}/upload: a backup file (the body) kept with
// the project's backups, to restore it.
func (s *server) handleQueryBackupUpload(w http.ResponseWriter, r *http.Request) {
	_, name, ok := s.queryBackupProject(w, r)
	if !ok {
		return
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, 256<<20))
	if err != nil {
		writeErr(w, 400, err)
		return
	}
	f, err := parseQueryBackup(b)
	if err != nil {
		writeErr(w, 400, err)
		return
	}
	dir := s.queryBackupFolder(name)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		writeErr(w, 500, err)
		return
	}
	f.Reason = "uploaded"
	out, _ := json.MarshalIndent(f, "", " ")
	base := "queries-" + time.Now().Format("2006-01-02-150405") + "-uploaded"
	file := base + ".json"
	for i := 2; fileExists(filepath.Join(dir, file)); i++ {
		file = fmt.Sprintf("%s-%d.json", base, i)
	}
	if err := os.WriteFile(filepath.Join(dir, file), out, 0o600); err != nil {
		writeErr(w, 500, err)
		return
	}
	logAction(r, "uploaded a query backup of project %q (%d queries) to project %q as %s", f.Project, len(f.Queries), name, file)
	writeJSON(w, 200, map[string]any{"file": file, "queries": len(f.Queries), "fromProject": f.Project})
}

// openBackupForProject opens every query of a backup with an open project's
// key, which must be the backup's project.
func (s *server) openBackupForProject(r *http.Request, w http.ResponseWriter, pid int64, path string) (*projectSession, *queryBackupFile, []projectQueryData, bool) {
	ps, err := s.project(r, r.URL.Query().Get("session"))
	if err != nil || ps.projectID != pid {
		writeErr(w, 409, errors.New("open the project in the Advanced query builder first: restoring needs its key"))
		return nil, nil, nil, false
	}
	f, err := readQueryBackup(path)
	if err != nil {
		writeErr(w, 400, err)
		return nil, nil, nil, false
	}
	datas := make([]projectQueryData, len(f.Queries))
	for i, q := range f.Queries {
		d, err := s.store.openProjectQuery(ps.key, q.Data)
		if err == nil {
			for _, v := range q.Versions {
				if _, err = s.store.openProjectQuery(ps.key, v.Data); err != nil {
					break
				}
			}
		}
		if err != nil {
			writeErr(w, 400, fmt.Errorf("this backup can't be opened with this project's key: it belongs to another project (%q)", f.Project))
			return nil, nil, nil, false
		}
		datas[i] = d
	}
	return ps, f, datas, true
}

// GET /api/querybackups/{project}/files/{file}/contents?session=…: the
// queries of a backup beside the project's own (the project open).
func (s *server) handleQueryBackupContents(w http.ResponseWriter, r *http.Request) {
	pid, name, ok := s.queryBackupProject(w, r)
	if !ok {
		return
	}
	p, ok := s.queryBackupPath(w, r, name)
	if !ok {
		return
	}
	ps, f, datas, ok := s.openBackupForProject(r, w, pid, p)
	if !ok {
		return
	}
	current, err := s.store.ProjectQueries(pid, ps.key)
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	list := []map[string]any{}
	matched := map[int64]bool{}
	for i, q := range f.Queries {
		d := datas[i]
		state := "new"
		if c := matchQuery(current, q.ID, d.Name); c != nil {
			matched[c.ID] = true
			state = "changed"
			if c.Name == d.Name && c.Description == d.Description && c.SQL == d.SQL {
				state = "same"
			}
		}
		list = append(list, map[string]any{"id": q.ID, "name": d.Name, "description": d.Description, "versions": len(q.Versions),
			"updated": q.Updated, "state": state})
	}
	var others []map[string]any
	for _, c := range current {
		if !matched[c.ID] {
			others = append(others, map[string]any{"id": c.ID, "name": c.Name})
		}
	}
	writeJSON(w, 200, map[string]any{"project": f.Project, "created": f.Created, "reason": f.Reason, "queries": list, "notInBackup": others})
}

// matchQuery is the project's query a backed-up one restores onto: the same
// id, else the same name.
func matchQuery(current []ProjectQuery, id int64, name string) *ProjectQuery {
	for i := range current {
		if current[i].ID == id {
			return &current[i]
		}
	}
	for i := range current {
		if strings.EqualFold(current[i].Name, name) {
			return &current[i]
		}
	}
	return nil
}

// POST /api/querybackups/{project}/files/{file}/restore?session=…
// {"queries": [ids] (none: all), "removeOthers": bool}
func (s *server) handleQueryBackupRestore(w http.ResponseWriter, r *http.Request) {
	pid, name, ok := s.queryBackupProject(w, r)
	if !ok {
		return
	}
	var req struct {
		Queries      []int64 `json:"queries"`
		RemoveOthers bool    `json:"removeOthers"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, 400, err)
		return
	}
	p, ok := s.queryBackupPath(w, r, name)
	if !ok {
		return
	}
	ps, f, datas, ok := s.openBackupForProject(r, w, pid, p)
	if !ok {
		return
	}
	safety, _, err := s.backupProjectQueries(pid, "before-restore", "")
	if err != nil {
		writeErr(w, 500, fmt.Errorf("the backup made before restoring failed, so nothing was restored: %w", err))
		return
	}
	n, err := s.store.restoreProjectQueries(pid, ps.key, f, datas, req.Queries, req.RemoveOthers)
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	logAction(r, "restored %d saved queries of project %q from %s (before: %s)", n.restored, name, filepath.Base(p), safety)
	writeJSON(w, 200, map[string]any{"restored": n.restored, "added": n.added, "unchanged": n.unchanged, "removed": n.removed, "before": safety})
}

type restoreCounts struct{ restored, added, unchanged, removed int }

func (s *Store) restoreProjectQueries(pid int64, key []byte, f *queryBackupFile, datas []projectQueryData, pick []int64, removeOthers bool) (restoreCounts, error) {
	var n restoreCounts
	current, err := s.ProjectQueries(pid, key)
	if err != nil {
		return n, err
	}
	picked := func(id int64) bool { return len(pick) == 0 || slices.Contains(pick, id) }
	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := s.DB().Begin()
	if err != nil {
		return n, err
	}
	defer tx.Rollback()
	keep := map[int64]bool{}
	for i, q := range f.Queries {
		d := datas[i]
		c := matchQuery(current, q.ID, d.Name)
		if c != nil {
			keep[c.ID] = true
		}
		if !picked(q.ID) {
			continue
		}
		if c == nil { // missing: added with the backup's versions
			res, err := tx.Exec(`INSERT INTO project_queries (project_id, data, created_at, updated_at) VALUES (?, ?, ?, ?)`, pid, q.Data, q.Created, now)
			if err != nil {
				return n, err
			}
			id, _ := res.LastInsertId()
			keep[id] = true
			for _, v := range q.Versions {
				if _, err := tx.Exec(`INSERT INTO project_query_versions (query_id, project_id, version, data, saved_at) VALUES (?, ?, ?, ?, ?)`,
					id, pid, v.Version, v.Data, v.Saved); err != nil {
					return n, err
				}
			}
			if len(q.Versions) == 0 {
				if _, err := tx.Exec(`INSERT INTO project_query_versions (query_id, project_id, version, data, saved_at) VALUES (?, ?, 1, ?, ?)`, id, pid, q.Data, now); err != nil {
					return n, err
				}
			}
			n.added++
			continue
		}
		if c.Name == d.Name && c.Description == d.Description && c.SQL == d.SQL {
			n.unchanged++
			continue
		}
		// Exists and differs: the backup's text becomes a new version (the
		// layout too); the versions saved since stay.
		if d.Name != c.Name {
			for _, o := range current {
				if o.ID != c.ID && strings.EqualFold(o.Name, d.Name) {
					d.Name += " (restored)"
					break
				}
			}
		}
		data := s.sealProjectQuery(key, d)
		if _, err := tx.Exec(`UPDATE project_queries SET data = ?, updated_at = ? WHERE id = ? AND project_id = ?`, data, now, c.ID, pid); err != nil {
			return n, err
		}
		var ver int
		if err := tx.QueryRow(`SELECT COALESCE(MAX(version), 0) + 1 FROM project_query_versions WHERE query_id = ?`, c.ID).Scan(&ver); err != nil {
			return n, err
		}
		if _, err := tx.Exec(`INSERT INTO project_query_versions (query_id, project_id, version, data, saved_at) VALUES (?, ?, ?, ?, ?)`, c.ID, pid, ver, data, now); err != nil {
			return n, err
		}
		if _, err := tx.Exec(`DELETE FROM project_query_versions WHERE query_id = ? AND version <= ?`, c.ID, ver-maxQueryVersions); err != nil {
			return n, err
		}
		n.restored++
	}
	if removeOthers {
		for _, c := range current {
			if keep[c.ID] {
				continue
			}
			if _, err := tx.Exec(`DELETE FROM project_query_versions WHERE query_id = ?`, c.ID); err != nil {
				return n, err
			}
			if _, err := tx.Exec(`DELETE FROM project_queries WHERE id = ? AND project_id = ?`, c.ID, pid); err != nil {
				return n, err
			}
			n.removed++
		}
	}
	n.restored += n.added
	return n, tx.Commit()
}
