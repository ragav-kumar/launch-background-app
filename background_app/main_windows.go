// background_app.exe
//
//	background_app.exe                       asks whether to associate launch-poc:// with this exe
//	background_app.exe --register            associates launch-poc:// without asking
//	background_app.exe --unregister          removes the launch-poc:// association
//	background_app.exe launch-poc://<n>      what Windows runs when the protocol is opened: serves
//	                                         3 messages containing <n> to the React app over
//	                                         Server-Sent Events, appends them to a log file, exits
package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows/registry"
)

func main() {
	args := os.Args[1:]

	switch {
	case len(args) == 0:
		promptAndRegister()
	case args[0] == "--register":
		reportRegister(register())
	case args[0] == "--unregister":
		if err := unregister(); err != nil {
			messageBox("Failed to remove the launch-poc:// association:\n\n"+err.Error(), mbIconError)
			os.Exit(1)
		}
		messageBox("The launch-poc:// association has been removed.", mbIconInfo)
	case strings.HasPrefix(strings.ToLower(args[0]), scheme+":"):
		if err := handleLaunch(args[0]); err != nil {
			appendLog("ERROR: " + err.Error())
			os.Exit(1)
		}
	default:
		messageBox("Unrecognised argument: "+args[0]+"\n\nUsage:\n  background_app.exe\n  background_app.exe --register\n  background_app.exe --unregister\n  background_app.exe launch-poc://<number>", mbIconError)
		os.Exit(2)
	}
}

// ---------------------------------------------------------------------------
// Protocol association
// ---------------------------------------------------------------------------

func promptAndRegister() {
	exe, _ := exePath()
	msg := fmt.Sprintf("Associate the %s:// protocol with this application?\n\n%s\n\n"+
		"Choose Yes to register it for the current user.\n"+
		"Run \"background_app.exe --unregister\" to remove it later.", scheme, exe)
	if messageBox(msg, mbYesNo|mbIconQuestion) != idYes {
		return
	}
	reportRegister(register())
}

func reportRegister(err error) {
	if err != nil {
		messageBox("Failed to register launch-poc://:\n\n"+err.Error(), mbIconError)
		os.Exit(1)
	}
	messageBox("launch-poc:// is now associated with this application.\n\nYou can now click \"Launch\" in the React app.", mbIconInfo)
}

// register writes:
//
//	HKCU\Software\Classes\launch-poc                         (Default) = "URL:Launch POC Protocol"
//	                                                        URL Protocol = ""
//	HKCU\Software\Classes\launch-poc\DefaultIcon             (Default) = "<exe>,0"
//	HKCU\Software\Classes\launch-poc\shell\open\command      (Default) = "\"<exe>\" \"%1\""
func register() error {
	exe, err := exePath()
	if err != nil {
		return err
	}

	root, _, err := registry.CreateKey(registry.CURRENT_USER, protocolKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer root.Close()
	if err := root.SetStringValue("", "URL:Launch POC Protocol"); err != nil {
		return err
	}
	if err := root.SetStringValue("URL Protocol", ""); err != nil {
		return err
	}

	icon, _, err := registry.CreateKey(registry.CURRENT_USER, protocolKey+`\DefaultIcon`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer icon.Close()
	if err := icon.SetStringValue("", fmt.Sprintf(`"%s",0`, exe)); err != nil {
		return err
	}

	cmd, _, err := registry.CreateKey(registry.CURRENT_USER, protocolKey+`\shell\open\command`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer cmd.Close()
	return cmd.SetStringValue("", fmt.Sprintf(`"%s" "%%1"`, exe))
}

// unregister deletes HKCU\Software\Classes\launch-poc and everything below it.
func unregister() error {
	return deleteKeyTree(registry.CURRENT_USER, protocolKey)
}

func deleteKeyTree(root registry.Key, path string) error {
	k, err := registry.OpenKey(root, path, registry.ENUMERATE_SUB_KEYS)
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	subKeys, err := k.ReadSubKeyNames(-1)
	k.Close()
	if err != nil {
		return err
	}
	for _, sub := range subKeys {
		if err := deleteKeyTree(root, path+`\`+sub); err != nil {
			return err
		}
	}
	return registry.DeleteKey(root, path)
}

// ---------------------------------------------------------------------------
// Win32 MessageBox (the exe is built as a GUI app, so there is no console)
// ---------------------------------------------------------------------------

const (
	mbYesNo        = 0x00000004
	mbIconError    = 0x00000010
	mbIconQuestion = 0x00000020
	mbIconInfo     = 0x00000040
	idYes          = 6
)

var procMessageBoxW = syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")

func messageBox(text string, flags uintptr) int {
	t, _ := syscall.UTF16PtrFromString(text)
	c, _ := syscall.UTF16PtrFromString(title)
	ret, _, _ := procMessageBoxW.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), flags)
	return int(ret)
}
