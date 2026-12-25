package qr2

import (
	"wwfc/common"
	"wwfc/logging"
)

// noteGameSync starts the Game Sync relay for a Black or White console on its availability check: the type byte,
// four bytes of instance key, then the game name. The login it will not be sending here would have pinned it to the
// upstream its GameSpy connections belong to, so that is done now.
func noteGameSync(ip string, packet []byte) {
	if len(packet) < 6 || packet[0] != AvailableRequest {
		return
	}
	name := common.NullTerminatedString(packet[5:])
	if !common.GameSyncStarting(ip, name) {
		return
	}
	// The Black and White cartridges' codes all route alike; IRD is Black 2.
	const gamecd = "IRDO"
	pin := ""
	if route := common.RouteForGameCode(gamecd); route != nil {
		pin = route.Pin()
	} else {
		pin = common.FallbackPinFor(gamecd, true)
	}
	common.SetClientUpstream(ip, pin)
	common.NoteClientLoginHost(ip, "nas.nintendowifi.net")
	logging.Info("QR2", "Black/White starting: relaying this console's TLS to the Global Link")
}
