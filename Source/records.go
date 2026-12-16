package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Records writes the files K-Link keeps on the PC, all under one folder
// (Documents\K-Link on Windows) so a lab can back it up by copying it:
//
//	Logs\K-Link-<serial>-<date>-<time>.txt   one file per connection
//	Calibration\K-Link-calibration-<serial>.csv   every offset change
type Records struct {
	Dir func() (string, error)
	Now func() time.Time
	Who func() (computer, user string)
}

var unsafeName = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// offsetList is a list of signed numbers, safe to leave as typed.
var offsetList = regexp.MustCompile(`^[+-]?[0-9]+( [+-]?[0-9]+)*$`)

// fileSafe turns an instrument serial or port name into a file name part.
func fileSafe(s string) string {
	s = strings.Trim(unsafeName.ReplaceAllString(s, "_"), "._")
	if len(s) > 40 {
		s = s[:40]
	}
	if s == "" {
		return "unidentified"
	}
	return s
}

func (r Records) folder(name string) (string, error) {
	dir, err := r.Dir()
	if err != nil {
		return "", err
	}
	dir = filepath.Join(dir, name)
	return dir, os.MkdirAll(dir, 0o755)
}

// OpenLog creates a new session log named by serial number and start time.
func (r Records) OpenLog(serial string) (io.WriteCloser, string, error) {
	dir, err := r.folder("Logs")
	if err != nil {
		return nil, "", err
	}
	now := r.Now()
	base := "K-Link-" + fileSafe(serial) + "-" + now.Format("20060102-150405")
	for i := 1; i < 100; i++ {
		name := base + ".txt"
		if i > 1 {
			name = fmt.Sprintf("%s-%d.txt", base, i)
		}
		path := filepath.Join(dir, name)
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return nil, "", err
		}
		computer, user := r.Who()
		_, err = fmt.Fprintf(f, "K-Link %s | instrument %s | computer %s | user %s | started %s | 9600 8N1 XON/XOFF\r\n",
			Version, serial, computer, user, now.Format(time.RFC3339))
		if err != nil {
			f.Close()
			return nil, "", err
		}
		return f, path, nil
	}
	return nil, "", errors.New("Too many logs with the same name")
}

var historyHeader = []string{"Time", "Computer", "User", "Serial", "Instrument", "Action", "Command", "Before", "After", "Result"}

// historyFields is what the page supplies; the time, computer, user and
// serial columns are added here.
const historyFields = 6

// cell keeps instrument text from being read as a spreadsheet formula.
func cell(s string) string {
	s = strings.Map(func(c rune) rune {
		if c < 32 {
			return ' '
		}
		return c
	}, s)
	if len(s) > 300 {
		s = s[:300]
	}
	if s != "" && strings.ContainsRune("=+-@", rune(s[0])) && !offsetList.MatchString(s) {
		return "'" + s
	}
	return s
}

// AppendHistory adds one row to the instrument's calibration history.
func (r Records) AppendHistory(serial string, fields []string) error {
	if len(fields) != historyFields {
		return errors.New("Invalid calibration history entry")
	}
	dir, err := r.folder("Calibration")
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "K-Link-calibration-"+fileSafe(serial)+".csv")
	_, statErr := os.Stat(path)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	w := csv.NewWriter(f)
	w.UseCRLF = true
	if errors.Is(statErr, os.ErrNotExist) {
		w.Write(historyHeader)
	}
	computer, user := r.Who()
	row := []string{r.Now().Format("2006-01-02 15:04:05 -07:00"), cell(computer), cell(user), cell(serial)}
	for _, v := range fields {
		row = append(row, cell(v))
	}
	w.Write(row)
	w.Flush()
	err = w.Error()
	if e := f.Close(); err == nil {
		err = e
	}
	return err
}
