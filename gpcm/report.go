package gpcm

import (
	"strconv"
	"wwfc/common"
	"wwfc/logging"
	"wwfc/qr2"

	"github.com/logrusorgru/aurora/v3"
)

var reportRate = common.NewRateLimiter(1, 30)

// sharesGroup reports whether two players are in the same room, the only case in which one can report the other.
func sharesGroup(reporter, reported uint32) bool {
	mine, _, _ := qr2.GetMyGroupInfo(reporter)
	theirs, _, _ := qr2.GetMyGroupInfo(reported)
	return mine != "" && mine == theirs
}

func (g *GameSpySession) handleWWFCReport(command common.GameSpyCommand) {
	if !reportRate.Allow(g.RemoteAddr) {
		return
	}

	for key, value := range command.OtherValues {
		logging.Info(g.ModuleName, "WiiLink Report:", aurora.Yellow(key))

		keyColored := aurora.BrightCyan(key).String()

		switch key {
		default:
			logging.Error(g.ModuleName, "Unknown record", aurora.Cyan(key).String()+":", aurora.Cyan(value))

		case "wl:bad_packet":
			profileId, err := strconv.ParseUint(value, 10, 32)
			if err != nil {
				logging.Error(g.ModuleName, "Error decoding", keyColored+":", err.Error())
				continue
			}

			logging.Warn(g.ModuleName, "Report bad packet from", aurora.BrightCyan(strconv.FormatUint(profileId, 10)))

			g.BadPacketSenderID = uint32(profileId)

		case "wl:bad_packet_data":
			logging.Warn(g.ModuleName, "Report bad packet data:", aurora.BrightCyan(value))

			if g.BadPacketSenderID != 0 && sharesGroup(g.User.ProfileId, g.BadPacketSenderID) && len(value) <= 2048 {
				report := map[string]any{
					"profile_id": g.User.ProfileId,
					"sender_id":  g.BadPacketSenderID,
					"packet":     value,
				}
				if groupName, isPrivate, aid := qr2.GetMyGroupInfo(g.BadPacketSenderID); groupName != "" {
					report["group_name"] = groupName
					report["is_private_match"] = isPrivate
					if aid != "" {
						report["sender_aid"] = aid
					}
				}
				logging.Event("reported_bad_packet", report)

				g.BadPacketSenderID = 0
			}

		case "wl:stall":
			profileId, err := strconv.ParseUint(value, 10, 32)
			if err != nil {
				logging.Error(g.ModuleName, "Error decoding", keyColored+":", err.Error())
				continue
			}

			if !sharesGroup(g.User.ProfileId, uint32(profileId)) {
				continue
			}

			logging.Warn(g.ModuleName, "Room stall caused by", aurora.BrightCyan(strconv.FormatUint(profileId, 10)))
			logging.Event("reported_stall", map[string]any{
				"profile_id":  g.User.ProfileId,
				"stalling_id": profileId,
			})

		case "wl:mkw_user":
			if g.GameName != "mariokartwii" {
				logging.Warn(g.ModuleName, "Ignoring", keyColored+":", "from wrong game")
				continue
			}

			packet, err := common.Base64DwcEncoding.DecodeString(value)
			if err != nil {
				logging.Error(g.ModuleName, "Error decoding", keyColored+":", err.Error())
				continue
			}

			if len(packet) != 0xC0 {
				logging.Error(g.ModuleName, "Invalid", keyColored, "record length:", len(packet))
				continue
			}

			qr2.ProcessUSER(g.User.ProfileId, g.QR2IP, packet)

		case "wl:mkw_select_course", "wl:mkw_select_cc":
			if g.GameName != "mariokartwii" {
				logging.Warn(g.ModuleName, "Ignoring", keyColored, "from wrong game")
				continue
			}

			qr2.ProcessMKWSelectRecord(g.User.ProfileId, key, value)
		}
	}
}
