package deej

import (
	"errors"
	"fmt"
	"os"
)

// describeSerialOpenError turns an error from opening the serial port into a user-facing notification
// title and message. ok is false for errors that don't have a specific explanation
func describeSerialOpenError(port string, err error) (title string, message string, ok bool) {
	switch {
	case errors.Is(err, os.ErrNotExist):
		return fmt.Sprintf("Can't find %s!", port), serialNotFoundHint(), true

	case isSerialPortBusy(err):
		return fmt.Sprintf("%s is in use!", port),
			"Another program is using this serial port. Close any serial monitor (e.g. Arduino IDE) or other deej instance and try again.",
			true

	case errors.Is(err, os.ErrPermission):
		title, message = serialPermissionHint(port)
		return title, message, true
	}

	return "", "", false
}
