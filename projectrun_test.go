package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/xuri/excelize/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// A project over two databases: one SELECT joins them, with a LEFT JOIN that
// finds nothing and a NULL key; filters go to the source; limits stop the
// run; exports hold every row; write statements never run.
func TestProjectRun(t *testing.T) {
	s := newTestServer(t)
	fb := newSQLiteDB(t, "fb.db",
		`CREATE TABLE customer (id INTEGER PRIMARY KEY, name TEXT NOT NULL, city TEXT)`,
		`INSERT INTO customer VALUES (1, 'Ann', 'Cape Town'), (2, 'Bob', 'Durban'), (3, 'Cleo', NULL)`)
	maria := newSQLiteDB(t, "maria.db",
		`CREATE TABLE orders (id INTEGER PRIMARY KEY, customer_id INTEGER, order_date DATE, total NUMERIC(10,2))`,
		`INSERT INTO orders VALUES (10, 1, '2026-02-01', 100.50), (11, 1, '2026-03-05', 20), (12, 2, '2025-12-30', 7.25), (13, NULL, '2026-01-15', 1)`,
		`CREATE TABLE invoices (id INTEGER PRIMARY KEY, order_id INTEGER, amount NUMERIC(12,2))`,
		`INSERT INTO invoices VALUES (100, 10, 100.50)`)
	idA, boxA, _ := s.store.SaveLocked(SavedConn{Name: "fb", ConnParams: ConnParams{Engine: EngineSQLite, Database: fb}}, "password A", nil)
	idB, boxB, _ := s.store.SaveLocked(SavedConn{Name: "maria", ConnParams: ConnParams{Engine: EngineSQLite, Database: maria}}, "password B", nil)
	d := projectData{Links: []projectLink{{idA, "fb"}, {idB, "maria"}}, Tables: []projectTable{
		{Alias: "fb", Source: "customer", Name: "customer"}, {Alias: "maria", Source: "orders", Name: "orders"},
		{Alias: "maria", Source: "invoices", Name: "invoices"}}}
	checkProjectData(&d)
	pid, _, err := s.store.CreateProject("Sales", d, map[int64]*secretBox{idA: boxA, idB: boxB})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	s.projectRoutes(mux)
	call := func(method, path string, body any, want int) map[string]any {
		t.Helper()
		b, _ := json.Marshal(body)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, jsonReq(method, path, bytes.NewReader(b)))
		var out map[string]any
		json.Unmarshal(rec.Body.Bytes(), &out)
		if rec.Code != want {
			t.Fatalf("%s %s: status %d (want %d): %s", method, path, rec.Code, want, rec.Body.String())
		}
		return out
	}
	open := call("POST", "/api/projects/"+strconv.FormatInt(pid, 10)+"/open", map[string]any{"lockPasswords": map[string]string{
		strconv.FormatInt(idA, 10): "password A", strconv.FormatInt(idB, 10): "password B"}}, 200)
	ps := open["project"].(string)
	run := func(q string) map[string]any {
		t.Helper()
		call("POST", "/api/project/run", map[string]any{"project": ps, "sql": q}, 200)
		for i := 0; i < 200; i++ {
			st := call("GET", "/api/project/run?project="+ps, nil, 200)
			if st["state"] != "loading" && st["state"] != "querying" {
				return st
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatal("the run didn't finish")
		return nil
	}

	q := `SELECT c.name, o.id, o.order_date, i.amount
FROM fb.customer c
JOIN maria.orders o ON o.customer_id = c.id
LEFT JOIN maria.invoices i ON i.order_id = o.id
WHERE o.order_date >= '2026-01-01'
ORDER BY o.id`
	st := run(q)
	if st["state"] != "done" {
		t.Fatalf("run: %v", st)
	}
	res := st["result"].(map[string]any)
	if got := toJSON(res["rows"]); got != `[["Ann",10,"2026-02-01",100.5],["Ann",11,"2026-03-05",null]]` {
		t.Errorf("rows: %s", got)
	}
	tables := toJSON(st["tables"])
	// 3 of the 4 orders are read: the filter went to the source.
	if !strings.Contains(tables, `"name":"orders","pushed":["o.order_date \u003e= '2026-01-01'"],"rows":3`) {
		t.Errorf("pushdown: %s", tables)
	}
	// IN goes to the source too: only the rows of the list are read.
	st = run(`SELECT o.id FROM maria.orders o WHERE o.id IN (10, 12) ORDER BY o.id`)
	if got := toJSON(st["result"].(map[string]any)["rows"]); got != `[[10],[12]]` {
		t.Errorf("IN rows: %s", got)
	}
	if tb := toJSON(st["tables"]); !strings.Contains(tb, `"pushed":["o.id IN (10, 12)"],"rows":2`) {
		t.Errorf("IN pushdown: %s", tb)
	}
	// The order without a customer and the customer without orders: NULL keys
	// don't join, and a LEFT JOIN keeps the customer.
	st = run(`SELECT c.name, COUNT(o.id) AS n FROM fb.customer c LEFT JOIN maria.orders o ON o.customer_id = c.id GROUP BY c.name ORDER BY c.name`)
	if got := toJSON(st["result"].(map[string]any)["rows"]); got != `[["Ann",2],["Bob",1],["Cleo",0]]` {
		t.Errorf("left join: %s", got)
	}

	// Exports: all four formats, every row, from the staged copy.
	call("POST", "/api/project/export", map[string]any{"project": ps, "sql": q + " ", "format": "csv"}, 409) // changed text
	// Past the rows shown, the query's rows are still counted.
	call("POST", "/api/project/run", map[string]any{"project": ps, "sql": `SELECT * FROM maria.orders ORDER BY id`, "limit": 2}, 200)
	for i := 0; i < 200; i++ {
		if st = call("GET", "/api/project/run?project="+ps, nil, 200); st["state"] != "loading" && st["state"] != "querying" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if r := st["result"].(map[string]any); r["total"] != 4.0 || len(r["rows"].([]any)) != 2 || r["truncated"] != true || r["totalMore"] != false {
		t.Errorf("limited to 2: total %v, rows %d, truncated %v", r["total"], len(r["rows"].([]any)), r["truncated"])
	}
	st = run(`SELECT * FROM maria.orders ORDER BY id`)
	if r := st["result"].(map[string]any); r["total"] != 4.0 || r["truncated"] != false {
		t.Errorf("all shown: total %v, truncated %v", r["total"], r["truncated"])
	}
	ex := call("POST", "/api/project/export", map[string]any{"project": ps, "sql": `SELECT * FROM maria.orders ORDER BY id`, "format": "all", "name": "orders"}, 200)
	files := ex["files"].([]any)
	if len(files) != 4 {
		t.Fatalf("all formats: %v", ex)
	}
	for _, f := range files {
		m := f.(map[string]any)
		if m["rows"].(float64) != 4 || !strings.Contains(m["path"].(string), "/projects/Sales/") {
			t.Errorf("export: %v", m)
		}
		if fi, err := os.Stat(m["path"].(string)); err != nil || fi.Mode().Perm() != 0o600 {
			t.Errorf("export file: %v %v", fi, err)
		}
	}

	// The column names in the files: no spaces and lowercase (thisisacol), in
	// every format; the grid keeps them as written.
	nq := `SELECT o.id AS "This Is A Col", o.total AS "Order  Total" FROM maria.orders o ORDER BY o.id`
	if st = run(nq); toJSON(st["result"].(map[string]any)["columns"]) != `["This Is A Col","Order  Total"]` {
		t.Errorf("grid names: %v", st["result"].(map[string]any)["columns"])
	}
	ex = call("POST", "/api/project/export", map[string]any{"project": ps, "sql": nq, "format": "all", "name": "names"}, 200)
	for _, f := range ex["files"].([]any) {
		p := f.(map[string]any)["path"].(string)
		var head string
		if strings.HasSuffix(p, ".xlsx") {
			xf, err := excelize.OpenFile(p)
			if err != nil {
				t.Fatal(err)
			}
			a, _ := xf.GetCellValue(xf.GetSheetList()[0], "A1")
			b, _ := xf.GetCellValue(xf.GetSheetList()[0], "B1")
			xf.Close()
			head = a + "," + b
		} else {
			raw, _ := os.ReadFile(p)
			head = string(raw)
		}
		want := map[string][]string{".csv": {"thisisacol,ordertotal"}, ".xlsx": {"thisisacol,ordertotal"},
			".json": {`"thisisacol": 10`, `"ordertotal":`}, ".xml": {`name="thisisacol"`, `name="ordertotal"`}}[filepath.Ext(p)]
		for _, w := range want {
			if !strings.Contains(head, w) {
				t.Errorf("%s: no %q in %.200s", filepath.Base(p), w, head)
			}
		}
		if strings.Contains(head, "This Is") || strings.Contains(head, "Order  Total") {
			t.Errorf("%s: a name with spaces: %.200s", filepath.Base(p), head)
		}
	}

	run(`SELECT * FROM maria.orders ORDER BY id`) // the grid's query again, for the exports below

	// Export all queries: several at once, each on its own copy; one that
	// fails doesn't stop the others, and the grid's run is left as it was.
	var qs []map[string]string
	for i := range 8 {
		qs = append(qs, map[string]string{"name": fmt.Sprintf("q%d", i), "sql": fmt.Sprintf(`SELECT * FROM maria.orders WHERE id >= %d ORDER BY id`, 10+i%4)})
	}
	qs = append(qs, map[string]string{"name": "bad", "sql": `SELECT nope FROM maria.orders`})
	st = call("POST", "/api/project/exportall", map[string]any{"project": ps, "format": "csv", "queries": qs}, 200)
	if st["threads"].(float64) < exportAllMinThreads {
		t.Errorf("threads: %v", st["threads"])
	}
	call("POST", "/api/project/exportall", map[string]any{"project": ps, "format": "csv", "queries": qs}, 409) // one at a time
	for i := 0; st["running"] == true && i < 500; i++ {
		time.Sleep(20 * time.Millisecond)
		st = call("GET", "/api/project/exportall?project="+ps, nil, 200)
	}
	items := st["items"].([]any)
	for i, it := range items {
		m := it.(map[string]any)
		if i < 8 && (m["state"] != "done" || m["rows"].(float64) != float64(4-i%4) || len(m["files"].([]any)) != 1) {
			t.Errorf("export all %d: %v", i, m)
		}
		if i == 8 && (m["state"] != "failed" || !strings.Contains(m["error"].(string), "nope")) {
			t.Errorf("export all, the broken query: %v", m)
		}
	}
	call("POST", "/api/project/export", map[string]any{"project": ps, "sql": `SELECT * FROM maria.orders ORDER BY id`, "format": "csv", "name": "orders"}, 200)
	// Cancel: what hasn't finished is cancelled, and the job ends.
	call("POST", "/api/project/exportall", map[string]any{"project": ps, "format": "json", "queries": append(qs[:8:8], qs[:8]...)}, 200)
	call("POST", "/api/project/exportall/cancel", map[string]any{"project": ps}, 200)
	for i := 0; i < 500; i++ {
		if st = call("GET", "/api/project/exportall?project="+ps, nil, 200); st["running"] != true {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if st["running"] == true {
		t.Fatal("export all didn't stop after Cancel")
	}
	for _, it := range st["items"].([]any) {
		if m := it.(map[string]any); m["state"] != "done" && m["state"] != "cancelled" {
			t.Errorf("after Cancel: %v", m)
		}
	}

	// Downloading needs the open project (it links password-protected
	// connections); the files are listed under Exported files, protected.
	link := files[0].(map[string]any)["download"].(string)
	if !strings.HasPrefix(link, "/api/exports/projects/Sales/") {
		t.Fatalf("download link: %s", link)
	}
	dl := http.NewServeMux()
	dl.HandleFunc("GET /api/exports/{path...}", s.handleDownload)
	rec := httptest.NewRecorder()
	dl.ServeHTTP(rec, httptest.NewRequest("GET", link, nil))
	if rec.Code != 403 {
		t.Errorf("download without the project: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	dl.ServeHTTP(rec, httptest.NewRequest("GET", link+"?project="+ps, nil))
	if rec.Code != 200 || rec.Body.Len() == 0 {
		t.Errorf("download with the project: %d", rec.Code)
	}
	listed := 0
	for _, f := range s.listExportedFiles() {
		if f.Conn == "projects/Sales" {
			listed++
		}
	}
	if listed < 4+8+1 { // all four formats, the 8 of Export all, one more csv (and what the cancelled one wrote)
		t.Errorf("listed under Exported files: %d", listed)
	}
	if _, ok := s.protectedFolders()["projects/Sales"]; !ok {
		t.Error("the project's folder isn't protected")
	}

	// Refused before anything is read.
	for _, bad := range []string{"DELETE FROM maria.orders", "SELECT 1; DROP TABLE x", "ATTACH 'x' AS y", "PRAGMA query_only = 0",
		"SELECT * FROM maria.nope", "SELECT * FROM orders"} {
		call("POST", "/api/project/run", map[string]any{"project": ps, "sql": bad}, 400)
	}
	add := call("POST", "/api/project/run", map[string]any{"project": ps, "sql": "SELECT * FROM fb.notes"}, 400)
	if toJSON(add["addTable"]) != `{"alias":"fb","table":"notes"}` {
		t.Errorf("add-to-project hint: %v", add)
	}
	// The source is unchanged.
	if n := rowsIn(t, maria, "orders"); n != 4 {
		t.Errorf("orders changed: %d", n)
	}

	// The row limit stops the run, naming the table.
	d.Limits.MaxRows = 2
	ps2 := open["project"].(string)
	call("POST", "/api/project/save", map[string]any{"project": ps2, "name": "Sales", "links": d.Links, "tables": d.Tables, "limits": d.Limits}, 200)
	st = run(`SELECT * FROM maria.orders`)
	if st["state"] != "failed" || st["errorKind"] != "limit" || !strings.Contains(st["error"].(string), "maria.orders has more than 2 rows") {
		t.Errorf("row limit: %v", st)
	}

	// Closing removes the staging.
	s.mu.Lock()
	dir := s.projects[ps].run.dir
	s.mu.Unlock()
	call("POST", "/api/project/close", map[string]any{"project": ps}, 200)
	if _, err := os.Stat(dir); dir == "" || !os.IsNotExist(err) {
		t.Errorf("staging %q left behind: %v", dir, err)
	}
}

func rowsIn(t *testing.T, path, table string) int {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestStageValues(t *testing.T) {
	dec := &mCol{Kind: kDecimal}
	for in, want := range map[string]any{"100.50": 100.5, "7": int64(7), "123456789012345678.12": "123456789012345678.12", "-0.001": -0.001} {
		if got := stageValue(in, dec, false); got != want {
			t.Errorf("%s: %#v, want %#v", in, got, want)
		}
	}
	if got := stageValue("ab  ", &mCol{Kind: kChar}, true); got != "ab" {
		t.Errorf("Firebird CHAR: %q", got)
	}
	if got := stageValue(true, &mCol{Kind: kBool}, false); got != int64(1) {
		t.Errorf("bool: %#v", got)
	}
	if got := stageValue(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), &mCol{Kind: kTimestamp}, false); got != "2026-01-02 03:04:05" {
		t.Errorf("timestamp: %#v", got)
	}
}

// With one linked database down, the project opens, says which one, and
// queries on the others run; a query that needs it names it.
func TestProjectWithADatabaseDown(t *testing.T) {
	s := newTestServer(t)
	up := newSQLiteDB(t, "up.db", `CREATE TABLE t (id INTEGER)`, `INSERT INTO t VALUES (1), (2)`)
	down := filepath.Join(t.TempDir(), "gone", "down.db") // a file that isn't there
	idA, _ := s.store.SaveUnlocked(SavedConn{Name: "up", ConnParams: ConnParams{Engine: EngineSQLite, Database: up}})
	idB, _ := s.store.SaveUnlocked(SavedConn{Name: "down", ConnParams: ConnParams{Engine: EngineSQLite, Database: down}})
	d := projectData{Links: []projectLink{{idA, "a"}, {idB, "b"}}, Tables: []projectTable{{Alias: "a", Source: "t", Name: "t"}, {Alias: "b", Source: "t", Name: "t"}}}
	checkProjectData(&d)
	pid, _, err := s.store.CreateProject("Half", d, map[int64]*secretBox{idA: nil, idB: nil})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	s.projectRoutes(mux)
	call := func(method, path string, body any, want int) map[string]any {
		t.Helper()
		b, _ := json.Marshal(body)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, jsonReq(method, path, bytes.NewReader(b)))
		var out map[string]any
		json.Unmarshal(rec.Body.Bytes(), &out)
		if rec.Code != want {
			t.Fatalf("%s %s: %d (want %d): %s", method, path, rec.Code, want, rec.Body.String())
		}
		return out
	}
	open := call("POST", "/api/projects/"+strconv.FormatInt(pid, 10)+"/open", map[string]any{}, 200)
	states := map[string]any{}
	for _, l := range open["links"].([]any) {
		m := l.(map[string]any)
		states[m["alias"].(string)] = m["state"]
	}
	if states["a"] != "connected" || states["b"] != "failed" {
		t.Fatalf("states: %v", states)
	}
	ps := open["project"].(string)
	call("POST", "/api/project/run", map[string]any{"project": ps, "sql": "SELECT COUNT(*) FROM a.t"}, 200)
	var st map[string]any
	for i := 0; i < 100; i++ {
		if st = call("GET", "/api/project/run?project="+ps, nil, 200); st["state"] == "done" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if toJSON(st["result"].(map[string]any)["rows"]) != "[[2]]" {
		t.Errorf("the other database: %v", st)
	}
	miss := call("POST", "/api/project/run", map[string]any{"project": ps, "sql": "SELECT * FROM a.t JOIN b.t x ON x.id = t.id"}, 400)
	if miss["errorKind"] != "source" || !strings.Contains(miss["error"].(string), "the database b isn't connected") {
		t.Errorf("the missing database: %v", miss)
	}
}
