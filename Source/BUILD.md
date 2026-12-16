# Build and test

Use Go 1.25.5 or a compatible newer Go toolchain. The modules are pinned in go.mod and go.sum. The frontend files and command catalog are embedded at build time. No Node.js or Python runtime is needed by the Windows app.

In PowerShell, from the source directory, use the following commands.

```powershell
go mod verify
go test ./...
go vet ./...
go build -buildvcs=false -trimpath -ldflags="-H=windowsgui -s -w" -o K-Link.exe .
```

The included Windows resource object contains the icon and asInvoker manifest. Regenerate it after editing those assets with the following command.

```powershell
go run github.com/akavel/rsrc@v0.10.2 -manifest K-Link.manifest -ico K-Link.ico -arch amd64 -o rsrc_windows_amd64.syso
```

For a cross-build from Linux, set GOOS=windows, GOARCH=amd64 and CGO_ENABLED=0 for the build and Windows vet commands only. Run go test -race ./... on the host with a C compiler installed.

For the UI tests install the Python playwright package and set CHROMIUM to the path of a local Chromium or Chrome executable. Run python test_ui.py. The tests use the embedded UI template and mocked serial events or the simulator. They do not connect to a device.

## Source map

* main_windows.go creates the WebView2 window, embeds the assets and handles local export.
* serial_windows.go owns the Windows COM configuration.
* link.go validates the command catalog and runs the serial worker.
* commands.json contains the supported templates. The # character marks the validated numeric parameter.
* index.html, style.css and app.js implement the interface, response state machine and simulator.
* link_test.go and test_ui.py are the regression tests.
