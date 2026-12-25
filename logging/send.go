package logging

import (
	"fmt"
	"strings"
)

// SendError logs a failed send. The other end hanging up first is routine, so it is only a warning; anything else is
// an error. The text is matched because errors cross the frontend RPC as plain strings.
func SendError(module string, arguments ...any) {
	text := fmt.Sprint(arguments...)
	for _, gone := range []string{"connection reset by peer", "broken pipe", "use of closed network connection"} {
		if strings.Contains(text, gone) {
			Warn(module, arguments...)
			return
		}
	}
	Error(module, arguments...)
}
