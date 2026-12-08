package keyboard

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

type hidraw struct {
	*os.File
}

func Open() (Device, error) {
	path, err := find()
	if err != nil {
		return Device{}, err
	}
	file, err := os.OpenFile(path, os.O_RDWR, 0)
	if errors.Is(err, fs.ErrPermission) {
		return Device{}, fmt.Errorf("no permission for %s: install 70-redragon-k728.rules (see README.md)", path)
	}
	if err != nil {
		return Device{}, err
	}
	return Device{hidraw{file}}, nil
}

func find() (string, error) {
	nodes, err := filepath.Glob("/sys/class/hidraw/hidraw*")
	if err != nil {
		return "", err
	}
	for _, node := range nodes {
		uevent, err := os.ReadFile(filepath.Join(node, "device/uevent"))
		if err != nil || !strings.Contains(string(uevent), "HID_ID=0003:0000258A:00000049") {
			continue
		}
		descriptor, err := os.ReadFile(filepath.Join(node, "device/report_descriptor"))
		if err != nil {
			continue
		}
		pageReport := []byte{0x96, 0x07, 0x04}
		ledReport := []byte{0x96, 0x7d, 0x01}
		if bytes.Contains(descriptor, pageReport) && bytes.Contains(descriptor, ledReport) {
			return filepath.Join("/dev", filepath.Base(node)), nil
		}
	}
	return "", errors.New("keyboard not found (is it connected by USB cable?)")
}

func (h hidraw) SetFeature(report []byte) error {
	_, err := h.ioctl(0x06, report)
	return err
}

func (h hidraw) GetFeature(report []byte) (int, error) {
	return h.ioctl(0x07, report)
}

func (h hidraw) ioctl(nr uintptr, report []byte) (int, error) {
	const readWrite = 3
	request := readWrite<<30 | uintptr(len(report))<<16 | 'H'<<8 | nr
	n, _, errno := syscall.Syscall(syscall.SYS_IOCTL, h.Fd(), request, uintptr(unsafe.Pointer(&report[0])))
	if errno != 0 {
		return 0, errno
	}
	return int(n), nil
}
