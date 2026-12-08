package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var user = syscall.NewLazyDLL("user32.dll")
var kernel = syscall.NewLazyDLL("kernel32.dll")
var shell = syscall.NewLazyDLL("shell32.dll")
var gdi = syscall.NewLazyDLL("gdi32.dll")

func call(d *syscall.LazyDLL, n string, a ...uintptr) uintptr {
	r, _, _ := d.NewProc(n).Call(a...)
	return r
}

var retained [128]*uint16
var retainedIndex int

func u(s string) uintptr {
	p, _ := syscall.UTF16PtrFromString(strings.ReplaceAll(s, "\x00", ""))
	retained[retainedIndex] = p
	retainedIndex = (retainedIndex + 1) % len(retained)
	return uintptr(unsafe.Pointer(p))
}
func text(h uintptr, s string) { call(user, "SetWindowTextW", h, u(s)) }
func msg(s string, flags uintptr) uintptr {
	return call(user, "MessageBoxW", win, u(s), u("WinRescue360"), flags)
}

type wc struct {
	size, style                                          uint32
	proc                                                 uintptr
	clsExtra, winExtra                                   int32
	instance, icon, cursor, brush, menu, name, smallIcon uintptr
}
type message struct {
	hwnd    uintptr
	msg     uint32
	w, l    uintptr
	time    uint32
	x, y    int32
	private uint32
}

var win, inst, font, status, detail, heading uintptr
var titleFont, boldFont, smallFont, panelBrush, whiteBrush uintptr
var progress uintptr
var className *uint16
var buttons []uintptr
var selected, hovered int
var controls []layoutControl
var ready bool
var fullscreen bool
var previousStyle uintptr
var previousPlacement windowPlacement
var busy bool
var report string
var events = make(chan event, 256)

type event struct {
	line    string
	done    bool
	fail    int
	report  string
	step    string
	percent int
}

var names = []string{"My PC is slow or freezing", "Internet or Wi-Fi not working", "Printer is not working", "Cannot cast screen to TV", "Windows keeps crashing", "Check my PC", "Restart Wi-Fi", "Scan for viruses", "Create restore point"}
var hints = []string{"Close unused apps if memory is low. Review startup apps in Task Manager.", "Try opening your website again. If other devices also fail, check your router or provider.", "Try printing a test page. Check paper, power and the printer connection.", "Enable screen mirroring on your TV, then press Windows + K. Chromecast-only TVs need browser Cast.", "Restart manually if Windows requests it. If crashes continue, check hardware and drivers.", "Review technical details for any warnings. No changes were made.", "Reconnect to Wi-Fi if needed.", "Open Windows Security to review scan findings.", "If creation fails, open System Protection. Windows may limit new points to one per 24 hours. No repair was run."}

func ctrl(class, label string, style uintptr, x, y, w, h, id int) uintptr {
	a := call(user, "CreateWindowExW", 0, u(class), u(label), style|0x50000000, uintptr(x), uintptr(y), uintptr(w), uintptr(h), win, uintptr(id), inst, 0)
	call(user, "SendMessageW", a, 0x30, font, 1)
	controls = append(controls, layoutControl{a, x, y, w, h})
	return a
}
func appendText(s string) {
	call(user, "SendMessageW", detail, 0xB1, ^uintptr(0), ^uintptr(0))
	call(user, "SendMessageW", detail, 0xC2, 0, u(normalizeLog(s)))
}
func open(target string) {
	if call(shell, "ShellExecuteW", win, u("open"), u(target), 0, 0, 1) <= 32 {
		msg("Could not open the requested Windows feature.", 0x30)
	}
}
func start(id int) {
	if busy {
		return
	}
	if needsAdmin(id) && call(shell, "IsUserAnAdmin") == 0 {
		if msg("This repair needs administrator permission. Open WinRescue360 as administrator?", 0x24) == 6 {
			p, _ := os.Executable()
			if call(shell, "ShellExecuteW", win, u("runas"), u(p), u(fmt.Sprintf("--task=%d", id)), 0, 1) > 32 {
				call(user, "DestroyWindow", win)
			} else {
				msg("Administrator permission was not granted.", 0x30)
			}
		}
		return
	}
	if id == 9 && msg("Start enabled recovery services, enable System Protection on your Windows drive and create a restore point? This uses disk space and keeps protection enabled. Organization policies will be respected.", 0x24) != 6 {
		return
	}
	if id == 3 && msg("This may briefly interrupt printing. Continue?", 0x24) != 6 {
		return
	}
	if id == 7 && msg("Wi-Fi will disconnect briefly. Only continue on a local PC, not a remote session.", 0x24) != 6 {
		return
	}
	if id == 5 && msg("Advanced repair can take a long time. Save your work and ensure you have a backup. Allow WinRescue to start enabled recovery services and enable System Protection on your Windows drive (uses disk space and remains enabled)? If a new restore point cannot be created, allow use of a verified existing point less than 24 hours old? If neither is available, repair will stop. Continue?", 0x24) != 6 {
		return
	}
	if id == 1 && msg("Check performance and remove temporary files older than seven days? Close unused apps first.", 0x24) != 6 {
		return
	}
	busy = true
	selected = id
	refreshOptions()
	for _, b := range buttons {
		call(user, "EnableWindow", b, 0)
	}
	text(heading, names[id-1])
	text(detail, "")
	text(status, "Starting checks...")
	call(user, "SendMessageW", progress, 0x402, 0, 0)
	go work(id)
}
func work(id int) {
	dir := filepath.Join(os.Getenv("LOCALAPPDATA"), "WinRescue360", "Reports")
	err := os.MkdirAll(dir, 0700)
	p := filepath.Join(dir, fmt.Sprintf("WinRescue360-%d.txt", time.Now().UnixNano()))
	var f *os.File
	if err == nil {
		f, err = os.Create(p)
	}
	if err != nil {
		events <- event{line: "Could not create a report: " + err.Error() + "\n", done: true, fail: 1}
		return
	}
	defer f.Close()
	fail := 0
	log := func(s string) { fmt.Fprintln(f, s); events <- event{line: s + "\n"} }
	steps := plan(id)
	for i, s := range steps {
		events <- event{step: fmt.Sprintf("Step %d of %d: %s", i+1, len(steps), s.name), percent: i * 100 / len(steps)}
		log("\n--- " + s.name + " ---")
		exe := filepath.Join(os.Getenv("SystemRoot"), "System32", filepath.FromSlash(s.exe))
		args := s.args
		if s.exe == "chkdsk.exe" {
			args = append([]string{os.Getenv("SystemDrive")}, args...)
		}
		cmd := exec.Command(exe, args...)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
		r, w, e := os.Pipe()
		if e != nil {
			log(e.Error())
			fail++
			break
		}
		cmd.Stdout = w
		cmd.Stderr = w
		e = cmd.Start()
		w.Close()
		if e != nil {
			r.Close()
			log(e.Error())
			fail++
			if id == 5 && i == 0 {
				break
			}
			continue
		}
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer r.Close()
			rd := bufio.NewReader(r)
			for {
				line, e := rd.ReadString('\n')
				if len(line) > 0 {
					log(strings.TrimRight(line, "\r\n"))
				}
				if e != nil {
					if e != io.EOF {
						log(e.Error())
					}
					break
				}
			}
		}()
		wg.Wait()
		e = cmd.Wait()
		if e != nil {
			fail++
			log("Needs attention: " + e.Error())
			if id == 5 && i == 0 {
				log("No acceptable restore point confirmed; advanced repair stopped. Use Create restore point or System Protection settings.")
				break
			}
		} else {
			log("Command completed. Review findings above.")
		}
	}
	if id == 5 && fail > 0 {
		log("Next step: Review the failed step above. If the restore point failed, configure System Protection and retry.")
	} else {
		log("\nNext step: " + hints[id-1])
	}
	f.Sync()
	events <- event{done: true, fail: fail, report: p}
}
func wnd(h uintptr, m uint32, w, l uintptr) uintptr {
	switch m {
	case 0x5: // WM_SIZE
		if ready && w != 1 {
			layout()
		}
		return 0
	case 0x24: // WM_GETMINMAXINFO
		if l != 0 {
			q := (*minmax)(unsafe.Pointer(l))
			q.MinTrack = point{850, 690}
		}
		return 0
	case 0x14: // WM_ERASEBKGND
		var r rect
		call(user, "GetClientRect", h, uintptr(unsafe.Pointer(&r)))
		fill(w, r, themeBackground())
		return 1
	case 0x138: // WM_CTLCOLORSTATIC
		call(gdi, "SetTextColor", w, themeText())
		if l == detail {
			call(gdi, "SetBkMode", w, 2)
			call(gdi, "SetBkColor", w, themeSurface())
			return surfaceBrush()
		}
		call(gdi, "SetBkMode", w, 2)
		call(gdi, "SetBkColor", w, themeBackground())
		return backgroundBrush()
	case 0x133: // WM_CTLCOLOREDIT
		call(gdi, "SetBkMode", w, 2)
		call(gdi, "SetTextColor", w, themeText())
		call(gdi, "SetBkColor", w, themeSurface())
		return surfaceBrush()
	case 0x2B:
		return drawThemedControl(l)
	case 0x111:
		id := int(w & 0xffff)
		if id >= 1 && id <= 9 {
			start(id)
		} else if id == 20 {
			open("ms-settings-connectabledevices:devicediscovery")
		} else if id == 21 {
			if report != "" {
				open(report)
			} else {
				msg("Run a check first to create a report.", 0x40)
			}
		} else if id == 23 {
			open(filepath.Join(os.Getenv("SystemRoot"), "System32", "SystemPropertiesProtection.exe"))
		} else if id == 25 {
			switchTheme()
		} else if id == 24 {
			toggleFullscreen()
		} else if id == 22 {
			open("ms-settings:")
		}
		return 0
	case 0x113:
		updateHover()
		changed := false
		defer func() {
			if changed {
				call(user, "RedrawWindow", detail, 0, 0, 0x105)
			}
		}()
		for i := 0; i < 80; i++ {
			select {
			case e := <-events:
				if e.step != "" {
					text(status, e.step)
					call(user, "SendMessageW", progress, 0x402, uintptr(e.percent), 0)
				}
				if e.line != "" {
					appendText(e.line)
					changed = true
				}
				if e.done {
					busy = false
					if e.fail == 0 {
						call(user, "SendMessageW", progress, 0x402, 100, 0)
					}
					report = e.report
					for _, b := range buttons {
						call(user, "EnableWindow", b, 1)
					}
					title, message, flags := resultMessage(selected, e.fail)
					text(status, title)
					call(user, "RedrawWindow", detail, 0, 0, 0x105)
					showResult(title, message, flags)

				}
			default:
				return 0
			}
		}
		return 0
	case 0x10:
		if busy {
			msg("A check or repair is running. Close after it finishes.", 0x30)
			return 0
		}
	case 2:
		call(user, "PostQuitMessage", 0)
		return 0
	}
	return call(user, "DefWindowProcW", h, uintptr(m), w, l)
}
func main() {
	runtime.LockOSThread()
	defer func() {
		if e := recover(); e != nil {
			msg(fmt.Sprint("Startup error: ", e), 0x10)
		}
	}()
	inst = call(kernel, "GetModuleHandleW", 0)
	font = makeFont(17, 400)
	titleFont = makeFont(29, 700)
	boldFont = makeFont(21, 600)
	smallFont = makeFont(14, 400)
	panelBrush = call(gdi, "CreateSolidBrush", themeBackground())
	whiteBrush = call(gdi, "CreateSolidBrush", themeSurface())
	darkPanelBrush = call(gdi, "CreateSolidBrush", color(10, 22, 38))
	darkSurfaceBrush = call(gdi, "CreateSolidBrush", color(20, 37, 56))
	call(syscall.NewLazyDLL("comctl32.dll"), "InitCommonControls")
	className, _ = syscall.UTF16PtrFromString("WinRescue360NativeWindow")
	cn := uintptr(unsafe.Pointer(className))
	largeIcon := call(user, "LoadImageW", inst, 1, 1, 32, 32, 0)
	smallIcon := call(user, "LoadImageW", inst, 1, 1, 16, 16, 0)
	c := wc{icon: largeIcon, smallIcon: smallIcon, size: uint32(unsafe.Sizeof(wc{})), proc: syscall.NewCallback(wnd), instance: inst, cursor: call(user, "LoadCursorW", 0, 32512), brush: panelBrush, name: cn}
	if call(user, "RegisterClassExW", uintptr(unsafe.Pointer(&c))) == 0 {
		msg("Unable to register the application window.", 0x10)
		return
	}
	win = call(user, "CreateWindowExW", 0, cn, u("WinRescue360 0.5.0 | PC Help Center"), 0x00CF0000, 0x80000000, 0x80000000, 1060, 760, 0, 0, inst, 0)
	if win == 0 {
		msg("Unable to create the application window.", 0x10)
		return
	}
	label := func(t string, x, y, w, h int, f uintptr) uintptr {
		a := ctrl("STATIC", t, 0, x, y, w, h, 0)
		call(user, "SendMessageW", a, 0x30, f, 1)
		return a
	}
	brand := ctrl("STATIC", "", 0x3|0x200, 24, 15, 48, 48, 0)
	brandIcon := call(user, "LoadImageW", inst, 1, 1, 48, 48, 0)
	call(user, "SendMessageW", brand, 0x170, brandIcon, 0)
	label("WinRescue360  /  PC Help Center", 84, 15, 620, 38, titleFont)
	label("Repair. Optimize. Protect. Manage.", 84, 55, 620, 25, font)
	themeButton = ctrl("BUTTON", "Dark mode", 0x1000B, 750, 22, 140, 36, 25)
	label("TROUBLESHOOTING", 26, 87, 340, 22, smallFont)
	for i, n := range names {
		buttons = append(buttons, ctrl("BUTTON", n, 0x10000|0xB, 24, 112+i*59, 348, 52, i+1))
	}
	label("YOUR REPAIR WORKSPACE", 398, 87, 620, 22, smallFont)
	heading = label("How can we help?", 398, 116, 625, 32, boldFont)
	status = label("Ready. Choose an option to begin.", 398, 153, 620, 52, font)
	progress = ctrl("msctls_progress32", "", 0, 398, 208, 620, 12, 0)
	label("ACTIVITY && RESULTS", 398, 237, 620, 23, smallFont)
	detail = ctrl("EDIT", "Results and suggested next steps will appear here.", 0x00800000|0x00200000|0x0800|0x0004|0x0040, 398, 264, 620, 300, 0)
	ctrl("BUTTON", "Open report", 0x1000B, 398, 578, 150, 38, 21)
	ctrl("BUTTON", "Windows settings", 0x1000B, 558, 578, 170, 38, 22)
	ctrl("BUTTON", "System Protection", 0x1000B, 738, 578, 280, 38, 23)
	label("SAFE BY DESIGN  |  No automatic restart, firewall disabling or print job deletion.", 398, 635, 620, 48, smallFont)
	label("Created By Sanjeev Kumar", 24, 697, 348, 24, smallFont)
	ready = true
	layout()
	call(user, "SetTimer", win, 1, 100, 0)
	call(user, "ShowWindow", win, 3)
	call(user, "UpdateWindow", win)
	if len(os.Args) == 2 {
		var task int
		if _, e := fmt.Sscanf(os.Args[1], "--task=%d", &task); e == nil && task >= 1 && task <= 9 {
			start(task)
		}
	}
	var m message
	for {
		r := int32(call(user, "GetMessageW", uintptr(unsafe.Pointer(&m)), 0, 0, 0))
		if r <= 0 {
			break
		}
		if resultWindow != 0 && m.msg == 0x100 && m.w == 0x1B {
			call(user, "DestroyWindow", resultWindow)
			continue
		}
		if resultWindow == 0 && m.msg == 0x100 && m.w == 0x7A {
			toggleFullscreen()
			continue
		}
		if resultWindow == 0 && m.msg == 0x100 && m.w == 0x1B && fullscreen {
			toggleFullscreen()
			continue
		}
		call(user, "TranslateMessage", uintptr(unsafe.Pointer(&m)))
		call(user, "DispatchMessageW", uintptr(unsafe.Pointer(&m)))
	}
}

func makeFont(size, weight int) uintptr {
	return call(gdi, "CreateFontW", uintptr(-size), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, u("Segoe UI"))
}
