package app

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestQueryScheduleNext(t *testing.T) {
	at := func(s string) time.Time {
		tm, err := time.ParseInLocation("2006-01-02 15:04", s, time.Local)
		if err != nil {
			t.Fatal(err)
		}
		return tm
	}
	for _, c := range []struct {
		q          querySchedule
		from, want string
	}{
		{querySchedule{Every: "hour", At: "00:15"}, "2026-12-24 10:20", "2026-12-24 11:15"},
		{querySchedule{Every: "hour", At: "00:15"}, "2026-12-24 10:10", "2026-12-24 10:15"},
		{querySchedule{Every: "day", At: "02:00"}, "2026-12-24 01:59", "2026-12-24 02:00"},
		{querySchedule{Every: "day", At: "02:00"}, "2026-12-24 02:00", "2026-12-25 02:00"},
		{querySchedule{Every: "week", At: "03:30", Weekday: 0}, "2026-12-24 10:00", "2026-12-27 03:30"}, // a Thursday → Sunday
		{querySchedule{Every: "week", At: "03:30", Weekday: 4}, "2026-12-24 10:00", "2026-12-31 03:30"}, // Thursday, already past
	} {
		if got := c.q.next(at(c.from)); !got.Equal(at(c.want)) {
			t.Errorf("%s %s from %s: %s, want %s", c.q.Every, c.q.At, c.from, got.Format("2006-01-02 15:04 Mon"), c.want)
		}
	}
	if !(&querySchedule{Every: "off", At: "02:00"}).next(time.Now()).IsZero() {
		t.Error("off has a next time")
	}
	for _, bad := range []querySchedule{{Every: "month", At: "02:00", Keep: 3}, {Every: "day", At: "25:00", Keep: 3}, {Every: "day", At: "02:00", Keep: 0}} {
		if bad.check() == nil {
			t.Errorf("%+v passed the check", bad)
		}
	}
}

// A backup holds the queries sealed; restoring needs the project open, keeps
// the history, adds what's missing, and backs up what was there first.
func TestQueryBackupRestore(t *testing.T) {
	s := newTestServer(t)
	st := s.store
	pid, key, err := st.CreateProject("Vernon", projectData{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	save := func(id int64, name, q string) int64 {
		t.Helper()
		id, _, err := st.SaveProjectQuery(pid, key, ProjectQuery{ID: id, projectQueryData: projectQueryData{Name: name, SQL: q}})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	a := save(0, "590 - Conservation note", "SELECT 1")
	save(a, "590 - Conservation note", "SELECT 2")
	b := save(0, "Orders", "SELECT * FROM orders")

	file, f, err := s.backupProjectQueries(pid, "manual", "")
	if err != nil || file == "" || len(f.Queries) != 2 {
		t.Fatalf("backup: %q %v", file, err)
	}
	raw, _ := os.ReadFile(filepath.Join(s.queryBackupFolder("Vernon"), file))
	if strings.Contains(string(raw), "SELECT") || strings.Contains(string(raw), "Conservation") {
		t.Error("the backup file shows a query in plain text")
	}
	if file2, _, _ := s.backupProjectQueries(pid, "scheduled", f.Hash); file2 != "" {
		t.Error("an unchanged scheduled backup was written")
	}

	// Change things after the backup: a new text, a deleted query, a new one.
	save(a, "590 - Conservation note", "SELECT 3")
	if err := st.DeleteProjectQuery(pid, b); err != nil {
		t.Fatal(err)
	}
	c := save(0, "Later", "SELECT 'later'")

	call := func(method, path, session, body string) (int, map[string]any) {
		req := httptest.NewRequest(method, path+"?session="+session, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		parts := strings.Split(strings.TrimPrefix(path, "/api/querybackups/"), "/")
		req.SetPathValue("project", parts[0])
		if len(parts) > 2 {
			req.SetPathValue("file", parts[2])
		}
		rec := httptest.NewRecorder()
		switch {
		case strings.HasSuffix(path, "/contents"):
			s.handleQueryBackupContents(rec, req)
		case strings.HasSuffix(path, "/restore"):
			s.handleQueryBackupRestore(rec, req)
		}
		var out map[string]any
		json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out
	}
	base := "/api/querybackups/" + i64(pid) + "/files/" + file
	if code, out := call("GET", base+"/contents", "nope", ""); code != 409 {
		t.Errorf("contents without the project open: %d %v", code, out)
	}
	s.projectMap()["sess1"] = &projectSession{id: "sess1", projectID: pid, key: key}
	code, out := call("GET", base+"/contents", "sess1", "")
	if code != 200 {
		t.Fatalf("contents: %d %v", code, out)
	}
	states := map[string]string{}
	for _, q := range out["queries"].([]any) {
		m := q.(map[string]any)
		states[m["name"].(string)] = m["state"].(string)
	}
	if states["590 - Conservation note"] != "changed" || states["Orders"] != "new" || len(out["notInBackup"].([]any)) != 1 {
		t.Errorf("contents: %v %v", states, out["notInBackup"])
	}

	// Another project's key can't restore it.
	pid2, key2, _ := st.CreateProject("Other", projectData{}, nil)
	s.projectMap()["sess2"] = &projectSession{id: "sess2", projectID: pid2, key: key2}
	if code, _ := call("GET", "/api/querybackups/"+i64(pid2)+"/files/"+file+"/contents", "sess2", ""); code != 404 {
		t.Errorf("another project's folder has the file: %d", code)
	}

	code, out = call("POST", base+"/restore", "sess1", `{"removeOthers": true}`)
	if code != 200 {
		t.Fatalf("restore: %d %v", code, out)
	}
	if out["restored"].(float64) != 2 || out["added"].(float64) != 1 || out["removed"].(float64) != 1 || out["before"] == "" {
		t.Errorf("restore counts: %v", out)
	}
	list, _ := st.ProjectQueries(pid, key)
	got := map[string]ProjectQuery{}
	for _, q := range list {
		got[q.Name] = q
	}
	if q := got["590 - Conservation note"]; q.SQL != "SELECT 2" || q.Version != 4 {
		t.Errorf("restored query: %q version %d (want SELECT 2, version 4: the history kept)", q.SQL, q.Version)
	}
	if q, ok := got["Orders"]; !ok || q.SQL != "SELECT * FROM orders" {
		t.Errorf("the deleted query wasn't added back: %+v", got)
	}
	if _, ok := got["Later"]; ok || len(list) != 2 {
		t.Errorf("removeOthers kept %v", got)
	}
	// What was there before the restore is in the before-restore backup.
	before, err := readQueryBackup(filepath.Join(s.queryBackupFolder("Vernon"), out["before"].(string)))
	if err != nil || before.Reason != "before-restore" || len(before.Queries) != 2 {
		t.Fatalf("before-restore backup: %v %+v", err, before)
	}
	found := false
	for _, q := range before.Queries {
		found = found || q.ID == c
	}
	if !found {
		t.Error("the before-restore backup lacks the query removed by the restore")
	}
	vs, _ := st.ProjectQueryVersions(pid, key, a)
	if len(vs) != 4 {
		t.Errorf("versions of the restored query: %d, want 4", len(vs))
	}
}

func TestQueryBackupSchedulePrune(t *testing.T) {
	s := newTestServer(t)
	pid, key, _ := s.store.CreateProject("Sched", projectData{}, nil)
	q := &querySchedule{ProjectID: pid, Every: "hour", At: "00:00", Keep: 2}
	for i := range 4 {
		if _, _, err := s.store.SaveProjectQuery(pid, key, ProjectQuery{projectQueryData: projectQueryData{Name: "q" + itoa(i), SQL: "SELECT 1"}}); err != nil {
			t.Fatal(err)
		}
		s.scheduledQueryBackup(q, time.Now())
		time.Sleep(1100 * time.Millisecond) // a new file name each second
	}
	s.scheduledQueryBackup(q, time.Now()) // nothing changed: no file
	n := 0
	for _, b := range s.queryBackups("Sched") {
		if b.Reason == "scheduled" {
			n++
		}
	}
	if n != 2 || q.LastError != "" || q.LastFile == "" {
		t.Errorf("%d scheduled backups kept (want 2), error %q", n, q.LastError)
	}
	scheds, _ := s.store.querySchedules()
	if scheds[pid] == nil || scheds[pid].LastHash == "" {
		t.Error("the schedule's last run wasn't saved")
	}
}

func i64(n int64) string { return strconv.FormatInt(n, 10) }
