# v0.5.0-preview

- New transparent WinRescue360 branding and Windows icon resource.
- Desktop light/dark switch and themed controls.
- Light-first website with persistent theme preference, interactive demo and published-release discovery.
- Repair plans unchanged; actual Windows runtime verification remains pending.

# WinRescue360 0.4.9 preview
Portable Windows x64 troubleshooting GUI. Double-click the EXE. No installer. Administrator consent is requested for elevated tasks. The application is unsigned.

The redesigned interface uses color-coded native controls, task-level progress, and report output. Restore point creation checks client OS, organization policy, and VSS services, enables System Protection only with consent using the dedicated Create restore point action, and verifies the new checkpoint by unique description. Deep repair may use a verified checkpoint less than 24 hours old with explicit consent; otherwise it stops. Disabled services and policies are not overridden. Restore points are not personal file backups.

Build: `go build -trimpath -ldflags '-H=windowsgui' -o WinRescue360.exe .` on Windows x64. Tests: `go test ./...`. Windows vet: `go vet -unsafeptr=false ./...` (Win32 DRAWITEMSTRUCT pointer received via message callback triggers unsafe pointer analyzer; manually review this boundary). Cross-compilation and plan tests do not establish Windows runtime behavior.

Before stable release test GUI at different DPI/resolutions, all actions on Windows 10/11 VMs, policy restrictions, restore point success/failure/recent point, admin cancellation, and report creation. No live Windows test has been performed in this environment.

## 0.4.3 UI changes
Starts maximized, supports normal resizing and F11/button fullscreen toggle (Esc exits fullscreen), highlights hovered/selected options, and credits Sanjeev Kumar in the footer. Read-only edit control now uses opaque white painting and explicit redraw after batched log updates. Console carriage returns are normalized to Windows line endings. Existing repair plans are unchanged. Verify long report scrolling and fullscreen transitions on a Windows VM before stable release.

## 0.4.4
Original vector line icons on rounded pastel tiles, vertically centered option labels, and completion dialogs with task-specific next steps. Successful command completion is not treated as proof that the original problem is solved. Existing repair plans unchanged. Windows runtime testing pending.

## 0.4.5
Original gradient icons rendered with supersampling, embedded in the EXE. Artwork sources and optional generator included; no Python dependency for builds. Repair logic unchanged. Windows visual testing pending.

## 0.4.6 branding
New original icon embedded as a Win32 icon resource (Explorer, title bar and taskbar) and displayed in the application header. Created By Sanjeev Kumar retained. Repair plans unchanged. The committed resource object builds without additional tools; optional regeneration: `python artwork/make_resource.py` with clang.

## 0.4.7
Custom owned completion window with green or amber icon and colored OK button. Restore verification retries enumeration, accepts both DateTime and WMI timestamp strings, and prints concise exception messages. Advanced repair still stops if no acceptable restore point is verified. Windows runtime and actual checkpoint creation remain untested.

## 0.4.9
Deep repair now requests permission to enable System Protection and start enabled VSS services before checkpoint creation. Additional dependency diagnostics; disabled services and policies are respected. Windows runtime verification pending.

### 0.4.9 UI update
Removed the standalone Connect to TV and Fullscreen buttons. F11 remains available, and TV troubleshooting remains in the sidebar. Sidebar icons are embedded transparent PNGs. Recovery engine unchanged.
