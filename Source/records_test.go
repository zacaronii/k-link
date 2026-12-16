package main

import (
	"encoding/csv"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func testRecords(t *testing.T) (Records, string) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 16, 16, 30, 5, 0, time.Local)
	return Records{
		Dir: func() (string, error) { return dir, nil },
		Now: func() time.Time { return now },
		Who: func() (string, string) { return "DESKTOP-TEST", "tech1" },
	}, dir
}

func TestFileSafe(t *testing.T) {
	for in, want := range map[string]string{
		"711-83136":             "711-83136",
		"unidentified-COM7":     "unidentified-COM7",
		`..\..\x`:               "x",
		"a b/c:d":               "a_b_c_d",
		"":                      "unidentified",
		"...":                   "unidentified",
		strings.Repeat("9", 60): strings.Repeat("9", 40),
	} {
		if got := fileSafe(in); got != want {
			t.Errorf("fileSafe(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSessionLogFiles(t *testing.T) {
	r, dir := testRecords(t)
	w, path, err := r.OpenLog("711-83136")
	if err != nil {
		t.Fatal(err)
	}
	w.Write([]byte("line\r\n"))
	w.Close()
	if want := filepath.Join(dir, "Logs", "K-Link-711-83136-20261216-163005.txt"); path != want {
		t.Fatalf("path %q, want %q", path, want)
	}
	b, _ := os.ReadFile(path)
	if !strings.HasPrefix(string(b), "K-Link "+Version+" | instrument 711-83136 | computer DESKTOP-TEST | user tech1 | started ") ||
		!strings.HasSuffix(string(b), "\r\nline\r\n") {
		t.Fatalf("contents %q", b)
	}
	// A second connection in the same second gets its own file.
	w, path, err = r.OpenLog("711-83136")
	if err != nil {
		t.Fatal(err)
	}
	w.Close()
	if !strings.HasSuffix(path, "-163005-2.txt") {
		t.Fatalf("second path %q", path)
	}
}

func TestCalibrationHistory(t *testing.T) {
	r, dir := testRecords(t)
	if err := r.AppendHistory("711-83136", []string{"too", "few"}); err == nil {
		t.Fatal("accepted a short entry")
	}
	fields := []string{"KingFisherFlex 1.01.0 711-83136", "Heater offset -500", "PAR 1 0 0 0 -500 0", "-20 -160 1995 -20 -50", "-20 -160 1995 -520 -50", "Verified by readback"}
	if err := r.AppendHistory("711-83136", fields); err != nil {
		t.Fatal(err)
	}
	if err := r.AppendHistory("711-83136", []string{"=cmd()", "Saved offsets", "", "1 2 3 4 5", "", "Saved\non this PC"}); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(filepath.Join(dir, "Calibration", "K-Link-calibration-711-83136.csv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || strings.Join(rows[0], ",") != strings.Join(historyHeader, ",") {
		t.Fatalf("rows %q", rows)
	}
	if !regexp.MustCompile(`^2026-12-16 16:30:05 [+-]\d\d:\d\d$`).MatchString(rows[1][0]) ||
		rows[1][1] != "DESKTOP-TEST" || rows[1][2] != "tech1" || rows[1][3] != "711-83136" ||
		rows[1][7] != "-20 -160 1995 -20 -50" || rows[1][9] != "Verified by readback" {
		t.Fatalf("row %q", rows[1])
	}
	// Spreadsheet formulas and line breaks are neutralised.
	if rows[2][4] != "'=cmd()" || rows[2][9] != "Saved on this PC" {
		t.Fatalf("row %q", rows[2])
	}
}

func TestDriverRecords(t *testing.T) {
	r, dir := testRecords(t)
	opened := false
	f := startDriver(t, Driver{
		logOpen: r.OpenLog,
		history: r.AppendHistory,
		reveal:  func() error { opened = true; return nil },
	})
	f.in <- Request{Op: "logStart", Text: "711-83136"}
	if got := f.expect("logStarted").Data; !strings.HasSuffix(got, "K-Link-711-83136-20261216-163005.txt") {
		t.Fatalf("logStarted %q", got)
	}
	f.in <- Request{Op: "logAppend", Text: "a\r\n"}
	f.in <- Request{Op: "logAppend", Text: "b\r\n"}
	f.in <- Request{Op: "logEnd"}
	f.in <- Request{Op: "logAppend", Text: "after end\r\n"}
	f.in <- Request{Op: "history", Text: `{"Serial":"711-83136","Fields":["i","a","c","b","x","r"]}`}
	f.in <- Request{Op: "history", Text: `{"Serial":"711-83136","Fields":["short"]}`}
	if got := f.expect("historyError").Data; !strings.Contains(got, "Invalid") {
		t.Fatalf("historyError %q", got)
	}
	f.in <- Request{Op: "openRecords"}
	f.stop()
	if !opened {
		t.Fatal("records folder not opened")
	}
	b, _ := os.ReadFile(filepath.Join(dir, "Logs", "K-Link-711-83136-20261216-163005.txt"))
	if !strings.HasSuffix(string(b), "\r\na\r\nb\r\n") {
		t.Fatalf("log %q", b)
	}
	h, _ := os.ReadFile(filepath.Join(dir, "Calibration", "K-Link-calibration-711-83136.csv"))
	if strings.Count(string(h), "\r\n") != 2 {
		t.Fatalf("history %q", h)
	}

	// Without storage, or when it fails, the page is told.
	g := startDriver(t, Driver{
		logOpen: func(string) (_ io.WriteCloser, _ string, err error) { return nil, "", errors.New("read-only") },
		reveal:  func() error { return errors.New("no explorer") },
	})
	g.in <- Request{Op: "logStart", Text: "x"}
	if got := g.expect("logError").Data; got != "read-only" {
		t.Fatalf("logError %q", got)
	}
	g.in <- Request{Op: "history", Text: `{"Serial":"x","Fields":["1","2","3","4","5","6"]}`}
	g.expect("historyError")
	g.in <- Request{Op: "openRecords"}
	if got := g.expect("error").Data; !strings.Contains(got, "no explorer") {
		t.Fatalf("openRecords %q", got)
	}
}

func TestVersionMatches(t *testing.T) {
	for _, name := range []string{"app.js", "index.html"} {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), Version) {
			t.Errorf("%s does not mention version %s", name, Version)
		}
	}
}
