package database

import (
	"crypto/rand"
	"fmt"
	"wwfc/common"
)

const (
	createServerSecretsTable = `
	CREATE TABLE IF NOT EXISTS public.server_secrets (
		name character varying PRIMARY KEY,
		value bytea NOT NULL
	)`

	insertServerSecret = `
	INSERT INTO public.server_secrets (name, value) VALUES ($1, $2)
	ON CONFLICT (name) DO NOTHING`

	getServerSecret = `
	SELECT value FROM public.server_secrets WHERE name = $1`

	// Binds a console friend code to exactly one account, once. It never overwrites an existing binding, and a code
	// already bound to any account (including this one) is left alone.
	bindConsoleFriendCode = `
	UPDATE public.users SET console_friend_code = $1
	WHERE profile_id = $2 AND user_id = $3 AND gsbrcd = $4
	  AND console_friend_code IS NULL
	  AND NOT EXISTS (SELECT 1 FROM public.users WHERE console_friend_code = $1)`

	createConsoleFriendCodeIndex = `
	CREATE UNIQUE INDEX IF NOT EXISTS users_console_friend_code_key
	ON public.users (console_friend_code) WHERE console_friend_code IS NOT NULL`
)

const loginTicketSecretName = "gpcm_login_ticket"

// LoadLoginTicketSecret makes GPCM login tickets survive restarts. The secret is generated once and stored in the
// database; every later start, and every server sharing the database, derives the same ticket keys from it.
func (c *Connection) LoadLoginTicketSecret() error {
	if _, err := c.pool.Exec(c.ctx, createServerSecretsTable); err != nil {
		return fmt.Errorf("create server_secrets: %w", err)
	}

	candidate := make([]byte, 32)
	if _, err := rand.Read(candidate); err != nil {
		return err
	}

	if _, err := c.pool.Exec(c.ctx, insertServerSecret, loginTicketSecretName, candidate); err != nil {
		return fmt.Errorf("store login ticket secret: %w", err)
	}

	var secret []byte
	if err := c.pool.QueryRow(c.ctx, getServerSecret, loginTicketSecretName).Scan(&secret); err != nil {
		return fmt.Errorf("read login ticket secret: %w", err)
	}

	return common.SetLoginTicketSecret(secret)
}

// BindConsoleFriendCode records a console friend code for a profile after a fully authenticated GPCM login. It reports
// whether a new binding was made; a code that is already bound to any account is never moved.
func (c *Connection) BindConsoleFriendCode(profileId uint32, userId uint64, gsbrcd string, consoleFriendCode uint64) (bool, error) {
	if consoleFriendCode == 0 || consoleFriendCode > common.MaxWiiFriendCode {
		return false, nil
	}

	tag, err := c.pool.Exec(c.ctx, bindConsoleFriendCode, int64(consoleFriendCode), int64(profileId), int64(userId), gsbrcd)
	if err != nil {
		return false, err
	}

	return tag.RowsAffected() == 1, nil
}

func (c *Connection) createConsoleFriendCodeColumn() {
	_, _ = c.pool.Exec(c.ctx, `
	ALTER TABLE ONLY public.users
		ADD IF NOT EXISTS console_friend_code bigint`)
	_, _ = c.pool.Exec(c.ctx, createConsoleFriendCodeIndex)
}
