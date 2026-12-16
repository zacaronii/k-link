package main

import (
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	webview "github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"
)

//go:embed index.html
var page string

//go:embed style.css
var css string

//go:embed app.js
var js string

func save(text string) (string, error) {
	if len(text) > 32<<20 {
		return "", errors.New("Log exceeds 32 MiB")
	}
	folder, err := windows.KnownFolderPath(windows.FOLDERID_Downloads, 0)
	if err != nil {
		return "", err
	}
	f, err := os.CreateTemp(folder, "K-Link-"+time.Now().Format("20060102-150405")+"-*.txt")
	if err != nil {
		return "", err
	}
	_, err = f.WriteString(text)
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

// dataDir is Documents\K-Link. It holds saved offsets, session logs and
// calibration history, so a lab backup is one folder to copy.
var dataDir = func() (string, error) {
	docs, err := windows.KnownFolderPath(windows.FOLDERID_Documents, 0)
	if err != nil {
		return "", err
	}
	return filepath.Join(docs, "K-Link"), nil
}

// Saved offsets are keyed by instrument serial number. The page owns the
// format; this side only checks that it is JSON and replaces the file in
// one step.
func offsetsFile() (string, error) {
	dir, err := dataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "saved-offsets.json"), nil
}

// legacyOffsetsFile is where build 2.0.1 kept saved offsets. It is only read,
// until the first save writes the new location.
func legacyOffsetsFile() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "K-Link", "saved-offsets.json"), nil
}

func loadOffsets() (string, error) {
	name, err := offsetsFile()
	if err != nil {
		return "", err
	}
	b, err := os.ReadFile(name)
	if errors.Is(err, os.ErrNotExist) {
		if legacy, e := legacyOffsetsFile(); e == nil {
			name = legacy
			b, err = os.ReadFile(name)
		}
	}
	if errors.Is(err, os.ErrNotExist) {
		return "{}", nil
	}
	if err != nil {
		return "", err
	}
	if !json.Valid(b) {
		return "", errors.New(name + " is not valid JSON")
	}
	return string(b), nil
}

func storeOffsets(text string) error {
	if len(text) > 1<<20 {
		return errors.New("Saved offsets exceed 1 MiB")
	}
	if !json.Valid([]byte(text)) {
		return errors.New("Saved offsets are not valid JSON")
	}
	name, err := offsetsFile()
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(name), 0o700); err != nil {
		return err
	}
	tmp := name + ".tmp"
	if err = os.WriteFile(tmp, []byte(text), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, name)
}

func main() {
	windows.SetDefaultDllDirectories(windows.LOAD_LIBRARY_SEARCH_SYSTEM32)
	base, _ := os.UserCacheDir()
	metric := windows.NewLazySystemDLL("user32.dll").NewProc("GetSystemMetrics")
	sw, _, _ := metric.Call(0)
	sh, _, _ := metric.Call(1)
	dpi, _, _ := windows.NewLazySystemDLL("user32.dll").NewProc("GetDpiForSystem").Call()
	if dpi == 0 {
		dpi = 96
	}
	w := webview.NewWithOptions(webview.WebViewOptions{
		AutoFocus: true, DataPath: filepath.Join(base, "K-Link", "WebView2"),
		WindowOptions: webview.WindowOptions{Title: "K-Link " + Version + "  |  KingFisher Flex", Width: uint(min(1190*dpi/96, sw*95/100)), Height: uint(min(850*dpi/96, sh*90/100)), Center: true, IconId: 2},
	})
	if w == nil {
		windows.MessageBox(0, windows.StringToUTF16Ptr("K-Link could not start. Check the Microsoft Edge WebView2 Runtime installation."), windows.StringToUTF16Ptr("K-Link"), windows.MB_ICONERROR)
		return
	}
	w.SetSize(520, 480, webview.HintMin)
	// Windows 11 dark title bar.
	dark := int32(1)
	windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute").Call(uintptr(w.Window()), 20, uintptr(unsafe.Pointer(&dark)), 4)
	in := make(chan Request, 8)
	done := make(chan struct{})
	stopped := make(chan struct{})
	token := rand.Text()
	rec := Records{Dir: dataDir, Now: time.Now, Who: func() (string, string) {
		return os.Getenv("COMPUTERNAME"), os.Getenv("USERNAME")
	}}
	d := Driver{list: ports, open: openPort, save: save, load: loadOffsets, store: storeOffsets,
		logOpen: rec.OpenLog, history: rec.AppendHistory, reveal: func() error {
			dir, err := dataDir()
			if err == nil {
				err = os.MkdirAll(dir, 0o755)
			}
			if err == nil {
				err = exec.Command(filepath.Join(os.Getenv("SystemRoot"), "explorer.exe"), dir).Start()
			}
			return err
		}, emit: func(e Event) {
			b, _ := json.Marshal(e)
			w.Dispatch(func() { w.Eval("window.onLinkEvent?.(" + string(b) + ")") })
		}}
	if err := w.Bind("linkRequest", func(key string, r Request) error {
		if key != token {
			return errors.New("Session expired")
		}
		select {
		case in <- r:
			return nil
		default:
			return errors.New("Busy. Please wait.")
		}
	}); err != nil {
		panic(err)
	}
	go func() { defer close(stopped); d.run(in, done) }()
	html := strings.Replace(page, "__CATALOG__", catalog, 1)
	html = strings.NewReplacer("__CSS__", css, "__JS__", js).Replace(html)
	w.SetHtml(strings.Replace(html, "__TOKEN__", token, 1))
	w.Run()
	close(done)
	select {
	case <-stopped:
	case <-time.After(2 * time.Second):
	}
}
