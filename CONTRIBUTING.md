# Contributing

Open an issue describing the symptom and expected behavior before large changes. Keep pull requests focused, document changes and add regression tests. Run `go test ./...`, the documented vet command and a Windows x64 build. For repair changes, test on disposable Windows VMs with snapshots, not production PCs. Include before/after evidence, OS build, and consent/error paths. Never introduce policy bypasses, hidden downloads, credential collection, destructive defaults or misleading success messages. Do not submit unredacted diagnostic reports. Be respectful and constructive.
