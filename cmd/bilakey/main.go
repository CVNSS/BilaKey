//go:build windows
// +build windows

package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"unicode"
	"unicode/utf16"
	"unsafe"
)

const (
	WH_KEYBOARD_LL    = 13
	HC_ACTION         = 0
	WM_KEYDOWN        = 0x0100
	WM_KEYUP          = 0x0101
	WM_SYSKEYDOWN     = 0x0104
	WM_CREATE         = 0x0001
	WM_DESTROY        = 0x0002
	WM_CLOSE          = 0x0010
	WM_ERASEBKGND     = 0x0014
	WM_CTLCOLORBTN    = 0x0135
	WM_CTLCOLORSTATIC = 0x0138
	WM_COMMAND        = 0x0111
	WM_SETFONT        = 0x0030
	WM_SETICON        = 0x0080
	WM_USER           = 0x0400
	WM_TRAY           = WM_USER + 41
	WM_WAKE           = WM_USER + 70
	WM_RBUTTONUP      = 0x0205
	WM_LBUTTONUP      = 0x0202

	VK_BACK    = 0x08
	VK_TAB     = 0x09
	VK_RETURN  = 0x0D
	VK_SHIFT   = 0x10
	VK_CONTROL = 0x11
	VK_MENU    = 0x12
	VK_CAPITAL = 0x14
	VK_ESCAPE  = 0x1B
	VK_SPACE   = 0x20
	VK_LWIN    = 0x5B
	VK_RWIN    = 0x5C

	LLKHF_INJECTED = 0x10

	INPUT_KEYBOARD    = 1
	KEYEVENTF_KEYUP   = 0x0002
	KEYEVENTF_UNICODE = 0x0004

	NIM_ADD         = 0x00000000
	NIM_MODIFY      = 0x00000001
	NIM_DELETE      = 0x00000002
	NIF_MESSAGE     = 0x00000001
	NIF_ICON        = 0x00000002
	NIF_TIP         = 0x00000004
	IMAGE_ICON      = 1
	LR_LOADFROMFILE = 0x00000010
	LR_DEFAULTSIZE  = 0x00000040
	IDI_APPLICATION = 32512
	ICON_SMALL      = 0
	ICON_BIG        = 1

	MF_STRING       = 0x00000000
	MF_SEPARATOR    = 0x00000800
	MF_CHECKED      = 0x00000008
	TPM_RIGHTBUTTON = 0x0002

	WS_OVERLAPPED       = 0x00000000
	WS_CAPTION          = 0x00C00000
	WS_SYSMENU          = 0x00080000
	WS_MINIMIZEBOX      = 0x00020000
	WS_VISIBLE          = 0x10000000
	WS_CHILD            = 0x40000000
	WS_BORDER           = 0x00800000
	WS_TABSTOP          = 0x00010000
	WS_GROUP            = 0x00020000
	WS_OVERLAPPEDWINDOW = 0x00CF0000
	WS_EX_DLGMODALFRAME = 0x00000001

	BS_PUSHBUTTON      = 0x00000000
	BS_DEFPUSHBUTTON   = 0x00000001
	BS_AUTORADIOBUTTON = 0x00000009
	BS_GROUPBOX        = 0x00000007
	SS_LEFT            = 0x00000000
	SS_CENTER          = 0x00000001
	SS_ICON            = 0x00000003
	SS_NOTIFY          = 0x00000100
	CBS_DROPDOWNLIST   = 0x00000003
	CBS_HASSTRINGS     = 0x00000200
	CBN_SELCHANGE      = 1
	CB_ADDSTRING       = 0x0143
	CB_SETCURSEL       = 0x014E
	CB_GETCURSEL       = 0x0147
	BM_SETCHECK        = 0x00F1
	BST_CHECKED        = 1
	DEFAULT_GUI_FONT   = 17
	SW_HIDE            = 0
	SW_SHOW            = 5
	SW_SHOWNORMAL      = 1
	SW_RESTORE         = 9

	MB_OK                = 0x00000000
	MB_ICONINFORMATION   = 0x00000040
	ERROR_ALREADY_EXISTS = 183
	TRANSPARENT          = 1

	IDM_OFF   = 1001
	IDM_TELEX = 1002
	IDM_VNI   = 1003
	IDM_CVNSS = 1004
	IDM_PANEL = 1005
	IDM_EXIT  = 1099

	IDC_CHARSET  = 2001
	IDC_INPUT    = 2002
	IDC_RAD_CTRL = 2003
	IDC_RAD_ALT  = 2004
	IDC_CLOSE    = 2005
	IDC_EXIT     = 2006
	IDC_EXTEND   = 2007
	IDC_HELP     = 2008
	IDC_ABOUT    = 2009
	IDC_DEFAULT  = 2010
	IDC_STATUS   = 2011
)

const (
	ModeOff int32 = iota
	ModeTelex
	ModeVNI
	ModeCVNSS
)
const (
	HotCtrlShift int32 = iota
	HotAltZ
)

type POINT struct{ X, Y int32 }
type MSG struct {
	HWnd           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Pt             POINT
}
type KBDLLHOOKSTRUCT struct {
	VkCode, ScanCode, Flags, Time uint32
	DwExtraInfo                   uintptr
}
type KEYBDINPUT struct {
	WVk, WScan    uint16
	DwFlags, Time uint32
	DwExtraInfo   uintptr
}
type INPUT struct {
	Type uint32
	_    uint32
	Ki   KEYBDINPUT
	_pad [8]byte
}
type WNDCLASSEX struct {
	CbSize                                   uint32
	Style                                    uint32
	LpfnWndProc                              uintptr
	CbClsExtra, CbWndExtra                   int32
	HInstance, HIcon, HCursor, HbrBackground uintptr
	LpszMenuName, LpszClassName              *uint16
	HIconSm                                  uintptr
}
type NOTIFYICONDATAW struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         [16]byte
	HBalloonIcon     uintptr
}

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")

	pSetWindowsHookEx    = user32.NewProc("SetWindowsHookExW")
	pCallNextHookEx      = user32.NewProc("CallNextHookEx")
	pUnhookWindowsHookEx = user32.NewProc("UnhookWindowsHookEx")
	pGetMessage          = user32.NewProc("GetMessageW")
	pTranslateMessage    = user32.NewProc("TranslateMessage")
	pDispatchMessage     = user32.NewProc("DispatchMessageW")
	pSendInput           = user32.NewProc("SendInput")
	pGetAsyncKeyState    = user32.NewProc("GetAsyncKeyState")
	pGetKeyState         = user32.NewProc("GetKeyState")
	pRegisterClassEx     = user32.NewProc("RegisterClassExW")
	pCreateWindowEx      = user32.NewProc("CreateWindowExW")
	pDefWindowProc       = user32.NewProc("DefWindowProcW")
	pPostQuitMessage     = user32.NewProc("PostQuitMessage")
	pPostMessage         = user32.NewProc("PostMessageW")
	pLoadImage           = user32.NewProc("LoadImageW")
	pSetProcessDPIAware  = user32.NewProc("SetProcessDPIAware")
	pLoadIcon            = user32.NewProc("LoadIconW")
	pCreatePopupMenu     = user32.NewProc("CreatePopupMenu")
	pAppendMenu          = user32.NewProc("AppendMenuW")
	pTrackPopupMenu      = user32.NewProc("TrackPopupMenu")
	pDestroyMenu         = user32.NewProc("DestroyMenu")
	pSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	pGetCursorPos        = user32.NewProc("GetCursorPos")
	pFindWindow          = user32.NewProc("FindWindowW")
	pIsWindowVisible     = user32.NewProc("IsWindowVisible")
	pDestroyWindow       = user32.NewProc("DestroyWindow")
	pDestroyIcon         = user32.NewProc("DestroyIcon")
	pShowWindow          = user32.NewProc("ShowWindow")
	pUpdateWindow        = user32.NewProc("UpdateWindow")
	pSendMessage         = user32.NewProc("SendMessageW")
	pMessageBox          = user32.NewProc("MessageBoxW")
	pSetWindowText       = user32.NewProc("SetWindowTextW")
	pGetModuleHandle     = kernel32.NewProc("GetModuleHandleW")
	pCreateMutex         = kernel32.NewProc("CreateMutexW")
	pGetLastError        = kernel32.NewProc("GetLastError")
	pCloseHandle         = kernel32.NewProc("CloseHandle")
	pGetTempPath         = kernel32.NewProc("GetTempPathW")
	pGetStockObject      = gdi32.NewProc("GetStockObject")
	pCreateSolidBrush    = gdi32.NewProc("CreateSolidBrush")
	pDeleteObject        = gdi32.NewProc("DeleteObject")
	pSetTextColor        = gdi32.NewProc("SetTextColor")
	pSetBkColor          = gdi32.NewProc("SetBkColor")
	pSetBkMode           = gdi32.NewProc("SetBkMode")
	pShellNotifyIcon     = shell32.NewProc("Shell_NotifyIconW")

	hwndTray     uintptr
	hwndPanel    uintptr
	appMutex     uintptr
	hicon        uintptr
	hfont        uintptr
	comboCharset uintptr
	comboInput   uintptr
	radioCtrl    uintptr
	radioAlt     uintptr
	statusText   uintptr
	hook         uintptr
	blueBrush    uintptr
	tagBrush     uintptr
	fieldBrush   uintptr
	whiteBrush   uintptr
	helpTag      uintptr
	aboutTag     uintptr
	sourceTag    uintptr
	closeTag     uintptr
	exitTag      uintptr
	extendTag    uintptr
	mode         int32 = ModeCVNSS
	lastMode     int32 = ModeCVNSS
	hotkeyMode   int32 = HotCtrlShift
	hotkeyLatch  int32
	rawBuffer    string
	lastOut      string
)

func main() {
	runtime.LockOSThread()
	pSetProcessDPIAware.Call()
	if !enforceSingleInstance() {
		return
	}
	defer releaseSingleInstance()
	// Single-file build: BilaCore is compiled into BilaKey.exe. No external DLL is required.
	initTrayWindow()
	addTrayIcon()
	installHook()
	messageLoop()
	shutdownCleanly()
}

func loadCoreDLL() {
	// Legacy no-op: core is embedded in BilaKey.exe for single-file portable build.
}

func enforceSingleInstance() bool {
	name, _ := syscall.UTF16PtrFromString("Global\\BilaKey_Professional_Single_Instance")
	h, _, _ := pCreateMutex.Call(0, 1, uintptr(unsafe.Pointer(name)))
	appMutex = h
	errCode, _, _ := pGetLastError.Call()
	if h != 0 && errCode == ERROR_ALREADY_EXISTS {
		cls, _ := syscall.UTF16PtrFromString("BilaKeyCVNSS40TrayWindowClass")
		w, _, _ := pFindWindow.Call(uintptr(unsafe.Pointer(cls)), 0)
		if w != 0 {
			pPostMessage.Call(w, WM_WAKE, 0, 0)
		}
		return false
	}
	return true
}

func releaseSingleInstance() {
	if appMutex != 0 {
		pCloseHandle.Call(appMutex)
		appMutex = 0
	}
}

func shutdownCleanly() {
	if hook != 0 {
		pUnhookWindowsHookEx.Call(hook)
		hook = 0
	}
	delTrayIcon()
	cleanupGDI()
}

func initTrayWindow() {
	hinst, _, _ := pGetModuleHandle.Call(0)
	cls, _ := syscall.UTF16PtrFromString("BilaKeyCVNSS40TrayWindowClass")
	wc := WNDCLASSEX{CbSize: uint32(unsafe.Sizeof(WNDCLASSEX{})), HInstance: hinst, LpfnWndProc: syscall.NewCallback(trayWndProc), LpszClassName: cls}
	pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	title, _ := syscall.UTF16PtrFromString("BilaKey")
	r, _, _ := pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(title)), 0, 0, 0, 0, 0, 0, 0, hinst, 0)
	hwndTray = r
}

func messageLoop() {
	var msg MSG
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func trayWndProc(h uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case WM_TRAY:
		switch uint32(lParam) {
		case WM_LBUTTONUP:
			togglePanel()
			return 0
		case WM_RBUTTONUP:
			showMenu(h)
			return 0
		}
	case WM_WAKE:
		showPanel()
		return 0
	case WM_COMMAND:
		switch uint32(wParam) & 0xffff {
		case IDM_OFF:
			setMode(ModeOff)
		case IDM_CVNSS:
			setMode(ModeCVNSS)
		case IDM_PANEL:
			togglePanel()
		case IDM_EXIT:
			pDestroyWindow.Call(h)
		}
		return 0
	case WM_DESTROY:
		if hwndPanel != 0 {
			pDestroyWindow.Call(hwndPanel)
			hwndPanel = 0
		}
		pPostQuitMessage.Call(0)
		return 0
	}
	ret, _, _ := pDefWindowProc.Call(h, uintptr(msg), wParam, lParam)
	return ret
}

func panelWndProc(h uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case WM_CREATE:
		createPanelControls(h)
		return 0
	case WM_CTLCOLORSTATIC, WM_CTLCOLORBTN:
		ensureBrushes()
		if lParam == helpTag || lParam == aboutTag || lParam == sourceTag || lParam == closeTag || lParam == exitTag || lParam == extendTag || lParam == statusText {
			pSetTextColor.Call(wParam, accentBlue)
			pSetBkColor.Call(wParam, whiteColor)
			return whiteBrush
		}
		if lParam == comboCharset || lParam == comboInput {
			pSetTextColor.Call(wParam, accentBlue)
			pSetBkColor.Call(wParam, whiteColor)
			return whiteBrush
		}
		pSetTextColor.Call(wParam, 0x00FFFFFF)
		pSetBkColor.Call(wParam, panelBlue)
		pSetBkMode.Call(wParam, TRANSPARENT)
		return blueBrush
	case WM_COMMAND:
		id := uint32(wParam) & 0xffff
		code := (uint32(wParam) >> 16) & 0xffff
		switch id {
		case IDC_INPUT:
			if code == CBN_SELCHANGE {
				applyComboMode()
			}
		case IDC_RAD_CTRL:
			atomic.StoreInt32(&hotkeyMode, HotCtrlShift)
			updatePanelState()
		case IDC_RAD_ALT:
			atomic.StoreInt32(&hotkeyMode, HotAltZ)
			updatePanelState()
		case IDC_CLOSE:
			pShowWindow.Call(h, SW_HIDE)
		case IDC_EXIT:
			pDestroyWindow.Call(hwndTray)
		case IDC_DEFAULT:
			info("Nguồn", "BilaKey được phát triển theo hướng Unicode-only, kế thừa tinh thần gọn nhẹ của các bộ gõ tiếng Việt mã nguồn mở và tối ưu riêng cho kiểu gõ CVNSS4.0. Phát triển bởi Long Ngo.")
		case IDC_HELP:
			info("Hướng dẫn", "CVNSS4.0 là cách gõ tốc ký chữ Việt không dấu trong thời công nghệ số, chỉ dùng 26 chữ cái Latinh.\n\nBilaKey dùng duy nhất bảng mã Unicode và duy nhất kiểu gõ CVNSS4.0 → Unicode.\n\nClick trái icon chữ B ở khay taskbar để mở/ẩn bảng điều khiển. Click phải để mở menu nhanh.")
		case IDC_ABOUT:
			info("Thông tin", "BilaKey CVNSS4.0 Unicode 2.1 Single EXE Win64\nBộ gõ tiếng Việt Unicode chỉ với kiểu gõ duy nhất CVNSS4.0.\nGọn nhẹ, đơn giản, chạy khay hệ thống và thoát sạch.\nTheo Bộ Quy tắc do hai tác giả Trần Tư Bình và Kiều Trường Lâm được cấp bản quyền SHTT năm 2020.")
		case IDC_EXTEND:
			info("Thêm", "BilaKey CVNSS4.0 được tối ưu theo hướng single-file portable trên Windows 64-bit:\n- Chỉ cần duy nhất BilaKey.exe.\n- Chỉ dùng Unicode.\n- Chỉ dùng kiểu gõ CVNSS4.0.\n- Không ghi registry bắt buộc.\n- Không cài service nền.\n- Không tạo tiến trình phụ.\n- Gỡ hook bàn phím, xóa tray icon và giải phóng GDI khi kết thúc.")
		}
		return 0
	case WM_CLOSE:
		pShowWindow.Call(h, SW_HIDE)
		return 0
	case WM_DESTROY:
		hwndPanel = 0
		return 0
	}
	ret, _, _ := pDefWindowProc.Call(h, uintptr(msg), wParam, lParam)
	return ret
}

const panelBlue uintptr = 0x00602503 // COLORREF RGB(3,37,96) - xanh dương đậm nền chính
const tagBlue uintptr = 0x00A84E0E   // giữ tương thích nội bộ
const fieldBlue uintptr = 0x007B3B07 // COLORREF RGB(7,59,123) - ô Unicode
const whiteColor uintptr = 0x00FFFFFF
const accentBlue uintptr = 0x00602503 // chữ xanh trên nền trắng
func ensureBrushes() {
	if blueBrush == 0 {
		r, _, _ := pCreateSolidBrush.Call(panelBlue)
		blueBrush = r
	}
	if tagBrush == 0 {
		r, _, _ := pCreateSolidBrush.Call(tagBlue)
		tagBrush = r
	}
	if fieldBrush == 0 {
		r, _, _ := pCreateSolidBrush.Call(fieldBlue)
		fieldBrush = r
	}
	if whiteBrush == 0 {
		r, _, _ := pCreateSolidBrush.Call(whiteColor)
		whiteBrush = r
	}
}
func ensureBlueBrush() { ensureBrushes() }
func cleanupGDI() {
	if blueBrush != 0 {
		pDeleteObject.Call(blueBrush)
		blueBrush = 0
	}
	if tagBrush != 0 {
		pDeleteObject.Call(tagBrush)
		tagBrush = 0
	}
	if fieldBrush != 0 {
		pDeleteObject.Call(fieldBrush)
		fieldBrush = 0
	}
	if whiteBrush != 0 {
		pDeleteObject.Call(whiteBrush)
		whiteBrush = 0
	}
	if hicon != 0 {
		pDestroyIcon.Call(hicon)
		hicon = 0
	}
}

func createPanelControls(h uintptr) {
	hfont, _, _ = pGetStockObject.Call(DEFAULT_GUI_FONT)

	// Professional compact blue/white control panel.
	title := ctl("STATIC", "BilaKey CVNSS4.0 Unicode", WS_CHILD|WS_VISIBLE|SS_LEFT, 32, 18, 306, 30, h, 0)
	setFont(title)
	ctl("STATIC", "Unicode-only · Kiểu gõ duy nhất: CVNSS4.0", WS_CHILD|WS_VISIBLE|SS_LEFT, 34, 50, 330, 22, h, 0)

	// Top-right information tags: white background, blue text, evenly aligned.
	helpTag = ctl("STATIC", "Hướng dẫn", WS_CHILD|WS_VISIBLE|SS_CENTER|SS_NOTIFY|WS_BORDER, 382, 18, 92, 30, h, IDC_HELP)
	aboutTag = ctl("STATIC", "Thông tin", WS_CHILD|WS_VISIBLE|SS_CENTER|SS_NOTIFY|WS_BORDER, 486, 18, 92, 30, h, IDC_ABOUT)
	sourceTag = ctl("STATIC", "Nguồn", WS_CHILD|WS_VISIBLE|SS_CENTER|SS_NOTIFY|WS_BORDER, 590, 18, 92, 30, h, IDC_DEFAULT)

	ctl("STATIC", "Bảng mã:", WS_CHILD|WS_VISIBLE|SS_LEFT, 52, 96, 90, 24, h, 0)
	comboCharset = ctl("STATIC", "  Unicode", WS_CHILD|WS_VISIBLE|SS_LEFT|WS_BORDER, 164, 91, 300, 32, h, IDC_CHARSET)

	ctl("STATIC", "Kiểu gõ:", WS_CHILD|WS_VISIBLE|SS_LEFT, 52, 142, 90, 24, h, 0)
	comboInput = ctl("STATIC", "  CVNSS4.0 → Unicode", WS_CHILD|WS_VISIBLE|SS_LEFT|WS_BORDER, 164, 137, 300, 32, h, IDC_INPUT)

	ctl("STATIC", "Phím chuyển:", WS_CHILD|WS_VISIBLE|SS_LEFT, 52, 188, 104, 24, h, 0)
	radioCtrl = ctl("BUTTON", "CTRL + SHIFT", WS_CHILD|WS_VISIBLE|WS_TABSTOP|BS_AUTORADIOBUTTON|WS_GROUP, 164, 184, 132, 26, h, IDC_RAD_CTRL)
	radioAlt = ctl("BUTTON", "ALT + Z", WS_CHILD|WS_VISIBLE|WS_TABSTOP|BS_AUTORADIOBUTTON, 320, 184, 92, 26, h, IDC_RAD_ALT)

	ctl("STATIC", "BilaKey chạy nền khay hệ thống, gọn nhẹ, một file duy nhất, không cài service, không ghi registry bắt buộc.", WS_CHILD|WS_VISIBLE|SS_CENTER, 52, 244, 630, 24, h, 0)

	// Bottom action tags: white background, blue text, evenly aligned.
	closeTag = ctl("STATIC", "Đóng", WS_CHILD|WS_VISIBLE|SS_CENTER|SS_NOTIFY|WS_BORDER, 102, 304, 150, 38, h, IDC_CLOSE)
	exitTag = ctl("STATIC", "Thoát", WS_CHILD|WS_VISIBLE|SS_CENTER|SS_NOTIFY|WS_BORDER, 292, 304, 150, 38, h, IDC_EXIT)
	extendTag = ctl("STATIC", "Thêm", WS_CHILD|WS_VISIBLE|SS_CENTER|SS_NOTIFY|WS_BORDER, 482, 304, 150, 38, h, IDC_EXTEND)

	statusText = ctl("STATIC", "", WS_CHILD|WS_VISIBLE|SS_CENTER|WS_BORDER, 52, 374, 630, 34, h, IDC_STATUS)
	updatePanelState()
}

func ctl(class, text string, style uintptr, x, y, w, hgt int, parent uintptr, id int) uintptr {
	hinst, _, _ := pGetModuleHandle.Call(0)
	c, _ := syscall.UTF16PtrFromString(class)
	t, _ := syscall.UTF16PtrFromString(text)
	r, _, _ := pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(c)), uintptr(unsafe.Pointer(t)), style, uintptr(x), uintptr(y), uintptr(w), uintptr(hgt), parent, uintptr(id), hinst, 0)
	if r != 0 {
		setFont(r)
	}
	return r
}
func setFont(h uintptr) {
	if h != 0 && hfont != 0 {
		pSendMessage.Call(h, WM_SETFONT, hfont, 1)
	}
}
func comboAdd(h uintptr, s string) {
	p, _ := syscall.UTF16PtrFromString(s)
	pSendMessage.Call(h, CB_ADDSTRING, 0, uintptr(unsafe.Pointer(p)))
}
func comboSet(h uintptr, idx int) { pSendMessage.Call(h, CB_SETCURSEL, uintptr(idx), 0) }
func comboGet(h uintptr) int      { r, _, _ := pSendMessage.Call(h, CB_GETCURSEL, 0, 0); return int(r) }
func buttonCheck(h uintptr, checked bool) {
	v := uintptr(0)
	if checked {
		v = BST_CHECKED
	}
	pSendMessage.Call(h, BM_SETCHECK, v, 0)
}
func setText(h uintptr, s string) {
	p, _ := syscall.UTF16PtrFromString(s)
	pSetWindowText.Call(h, uintptr(unsafe.Pointer(p)))
}

func ensurePanel() {
	if hwndPanel != 0 {
		return
	}
	hinst, _, _ := pGetModuleHandle.Call(0)
	cls, _ := syscall.UTF16PtrFromString("BilaKeyCVNSS40PanelClass")
	ensureBlueBrush()
	wc := WNDCLASSEX{CbSize: uint32(unsafe.Sizeof(WNDCLASSEX{})), HInstance: hinst, LpfnWndProc: syscall.NewCallback(panelWndProc), LpszClassName: cls, HIcon: hicon, HIconSm: hicon, HbrBackground: blueBrush}
	pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	title, _ := syscall.UTF16PtrFromString("BilaKey CVNSS4.0 Unicode")
	style := uintptr(WS_CAPTION | WS_SYSMENU | WS_MINIMIZEBOX)
	r, _, _ := pCreateWindowEx.Call(WS_EX_DLGMODALFRAME, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(title)), style, 240, 140, 740, 470, 0, 0, hinst, 0)
	hwndPanel = r
	if hicon != 0 {
		pSendMessage.Call(hwndPanel, WM_SETICON, ICON_SMALL, hicon)
		pSendMessage.Call(hwndPanel, WM_SETICON, ICON_BIG, hicon)
	}
}
func showPanel() {
	ensurePanel()
	updatePanelState()
	pShowWindow.Call(hwndPanel, SW_SHOW)
	pUpdateWindow.Call(hwndPanel)
	pSetForegroundWindow.Call(hwndPanel)
}
func togglePanel() {
	ensurePanel()
	r, _, _ := pIsWindowVisible.Call(hwndPanel)
	if r != 0 {
		pShowWindow.Call(hwndPanel, SW_HIDE)
		return
	}
	showPanel()
}

func applyComboMode() {
	setMode(ModeCVNSS)
}
func updatePanelState() {
	if hwndPanel == 0 {
		return
	}
	buttonCheck(radioCtrl, atomic.LoadInt32(&hotkeyMode) == HotCtrlShift)
	buttonCheck(radioAlt, atomic.LoadInt32(&hotkeyMode) == HotAltZ)
	if statusText != 0 {
		setText(statusText, "Unicode-only · CVNSS4.0 → Unicode · Click icon B để mở/ẩn bảng điều khiển")
	}
}

func info(title, body string) {
	t, _ := syscall.UTF16PtrFromString(title)
	b, _ := syscall.UTF16PtrFromString(body)
	pMessageBox.Call(hwndPanel, uintptr(unsafe.Pointer(b)), uintptr(unsafe.Pointer(t)), MB_OK|MB_ICONINFORMATION)
}

func installHook() {
	cb := syscall.NewCallback(keyboardProc)
	r, _, _ := pSetWindowsHookEx.Call(WH_KEYBOARD_LL, cb, 0, 0)
	hook = r
}
func keyboardProc(nCode int, wParam, lParam uintptr) uintptr {
	if nCode == HC_ACTION && (wParam == WM_KEYDOWN || wParam == WM_SYSKEYDOWN) {
		k := (*KBDLLHOOKSTRUCT)(unsafe.Pointer(lParam))
		if k.Flags&LLKHF_INJECTED == 0 {
			if handleKey(k.VkCode) {
				return 1
			}
		}
	}
	ret, _, _ := pCallNextHookEx.Call(hook, uintptr(nCode), wParam, lParam)
	return ret
}

func handleKey(vk uint32) bool {
	ctrl := keyDown(VK_CONTROL)
	alt := keyDown(VK_MENU)
	shift := keyDown(VK_SHIFT)
	if isToggleChord(vk, ctrl, alt, shift) {
		toggleOnOff()
		return true
	}
	if !(ctrl && shift) && !(alt && vk == 'Z') {
		atomic.StoreInt32(&hotkeyLatch, 0)
	}
	if ctrl && alt {
		switch vk {
		case '1':
			setMode(ModeOff)
			return true
		case '2', '4':
			setMode(ModeCVNSS)
			return true
		case 'Q':
			if hwndTray != 0 {
				pDestroyWindow.Call(hwndTray)
			}
			return true
		}
	}
	m := atomic.LoadInt32(&mode)
	if m == ModeOff {
		return false
	}
	if ctrl || alt || keyDown(VK_LWIN) || keyDown(VK_RWIN) {
		return false
	}
	switch vk {
	case VK_SPACE, VK_RETURN, VK_TAB, VK_ESCAPE:
		resetBuffer()
		return false
	case VK_BACK:
		if rawBuffer != "" {
			rawBuffer = dropLastRune(rawBuffer)
			replaceCurrent(convertCurrent(rawBuffer, m))
			return true
		}
		resetBuffer()
		return false
	}
	ch, ok := vkToChar(vk)
	if !ok {
		resetBuffer()
		return false
	}
	if m != ModeCVNSS || !(isAsciiLetter(ch) || (ch >= '0' && ch <= '9')) {
		resetBuffer()
		return false
	}
	rawBuffer += string(ch)
	replaceCurrent(convertCurrent(rawBuffer, m))
	return true
}
func isToggleChord(vk uint32, ctrl, alt, shift bool) bool {
	hm := atomic.LoadInt32(&hotkeyMode)
	if hm == HotCtrlShift && ctrl && shift && (vk == VK_SHIFT || vk == VK_CONTROL) {
		return atomic.CompareAndSwapInt32(&hotkeyLatch, 0, 1)
	}
	if hm == HotAltZ && alt && (vk == 'Z') {
		return atomic.CompareAndSwapInt32(&hotkeyLatch, 0, 1)
	}
	return false
}
func toggleOnOff() {
	if atomic.LoadInt32(&mode) == ModeOff {
		setMode(atomic.LoadInt32(&lastMode))
	} else {
		setMode(ModeOff)
	}
}
func replaceCurrent(out string) {
	sendBackspaces(utf16Len(lastOut))
	if out != "" {
		sendUnicode(out)
	}
	lastOut = out
}
func resetBuffer() { rawBuffer = ""; lastOut = "" }
func dropLastRune(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	return string(r[:len(r)-1])
}
func setMode(m int32) {
	if m != ModeOff {
		m = ModeCVNSS
		atomic.StoreInt32(&lastMode, ModeCVNSS)
	}
	atomic.StoreInt32(&mode, m)
	resetBuffer()
	updateTrayIcon()
	updatePanelState()
}
func modeName() string {
	if atomic.LoadInt32(&mode) == ModeOff {
		return "Off"
	}
	return "CVNSS4.0 → Unicode"
}
func keyDown(vk int) bool { r, _, _ := pGetAsyncKeyState.Call(uintptr(vk)); return (r & 0x8000) != 0 }
func capsOn() bool        { r, _, _ := pGetKeyState.Call(VK_CAPITAL); return (r & 1) != 0 }
func vkToChar(vk uint32) (byte, bool) {
	if vk >= 'A' && vk <= 'Z' {
		upper := keyDown(VK_SHIFT) != capsOn()
		if upper {
			return byte(vk), true
		}
		return byte(vk + 32), true
	}
	if vk >= '0' && vk <= '9' {
		return byte(vk), true
	}
	return 0, false
}
func isAsciiLetter(b byte) bool { return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') }
func convertCurrent(raw string, m int32) string {
	if m == ModeCVNSS {
		return cvnssToCQN(raw)
	}
	return raw
}

func sendBackspaces(n int) {
	for i := 0; i < n; i++ {
		sendVK(VK_BACK)
	}
}
func sendVK(vk uint16) {
	inputs := [2]INPUT{{Type: INPUT_KEYBOARD, Ki: KEYBDINPUT{WVk: vk}}, {Type: INPUT_KEYBOARD, Ki: KEYBDINPUT{WVk: vk, DwFlags: KEYEVENTF_KEYUP}}}
	pSendInput.Call(2, uintptr(unsafe.Pointer(&inputs[0])), unsafe.Sizeof(inputs[0]))
}
func sendUnicode(s string) {
	for _, r := range s {
		units := utf16.Encode([]rune{r})
		for _, u := range units {
			inputs := [2]INPUT{{Type: INPUT_KEYBOARD, Ki: KEYBDINPUT{WScan: u, DwFlags: KEYEVENTF_UNICODE}}, {Type: INPUT_KEYBOARD, Ki: KEYBDINPUT{WScan: u, DwFlags: KEYEVENTF_UNICODE | KEYEVENTF_KEYUP}}}
			pSendInput.Call(2, uintptr(unsafe.Pointer(&inputs[0])), unsafe.Sizeof(inputs[0]))
		}
	}
}
func utf16Len(s string) int { return len(utf16.Encode([]rune(s))) }

func writeIconTemp() string {
	dir := os.TempDir()
	p := filepath.Join(dir, "BilaKey_B_SolidBlue.ico")
	if info, err := os.Stat(p); err == nil && info.Size() == int64(len(embeddedIcon)) {
		return p
	}
	_ = os.WriteFile(p, embeddedIcon, 0644)
	return p
}
func loadTrayIcon() uintptr {
	p := writeIconTemp()
	up, _ := syscall.UTF16PtrFromString(p)
	r, _, _ := pLoadImage.Call(0, uintptr(unsafe.Pointer(up)), IMAGE_ICON, 0, 0, LR_LOADFROMFILE|LR_DEFAULTSIZE)
	if r == 0 {
		r, _, _ = pLoadIcon.Call(0, IDI_APPLICATION)
	}
	return r
}
func fillTip(nid *NOTIFYICONDATAW) {
	copy(nid.SzTip[:], utf16.Encode([]rune("BilaKey CVNSS4.0 | Single EXE | click để mở/ẩn")))
}
func addTrayIcon() {
	hicon = loadTrayIcon()
	var nid NOTIFYICONDATAW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = hwndTray
	nid.UID = 1
	nid.UFlags = NIF_MESSAGE | NIF_ICON | NIF_TIP
	nid.UCallbackMessage = WM_TRAY
	nid.HIcon = hicon
	fillTip(&nid)
	pShellNotifyIcon.Call(NIM_ADD, uintptr(unsafe.Pointer(&nid)))
}
func updateTrayIcon() {
	var nid NOTIFYICONDATAW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = hwndTray
	nid.UID = 1
	nid.UFlags = NIF_TIP
	fillTip(&nid)
	pShellNotifyIcon.Call(NIM_MODIFY, uintptr(unsafe.Pointer(&nid)))
}
func delTrayIcon() {
	var nid NOTIFYICONDATAW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = hwndTray
	nid.UID = 1
	pShellNotifyIcon.Call(NIM_DELETE, uintptr(unsafe.Pointer(&nid)))
}

func showMenu(h uintptr) {
	menu, _, _ := pCreatePopupMenu.Call()
	addMenu(menu, IDM_PANEL, "Mở/ẩn bảng điều khiển", false)
	pAppendMenu.Call(menu, MF_SEPARATOR, 0, 0)
	addMenu(menu, IDM_OFF, "Tắt tạm", atomic.LoadInt32(&mode) == ModeOff)
	addMenu(menu, IDM_CVNSS, "CVNSS4.0 → Unicode", atomic.LoadInt32(&mode) == ModeCVNSS)
	pAppendMenu.Call(menu, MF_SEPARATOR, 0, 0)
	addMenu(menu, IDM_EXIT, "Thoát", false)
	var pt POINT
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForegroundWindow.Call(h)
	pTrackPopupMenu.Call(menu, TPM_RIGHTBUTTON, uintptr(pt.X), uintptr(pt.Y), 0, h, 0)
	pDestroyMenu.Call(menu)
}
func addMenu(menu uintptr, id int, label string, checked bool) {
	flags := uintptr(MF_STRING)
	if checked {
		flags |= MF_CHECKED
	}
	p, _ := syscall.UTF16PtrFromString(label)
	pAppendMenu.Call(menu, flags, uintptr(id), uintptr(unsafe.Pointer(p)))
}

var toneForms = map[rune][6]rune{
	'a': {'a', 'á', 'à', 'ả', 'ã', 'ạ'}, 'ă': {'ă', 'ắ', 'ằ', 'ẳ', 'ẵ', 'ặ'}, 'â': {'â', 'ấ', 'ầ', 'ẩ', 'ẫ', 'ậ'},
	'e': {'e', 'é', 'è', 'ẻ', 'ẽ', 'ẹ'}, 'ê': {'ê', 'ế', 'ề', 'ể', 'ễ', 'ệ'},
	'i': {'i', 'í', 'ì', 'ỉ', 'ĩ', 'ị'}, 'o': {'o', 'ó', 'ò', 'ỏ', 'õ', 'ọ'}, 'ô': {'ô', 'ố', 'ồ', 'ổ', 'ỗ', 'ộ'}, 'ơ': {'ơ', 'ớ', 'ờ', 'ở', 'ỡ', 'ợ'},
	'u': {'u', 'ú', 'ù', 'ủ', 'ũ', 'ụ'}, 'ư': {'ư', 'ứ', 'ừ', 'ử', 'ữ', 'ự'}, 'y': {'y', 'ý', 'ỳ', 'ỷ', 'ỹ', 'ỵ'},
	'đ': {'đ', 'đ', 'đ', 'đ', 'đ', 'đ'},
}

func hasVowel(s string) bool {
	for _, r := range s {
		if _, ok := toneForms[r]; ok && r != 'đ' {
			return true
		}
	}
	return false
}
func isCap(raw string) bool {
	if raw == "" {
		return false
	}
	r, _ := firstRuneWithLen(raw)
	return unicode.IsUpper(r)
}
func firstRuneWithLen(s string) (rune, int) {
	for _, r := range s {
		return r, len(string(r))
	}
	return 0, 0
}
func upperFirst(s string) string {
	if s == "" {
		return s
	}
	rs := []rune(s)
	rs[0] = unicode.ToUpper(rs[0])
	return string(rs)
}
func convertTelex(raw string) string {
	capFirst := isCap(raw)
	s := strings.ToLower(raw)
	tone := 0
	toneKey := map[byte]int{'s': 1, 'f': 2, 'r': 3, 'x': 4, 'j': 5}
	for i := len(s) - 1; i >= 0; i-- {
		if t, ok := toneKey[s[i]]; ok && hasVowel(s[:i]) {
			tone = t
			s = s[:i] + s[i+1:]
			break
		}
	}
	s = applyTelexMarks(s)
	s = applyTone(s, tone)
	if capFirst {
		s = upperFirst(s)
	}
	return s
}
func applyTelexMarks(s string) string {
	var out []rune
	for i := 0; i < len(s); i++ {
		c := s[i]
		if i+1 < len(s) {
			n := s[i+1]
			if c == 'd' && n == 'd' {
				out = append(out, 'đ')
				i++
				continue
			}
			if c == 'a' && n == 'a' {
				out = append(out, 'â')
				i++
				continue
			}
			if c == 'a' && n == 'w' {
				out = append(out, 'ă')
				i++
				continue
			}
			if c == 'e' && n == 'e' {
				out = append(out, 'ê')
				i++
				continue
			}
			if c == 'o' && n == 'o' {
				out = append(out, 'ô')
				i++
				continue
			}
			if c == 'o' && n == 'w' {
				out = append(out, 'ơ')
				i++
				continue
			}
			if c == 'u' && n == 'w' {
				out = append(out, 'ư')
				i++
				continue
			}
		}
		out = append(out, rune(c))
	}
	return string(out)
}
func convertVNI(raw string) string {
	capFirst := isCap(raw)
	s := strings.ToLower(raw)
	tone := 0
	out := []rune{}
	for _, r := range s {
		switch r {
		case '1', '2', '3', '4', '5':
			tone = int(r - '0')
		case '0':
			tone = 0
		case '6', '7', '8', '9':
			if len(out) > 0 {
				out[len(out)-1] = applyVNIMark(out[len(out)-1], r)
			}
		default:
			out = append(out, r)
		}
	}
	res := applyTone(string(out), tone)
	if capFirst {
		res = upperFirst(res)
	}
	return res
}
func applyVNIMark(prev rune, d rune) rune {
	switch d {
	case '6':
		if prev == 'a' {
			return 'â'
		}
		if prev == 'e' {
			return 'ê'
		}
		if prev == 'o' {
			return 'ô'
		}
	case '7':
		if prev == 'o' {
			return 'ơ'
		}
		if prev == 'u' {
			return 'ư'
		}
	case '8':
		if prev == 'a' {
			return 'ă'
		}
	case '9':
		if prev == 'd' {
			return 'đ'
		}
	}
	return prev
}
func applyTone(s string, tone int) string {
	if tone <= 0 || tone > 5 {
		return s
	}
	rs := []rune(s)
	pos := -1
	for i, r := range rs {
		if _, ok := toneForms[r]; ok && r != 'đ' {
			pos = i
		}
	}
	if pos < 0 {
		return s
	}
	forms := toneForms[rs[pos]]
	rs[pos] = forms[tone]
	return string(rs)
}

func cvnssToCQN(raw string) string {
	capFirst := isCap(raw)
	lower := strings.ToLower(raw)
	consonant := ""
	cqnCon := ""
	vowelPart := lower
	for _, p := range cvnssConsonants {
		if strings.HasPrefix(lower, p.cvn) {
			consonant = p.cvn
			cqnCon = p.cqn
			vowelPart = strings.TrimPrefix(lower, p.cvn)
			break
		}
	}
	cqnVowel, ok := cvnssVowels[vowelPart]
	if !ok {
		cqnVowel = vowelPart
	}
	if consonant == "j" && vowelPart == "iar" {
		cqnCon = "gi"
		cqnVowel = "ỵa"
	}
	if lower == "it" {
		cqnCon = ""
		cqnVowel = "ít"
	}
	if lower == "ikj" {
		cqnCon = ""
		cqnVowel = "ích"
	}
	cqnCon, cqnVowel = adjustCqnConsonant(cqnCon, cqnVowel)
	out := cqnCon + cqnVowel
	if capFirst {
		out = upperFirst(out)
	}
	return out
}
func adjustCqnConsonant(cqnPad, cqnVan string) (string, string) {
	first := firstRune(cqnVan)
	base := baseVowel(first)
	if cqnPad == "qu" && base == 'u' {
		cqnPad = "q"
	}
	if cqnPad == "" && base == 'i' {
		cqnVan = replaceFirstByY(cqnVan, first)
	}
	if cqnPad == "gi" && base == 'i' {
		cqnPad = "g"
	}
	if (cqnPad == "ngh" || cqnPad == "gh" || cqnPad == "k") && !strings.ContainsRune("ieê", base) {
		if cqnPad == "ngh" {
			cqnPad = "ng"
		} else if cqnPad == "gh" {
			cqnPad = "g"
		} else {
			cqnPad = "c"
		}
	}
	return cqnPad, cqnVan
}
func firstRune(s string) rune {
	for _, r := range s {
		return r
	}
	return 0
}
func baseVowel(r rune) rune {
	groups := []string{"aàảãáạ", "ăằẳẵắặ", "âầẩẫấậ", "eèẻẽéẹ", "êềểễếệ", "iìỉĩíị", "oòỏõóọ", "ôồổỗốộ", "ơờởỡớợ", "uùủũúụ", "ưừửữứự", "yỳỷỹýỵ"}
	for _, g := range groups {
		rs := []rune(g)
		for _, x := range rs {
			if x == r {
				return rs[0]
			}
		}
	}
	return r
}
func replaceFirstByY(s string, first rune) string {
	iRunes := []rune("iìỉĩíị")
	yRunes := []rune("yỳỷỹýỵ")
	idx := -1
	for i, r := range iRunes {
		if r == first {
			idx = i
			break
		}
	}
	if idx < 0 {
		return s
	}
	rs := []rune(s)
	if len(rs) > 0 {
		rs[0] = yRunes[idx]
	}
	return string(rs)
}
