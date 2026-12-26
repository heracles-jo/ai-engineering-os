package configsync

import (
	"os"
	"strconv"

	"golang.org/x/sys/windows"
)

// dirIdentity is the identity of the directory f is open on: the serial
// number of its volume and its file index, which name the same directory
// for as long as it exists, whatever path leads to it. It is read from the
// handle f holds, not from a name opened again: a name can lead to another
// directory by now (moved aside, made anew, another volume mounted), the
// handle cannot (ADR-037 J8).
func dirIdentity(f *os.File) (string, error) {
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(windows.Handle(f.Fd()), &info); err != nil {
		return "", err
	}
	return strconv.FormatUint(uint64(info.VolumeSerialNumber), 10) + ":" + strconv.FormatUint(uint64(info.FileIndexHigh)<<32|uint64(info.FileIndexLow), 10), nil
}
