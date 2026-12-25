package app

import (
	"syscall"
	"unsafe"
)

// alert shows a message box: the Windows build has no console, so an error
// would otherwise close it silently.
func alert(text string) {
	title, _ := syscall.UTF16PtrFromString("Nibble")
	body, err := syscall.UTF16PtrFromString(text)
	if err != nil {
		return
	}
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(body)), uintptr(unsafe.Pointer(title)), 0x10) // error icon
}
