package natneg

import (
	"encoding/binary"
	"net"
	"time"
	"wwfc/common"
	"wwfc/logging"

	"github.com/logrusorgru/aurora/v3"
)

func (session *NATNEGSession) sendConnectRequests(moduleName string) {
	for id, sender := range session.Clients {
		if !sender.isMapped() || sender.ConnectingIndex != id {
			continue
		}

		for destID, destination := range session.Clients {
			if id == destID || !destination.isMapped() || destination.ConnectingIndex != destID {
				continue
			}

			if _, hasResult := destination.Result[id]; hasResult {
				continue
			}

			logging.Notice(moduleName, "Exchange connect requests between", aurora.BrightCyan(id), "and", aurora.BrightCyan(destID))
			// "" means a direct match. Decided once here, so every resend below carries the same address.
			relayAddr := session.relayEndpoint(sender, destination)
			sender.ConnectingIndex = destID
			sender.ConnectAck = false
			destination.ConnectingIndex = id
			destination.ConnectAck = false

			waitGroup.Add(1)
			go func(session *NATNEGSession, sender *NATNEGClient, destination *NATNEGClient, relayAddr string) {
				defer waitGroup.Done()
				// The address is only claimed, so it gets a bounded number of packets for one that came in.
				for range maxConnectRequests {
					if inShutdown.Load() {
						return
					}
					mutex.Lock()
					open := session.Open
					mutex.Unlock()
					if !open {
						return
					}

					check := false

					session.mutex.Lock()
					sendToDest := !destination.ConnectAck && destination.ConnectingIndex == sender.Index
					sendToSender := !sender.ConnectAck && sender.ConnectingIndex == destination.Index
					version := session.Version
					// Snapshot the mutable addresses while holding the lock;
					// handlers rewrite them concurrently.
					senderServerIP, senderNegotiateIP := sender.ServerIP, sender.NegotiateIP
					destServerIP, destNegotiateIP := destination.ServerIP, destination.NegotiateIP
					session.mutex.Unlock()

					if relayAddr != "" {
						senderServerIP, destServerIP = relayAddr, relayAddr
					}

					if sendToDest {
						check = true
						sendConnectRequestPacket(natnegConn, senderServerIP, destNegotiateIP, destination.Cookie, version)
					}

					if sendToSender {
						check = true
						sendConnectRequestPacket(natnegConn, destServerIP, senderNegotiateIP, sender.Cookie, version)
					}

					if !check {
						return
					}

					time.Sleep(500 * time.Millisecond)
				}
			}(session, sender, destination, relayAddr)
		}
	}
}

const maxConnectRequests = 20

// sameHost reports whether a packet comes from the address the client registered from. Ports differ by socket.
func (c *NATNEGClient) sameHost(addr net.Addr) bool {
	host := common.HostOf(addr.String())
	known := false
	for _, registered := range []string{c.NegotiateIP, c.ServerIP} {
		if registered != "" {
			if common.HostOf(registered) == host {
				return true
			}
			known = true
		}
	}
	return !known
}

func sendConnectRequestPacket(conn net.PacketConn, clientServerIP string, destinationNegotiateIP string, cookie uint32, version byte) {
	connectHeader := createPacketHeader(version, NNConnectRequest, cookie)
	connectHeader = append(connectHeader, common.IPFormatBytes(clientServerIP)...)
	_, port := common.IPFormatToInt(clientServerIP)
	connectHeader = binary.BigEndian.AppendUint16(connectHeader, port)
	// Two bytes: "gotyourdata" and "finished"
	connectHeader = append(connectHeader, 0x42, 0x00)

	destIPAddr, err := net.ResolveUDPAddr("udp", destinationNegotiateIP)
	if err != nil {
		logging.Error("NATNEG", "Failed to resolve destination", destinationNegotiateIP, ":", err)
		return
	}
	_, _ = conn.WriteTo(connectHeader, destIPAddr)
}

func (session *NATNEGSession) handleConnectReply(conn net.PacketConn, addr net.Addr, buffer []byte, moduleName string, version byte) {
	common.MaybeUnused(conn, addr, buffer, moduleName, version)

	if len(buffer) < 2 {
		logging.Warn(moduleName, "Invalid packet size")
		return
	}

	// portType := buffer[0]
	clientIndex := buffer[1]
	// useGamePort := buffer[2]
	// localIPBytes := buffer[3:7]

	if client, exists := session.Clients[clientIndex]; exists && client.sameHost(addr) {
		client.ConnectAck = true
	}
}
