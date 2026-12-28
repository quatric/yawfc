package qr2

var gpErrorCallback func(uint32, string)

func SetGPErrorCallback(callback func(uint32, string)) {
	// The callback takes the login server's lock, and the login server calls into this package while holding it.
	// Calling it directly from here would deadlock, so it always runs on its own.
	gpErrorCallback = func(profileID uint32, reason string) {
		go callback(profileID, reason)
	}
}
