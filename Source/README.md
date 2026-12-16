# K-Link 2.0 for KingFisher Flex

Windows 11 x64 test build. Rebuilt from the K-Link 1.1a testbed and the KingFisher Flex service manual, version 1.1. This is independent service software. It has not been validated on a physical Flex. Use only by trained service personnel. Preserve your original program and calibration records.

## Try the simulator first

Open K-Link Simulator.html in Edge or Chrome. It runs offline. Click Connect, then Read offsets. Select a tab to see the corresponding stored value. The simulator uses invented readings and has no serial connection. Its timing, temperatures, movements and error behavior do not model the physical instrument.

The Windows app also has a Simulator button. You can switch modes only while disconnected.

## First connection on Windows

1. Extract the archive. Run K-Link.exe as a regular user. Windows 11 normally includes the Microsoft Edge WebView2 Runtime. If it is missing, install it from Microsoft. This build is unsigned. Follow your organization's software policy.
2. With the Flex idle and the correct cable type selected in its Maintenance menu, check the port in Windows Device Manager. Close any other program using that port. Only Windows COM ports are supported. USB requires a driver that exposes a COM port.
3. Select the port and click Connect. K-Link sends VER to request computer control. Verify the returned identity against the instrument. A successful response does not authenticate the model. Port refresh keeps the log.
4. For an initial communications check, use Read offsets or Check stability ×5. Neither changes calibration. The stability check compares five successive reports. It does not test mechanical stability. Export saves a text log in Downloads. Reports can include identifiers and stored protocol names.
5. Choose Disconnect while idle before closing the window. A normal idle disconnect sends QIT to release computer control. Closing the window, unplugging, or disconnecting during an error or pending command can leave the control mode unresolved. Disconnecting is not a stop command and does not turn heating off.

## What changed

* The interface uses Windows port discovery, a background serial worker, bounded I/O and a continuously collected log. It waits for a matching completion message. A missing or inconsistent result locks the controls. K-Link does not automatically retry writes.
* The link uses 9600 baud, 8 data bits, no parity, 1 stop bit, XON/XOFF and ASCII with CR LF. Command case follows the manual. K-Link expects the identifier, any data, then the matching END and numeric status, as in the manual's worked examples. An incomplete or different firmware response can time out.
* Read offsets replaces the old Check Position label. The report describes stored home sensor offsets, not current positions. More reports includes serial number, name, acceleration and memory information. Acknowledge error replaces the misleading Check All label. It clears an error state. Review and correct the cause first.
* Calibration changes are cumulative and stored on the instrument. Read the existing offsets first. The dialog previews the proposed stored value. The app reads back all five values after a successful change. Format and integer range checks cannot establish safe mechanical limits. Follow the instrument-specific service procedure. Do not use the simulator values as calibration recommendations.
* Hardware controls can cause real movement or heating. Review the selected port, instrument identity and command before confirmation. A command timeout does not establish whether the instrument acted. Check the instrument before reconnecting. Do not repeat an uncertain adjustment. End check requests room temperature and stops reporting. A block can remain hot.
* The temperature tab shows the last reported readings and time. The serial log shows 600 entries for the selected filter. Export includes up to 5,000 recent entries across all filters. Logs remain in memory until cleared or closed unless exported.

## Verification and scope

The x64 executable was cross-compiled on Linux. Platform-independent Go tests with race detection, Windows-targeted static analysis and ten Chromium tests using a simulator or mocked Windows messages passed. Real Windows startup, COM driver behavior, flow control under load, firmware differences, thermal behavior, calibration and movement need physical validation. No vendor certification or comprehensive command-set support is claimed.

Reference sections in the supplied service manual are 7.1.1–7.1.5 for framing, 7.1.9–7.1.11 for control and commands, 8.1.1 for cable selection, 8.1.7 for offset order and 8.1.8 for temperature readings. Keep the manual for your instrument revision.
