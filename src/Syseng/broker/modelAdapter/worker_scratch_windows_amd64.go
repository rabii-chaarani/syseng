package modeladapter

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

type windowsWorkerScratch struct {
	path     string
	handle   windows.Handle
	original *windows.ACL
}

// Hold the directory by identity while the restricting SID can write to it.
func openWorkerScratch(path string, sid *windows.SID) (*windowsWorkerScratch, error) {
	if !filepath.IsAbs(path) {
		return nil, errors.New("worker scratch must be an absolute directory")
	}
	wide, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	handle, err := windows.CreateFile(wide, windows.READ_CONTROL|windows.WRITE_DAC|windows.FILE_READ_ATTRIBUTES,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, fmt.Errorf("open worker scratch: %w", err)
	}
	canonical, err := localWorkerDirectory(handle)
	if err != nil {
		return nil, errors.Join(err, windows.CloseHandle(handle))
	}
	scratch := &windowsWorkerScratch{path: canonical, handle: handle}
	if err := scratch.grant(sid); err != nil {
		return nil, errors.Join(err, scratch.close())
	}
	return scratch, nil
}

func localWorkerDirectory(handle windows.Handle) (string, error) {
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(handle, &info); err != nil {
		return "", err
	}
	if info.FileAttributes&(windows.FILE_ATTRIBUTE_DIRECTORY|windows.FILE_ATTRIBUTE_REPARSE_POINT) != windows.FILE_ATTRIBUTE_DIRECTORY {
		return "", errors.New("worker scratch must be an ordinary directory")
	}
	var fileSystem [32]uint16
	if err := windows.GetVolumeInformationByHandle(handle, nil, 0, nil, nil, nil, &fileSystem[0], uint32(len(fileSystem))); err != nil {
		return "", err
	}
	if windows.UTF16ToString(fileSystem[:]) != "NTFS" {
		return "", errors.New("worker scratch must use NTFS")
	}
	name := make([]uint16, 32768)
	n, err := windows.GetFinalPathNameByHandle(handle, &name[0], uint32(len(name)), 0)
	if err != nil || n == 0 || n >= uint32(len(name)) {
		return "", fmt.Errorf("resolve worker scratch identity: %v", err)
	}
	path, ok := strings.CutPrefix(windows.UTF16ToString(name[:n]), `\\?\`)
	if !ok || !filepath.IsAbs(path) || len(filepath.VolumeName(path)) != 2 {
		return "", errors.New("worker scratch must have a local drive path")
	}
	root, err := windows.UTF16PtrFromString(filepath.VolumeName(path) + `\`)
	if err != nil || windows.GetDriveType(root) == windows.DRIVE_REMOTE {
		return "", errors.New("worker scratch must have a local drive path")
	}
	return path, nil
}

func (s *windowsWorkerScratch) grant(sid *windows.SID) error {
	const fileDeleteChild = 0x40
	sd, err := windows.GetSecurityInfo(s.handle, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return err
	}
	original, _, err := sd.DACL()
	if err != nil || original == nil {
		return fmt.Errorf("worker scratch needs an existing DACL: %v", err)
	}
	entry := windows.EXPLICIT_ACCESS{
		AccessPermissions: windows.FILE_GENERIC_READ | windows.FILE_GENERIC_WRITE | windows.FILE_GENERIC_EXECUTE | windows.DELETE | fileDeleteChild,
		AccessMode:        windows.GRANT_ACCESS,
		Inheritance:       windows.OBJECT_INHERIT_ACE | windows.CONTAINER_INHERIT_ACE,
		Trustee: windows.TRUSTEE{
			TrusteeForm:  windows.TRUSTEE_IS_SID,
			TrusteeType:  windows.TRUSTEE_IS_UNKNOWN,
			TrusteeValue: windows.TrusteeValueFromSID(sid),
		},
	}
	restricted, err := windows.ACLFromEntries([]windows.EXPLICIT_ACCESS{entry}, original)
	if err != nil {
		return err
	}
	s.original = original
	return windows.SetSecurityInfo(s.handle, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION, nil, nil, restricted, nil)
}

func (s *windowsWorkerScratch) close() error {
	var err error
	if s.original != nil {
		err = windows.SetSecurityInfo(s.handle, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION, nil, nil, s.original, nil)
		if err != nil {
			err = fmt.Errorf("restore worker scratch ACL: %w", err)
		}
	}
	return errors.Join(err, windows.CloseHandle(s.handle))
}
