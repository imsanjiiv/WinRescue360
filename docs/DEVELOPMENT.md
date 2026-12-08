# Development

The native Win32 UI uses Go and standard library calls. `plan.go` defines fixed Windows command plans; `main_windows.go` handles consent, process execution and reporting; `ui_windows.go` handles layout and interaction; `icons_windows.go` and `popup_windows.go` handle artwork and dialogs; `result.go` maps results to user guidance; `log.go` normalizes console lines.

Cross-build from Linux/macOS: `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags '-H=windowsgui' -o WinRescue360.exe .`.

Artwork PNG and SVG files are committed. Optional regeneration uses Python, Pillow and CairoSVG via `python artwork/generate.py`. Regenerate the checked-in icon resource with `python artwork/make_resource.py` and clang after changing brand.ico. No artwork tools are required for normal compilation. Check source and generated resource changes together.

Future modules should have separate plans, consent for changes, explicit outcome verification, bounded diagnostics and privacy-aware reports. No Windows repair commands should be executed by CI on hosted runners.
