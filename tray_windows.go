//go:build windows

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var user32 = syscall.NewLazyDLL("user32.dll")
var shell32 = syscall.NewLazyDLL("shell32.dll")
var kernel32 = syscall.NewLazyDLL("kernel32.dll")
var gdi32 = syscall.NewLazyDLL("gdi32.dll")

func call(d *syscall.LazyDLL, n string, a ...uintptr) uintptr {
	r, _, _ := d.NewProc(n).Call(a...)
	return r
}
func u16(s string) uintptr { p, _ := syscall.UTF16PtrFromString(s); return uintptr(unsafe.Pointer(p)) }

type point struct{ X, Y int32 }
type rect struct{ L, T, R, B int32 }
type msgWin struct {
	H       uintptr
	Message uint32
	W, L    uintptr
	Time    uint32
	P       point
	Private uint32
}
type wc struct {
	Style                         uint32
	Proc                          uintptr
	Cls, Wnd                      int32
	Instance, Icon, Cursor, Brush uintptr
	Menu, Name                    *uint16
}
type nid struct {
	Size                uint32
	H                   uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, StateMask    uint32
	Info                [256]uint16
	Timeout             uint32
	Title               [64]uint16
	InfoFlags           uint32
	Guid                [16]byte
	Balloon             uintptr
}

var trayH, statusH, punchH, iconH, progressH, activeIcon, idleIcon uintptr
var heroH, detailH, titleH, pinH, openH, undoH uintptr
var widgetPinned bool
var counterIcon uintptr
var counterKey string
var widgetBG, widgetInk, widgetAccent, widgetMuted uintptr
var widgetBrush uintptr
var widgetFont, heroFont, titleFont uintptr
var widgetTheme string
var lastRefresh string
var appURL string
var trayData nid

const trayMessage = 0x8001

func utf16arr(dst []uint16, s string) {
	a, _ := syscall.UTF16FromString(s)
	for i := range dst {
		dst[i] = 0
	}
	copy(dst, a)
}
func textWin(h uintptr, s string) { call(user32, "SetWindowTextW", h, u16(s)) }
func ctrl(parent uintptr, class, title string, style uintptr, x, y, w, h, id int) uintptr {
	return call(user32, "CreateWindowExW", 0, u16(class), u16(title), style|0x50000000, uintptr(x), uintptr(y), uintptr(w), uintptr(h), parent, uintptr(id), 0, 0)
}
func activateExisting() bool {
	h := call(user32, "FindWindowW", u16("DochazkaTray"), 0)
	if h == 0 {
		return false
	}
	call(user32, "PostMessageW", h, 0x8002, 0, 0)
	return true
}
func wifiSSID() string {
	c := exec.Command("netsh", "wlan", "show", "interfaces")
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	b, e := c.Output()
	if e != nil {
		return "?"
	}
	re := regexp.MustCompile(`(?mi)^\s*SSID\s*:\s*([^\r\n]+)`)
	m := re.FindStringSubmatch(string(b))
	if len(m) < 2 {
		if regexp.MustCompile(`(?mi)^\s*(?:State|Stav)\s*:\s*(?:disconnected|odpojeno)`).Match(b) {
			return ""
		}
		return "?"
	}
	return strings.TrimSpace(m[1])
}

type interval struct {
	Start int
	End   *int
}
type dayWin struct {
	Status                string
	Intervals             []interval
	Lunch, Credit, Target, LunchTotal, ExtraBreak *int
}
type rulesWin struct {
	Periods []struct {Until string; Values *rulesWin}
	Work, Lunch, Threshold, Round       int
	Weekdays                            []int
	Daily                               []*int
	Holidays, Carry                     bool
	Start                               string
	Pin                                 json.RawMessage
	ArrivalOffset, DepartureOffset      *int
	HotArrival, HotDeparture, HotWidget string
	Theme, Profile                      string
	TrayMetric, WidgetSize, WidgetFields string
	WidgetOpacity int
}
type dataWin struct {
	Rules   rulesWin
	Records map[string]struct{ Day *dayWin }
}

var cachedFile os.FileInfo
var cachedWin dataWin
var cachedRevision uint64
var previousMinute string
func getState() dataWin {
    mu.Lock()
    defer mu.Unlock()
    info,err:=os.Stat(dataFile)
    if err!=nil { cachedFile=nil;return dataWin{} }
    if cachedFile!=nil&&cachedRevision==stateRevision&&info.ModTime().Equal(cachedFile.ModTime())&&info.Size()==cachedFile.Size(){return cachedWin}
    var d dataWin
    b,err:=os.ReadFile(dataFile)
    if err!=nil||json.Unmarshal(b,&d)!=nil{return dataWin{}}
    cachedWin=d;cachedFile=info;cachedRevision=stateRevision;previousMinute=""
    return d
}
func periodWin(s string,r rulesWin) rulesWin{
    for _,p:=range r.Periods{
        if s<p.Until&&p.Values!=nil{
            v:=*p.Values;v.Start=r.Start;return v
        }
    }
    return r
}
func minW(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func maxW(a, b int) int {
	if a > b {
		return a
	}
	return b
}
func easterWin(y int) time.Time {
	a, b, c := y%19, y/100, y%100
	d, e := b/4, b%4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i, k := c/4, c%4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	v := h + l - 7*m + 114
	return time.Date(y, time.Month(v/31), v%31+1, 0, 0, 0, 0, time.Local)
}
func holidayWin(d time.Time) bool {
	switch d.Format("01-02") {
	case "01-01", "05-01", "05-08", "07-05", "07-06", "09-28", "10-28", "11-17", "12-24", "12-25", "12-26":
		return true
	}
	e := easterWin(d.Year())
	return d.Format("2006-01-02") == e.AddDate(0, 0, -2).Format("2006-01-02") || d.Format("2006-01-02") == e.AddDate(0, 0, 1).Format("2006-01-02")
}
func calcWin(date time.Time, d *dayWin, r rulesWin, n int, cur bool) (fund, work, credit int, open bool) {
	s := date.Format("2006-01-02")
	r=periodWin(s,r)
	if d != nil && d.Target != nil {
		fund = *d.Target
	} else if s >= r.Start && !(r.Holidays && holidayWin(date)) {
		for _, w := range r.Weekdays {
			if w == int(date.Weekday()) {
				fund = r.Work
				if len(r.Daily) == 7 && r.Daily[w] != nil {
					fund = *r.Daily[w]
				}
				break
			}
		}
	}
	if d == nil {
		return
	}
	raw, gap, last := 0, 0, 0
	for i, x := range d.Intervals {
		end := x.Start
		if x.End != nil {
			end = *x.End
		} else if cur {
			end = maxW(n, x.Start)
			open = true
		}
		if i > 0 {
			gap += maxW(0, x.Start-last)
		}
		raw += maxW(0, end-x.Start)
		last = end
	}
	meal:=r.Lunch
	inGap := gap
	if d.LunchTotal!=nil { meal=*d.LunchTotal } else if d.Lunch != nil { inGap = minW(inGap, *d.Lunch) }
	inGap = minW(inGap, meal)
	deduct := 0
	if d.LunchTotal!=nil || raw > r.Threshold { deduct = minW(raw, maxW(0, meal-inGap)) }
	extra:=0
	if d.ExtraBreak!=nil { extra=minW(maxW(0,raw-deduct),maxW(0,*d.ExtraBreak)) }
	work = raw - deduct - extra
	if r.Round == 5 || r.Round == 10 || r.Round == 15 {
		work = (work + r.Round/2) / r.Round * r.Round
	}
	if d.Credit != nil {
		credit = *d.Credit
	} else {
		switch d.Status {
		case "vacation", "sick", "comp", "doctor", "trip", "training", "home":
			credit = maxW(0, fund-work)
		}
	}
	return
}
func hmWin(n int) string {
	if n < 0 {
		n = -n
	}
	return fmt.Sprintf("%02d:%02d", n/60, n%60)
}
func signWin(n int) string {
	p := ""
	if n < 0 {
		p = "−"
	} else if n > 0 {
		p = "+"
	}
	return p + hmWin(n)
}
func compactRemaining(n int) string {
	if n < 0 {
		n = 0
	}
	if n >= 60 {
		return fmt.Sprintf("%dh", n/60)
	}
	return fmt.Sprintf("%dm", n)
}
func updateCounter(n int, active bool) uintptr {
	if !active {
		return idleIcon
	}
	k := compactRemaining(n)
	if k == counterKey && counterIcon != 0 {
		return counterIcon
	}
	// resource atlas contains 0m..59m, then 1h..24h, each icon a raw 32x32 DIB.
	data, e := assets.ReadFile("tray-atlas.bin")
	if e != nil {
		return activeIcon
	}
	i := n
	if i < 0 {
		i = 0
	}
	if i >= 60 {
		i = 59 + minW(24, i/60)
	}
	const sz = 4264
	off := i * sz
	if off+sz > len(data) {
		return activeIcon
	}
	img := data[off : off+sz]
	h := call(user32, "CreateIconFromResourceEx", uintptr(unsafe.Pointer(&img[0])), uintptr(len(img)), 1, 0x00030000, 32, 32, 0)
	runtime.KeepAlive(img)
	if h == 0 {
		return activeIcon
	}
	old := counterIcon
	counterIcon = h
	counterKey = k
	if old != 0 {
		call(user32, "DestroyIcon", old)
	}
	return h
}
func rgb(r, g, b uintptr) uintptr { return r | (g << 8) | (b << 16) }
func themeWidget(r rulesWin) {
	dark := r.Theme == "dark" || r.Profile == "work"
	if r.Theme == "system" || r.Theme == "" {
		if r.Profile != "work" {
			dark = false
			var h syscall.Handle
			path, _ := syscall.UTF16PtrFromString(`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`)
			if syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, path, 0, syscall.KEY_QUERY_VALUE, &h) == nil {
				var typ, n, v uint32
				n = 4
				name, _ := syscall.UTF16PtrFromString("AppsUseLightTheme")
				if syscall.RegQueryValueEx(h, name, nil, &typ, (*byte)(unsafe.Pointer(&v)), &n) == nil {
					dark = v == 0
				}
				syscall.RegCloseKey(h)
			}
		}
	}
	mode := "light"
	if dark {
		mode = "dark"
	}
	if widgetTheme == mode {
		return
	}
	widgetTheme = mode
	if dark {
		widgetBG = rgb(34, 40, 50)
		widgetInk = rgb(215, 220, 229)
		widgetAccent = rgb(145, 179, 232)
		widgetMuted = rgb(169, 179, 194)
	} else {
		widgetBG = rgb(246, 248, 251)
		widgetInk = rgb(41, 51, 64)
		widgetAccent = rgb(0, 61, 165)
		widgetMuted = rgb(86, 100, 119)
	}
	old := widgetBrush
	widgetBrush = call(gdi32, "CreateSolidBrush", widgetBG)
	if old != 0 {
		call(gdi32, "DeleteObject", old)
	}
	call(user32, "InvalidateRect", trayH, 0, 1)
}
func setWidgetText(h uintptr, s string) {
	if h != 0 {
		textWin(h, s)
	}
}
func updateWindow(f, w, c, prior int, o bool, finish, zero string, r rulesWin) {
	status := "Mimo práci"
	label := "Příchod"
	if o {
		status = "V práci"
		label = "Odchod"
	}
	remaining := maxW(0, f-w-c)
	if o && remaining == 0 {
		status = "Fond splněn"
	}
	setWidgetText(titleH, "Docházka  ·  "+status)
	setWidgetText(heroH, hmWin(remaining))
	setWidgetText(statusH, "ZBÝVÁ DO DENNÍHO FONDU")
	fields:=r.WidgetFields
	if fields=="" { fields="work,finish,zero,month" }
	var lines []string
	for _,field:=range strings.Split(fields,",") {
		switch strings.TrimSpace(field) {case "work":lines=append(lines,"Odpracováno     "+hmWin(w));case "finish":lines=append(lines,"Odchod dnes      "+finish);case "zero":lines=append(lines,"Nulové saldo      "+zero);case "month":lines=append(lines,"Saldo měsíce     "+signWin(prior+w+c-f))}
	}
	setWidgetText(detailH,strings.Join(lines,"\r\n"))
	setWidgetText(punchH, label)
	setWidgetText(pinH, map[bool]string{true: "Uvolnit", false: "Připnout"}[widgetPinned])
}
func refreshTray() {
    d := getState()
    key:=time.Now().Format("200601021504")
    if key==previousMinute{return}
    previousMinute=key
	themeWidget(d.Rules)
	layoutWidget22(d.Rules)
	if d.Rules.Work == 0 {
		setWidgetText(titleH, "Docházka · bez dat")
		setWidgetText(heroH, "—")
		setWidgetText(statusH, "Otevři aplikaci a nastav pravidla.")
		setWidgetText(detailH, "")
		return
	}
	if len(d.Rules.Pin) > 0 && string(d.Rules.Pin) != "null" {
		setWidgetText(titleH, "Docházka · uzamčeno")
		setWidgetText(heroH, "—")
		setWidgetText(statusH, "Otevři aplikaci a zadej PIN.")
		setWidgetText(detailH, "")
		textWin(punchH, "Otevřít")
		call(user32, "SendMessageW", progressH, 0x402, 0, 0)
		utf16arr(trayData.Tip[:], "Docházka · uzamčeno")
		trayData.Icon = iconH
		trayData.Flags = 6
		call(shell32, "Shell_NotifyIconW", 1, uintptr(unsafe.Pointer(&trayData)))
		return
	}
	now := time.Now()
	s := now.Format("2006-01-02")
	n := now.Hour()*60 + now.Minute()
	day := d.Records[s].Day
	f, w, c, o := calcWin(now, day, d.Rules, n, true)
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
	if d.Rules.Carry {
		if t, e := time.ParseInLocation("2006-01-02", d.Rules.Start, time.Local); e == nil {
			start = t
		}
	}
	prior := 0
	for i := start; i.Format("2006-01-02") < s; i = i.AddDate(0, 0, 1) {
		a, b, c, _ := calcWin(i, d.Records[i.Format("2006-01-02")].Day, d.Rules, 0, false)
		prior += b + c - a
	}
	finish, zero := "—", "—"
	if o {
		for t := n; t <= 1440; t++ {
			_, a, b, _ := calcWin(now, day, d.Rules, t, true)
			if finish == "—" && a+b >= f {
				finish = hmWin(t)
			}
			if zero == "—" && a+b >= maxW(0, f-prior) {
				zero = hmWin(t)
			}
			if finish != "—" && zero != "—" {
				break
			}
		}
	}
	percentage := 0
	if f > 0 {
		percentage = minW(100, (w+c)*100/f)
	}
	call(user32, "SendMessageW", progressH, 0x402, uintptr(percentage), 0)
	updateWindow(f, w, c, prior, o, finish, zero,d.Rules)
	if !o&&openDateWin(d,s)!=""{setWidgetText(punchH,"Odchod");setWidgetText(titleH,"Docházka · otevřená směna")}
	status := "Mimo práci"
	if o {
		status = "V práci"
	}
	remaining := maxW(0, f-w-c)
	utf16arr(trayData.Tip[:], "Docházka · "+status+" · Zbývá "+hmWin(remaining)+" · Odchod "+finish)
	trayData.Flags = 6
	metric:=remaining
	switch d.Rules.TrayMetric { case "worked":metric=w;case "zero":metric=maxW(0,f-prior-w-c) }
	trayData.Icon = updateCounter(metric, o)
	if trayData.Icon == 0 {
		trayData.Icon = iconH
	}
	call(shell32, "Shell_NotifyIconW", 1, uintptr(unsafe.Pointer(&trayData)))
}
func showTray() {
	refreshTray()
	if widgetPinned {
		call(user32, "ShowWindow", trayH, 5)
		call(user32, "SetForegroundWindow", trayH)
		return
	}
	var r rect
	call(user32, "SystemParametersInfoW", 48, 0, uintptr(unsafe.Pointer(&r)), 0)
	var bounds rect
    call(user32,"GetWindowRect",trayH,uintptr(unsafe.Pointer(&bounds)))
    call(user32, "SetWindowPos", trayH, 0, uintptr(r.R-20-(bounds.R-bounds.L)), uintptr(r.B-20-(bounds.B-bounds.T)), 0, 0, 0x0041)
	call(user32, "ShowWindow", trayH, 5)
	call(user32, "SetForegroundWindow", trayH)
}
func showDesktopWidget() {
	refreshTray()
	widgetPinned = true
	call(user32, "SetWindowPos", trayH, ^uintptr(0), 0, 0, 0, 0, 0x0001|0x0002|0x0040)
	call(user32, "ShowWindow", trayH, 5)
	call(user32, "SetForegroundWindow", trayH)
	setWidgetText(pinH, "Uvolnit")
}
func openDateWin(d dataWin,s string)string{
    latest:=""
    for k,item:=range d.Records{
        if k>s||k<=latest||item.Day==nil{continue}
        a:=item.Day.Intervals
        if len(a)>0&&a[len(a)-1].End==nil{latest=k}
    }
    return latest
}
func trayPunch() {
	d := getState()
	if len(d.Rules.Pin) > 0 && string(d.Rules.Pin) != "null" {
		launch(appURL)
		return
	}
	s := time.Now().Format("2006-01-02")
	action := "arrival"
	if openDateWin(d,s)!="" {
		action = "departure"
	}
	queueCommand(action, appURL)
}
func autostart() {
	exe, _ := os.Executable()
	c := exec.Command("reg", "query", `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "/v", "Dochazka")
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if c.Run() == nil {
		c = exec.Command("reg", "delete", `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "/v", "Dochazka", "/f")
	} else {
		c = exec.Command("reg", "add", `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "/v", "Dochazka", "/t", "REG_SZ", "/d", `"`+exe+`"`, "/f")
	}
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if e := c.Run(); e != nil {
		fatal("Automatické spuštění nelze změnit.")
	} else {
		call(user32, "MessageBoxW", trayH, u16("Nastavení automatického spouštění bylo přepnuto."), u16("Docházka"), 0x40)
	}
}
func menuTray() {
	m := call(user32, "CreatePopupMenu")
	for _, a := range []struct {
		id    uintptr
		label string
	}{{1, "Otevřít docházku"}, {2, "Přehled u hodin"}, {6, "Widget na ploše"}, {3, "Příchod / odchod"}, {5, "Přepnout automatické spuštění"}, {4, "Ukončit"}} {
		call(user32, "AppendMenuW", m, 0, a.id, u16(a.label))
	}
	var p point
	call(user32, "GetCursorPos", uintptr(unsafe.Pointer(&p)))
	call(user32, "SetForegroundWindow", trayH)
	id := call(user32, "TrackPopupMenu", m, 0x102, uintptr(p.X), uintptr(p.Y), 0, trayH, 0)
	call(user32, "DestroyMenu", m)
	handleCommand(id)
}
func handleCommand(id uintptr) {
	switch id {
	case 1:
		launch(appURL)
	case 2:
		showTray()
	case 3:
		trayPunch()
	case 4:
		commandMu.Lock()
		fresh := time.Since(lastPoll) < 5*time.Second
		commandMu.Unlock()
		if fresh {
			queueCommand("quit", appURL)
		} else {
			call(user32, "DestroyWindow", trayH)
		}
	case 5:
		autostart()
	case 6:
		showDesktopWidget()
	case 7:
		if widgetPinned {
			widgetPinned = false
			previousMinute=""
			call(user32, "SetWindowPos", trayH, ^uintptr(1), 0, 0, 0, 0, 0x0001|0x0002)
			setWidgetText(pinH, "Připnout")
		} else {
			showDesktopWidget()
		}
	case 8:
		queueCommand("undo", appURL)
	}
}
func wndProc(h uintptr, m uint32, w, l uintptr) uintptr {
	switch m {
	case 0x8003:
		showDesktopWidget()
		return 0
	case 0x8002:
		showTray()
		return 0
	case trayMessage:
		if uint32(l) == 0x202 || uint32(l) == 0x203 {
			showTray()
		} else if uint32(l) == 0x205 {
			menuTray()
		}
		return 0
	case 0x0138: // WM_CTLCOLORSTATIC
		if widgetBrush != 0 {
			ink := widgetInk
			if l == heroH {
				ink = widgetAccent
			} else if l == statusH {
				ink = widgetMuted
			}
			call(gdi32, "SetTextColor", w, ink)
			call(gdi32, "SetBkColor", w, widgetBG)
			return widgetBrush
		}
	case 0x0014: // WM_ERASEBKGND
		if widgetBrush != 0 {
			var r rect
			call(user32, "GetClientRect", h, uintptr(unsafe.Pointer(&r)))
			call(user32, "FillRect", w, uintptr(unsafe.Pointer(&r)), widgetBrush)
			return 1
		}
	case 0x0111:
		handleCommand(w & 0xffff)
		return 0
	case 0x0113:
		refreshTray()
		return 0
	case 0x0312:
		if w == 1 {
			queueCommand("arrival", appURL)
		} else if w == 2 {
			queueCommand("departure", appURL)
		} else if w == 3 {
			showDesktopWidget()
		}
		return 0
	case 0x0232: // WM_EXITSIZEMOVE
		saveWidgetPosition22()
		return 0
	case 0x0010:
		saveWidgetPosition22()
		widgetPinned = false
		call(user32, "SetWindowPos", h, ^uintptr(1), 0, 0, 0, 0, 3)
		call(user32, "ShowWindow", h, 0)
		return 0
	case 0x0002:
		call(shell32, "Shell_NotifyIconW", 2, uintptr(unsafe.Pointer(&trayData)))
		call(user32, "PostQuitMessage", 0)
		return 0
	}
	return call(user32, "DefWindowProcW", h, uintptr(m), w, l)
}
func hotkey(id int, s string) {
	if s == "" {
		return
	}
	parts := strings.Split(strings.ToUpper(s), "+")
	var mod uintptr = 0x4000
	for _, p := range parts[:len(parts)-1] {
		switch p {
		case "ALT":
			mod |= 1
		case "CTRL":
			mod |= 2
		case "SHIFT":
			mod |= 4
		case "WIN":
			mod |= 8
		}
	}
	k := parts[len(parts)-1]
	var v uintptr
	if len(k) == 1 {
		v = uintptr(k[0])
	} else if strings.HasPrefix(k, "F") {
		n, _ := strconv.Atoi(k[1:])
		if n >= 1 && n <= 12 {
			v = uintptr(111 + n)
		}
	}
	if v != 0 {
		if call(user32, "RegisterHotKey", trayH, uintptr(id), mod|0x4000, v)==0{fatal("Zkratku "+s+" nelze registrovat. Zkontrolujte obsazení a Nastavení.")}
	}
}
func desktop(u string) {
	runtime.LockOSThread()
	appURL = u
	inst := call(kernel32, "GetModuleHandleW", 0)
	exe, _ := os.Executable()
	iconH = call(user32, "LoadImageW", 0, u16(filepath.Join(filepath.Dir(exe), "logo.ico")), 1, 32, 32, 0x10)
	if iconH == 0 {
		iconH = call(user32, "LoadIconW", inst, 1)
		if iconH == 0 {
			iconH = call(user32, "LoadIconW", 0, 32512)
		}
	}
	activeIcon = call(user32, "LoadImageW", 0, u16(filepath.Join(filepath.Dir(exe), "ikona-prace.ico")), 1, 32, 32, 0x10)
	idleIcon = call(user32, "LoadImageW", 0, u16(filepath.Join(filepath.Dir(exe), "ikona-volno.ico")), 1, 32, 32, 0x10)
	cc := struct{ Size, Flags uint32 }{8, 0x20}
	call(syscall.NewLazyDLL("comctl32.dll"), "InitCommonControlsEx", uintptr(unsafe.Pointer(&cc)))
	class, _ := syscall.UTF16PtrFromString("DochazkaTray")
	w := wc{Proc: syscall.NewCallback(wndProc), Instance: inst, Icon: iconH, Cursor: call(user32, "LoadCursorW", 0, 32512), Brush: 6, Name: class}
	call(user32, "RegisterClassW", uintptr(unsafe.Pointer(&w)))
	trayH = call(user32, "CreateWindowExW", 0x00040000|0x00080000, uintptr(unsafe.Pointer(class)), u16("Docházka"), 0x00CA0000, 0, 0, 364, 356, 0, 0, inst, 0)
	if trayH == 0 {
		return
	}
	titleH = ctrl(trayH, "STATIC", "Docházka", 0, 18, 12, 322, 26, 0)
	statusH = ctrl(trayH, "STATIC", "ZBÝVÁ DO DENNÍHO FONDU", 0, 18, 42, 322, 20, 0)
	heroH = ctrl(trayH, "STATIC", "—", 0, 18, 62, 322, 53, 0)
	progressH = ctrl(trayH, "msctls_progress32", "", 0, 18, 122, 312, 8, 0)
	detailH = ctrl(trayH, "STATIC", "", 0, 18, 143, 322, 86, 0)
	punchH = ctrl(trayH, "BUTTON", "Příchod", 0, 18, 237, 100, 32, 3)
	openH = ctrl(trayH, "BUTTON", "Otevřít", 0, 124, 237, 100, 32, 1)
	pinH = ctrl(trayH, "BUTTON", "Připnout", 0, 230, 237, 100, 32, 7)
	undoH = ctrl(trayH, "BUTTON", "Vrátit poslední akci", 0, 18, 274, 312, 25, 8)
	makeFont := func(size int, weight uintptr) uintptr {
		return call(gdi32, "CreateFontW", uintptr(-size), 0, 0, 0, weight, 0, 0, 0, 1, 0, 0, 5, 0, u16("Segoe UI"))
	}
	widgetFont = makeFont(15, 400)
	heroFont = makeFont(45, 600)
	titleFont = makeFont(19, 600)
	for _, h := range []uintptr{statusH, detailH, punchH, openH, pinH, undoH} {
		call(user32, "SendMessageW", h, 0x30, widgetFont, 1)
	}
	call(user32, "SendMessageW", heroH, 0x30, heroFont, 1)
	call(user32, "SendMessageW", titleH, 0x30, titleFont, 1)
	themeWidget(getState().Rules)
	layoutWidget22(getState().Rules)
	restoreWidgetPosition22()

	trayData = nid{H: trayH, ID: 1, Flags: 7, Callback: trayMessage, Icon: iconH}
	trayData.Size = uint32(unsafe.Sizeof(trayData))
	utf16arr(trayData.Tip[:], "Docházka")
	call(shell32, "Shell_NotifyIconW", 0, uintptr(unsafe.Pointer(&trayData)))
	call(user32, "SetTimer", trayH, 1, 1000, 0)
	d := getState()
	a, b, c := d.Rules.HotArrival, d.Rules.HotDeparture, d.Rules.HotWidget
	if d.Rules.Work == 0 {
		a, b, c = "Ctrl+Alt+F9", "Ctrl+Alt+F10", "Ctrl+Alt+F11"
	}
	hotkey(1, a)
	hotkey(2, b)
	hotkey(3, c)
	var m msgWin
	for {
		r := call(user32, "GetMessageW", uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		call(user32, "TranslateMessage", uintptr(unsafe.Pointer(&m)))
		call(user32, "DispatchMessageW", uintptr(unsafe.Pointer(&m)))
	}
	exitApp()
}

func openNativeWidget() {
	if trayH != 0 {
		call(user32, "PostMessageW", trayH, 0x8003, 0, 0)
	}
}

var widgetLayout22 string
func layoutWidget22(r rulesWin){
 size:=r.WidgetSize
 if size!="compact"&&size!="large"{size="normal"}
 opacity:=r.WidgetOpacity;if opacity<50||opacity>100{opacity=100}
 sig:=fmt.Sprintf("%s/%d",size,opacity);if sig==widgetLayout22{return};widgetLayout22=sig
 call(user32,"SetLayeredWindowAttributes",trayH,0,uintptr(opacity*255/100),2)
 width,height:=364,356
 detailY,detailHeight,buttonY,undoY:=143,86,237,274
 switch size{case "compact":width,height=364,306;detailY,detailHeight,buttonY,undoY=112,64,181,218
 case "large":width,height=444,385;detailY,detailHeight,buttonY,undoY=147,112,267,304}
 call(user32,"SetWindowPos",trayH,0,0,0,uintptr(width),uintptr(height),0x0002|0x0004|0x0010)
 inner:=width-52
 move:=func(h uintptr,x,y,w,z int){call(user32,"MoveWindow",h,uintptr(x),uintptr(y),uintptr(w),uintptr(z),1)}
 move(titleH,18,12,inner,26);move(statusH,18,42,inner,20);heroY,heroHeight,barY:=62,53,122;if size=="compact"{heroHeight,barY=43,103}
 move(heroH,18,heroY,inner,heroHeight);move(progressH,18,barY,inner,8);move(detailH,18,detailY,inner,detailHeight)
 bw:=(inner-12)/3;move(punchH,18,buttonY,bw,32);move(openH,18+bw+6,buttonY,bw,32);move(pinH,18+2*(bw+6),buttonY,bw,32);move(undoH,18,undoY,inner,25)
}
func saveWidgetPosition22(){if trayH==0{return};var r rect;if call(user32,"GetWindowRect",trayH,uintptr(unsafe.Pointer(&r)))==0{return};b,_:=json.Marshal([]int32{r.L,r.T});_ = atomic(filepath.Join(filepath.Dir(dataFile),"dochazka-widget-position.json"),b)}
func restoreWidgetPosition22(){b,e:=os.ReadFile(filepath.Join(filepath.Dir(dataFile),"dochazka-widget-position.json"));if e!=nil{return};var p []int32;if json.Unmarshal(b,&p)!=nil||len(p)!=2{return};q:=point{X:p[0]+30,Y:p[1]+20};packed:=uintptr(uint64(uint32(q.X))|uint64(uint32(q.Y))<<32);if call(user32,"MonitorFromPoint",packed,0)==0{return};call(user32,"SetWindowPos",trayH,0,uintptr(int64(p[0])),uintptr(int64(p[1])),0,0,0x0001|0x0004|0x0010)}
