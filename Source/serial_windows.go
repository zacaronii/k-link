package main

import (
	"errors"
	"fmt"
	"io"
	"sort"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func ports() ([]string, error) {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, "HARDWARE\\DEVICEMAP\\SERIALCOMM", registry.READ)
	if errors.Is(err, registry.ErrNotExist) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer k.Close()
	values, err := k.ReadValueNames(0)
	if err != nil {
		return nil, err
	}
	names := []string{}
	seen := make(map[string]bool)
	for _, key := range values {
		s, _, err := k.GetStringValue(key)
		if err == nil && com.MatchString(s) && !seen[s] {
			names = append(names, s)
			seen[s] = true
		}
	}
	sort.Slice(names, func(i, j int) bool {
		a, b := names[i], names[j]
		if len(a) != len(b) {
			return len(a) < len(b)
		}
		return a < b
	})
	return names, nil
}

type device struct{ h windows.Handle }

func (p device) Close() error { return windows.CloseHandle(p.h) }
func (p device) Read(buf []byte) (int, error) {
	var n uint32
	err := windows.ReadFile(p.h, buf, &n, nil)
	if err == nil {
		var flags uint32
		var stat windows.ComStat
		if err = windows.ClearCommError(p.h, &flags, &stat); err == nil && flags != 0 {
			err = fmt.Errorf("Serial line error 0x%X", flags)
		}
	}
	return int(n), err
}
func (p device) Write(buf []byte) (int, error) {
	var n uint32
	err := windows.WriteFile(p.h, buf, &n, nil)
	return int(n), err
}

func openPort(name string) (io.ReadWriteCloser, error) {
	if !com.MatchString(name) {
		return nil, errors.New("Invalid COM port")
	}
	path, err := windows.UTF16PtrFromString("\\\\.\\" + name)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(path, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		return nil, err
	}
	ok := false
	defer func() {
		if !ok {
			windows.CloseHandle(h)
		}
	}()
	var cfg windows.DCB
	cfg.DCBlength = uint32(unsafe.Sizeof(cfg))
	if err = windows.GetCommState(h, &cfg); err != nil {
		return nil, err
	}
	// KF Flex service manual 7.1.1–2. Keep DTR/RTS asserted as in 1.1a.
	// fOutX honors incoming XOFF. fInX controls the receive buffer.
	if err = windows.SetupComm(h, 8192, 4096); err != nil {
		return nil, err
	}
	cfg.XonChar, cfg.XoffChar = 17, 19
	cfg.XonLim, cfg.XoffLim = 512, 512
	cfg.BaudRate = 9600
	cfg.ByteSize = 8
	cfg.Parity = windows.NOPARITY
	cfg.StopBits = windows.ONESTOPBIT
	cfg.Flags = 0x0001 | 0x0010 | 0x0100 | 0x0200 | 0x1000
	if err = windows.SetCommState(h, &cfg); err != nil {
		return nil, err
	}
	t := windows.CommTimeouts{ReadIntervalTimeout: 5, ReadTotalTimeoutConstant: 40, WriteTotalTimeoutConstant: 1500}
	if err = windows.SetCommTimeouts(h, &t); err != nil {
		return nil, err
	}
	if err = windows.PurgeComm(h, windows.PURGE_RXCLEAR|windows.PURGE_TXCLEAR); err != nil {
		return nil, err
	}
	ok = true
	return device{h}, nil
}
