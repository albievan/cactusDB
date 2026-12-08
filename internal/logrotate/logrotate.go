// Package logrotate keeps cactusdb's log and crash log as one file per day.
package logrotate

import (
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"time"
)

// The log and the crash log start a new file every day: cactusdb.log is
// today's, earlier days are renamed to cactusdb-YYYY-MM-DD.log (the day of
// the lines in it). Files older than KeepDays are deleted. ☰ → Logs shows
// any day and downloads them all as a .zip.

const (
	KeepDays  = 30
	DayFormat = "2006-01-02"
)

func Today() string { return time.Now().Format(DayFormat) }

// DatedName is the file path of day: /x/cactusdb.log → /x/cactusdb-2026-11-06.log.
func DatedName(path, day string) string {
	ext := filepath.Ext(path)
	return strings.TrimSuffix(path, ext) + "-" + day + ext
}

// FileFor is the file holding day's lines of the log at path.
func FileFor(path, day string) string {
	if day == "" || day == Today() {
		return path
	}
	return DatedName(path, day)
}

// RotateIfOld renames path to its dated name when it was last written to
// before today; it is appended to a dated file that already exists.
func RotateIfOld(path string) {
	st, err := os.Stat(path)
	if err != nil || st.Size() == 0 {
		return
	}
	if day := st.ModTime().Format(DayFormat); day != Today() {
		moveLog(path, DatedName(path, day))
		pruneLogs(path)
	}
}

func moveLog(from, to string) {
	if !fileExists(to) {
		os.Rename(from, to)
		return
	}
	in, err := os.Open(from)
	if err != nil {
		return
	}
	defer in.Close()
	out, err := os.OpenFile(to, os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return
	}
	_, err = io.Copy(out, in)
	if out.Close() == nil && err == nil {
		os.Remove(from)
	}
}

var datedLogRe = regexp.MustCompile(`-(\d{4}-\d\d-\d\d)$`)

// Days lists the days there is a log file for, newest first: today when
// path exists, and every dated file.
func Days(path string) []string {
	var days []string
	if fileExists(path) {
		days = append(days, Today())
	}
	ext := filepath.Ext(path)
	stem := strings.TrimSuffix(filepath.Base(path), ext)
	entries, _ := os.ReadDir(filepath.Dir(path))
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), ext)
		if !e.Type().IsRegular() || !strings.HasSuffix(e.Name(), ext) || !strings.HasPrefix(name, stem+"-") {
			continue
		}
		if m := datedLogRe.FindStringSubmatch(name); m != nil && name == stem+"-"+m[1] && m[1] != Today() {
			days = append(days, m[1])
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(days)))
	return days
}

// pruneLogs deletes the dated files of path older than logKeepDays.
func pruneLogs(path string) {
	oldest := time.Now().AddDate(0, 0, -KeepDays).Format(DayFormat)
	for _, day := range Days(path) {
		if day < oldest {
			os.Remove(DatedName(path, day))
		}
	}
}

// Daily is a log file that is renamed to its dated name when the day
// changes, and started again.
type Daily struct {
	mu   sync.Mutex
	path string
	f    *os.File
	day  string
}

func OpenDaily(path string) (*Daily, error) {
	RotateIfOld(path)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	return &Daily{path: path, f: f, day: Today()}, nil
}

func (d *Daily) Write(p []byte) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if t := Today(); t != d.day {
		d.f.Close()
		moveLog(d.path, DatedName(d.path, d.day))
		f, err := os.OpenFile(d.path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
		if err != nil {
			return 0, err
		}
		d.f, d.day = f, t
		pruneLogs(d.path)
	}
	return d.f.Write(p)
}

func (d *Daily) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.f.Close()
}

// RotateCrashLogDaily starts a new crash log after every midnight when the
// current one has anything in it. The Go runtime writes to the file given to
// debug.SetCrashOutput, so that is set again to the new file.
func RotateCrashLogDaily(path string) {
	for {
		now := time.Now()
		next := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 1, 0, now.Location())
		time.Sleep(time.Until(next))
		st, err := os.Stat(path)
		if err != nil || st.Size() == 0 {
			continue
		}
		RotateIfOld(path)
		if f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600); err == nil {
			debug.SetCrashOutput(f, debug.CrashOptions{})
			f.Close()
		}
	}
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
