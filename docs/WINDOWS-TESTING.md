# Windows acceptance checklist

Status: **pending**. Use disposable Windows 10 and 11 x64 VMs, snapshot first, and record OS build, DPI and results. Do not mark items complete from compilation alone.

- [ ] Launch as standard user; verify no console, logo, icons, footer and correct version.
- [ ] Resize, maximize, F11 and Escape; test keyboard and mouse interactions at 100%, 150% and 200% scaling.
- [ ] Run each of nine actions, cancel consent, cancel UAC, and confirm the app remains usable.
- [ ] Verify logs scroll without ghosting; test lengthy output, completion dialogs, report location and error messages.
- [ ] Verify quick cleanup only targets eligible temporary files; no unrelated changes.
- [ ] Test online/offline network and failed DNS, real printer and test page, Wi-Fi reconnect and Miracast TV.
- [ ] Test new checkpoint, recent checkpoint, disabled protection, disabled VSS/provider, insufficient disk and policy restrictions. Verify deep repair stops when checkpoint cannot be confirmed.
- [ ] Test DISM/SFC/CHKDSK on a disposable VM; verify no automatic reboot and accurate warnings.
- [ ] Test Defender available/unavailable, verify results in Windows Security.
- [ ] Confirm Windows security settings remain intact and no sensitive reports are uploaded.
- [ ] Verify release SHA-256 and executable resource artwork.
