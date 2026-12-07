package database

import "strings"

// Game + IP address ban list, after dwc_network_server_emulator's admin "banhammer" page.
// A game code is matched without its region letter, so "RMCJ" and "RMCE" are both "RMC".

const (
	createIPBanTable = `CREATE TABLE IF NOT EXISTS public.ip_bans (
		gameid character varying NOT NULL,
		ipaddr character varying NOT NULL,
		created timestamp without time zone NOT NULL DEFAULT (now() at time zone 'utc'),
		PRIMARY KEY (gameid, ipaddr)
	)`
	insertIPBan = `INSERT INTO ip_bans (gameid, ipaddr) VALUES ($1, $2) ON CONFLICT DO NOTHING`
	deleteIPBan = `DELETE FROM ip_bans WHERE gameid = $1 AND ipaddr = $2`
	isIPBanned  = `SELECT EXISTS(SELECT 1 FROM ip_bans WHERE gameid = $1 AND ipaddr = $2)`
	listIPBans  = `SELECT gameid, ipaddr FROM ip_bans ORDER BY gameid, ipaddr`
)

type IPBan struct {
	GameID string `json:"gameid"`
	IP     string `json:"ip"`
}

// NormalizeIPBanGame uppercases a game code and strips the region letter.
func NormalizeIPBanGame(gameid string) string {
	gameid = strings.ToUpper(strings.TrimSpace(gameid))
	if len(gameid) > 3 {
		gameid = gameid[:3]
	}
	return gameid
}

func (c *Connection) createIPBanTable() {
	_, _ = c.pool.Exec(c.ctx, createIPBanTable)
}

func (c *Connection) AddIPBan(gameid, ip string) bool {
	_, err := c.pool.Exec(c.ctx, insertIPBan, NormalizeIPBanGame(gameid), ip)
	return err == nil
}

func (c *Connection) RemoveIPBan(gameid, ip string) bool {
	_, err := c.pool.Exec(c.ctx, deleteIPBan, NormalizeIPBanGame(gameid), ip)
	return err == nil
}

func (c *Connection) IsIPBanned(gameid, ip string) bool {
	var banned bool
	if err := c.pool.QueryRow(c.ctx, isIPBanned, NormalizeIPBanGame(gameid), ip).Scan(&banned); err != nil {
		return false
	}
	return banned
}

func (c *Connection) ListIPBans() ([]IPBan, bool) {
	rows, err := c.pool.Query(c.ctx, listIPBans)
	if err != nil {
		return nil, false
	}
	defer rows.Close()
	bans := []IPBan{}
	for rows.Next() {
		var b IPBan
		if err := rows.Scan(&b.GameID, &b.IP); err != nil {
			return nil, false
		}
		bans = append(bans, b)
	}
	return bans, rows.Err() == nil
}
