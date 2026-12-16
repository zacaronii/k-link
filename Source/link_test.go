package main

import (
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"time"
)

// Expected bytes are independent of the JSON catalog. Preserve 1.1a's
// opposite head/heater signs and its CR LF terminator. Use uppercase REP
// (Flex §7.1.2) and treat EAK as acknowledgment (§7.1.11.3).
func TestWireFrames(t *testing.T) {
	cases := []struct{ action, value, want string }{
		{"version", "", "VER"},
		{"quit", "", "QIT"},
		{"serial", "", "REP 0"},
		{"check", "", "REP 1"},
		{"name", "", "REP 2"},
		{"acceleration", "", "REP 3"},
		{"memory", "", "REP 4"},
		{"headUp", "17", "PAR 1 0 0 -17 0 0"},
		{"headDown", "17", "PAR 1 0 0 +17 0 0"},
		{"headAdjust", "", "MOH 0"},
		{"heaterUp", "23", "PAR 1 0 0 0 +23 0"},
		{"heaterDown", "23", "PAR 1 0 0 0 -23 0"},
		{"heaterAdjust", "", "MOI 0"},
		{"magnetMove", "-30", "PAR 1 0 -30 0 0 0"},
		// §7.1.10: magnets may only be sent to 0 from a negative position.
		{"magnetAdjust", "", "MOM 1"},
		{"shieldMove", "+10", "PAR 1 0 0 0 0 +10"},
		{"shieldIn", "", "MOS 1"},
		{"shieldOut", "", "MOS 0"},
		{"roundMove", "8", "MOR 8"},
		{"roundAdjust", "+20", "PAR 1 +20 0 0 0 0"},
		{"restoreOffsets", "0 -20 0 +550 -10", "PAR 1 0 -20 0 +550 -10"},
		{"ack", "", "EAK"},
		{"tempStart", "", "TEM 50 2700"},
		{"tempCool", "", "TEM 15 2500"},
		{"tempEnd", "", "TEM 0 0"},
	}
	// §7.1.11.1: Abort is a bare ESC, needs no confirmation and has no CR LF.
	covered := map[string]bool{"abort": true}
	if got, err := frame(Request{Op: "send", Action: "abort"}); err != nil || got != "\x1b" {
		t.Fatalf("abort: got %q (%v), want %q", got, err, "\x1b")
	}
	requireRejection(t, Request{Op: "send", Action: "abort", Value: "1", Confirm: true})
	for _, tc := range cases {
		covered[tc.action] = true
		t.Run(tc.action, func(t *testing.T) {
			r := Request{Op: "send", Action: tc.action, Value: tc.value}
			if tc.want != "VER" && tc.want != "QIT" && !strings.HasPrefix(tc.want, "REP ") {
				requireRejection(t, r)
				r.Confirm = true
			}
			got, err := frame(r)
			if err != nil || got != tc.want+"\r\n" {
				t.Fatalf("got %q (%v), want %q", got, err, tc.want+"\r\n")
			}
		})
	}
	for name := range commands {
		if !covered[name] {
			t.Errorf("missing wire test for %q", name)
		}
	}
}

func requireRejection(t *testing.T, r Request) {
	t.Helper()
	if line, err := frame(r); err == nil || line != "" {
		t.Fatalf("accepted %+v as %q (%v)", r, line, err)
	}
}

func TestFrameValidation(t *testing.T) {
	for _, tc := range []struct{ actions, valid, invalid []string }{
		{[]string{"headUp", "headDown", "heaterUp", "heaterDown"}, []string{"1", "32767"}, []string{"", "0", "-1", "+1", "01", "1.0", " 1", "1 ", "32768", strings.Repeat("9", 100), "Up", "１"}},
		{[]string{"roundMove"}, []string{"1", "2", "3", "4", "5", "6", "7", "8"}, []string{"", "0", "9", "01", "10", "-2"}},
		{[]string{"magnetMove", "shieldMove", "roundAdjust"}, []string{"-30", "-20", "-10", "+10", "+20", "+30"}, []string{"", "-40", "0", "10", "+0", "+15", "+40"}},
		{[]string{"check", "version", "ack", "tempStart"}, []string{""}, []string{"1", " "}},
		{[]string{"restoreOffsets"},
			[]string{"+1 0 0 0 0", "0 0 0 0 -1", "+32767 -32768 0 0 0", "+20 -180 -1995 +520 +50"},
			[]string{"", "0 0 0 0 0", "1 0 0 0 0", "+01 0 0 0 0", "+0 0 0 0 0", "+32768 0 0 0 0", "-32769 0 0 0 0",
				"+1 0 0 0", "+1 0 0 0 0 0", "+1  0 0 0 0", " +1 0 0 0 0", "+1 0 0 0 0 ", "+1,0,0,0,0", "+999999 0 0 0 0"}},
	} {
		for _, action := range tc.actions {
			r := Request{Action: action, Confirm: true}
			for _, v := range tc.valid {
				r.Value = v
				if _, err := frame(r); err != nil {
					t.Fatalf("rejected %+v: %v", r, err)
				}
			}
			for _, v := range append(tc.invalid, "1\r\nVER", "1\x00", "1\n", "\x1b", "+10\r\n") {
				r.Value = v
				requireRejection(t, r)
			}
		}
	}
	for _, a := range []string{"", "VER", "rep 1", "version\r\n", "unknown"} {
		requireRejection(t, Request{Action: a, Confirm: true})
	}
}

// A channel supplies read chunks and errors separately from the request queue.
// An idle read returns (0,nil), as a Windows serial read timeout does.
type testChunk struct {
	data string
	err  error
}
type mockPort struct {
	reads        chan testChunk
	writes       []string
	writeFailure error
	closeFailure error
	short        bool
	closes       int
}

func (p *mockPort) Read(b []byte) (int, error) {
	select {
	case c := <-p.reads:
		return copy(b, c.data), c.err
	default:
		return 0, nil
	}
}
func (p *mockPort) Write(b []byte) (int, error) {
	p.writes = append(p.writes, string(b))
	if p.writeFailure != nil {
		return 0, p.writeFailure
	}
	if p.short {
		return len(b) - 1, nil
	}
	return len(b), nil
}
func (p *mockPort) Close() error { p.closes++; return p.closeFailure }

type fixture struct {
	t             *testing.T
	in            chan Request
	out           chan Event
	done, stopped chan struct{}
}

func startDriver(t *testing.T, d Driver) *fixture {
	t.Helper()
	f := &fixture{t, make(chan Request, 8), make(chan Event, 32), make(chan struct{}), make(chan struct{})}
	d.emit = func(e Event) { f.out <- e }
	go func() { defer close(f.stopped); d.run(f.in, f.done) }()
	t.Cleanup(f.stop)
	return f
}
func (f *fixture) stop() {
	f.t.Helper()
	select {
	case <-f.done:
		return
	default:
		close(f.done)
	}
	select {
	case <-f.stopped:
	case <-time.After(3 * time.Second):
		f.t.Fatal("serial worker did not stop")
	}
}
func (f *fixture) expect(kind string) Event {
	f.t.Helper()
	select {
	case e := <-f.out:
		if e.Kind != kind {
			f.t.Fatalf("want %q event, got %+v", kind, e)
		}
		return e
	case <-time.After(3 * time.Second):
		f.t.Fatalf("timed out waiting for %q", kind)
	}
	return Event{}
}

func TestDriverConnectionLifecycle(t *testing.T) {
	p := &mockPort{}
	names := []string{"COM2", "COM43"}
	f := startDriver(t, Driver{
		list: func() ([]string, error) { return names, nil },
		open: func(name string) (io.ReadWriteCloser, error) {
			if name == "COM2" {
				return nil, errors.New("in use")
			}
			return p, nil
		},
	})
	f.in <- Request{Op: "scan"}
	if got := f.expect("ports").Ports; !slices.Equal(got, names) {
		t.Fatalf("ports: %v", got)
	}
	for _, name := range []string{"", "COM0", "COM01", "COM1\n", "COM7:", "COM5/path", "LPT1", "COM2"} {
		f.in <- Request{Op: "open", Port: name}
		if f.expect("closed").Data == "" {
			t.Fatalf("missing open error for %q", name)
		}
	}
	f.in <- Request{Op: "open", Port: "COM43"}
	if got := f.expect("open").Data; got != "COM43" {
		t.Fatalf("opened %q", got)
	}
	f.in <- Request{Op: "open", Port: "COM2"}
	f.expect("error")
	f.in <- Request{Op: "send", Action: "headUp", Value: "1"}
	f.expect("rejected")
	f.in <- Request{Op: "send", Action: "roundMove", Confirm: true, Value: "9"}
	f.expect("rejected")
	f.in <- Request{Op: "send", Action: "version"}
	if got := f.expect("tx").Data; got != "VER" {
		t.Fatalf("tx: %q", got)
	}
	f.in <- Request{Op: "close"}
	f.expect("closed")
	f.in <- Request{Op: "send", Action: "check"}
	f.expect("closed")
	f.stop()
	if p.closes != 1 || !slices.Equal(p.writes, []string{"VER\r\n"}) {
		t.Fatalf("closes %d writes %q", p.closes, p.writes)
	}
}

func TestDriverReadDisconnectAndReconnect(t *testing.T) {
	p := &mockPort{reads: make(chan testChunk, 4)}
	next := &mockPort{}
	f := startDriver(t, Driver{open: func(s string) (io.ReadWriteCloser, error) {
		if s == "COM11" {
			return p, nil
		}
		return next, nil
	}})
	f.in <- Request{Op: "open", Port: "COM11"}
	f.expect("open")
	f.in <- Request{Op: "send", Action: "version"}
	f.expect("tx")
	p.reads <- testChunk{"VER\r", nil}
	p.reads <- testChunk{"\nVER KF 1.1\r\nVER END 0\r\n", nil}
	p.reads <- testChunk{"\x00\xff\x1b", nil}
	// Never let an errored read complete a command.
	p.reads <- testChunk{"PAR END 0\r\n", io.ErrUnexpectedEOF}
	for _, want := range []string{"VER\r", "\nVER KF 1.1\r\nVER END 0\r\n", "\\x00\\xFF\\x1B"} {
		if got := f.expect("data").Data; got != want {
			t.Fatalf("data: %q want %q", got, want)
		}
	}
	if !strings.Contains(f.expect("closed").Data, io.ErrUnexpectedEOF.Error()) {
		t.Fatal("read error lost")
	}
	f.in <- Request{Op: "open", Port: "COM42"}
	f.expect("open")
	f.in <- Request{Op: "send", Action: "version"}
	f.expect("tx")
	f.stop()
	for _, port := range []*mockPort{p, next} {
		if port.closes != 1 || !slices.Equal(port.writes, []string{"VER\r\n"}) {
			t.Fatalf("closes %d writes %q", port.closes, port.writes)
		}
	}
}

func TestDriverNeverRetriesWriteFailure(t *testing.T) {
	for _, short := range []bool{true, false} {
		want := io.ErrShortWrite
		p := &mockPort{short: short}
		if !short {
			want = errors.New("device removed")
			p.writeFailure = want
		}
		f := startDriver(t, Driver{open: func(string) (io.ReadWriteCloser, error) { return p, nil }})
		f.in <- Request{Op: "open", Port: "COM12"}
		f.expect("open")
		f.in <- Request{Op: "send", Action: "check"}
		if !strings.Contains(f.expect("closed").Data, want.Error()) {
			t.Fatalf("lost write error %v", want)
		}
		f.in <- Request{Op: "send", Action: "version"}
		f.expect("closed")
		f.stop()
		if p.closes != 1 || !slices.Equal(p.writes, []string{"REP 1\r\n"}) {
			t.Fatalf("closes %d writes %q", p.closes, p.writes)
		}
	}
}

func TestDriverSavedOffsets(t *testing.T) {
	stored := ""
	f := startDriver(t, Driver{
		load: func() (string, error) { return `{"711-83136":{"offsets":[1,2,3,4,5]}}`, nil },
		store: func(text string) error {
			if text == "fail" {
				return errors.New("disk full")
			}
			stored = text
			return nil
		},
	})
	// Saved offsets work with no port open.
	f.in <- Request{Op: "loadOffsets"}
	if got := f.expect("savedOffsets").Data; !strings.Contains(got, "711-83136") {
		t.Fatalf("load: %q", got)
	}
	f.in <- Request{Op: "storeOffsets", Text: `{"a":1}`}
	f.expect("offsetsStored")
	f.in <- Request{Op: "storeOffsets", Text: "fail"}
	if got := f.expect("storeError").Data; !strings.Contains(got, "disk full") {
		t.Fatalf("store error: %q", got)
	}
	f.stop()
	if stored != `{"a":1}` {
		t.Fatalf("stored %q", stored)
	}
	g := startDriver(t, Driver{load: func() (string, error) { return "", errors.New("denied") }})
	g.in <- Request{Op: "loadOffsets"}
	if got := g.expect("error").Data; !strings.Contains(got, "denied") {
		t.Fatalf("load error: %q", got)
	}
	g.in <- Request{Op: "storeOffsets", Text: "{}"}
	g.expect("storeError")
}

func TestDriverScanAndExportFailures(t *testing.T) {
	p := &mockPort{closeFailure: errors.New("close error")}
	f := startDriver(t, Driver{
		open: func(string) (io.ReadWriteCloser, error) { return p, nil },
		list: func() ([]string, error) { return nil, errors.New("scan error") },
		save: func(text string) (string, error) {
			if text == "test log" {
				return "test.txt", nil
			}
			return "", errors.New("disk full")
		},
	})
	f.in <- Request{Op: "scan"}
	if got := f.expect("scanError").Data; !strings.Contains(got, "scan error") {
		t.Fatalf("scan error: %q", got)
	}
	f.in <- Request{Op: "open", Port: "COM15"}
	f.expect("open")
	f.in <- Request{Op: "save", Text: "test log"}
	if got := f.expect("saved").Data; got != "test.txt" {
		t.Fatalf("save: %q", got)
	}
	f.in <- Request{Op: "save", Text: "fail"}
	if got := f.expect("error").Data; !strings.Contains(got, "disk full") {
		t.Fatalf("export error: %q", got)
	}
	f.in <- Request{Op: "send", Action: "version"}
	f.expect("tx")
	f.in <- Request{Op: "close"}
	if got := f.expect("error").Data; !strings.Contains(got, "close error") {
		t.Fatalf("close error: %q", got)
	}
	f.expect("closed")
	f.stop()
	if p.closes != 1 {
		t.Fatalf("repeated close after driver failure, count %d", p.closes)
	}
}
