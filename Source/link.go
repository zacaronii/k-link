package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Version is shown in the title bar and written into logs. index.html and
// app.js carry the same number; TestVersionMatches keeps them in step.
const Version = "2.0.2"

//go:embed commands.json
var catalog string
var commands = func() map[string]string {
	var c map[string]string
	if err := json.Unmarshal([]byte(catalog), &c); err != nil {
		panic(err)
	}
	return c
}()

var number = regexp.MustCompile("^[1-9][0-9]*$")
var increment = regexp.MustCompile("^[+-](10|20|30)$")
var com = regexp.MustCompile("^COM[1-9][0-9]*$")

// Five signed changes, one per axis, as PAR 1 adds them to the stored offsets.
var offsetChanges = regexp.MustCompile(`^(0|[+-][1-9][0-9]{0,4})( (0|[+-][1-9][0-9]{0,4})){4}$`)

// validChanges accepts a restore only if every change fits a signed 16-bit
// integer and at least one axis actually changes.
func validChanges(s string) bool {
	if !offsetChanges.MatchString(s) {
		return false
	}
	moved := false
	for _, field := range strings.Fields(s) {
		n, err := strconv.Atoi(field)
		if err != nil || n < -32768 || n > 32767 {
			return false
		}
		moved = moved || n != 0
	}
	return moved
}

type Request struct {
	Op      string
	Port    string
	Action  string
	Value   string
	Confirm bool
	Text    string
}

func frame(r Request) (string, error) {
	template, ok := commands[r.Action]
	if !ok {
		return "", errors.New("Unknown action")
	}
	// Abort is the instrument's emergency stop, so it is never held for a
	// confirmation dialog.
	if !r.Confirm && r.Action != "version" && r.Action != "quit" && r.Action != "abort" && !strings.HasPrefix(template, "REP ") {
		return "", errors.New("Confirmation required")
	}
	// Service manual 7.1.11.1: Abort is the single ESC character. It is
	// processed ahead of the receive queue, so it is sent without CR LF.
	if r.Action == "abort" {
		if r.Value != "" {
			return "", errors.New("Invalid command parameter")
		}
		return template, nil
	}
	valid := false
	switch r.Action {
	case "headUp", "headDown", "heaterUp", "heaterDown":
		n, err := strconv.Atoi(r.Value)
		valid = number.MatchString(r.Value) && err == nil && n <= 32767
	case "roundMove":
		valid = len(r.Value) == 1 && r.Value >= "1" && r.Value <= "8"
	case "roundAdjust", "shieldMove", "magnetMove":
		valid = increment.MatchString(r.Value)
	case "restoreOffsets":
		valid = validChanges(r.Value)
	default:
		valid = r.Value == "" && !strings.Contains(template, "#")
	}
	if !valid {
		return "", errors.New("Invalid command parameter")
	}
	return strings.Replace(template, "#", r.Value, 1) + "\r\n", nil
}

type Event struct {
	Kind  string
	Data  string
	Ports []string
}
type Driver struct {
	list func() ([]string, error)
	open func(string) (io.ReadWriteCloser, error)
	save func(string) (string, error)
	// load and store read and replace the saved-offsets file (JSON text).
	load  func() (string, error)
	store func(string) error
	// logOpen starts a session log; history appends a calibration record.
	logOpen func(serial string) (io.WriteCloser, string, error)
	history func(serial string, fields []string) error
	// reveal opens the records folder in File Explorer.
	reveal func() error
	emit   func(Event)
}

// One worker owns the handle. Every read and write has a driver timeout.
// No blocking serial or file operation runs on the window thread.
func (d Driver) run(in <-chan Request, done <-chan struct{}) {
	var p io.ReadWriteCloser
	send := func(k, s string) { d.emit(Event{Kind: k, Data: s}) }
	closePort := func() {
		if p != nil {
			if err := p.Close(); err != nil {
				send("error", "Closing port: "+err.Error())
			}
			p = nil
		}
	}
	defer closePort()
	var sessionLog io.WriteCloser
	endLog := func() {
		if sessionLog != nil {
			sessionLog.Close()
			sessionLog = nil
		}
	}
	defer endLog()
	handle := func(r Request) {
		switch r.Op {
		case "logStart":
			endLog()
			if d.logOpen == nil {
				send("logError", "Automatic logs are not available")
				return
			}
			f, name, err := d.logOpen(r.Text)
			if err != nil {
				send("logError", err.Error())
				return
			}
			sessionLog = f
			send("logStarted", name)
		case "logAppend":
			if sessionLog == nil {
				return
			}
			if _, err := io.WriteString(sessionLog, r.Text); err != nil {
				endLog()
				send("logError", err.Error())
			}
		case "logEnd":
			endLog()
		case "openRecords":
			err := errors.New("The records folder is not available")
			if d.reveal != nil {
				err = d.reveal()
			}
			if err != nil {
				send("error", "Could not open the records folder. "+err.Error())
			}
		case "history":
			var entry struct {
				Serial string
				Fields []string
			}
			err := json.Unmarshal([]byte(r.Text), &entry)
			if err == nil && d.history == nil {
				err = errors.New("Calibration history is not available")
			}
			if err == nil {
				err = d.history(entry.Serial, entry.Fields)
			}
			if err != nil {
				send("historyError", err.Error())
			}
		case "scan":
			ports, err := d.list()
			if err != nil {
				send("scanError", err.Error())
				return
			}
			d.emit(Event{Kind: "ports", Ports: ports})
		case "open":
			if p != nil {
				send("error", "Disconnect the current port first")
				return
			}
			if !com.MatchString(r.Port) {
				send("closed", "Invalid port name")
				return
			}
			device, err := d.open(r.Port)
			if err != nil {
				send("closed", fmt.Sprintf("Cannot open %s. %v", r.Port, err))
				return
			}
			p = device
			send("open", r.Port)
		case "close":
			closePort()
			send("closed", "")
		case "send":
			if p == nil {
				send("closed", "Port is closed")
				return
			}
			line, err := frame(r)
			if err != nil {
				send("rejected", err.Error())
				return
			}
			n, err := p.Write([]byte(line))
			if err == nil && n != len(line) {
				err = io.ErrShortWrite
			}
			if err != nil {
				closePort()
				send("closed", "Write failed. Check instrument state before retrying. "+err.Error())
				return
			}
			send("tx", strings.TrimSuffix(line, "\r\n"))
		case "loadOffsets":
			if d.load == nil {
				send("error", "Saved offsets are not available")
				return
			}
			text, err := d.load()
			if err != nil {
				send("error", "Saved offsets could not be read. "+err.Error())
				return
			}
			send("savedOffsets", text)
		case "storeOffsets":
			if d.store == nil {
				send("storeError", "Saved offsets are not available")
				return
			}
			if err := d.store(r.Text); err != nil {
				send("storeError", "Offsets were not saved. "+err.Error())
				return
			}
			send("offsetsStored", "")
		case "save":
			go func() {
				name, err := d.save(r.Text)
				if err != nil {
					send("error", "Export failed. "+err.Error())
					return
				}
				send("saved", name)
			}()
		}
	}
	buf := make([]byte, 512)
	for {
		select {
		case <-done:
			return
		default:
		}
		if p == nil {
			select {
			case <-done:
				return
			case r := <-in:
				handle(r)
			}
			continue
		}
		select {
		case r := <-in:
			handle(r)
			continue
		default:
		}
		n, err := p.Read(buf)
		if n > 0 && err == nil {
			// Preserve non-ASCII bytes as visible escapes, including invalid UTF-8.
			var b strings.Builder
			for _, v := range buf[:n] {
				if (v >= 32 && v <= 126) || v == '\r' || v == '\n' || v == '\t' {
					b.WriteByte(v)
				} else {
					fmt.Fprintf(&b, "\\x%02X", v)
				}
			}
			send("data", b.String())
		}
		if err != nil {
			closePort()
			send("closed", "Serial read failed. "+err.Error())
		} else if n == 0 {
			time.Sleep(time.Millisecond)
		}
	}
}
