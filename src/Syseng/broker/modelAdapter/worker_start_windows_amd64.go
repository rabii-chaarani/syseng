package modeladapter

import (
	"errors"
	"fmt"
	"os"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

func startSuspendedWorker(token windows.Token, dir, executable string, args []string, capture *workerCapture) (child windows.ProcessInformation, err error) {
	image, err := windows.UTF16PtrFromString(executable)
	if err != nil {
		return child, err
	}
	command, err := windows.UTF16PtrFromString(windows.ComposeCommandLine(append([]string{executable}, args...)))
	if err != nil {
		return child, err
	}
	workDir, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return child, err
	}
	env, err := workerEnvironment(dir)
	if err != nil {
		return child, err
	}

	var handles [3]windows.Handle
	self := windows.CurrentProcess()
	for i, file := range []*os.File{capture.stdin, capture.stdout.writer, capture.stderr.writer} {
		if err := windows.DuplicateHandle(self, windows.Handle(file.Fd()), self, &handles[i], 0, true, windows.DUPLICATE_SAME_ACCESS); err != nil {
			return child, fmt.Errorf("duplicate standard worker handle: %w", err)
		}
		defer func(handle windows.Handle) { err = errors.Join(err, windows.CloseHandle(handle)) }(handles[i])
	}
	attributes, err := windows.NewProcThreadAttributeList(1)
	if err != nil {
		return child, err
	}
	defer attributes.Delete()
	if err := attributes.Update(windows.PROC_THREAD_ATTRIBUTE_HANDLE_LIST, unsafe.Pointer(&handles[0]), unsafe.Sizeof(handles)); err != nil {
		return child, err
	}
	startup := windows.StartupInfoEx{
		StartupInfo: windows.StartupInfo{
			Cb:        uint32(unsafe.Sizeof(windows.StartupInfoEx{})),
			Flags:     windows.STARTF_USESTDHANDLES,
			StdInput:  handles[0],
			StdOutput: handles[1],
			StdErr:    handles[2],
		},
		ProcThreadAttributeList: attributes.List(),
	}
	flags := uint32(windows.CREATE_UNICODE_ENVIRONMENT | windows.CREATE_SUSPENDED | windows.EXTENDED_STARTUPINFO_PRESENT)
	if err := windows.CreateProcessAsUser(token, image, command, nil, nil, true, flags, &env[0], workDir, &startup.StartupInfo, &child); err != nil {
		return child, fmt.Errorf("launch model worker with restricted token: %w", err)
	}
	return child, nil
}

func workerEnvironment(dir string) ([]uint16, error) {
	root, err := windows.GetSystemWindowsDirectory()
	if err != nil {
		return nil, err
	}
	return utf16.Encode([]rune("SystemRoot=" + root + "\x00TEMP=" + dir + "\x00TMP=" + dir + "\x00WINDIR=" + root + "\x00\x00")), nil
}
