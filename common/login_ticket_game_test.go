package common

import "testing"

func TestLoginTicketIsBoundToItsGame(t *testing.T) {
	ticket := GPCMLoginTicket{ProfileID: 5}.Marshal("mariokartwii")

	var out GPCMLoginTicket
	if err := out.Unmarshal(ticket, "mariokartwii"); err != nil || out.ProfileID != 5 {
		t.Fatal(out.ProfileID, err)
	}
	if err := out.Unmarshal(ticket, "mmvdkds"); err == nil {
		t.Fatal("ticket opened another game's storage")
	}
}
