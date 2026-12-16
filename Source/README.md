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

## Changes after the 2.0 release

Made after a review against the KingFisher Flex Service Manual v1.1 and logs from a Flex running firmware 1.01.0. Not yet tested on the instrument.

* Abort. A new Abort button sends the instrument's immediate stop, the Esc character from section 7.1.11.1, without a confirmation dialog. It works during a pending command or an error. The Flex cancels the current command, drives the head and magnets up and the heater down, turns the turntable to position 1 and clears any error. It does not change the temperature setting.
* Raise magnets. The Magnet tab's Move to zero button sent MOM 0. Section 7.1.10 only allows a move to 0 or below from a negative position, so the Flex refused it with error 12 in normal use. The button is now Raise magnets and sends MOM 1, 0.1 mm below the top position.
* Fan cool. The Cool · 15 °C button is now Fan cool · set 15 °C. The heating block cannot cool below room temperature. A 15 °C setpoint stops heating and lets the heater fan run while the block is more than 3 °C above ambient.
* Save / restore offsets. A new button keeps one saved copy of the five calibration offsets per instrument serial number, on the PC (Documents\K-Link\saved-offsets.json from 2.0.2). Restore sets all five back to the saved values in one PAR 1 command and verifies them by readback. Factory settings sets all five to 0, the manufacturer's starting value from section 7.1.11.11. That clears the calibration, so the instrument stays misaligned until it is recalibrated. Acceleration and temperature parameters are not changed.
* Error 12, Cannot move, means a command broke a movement rule in section 7.1.10. The turntable cannot rotate while the heater is up. The shield cannot move under the tips unless the head and magnets are up.

## Changes in 2.0.2

* Error explanations. When the Flex reports an error, K-Link now says what it means in plain words, taken from the service manual. For error 12 (movement not allowed) it names the movement rule the refused command breaks, and the status bar shows the error name, not only its number.
* Automatic session logs. Every connection is written to Documents\K-Link\Logs on the PC, in a file named by instrument serial number, date and time (for example K-Link-711-83136-20261216-163005.txt). The log says when it starts saving and where. Export still works as before.
* Calibration history. Every offset change, restore, factory reset and saved copy adds a row to Documents\K-Link\Calibration\K-Link-calibration-<serial>.csv, which opens in Excel. Each row has the time, PC name, Windows user, command, offsets before and after, and whether the readback confirmed the change.
* Automatic first backup. The first time a PC reads an instrument's offsets, they are saved as that instrument's starting point, so Save / restore offsets always has something to return to.
* Saved offsets moved to Documents\K-Link\saved-offsets.json, beside the logs and history. Offsets saved by 2.0.1 in %AppData%\K-Link are still read until the next save.
* Records button. Opens Documents\K-Link, so the whole folder can be copied to a lab backup drive.
* Large change check. A head or heater offset change of more than 100 steps needs a second confirmation that shows the before and after values.
* The title bar and log files show the version, 2.0.2.
## Verification and scope

The x64 executable was cross-compiled on Linux. Platform-independent Go tests with race detection, Windows-targeted static analysis and ten Chromium tests using a simulator or mocked Windows messages passed. Real Windows startup, COM driver behavior, flow control under load, firmware differences, thermal behavior, calibration and movement need physical validation. No vendor certification or comprehensive command-set support is claimed.

Reference sections in the supplied service manual are 7.1.1–7.1.5 for framing, 7.1.9–7.1.11 for control and commands, 8.1.1 for cable selection, 8.1.7 for offset order and 8.1.8 for temperature readings. Keep the manual for your instrument revision.
