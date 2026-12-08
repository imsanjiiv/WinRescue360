<p align="center"><img src="artwork/brand.png" width="112" alt="WinRescue360 logo"></p>

# WinRescue360

**Repair. Optimize. Protect. Manage.**

Free, portable Windows troubleshooting software created by **Sanjeev Kumar**. Choose the problem you are experiencing, follow the on-screen guidance, and use built-in Windows tools without memorizing technical commands.

![Preview](https://img.shields.io/badge/release-v0.5.0--preview-blue) ![Platform](https://img.shields.io/badge/platform-Windows%20x64-blue) ![License](https://img.shields.io/badge/license-MIT-green)

> **Preview:** The source and cross-platform logic tests are available for review. Windows runtime acceptance testing is still required. This tool cannot guarantee that every issue will be resolved. Back up important files before repairs.

## Website and downloads

[Official website](https://winrescue360.vercel.app/) · [All releases](https://github.com/imsanjiiv/WinRescue360/releases) · [Current published preview (v0.4.9)](https://github.com/imsanjiiv/WinRescue360/releases/tag/v0.4.9-preview)

The v0.5.0 source adds the transparent logo and a desktop light/dark switch. The new executable is a preview awaiting publication and Windows runtime acceptance testing. The website discovers published releases with a SHA-256 digest and falls back to the existing v0.4.9 release.

## Get started (no technical knowledge needed)

1. Open the [Releases page](https://github.com/imsanjiiv/WinRescue360/releases) and download the Windows EXE from the release assets, not the source ZIP.
2. Double-click the downloaded EXE. No installation, Python, or external runtime is required.
3. Choose your problem from the left panel. Read the confirmation before allowing repairs or administrator access.
4. Read the result popup and follow the suggested next step. Use **Open report** if you need details.

Only run binaries from a trusted source. Preview builds are unsigned; do not disable antivirus or organization security controls to run them. Compare the published SHA-256 checksum with your download.

## What can it do?

| Choose this option | What happens | What to try afterward |
| --- | --- | --- |
| My PC is slow or freezing | Checks CPU, RAM, storage and startup apps; removes old files in the user's temporary folder with consent | Close unnecessary apps; check whether performance improves |
| Internet or Wi-Fi not working | Flushes DNS cache and checks DNS and HTTPS connectivity to Microsoft | Open your usual website |
| Printer is not working | Checks printer configuration and queue; restarts or starts the spooler with consent | Print a test page |
| Cannot cast screen to TV | Checks Wi-Fi drivers and wireless display compatibility | Enable mirroring on the TV, press Win+K |
| Windows keeps crashing | Attempts a verified recovery checkpoint, then DISM, SFC and online disk scan | Review results; restart if Windows requests it |
| Check my PC | Read-only system, network, printer, display, disk and recent crash diagnostics | Follow the report recommendations |
| Restart Wi-Fi | Restarts the wireless service with consent | Reconnect to Wi-Fi; do not run over remote access |
| Scan for viruses | Requests Microsoft Defender quick scan | Review Windows Security findings |
| Create restore point | Checks recovery prerequisites and requests enabling System Protection with consent; verifies a new checkpoint | Review the result or open System Protection |

## Interface

The native desktop application includes embedded branding, transparent PNG icons, hover and selection states, an activity panel, task progress and custom completion dialogs. Use the theme button to switch between light and dark mode during the session. Use F11 to toggle fullscreen and Esc to leave fullscreen. Results describe command outcomes, not guaranteed symptom resolution.

<p><img src="artwork/preview.png" width="540" alt="Actual embedded troubleshooting icon artwork"></p>

## Safety and privacy

- No automatic reboot, firewall disabling, driver replacement, print-job deletion or forced execution-policy changes.
- Quick checks do not run the lengthy DISM/SFC/CHKDSK sequence. Deep repair is opt-in and stops if no acceptable restore point is verified.
- Restore points are not backups of personal documents. Enabling System Protection uses disk space and remains enabled. Disabled services and organization restrictions are not overridden.
- No built-in telemetry or account requirement. Internet diagnostics contact Microsoft; Windows repair and Defender may use their normal network services.
- Reports are saved locally under `%LOCALAPPDATA%\WinRescue360\Reports`. They may contain device names, network addresses, printer names and system events. Review and redact before sharing.
- Windows 10/11 x64 is the intended target; Windows Server, ARM64 and 32-bit Windows are not supported release targets. Hardware faults and third-party driver/TV issues may require a technician.

## Build from source

Install Go 1.22 or later (use a currently supported Go release). Download or clone this repository, open a terminal in its root, then run on Windows x64:

```powershell
go test ./...
go vet -unsafeptr=false ./...
go build -trimpath -ldflags '-H=windowsgui' -o WinRescue360.exe .
```

No external Go packages are required. The checked-in Windows x64 resource object embeds the application icon. See [developer notes](docs/DEVELOPMENT.md) for artwork and cross-build instructions. The unsafe pointer vet exclusion is limited to the Win32 callback boundary in intent, but technically disables that analyzer for the entire package; review unsafe conversions manually.

## Help and contribute

- [Troubleshooting guide](docs/TROUBLESHOOTING.md)
- [Contributing](CONTRIBUTING.md)
- [Security policy](SECURITY.md)
- [Windows acceptance test checklist](docs/WINDOWS-TESTING.md)
- [Version history](docs/VERSION-HISTORY.md)
- [Future roadmap](docs/ROADMAP.md)

Use GitHub Issues to report reproducible problems, without sharing private information. Contributions that improve accessibility, safe diagnostics and verified repair outcomes are welcome.

## License

MIT — see [LICENSE](LICENSE). WinRescue360 is independent software and is not affiliated with Microsoft.

**Created By Sanjeev Kumar**
