package main

import (
	"errors"
	"os"
	"syscall"
	"unsafe"
)

const (
	startupKey   = `Software\Microsoft\Windows\CurrentVersion\Run`
	startupValue = "KaySymbolTerminal"
)

var (
	advapi32              = syscall.NewLazyDLL("advapi32.dll")
	regCreateStartupKey   = proc(advapi32, "RegCreateKeyExW")
	regSetStartupValue    = proc(advapi32, "RegSetValueExW")
	regDeleteStartupValue = proc(advapi32, "RegDeleteValueW")
)

func startupRegistered() (bool, error) {
	var key syscall.Handle
	err := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, textPointer(startupKey), 0, syscall.KEY_QUERY_VALUE, &key)
	if errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer syscall.RegCloseKey(key)
	var size uint32
	err = syscall.RegQueryValueEx(key, textPointer(startupValue), nil, nil, nil, &size)
	if errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) {
		return false, nil
	}
	return err == nil, err
}

func registerStartup() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	command, err := syscall.UTF16FromString(`"` + exe + `"`)
	if err != nil {
		return err
	}
	if len(command)-1 > 260 {
		return errors.New("启动路径过长，请将程序移至较短的路径 / Startup path exceeds 260 characters")
	}
	var key syscall.Handle
	result := call(regCreateStartupKey, uintptr(syscall.HKEY_CURRENT_USER), uintptr(unsafe.Pointer(textPointer(startupKey))),
		0, 0, 0, syscall.KEY_SET_VALUE, 0, uintptr(unsafe.Pointer(&key)), 0)
	if result != 0 {
		return syscall.Errno(result)
	}
	defer syscall.RegCloseKey(key)
	result = call(regSetStartupValue, uintptr(key), uintptr(unsafe.Pointer(textPointer(startupValue))), 0, syscall.REG_SZ,
		uintptr(unsafe.Pointer(&command[0])), uintptr(len(command)*2))
	if result != 0 {
		return syscall.Errno(result)
	}
	return nil
}

func unregisterStartup() error {
	var key syscall.Handle
	err := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, textPointer(startupKey), 0, syscall.KEY_SET_VALUE, &key)
	if errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) {
		return nil
	}
	if err != nil {
		return err
	}
	defer syscall.RegCloseKey(key)
	result := call(regDeleteStartupValue, uintptr(key), uintptr(unsafe.Pointer(textPointer(startupValue))))
	if result != 0 && syscall.Errno(result) != syscall.ERROR_FILE_NOT_FOUND {
		return syscall.Errno(result)
	}
	return nil
}

func (a *application) toggleStartup() {
	enabled, err := startupRegistered()
	if err == nil {
		a.startupEnabled = enabled
		if enabled {
			err = unregisterStartup()
		} else {
			err = registerStartup()
		}
	}
	if err != nil {
		tell(a.panel, a.title(), a.ui("无法更改开机自启。", "Could not change startup registration.")+"\n"+err.Error())
		return
	}
	a.startupEnabled = !enabled
}
