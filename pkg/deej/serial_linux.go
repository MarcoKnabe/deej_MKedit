package deej

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// lockSerialPort puts the tty into exclusive mode (TIOCEXCL), so other programs (or a second deej instance)
// can't open it while we're connected and get a clear "busy" error instead of silently stealing data
func lockSerialPort(conn io.ReadWriteCloser) error {
	file, ok := conn.(interface {
		SyscallConn() (syscall.RawConn, error)
	})
	if !ok {
		return nil
	}

	rawConn, err := file.SyscallConn()
	if err != nil {
		return fmt.Errorf("get raw serial conn: %w", err)
	}

	var ioctlErr error
	if err := rawConn.Control(func(fd uintptr) {
		if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, syscall.TIOCEXCL, 0); errno != 0 {
			ioctlErr = errno
		}
	}); err != nil {
		return fmt.Errorf("control raw serial conn: %w", err)
	}

	if ioctlErr != nil {
		return fmt.Errorf("set exclusive mode: %w", ioctlErr)
	}

	return nil
}

func isSerialPortBusy(err error) bool {
	return errors.Is(err, syscall.EBUSY)
}

func serialNotFoundHint() string {
	hint := "Make sure your Arduino is plugged in and com_port in config.yaml is correct."

	// suggest the serial devices that are actually connected
	if devices, _ := filepath.Glob("/dev/serial/by-id/*"); len(devices) > 0 {
		hint += " Connected serial devices: " + strings.Join(devices, ", ")
	}

	return hint
}

func serialPermissionHint(port string) (title string, message string) {
	title = fmt.Sprintf("No permission to open %s!", port)

	if group := deviceGroupName(port); group != "" {
		return title, fmt.Sprintf("Your user can't access this serial port. Add yourself to the '%s' group "+
			"(sudo usermod -aG %s $USER), then log out and back in.", group, group)
	}

	return title, fmt.Sprintf("Your user can't access this serial port. Add yourself to the group that owns it "+
		"(see ls -lL %s), then log out and back in.", port)
}

// deviceGroupName returns the name of the group owning the given device file (following symlinks), if known
func deviceGroupName(path string) string {
	info, err := os.Stat(path)
	if err != nil {
		return ""
	}

	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return ""
	}

	group, err := user.LookupGroupId(strconv.FormatUint(uint64(stat.Gid), 10))
	if err != nil {
		return ""
	}

	return group.Name
}
