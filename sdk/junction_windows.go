//go:build windows

package sdk

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"syscall"
)

const (
	ioReparseTagMountPoint   = uint32(0xA0000003)
	fsctlSetReparsePoint     = uint32(0x000900A4)
	fileFlagOpenReparsePoint = uint32(0x00200000)
)

// createJunction creates a Windows directory junction at link pointing to target.
// Junctions do not require Developer Mode or elevated privileges, making them
// the preferred fallback when os.Symlink fails on a standard Windows account.
func createJunction(link, target string) error {
	target, err := filepath.Abs(target)
	if err != nil {
		return err
	}
	if err := os.Mkdir(link, 0777); err != nil {
		return err
	}

	// The SubstituteName field must use the NT-format path \??\<absolute>
	ntTarget := `\??\` + target
	subst := syscall.StringToUTF16(ntTarget)
	print := syscall.StringToUTF16(target)

	// Byte lengths, excluding null terminators
	substLen := uint16((len(subst) - 1) * 2)
	printLen := uint16((len(print) - 1) * 2)
	substOff := uint16(0)
	printOff := substLen + 2 // skip past SubstituteName's null terminator

	// PathBuffer: SubstituteName + null + PrintName + null
	pathBufSize := int(printOff) + int(printLen) + 2

	// ReparseDataLength covers the four USHORT offset/length fields and PathBuffer
	reparseDataLen := uint16(8 + pathBufSize)

	// Layout: [ReparseTag(4)][ReparseDataLen(2)][Reserved(2)][SubstOff(2)][SubstLen(2)][PrintOff(2)][PrintLen(2)][PathBuffer...]
	buf := make([]byte, 8+int(reparseDataLen))
	binary.LittleEndian.PutUint32(buf[0:], ioReparseTagMountPoint)
	binary.LittleEndian.PutUint16(buf[4:], reparseDataLen)
	// buf[6:8] = Reserved, already zero
	binary.LittleEndian.PutUint16(buf[8:], substOff)
	binary.LittleEndian.PutUint16(buf[10:], substLen)
	binary.LittleEndian.PutUint16(buf[12:], printOff)
	binary.LittleEndian.PutUint16(buf[14:], printLen)

	for i, c := range subst[:len(subst)-1] {
		binary.LittleEndian.PutUint16(buf[16+i*2:], c)
	}
	for i, c := range print[:len(print)-1] {
		binary.LittleEndian.PutUint16(buf[16+int(printOff)+i*2:], c)
	}

	linkPtr, err := syscall.UTF16PtrFromString(link)
	if err != nil {
		os.Remove(link)
		return err
	}
	handle, err := syscall.CreateFile(
		linkPtr,
		syscall.GENERIC_WRITE,
		syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE,
		nil,
		syscall.OPEN_EXISTING,
		syscall.FILE_FLAG_BACKUP_SEMANTICS|fileFlagOpenReparsePoint,
		0,
	)
	if err != nil {
		os.Remove(link)
		return err
	}
	defer syscall.CloseHandle(handle)

	var bytesReturned uint32
	if err = syscall.DeviceIoControl(
		handle,
		fsctlSetReparsePoint,
		&buf[0],
		uint32(len(buf)),
		nil,
		0,
		&bytesReturned,
		nil,
	); err != nil {
		os.Remove(link)
		return err
	}
	return nil
}
