package deej

import (
	"fmt"
	"io"
)

// lockSerialPort is a no-op on windows, where COM ports are always opened exclusively
func lockSerialPort(conn io.ReadWriteCloser) error {
	return nil
}

func isSerialPortBusy(err error) bool {
	return false
}

func serialNotFoundHint() string {
	return "This serial port doesn't exist, check your configuration and make sure it's set correctly."
}

// on windows, "access denied" when opening a COM port means another program already has it open
func serialPermissionHint(port string) (title string, message string) {
	return fmt.Sprintf("Can't connect to %s!", port),
		"This serial port is busy, make sure to close any serial monitor or other deej instance."
}
