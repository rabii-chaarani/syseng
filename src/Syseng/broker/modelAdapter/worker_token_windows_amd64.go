//go:build windows && amd64

package modeladapter

import (
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	workerTokenDisableMaxPrivilege = 0x1
	workerTokenWriteRestricted     = 0x8
)

var createRestrictedTokenProc = windows.NewLazySystemDLL("advapi32.dll").NewProc("CreateRestrictedToken")

func newWorkerSID() (*windows.SID, error) {
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return nil, fmt.Errorf("generate worker SID: %w", err)
	}
	value := fmt.Sprintf("S-1-5-21-%d-%d-%d-%d",
		binary.LittleEndian.Uint32(random[0:4]),
		binary.LittleEndian.Uint32(random[4:8]),
		binary.LittleEndian.Uint32(random[8:12]),
		binary.LittleEndian.Uint32(random[12:16]))
	sid, err := windows.StringToSid(value)
	if err != nil {
		return nil, fmt.Errorf("create worker SID: %w", err)
	}
	return sid, nil
}

func openWorkerToken(sid *windows.SID) (windows.Token, error) {
	if sid == nil || !sid.IsValid() {
		return 0, errors.New("worker SID is invalid")
	}
	var parent windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(),
		windows.TOKEN_QUERY|windows.TOKEN_DUPLICATE|windows.TOKEN_ASSIGN_PRIMARY, &parent); err != nil {
		return 0, fmt.Errorf("open broker process token: %w", err)
	}
	token, deriveErr := restrictWorkerToken(parent, sid)
	closeErr := windows.CloseHandle(windows.Handle(parent))
	if closeErr != nil {
		closeErr = fmt.Errorf("close broker process token: %w", closeErr)
		if token != 0 {
			closeErr = errors.Join(closeErr, windows.CloseHandle(windows.Handle(token)))
			token = 0
		}
		return 0, errors.Join(deriveErr, closeErr)
	}
	return token, deriveErr
}

func restrictWorkerToken(parent windows.Token, sid *windows.SID) (windows.Token, error) {
	if parent == 0 || sid == nil || !sid.IsValid() {
		return 0, errors.New("parent token or worker SID is invalid")
	}
	if err := verifyWorkerParentToken(parent); err != nil {
		return 0, fmt.Errorf("refuse restricted worker parent token: %w", err)
	}
	restrictedSID := windows.SIDAndAttributes{Sid: sid}
	var token windows.Token
	result, _, callErr := createRestrictedTokenProc.Call(
		uintptr(parent),
		workerTokenDisableMaxPrivilege|workerTokenWriteRestricted,
		0, 0, 0, 0,
		1, uintptr(unsafe.Pointer(&restrictedSID)),
		uintptr(unsafe.Pointer(&token)),
	)
	runtime.KeepAlive(restrictedSID)
	runtime.KeepAlive(sid)
	if result == 0 {
		if callErr == nil || callErr == syscall.Errno(0) {
			callErr = errors.New("CreateRestrictedToken returned FALSE without a Windows error")
		}
		return 0, fmt.Errorf("create restricted worker token: %w", callErr)
	}
	if token == 0 {
		return 0, errors.New("CreateRestrictedToken returned a null token")
	}
	if err := verifyWorkerToken(token, sid); err != nil {
		return 0, errors.Join(fmt.Errorf("verify restricted worker token: %w", err),
			windows.CloseHandle(windows.Handle(token)))
	}
	return token, nil
}

func verifyWorkerParentToken(token windows.Token) error {
	typeInfo, err := workerTokenInfo(token, windows.TokenType)
	if err != nil {
		return fmt.Errorf("query parent token type: %w", err)
	}
	if len(typeInfo) < 4 || binary.LittleEndian.Uint32(typeInfo[:4]) != windows.TokenPrimary {
		return errors.New("worker parent token is not primary")
	}
	restricted, err := workerTokenInfo(token, windows.TokenRestrictedSids)
	if err != nil {
		return fmt.Errorf("query parent restricting SIDs: %w", err)
	}
	if binary.LittleEndian.Uint32(restricted[:4]) != 0 {
		return errors.New("worker parent token already has restricting SIDs")
	}
	return nil
}

func verifyWindowsWorkerToken(process windows.Handle, sid *windows.SID) error {
	if process == 0 {
		return errors.New("worker process handle is invalid")
	}
	var token windows.Token
	if err := windows.OpenProcessToken(process, windows.TOKEN_QUERY, &token); err != nil {
		return fmt.Errorf("open suspended worker process token: %w", err)
	}
	err := verifyWorkerToken(token, sid)
	return errors.Join(err, windows.CloseHandle(windows.Handle(token)))
}

func verifyWorkerToken(token windows.Token, sid *windows.SID) error {
	if token == 0 || sid == nil || !sid.IsValid() {
		return errors.New("worker token or SID is invalid")
	}
	typeInfo, err := workerTokenInfo(token, windows.TokenType)
	if err != nil {
		return fmt.Errorf("query worker token type: %w", err)
	}
	if len(typeInfo) < 4 || binary.LittleEndian.Uint32(typeInfo[:4]) != windows.TokenPrimary {
		return errors.New("worker token is not primary")
	}
	restricted, err := workerTokenInfo(token, windows.TokenRestrictedSids)
	if err != nil {
		return fmt.Errorf("query worker restricting SIDs: %w", err)
	}
	groupOffset := unsafe.Offsetof(windows.Tokengroups{}.Groups)
	if len(restricted) < int(groupOffset) || binary.LittleEndian.Uint32(restricted[:4]) != 1 ||
		len(restricted) < int(groupOffset+unsafe.Sizeof(windows.SIDAndAttributes{})) {
		return errors.New("worker token does not have exactly one restricting SID")
	}
	restrictedGroup := (*windows.SIDAndAttributes)(unsafe.Pointer(&restricted[int(groupOffset)]))
	if restrictedGroup.Sid == nil || !restrictedGroup.Sid.Equals(sid) {
		return errors.New("worker token restricting SID differs from the requested SID")
	}
	privileges, err := workerTokenInfo(token, windows.TokenPrivileges)
	if err != nil {
		return fmt.Errorf("query worker token privileges: %w", err)
	}
	privilegeOffset := unsafe.Offsetof(windows.Tokenprivileges{}.Privileges)
	privilegeCount := binary.LittleEndian.Uint32(privileges[:4])
	if len(privileges) < int(privilegeOffset) || privilegeCount > 1 ||
		(privilegeCount == 1 && len(privileges) < int(privilegeOffset+unsafe.Sizeof(windows.LUIDAndAttributes{}))) {
		return errors.New("worker token has privileges beyond SeChangeNotify")
	}
	if privilegeCount == 1 {
		name, err := windows.UTF16PtrFromString("SeChangeNotifyPrivilege")
		if err != nil {
			return err
		}
		var changeNotify windows.LUID
		if err := windows.LookupPrivilegeValue(nil, name, &changeNotify); err != nil {
			return fmt.Errorf("look up SeChangeNotifyPrivilege: %w", err)
		}
		privilege := (*windows.LUIDAndAttributes)(unsafe.Pointer(&privileges[int(privilegeOffset)]))
		if privilege.Luid != changeNotify {
			return errors.New("worker token has a privilege other than SeChangeNotify")
		}
	}
	return nil
}

func workerTokenInfo(token windows.Token, class uint32) ([]byte, error) {
	var size uint32
	if err := windows.GetTokenInformation(token, class, nil, 0, &size); err != windows.ERROR_INSUFFICIENT_BUFFER || size < 4 {
		if err == nil {
			return nil, errors.New("worker token information returned no size")
		}
		return nil, err
	}
	info := make([]byte, size)
	var returned uint32
	if err := windows.GetTokenInformation(token, class, &info[0], uint32(len(info)), &returned); err != nil {
		return nil, err
	}
	if returned < 4 || returned > uint32(len(info)) {
		return nil, errors.New("worker token information returned an invalid size")
	}
	return info[:returned], nil
}
