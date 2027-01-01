package database

import "wwfc/logging"

func (c *Connection) UpdateTables() {
	c.createRankingTable()
	c.createStorageTable()
	c.createTVShowKingTable()
	c.createBlastWorksTable()
	c.createIPBanTable()
	c.createConsoleFriendCodeColumn()
	c.raiseSakeFieldLimit()
	c.createSakeContentIDs()

	_, _ = c.pool.Exec(c.ctx, `

	ALTER TABLE ONLY public.users
		ADD IF NOT EXISTS last_ip_address character varying DEFAULT ''::character varying,
		ADD IF NOT EXISTS last_ingamesn character varying DEFAULT ''::character varying,
		ADD IF NOT EXISTS has_ban boolean DEFAULT false,
		ADD IF NOT EXISTS ban_issued timestamp without time zone,
		ADD IF NOT EXISTS ban_expires timestamp without time zone,
		ADD IF NOT EXISTS ban_reason character varying,
		ADD IF NOT EXISTS ban_reason_hidden character varying,
		ADD IF NOT EXISTS ban_moderator character varying,
		ADD IF NOT EXISTS ban_tos boolean,
		ADD IF NOT EXISTS open_host boolean DEFAULT false,
		ADD IF NOT EXISTS allow_default_keys boolean DEFAULT false,
		ADD IF NOT EXISTS login_count bigint DEFAULT 0,
		ADD IF NOT EXISTS last_login timestamp without time zone;
	`)

	_, _ = c.pool.Exec(c.ctx, `

	DO $$ 
	BEGIN
    	IF (SELECT data_type FROM information_schema.columns WHERE table_name='users' AND column_name='ng_device_id') != 'ARRAY' THEN
        	ALTER TABLE public.users
            	ALTER COLUMN ng_device_id TYPE bigint[] using array[ng_device_id];
    	END IF;
	END $$;

	`)

	_, _ = c.pool.Exec(c.ctx, `

	ALTER TABLE ONLY public.mario_kart_wii_sake
        ADD IF NOT EXISTS id serial PRIMARY KEY,
		ADD IF NOT EXISTS upload_time timestamp without time zone;
	
	`)
}

// raiseSakeFieldLimit lets databases made with the 64-field limit on sake_records hold 128 fields
// (sake.MaxSakeFieldsPerRecord).
func (c *Connection) raiseSakeFieldLimit() {
	_, err := c.pool.Exec(c.ctx, `
	DO $$
	DECLARE
		old record;
	BEGIN
		FOR old IN SELECT conname FROM pg_constraint WHERE conrelid = 'public.sake_records'::regclass AND contype = 'c'
			AND pg_get_constraintdef(oid) LIKE '%jsonb_array_length%<= 64%' LOOP
			EXECUTE 'ALTER TABLE public.sake_records DROP CONSTRAINT ' || quote_ident(old.conname);
			ALTER TABLE public.sake_records ADD CONSTRAINT sake_records_fields_check
				CHECK (jsonb_typeof(fields) = 'object' AND jsonb_array_length(jsonb_path_query_array(fields, '$.keyvalue().key')) <= 128);
		END LOOP;
	END $$;
	`)
	if err != nil {
		logging.Error("DATABASE", "Failed to raise the sake_records field limit:", err)
	}
}

// createSakeContentIDs makes the counter for the IDs of player-made levels and songs. It starts at 100001, so the
// IDs are short, in upload order and all six digits, and clear of the IDs of Nintendo's songs (below 100000).
// Records made before it keep their random IDs, which links, ratings and consoles already refer to.
func (c *Connection) createSakeContentIDs() {
	_, err := c.pool.Exec(c.ctx, `CREATE SEQUENCE IF NOT EXISTS public.sake_content_id_seq AS integer START WITH 100001`)
	if err != nil {
		logging.Error("DATABASE", "Failed to create the level ID counter:", err)
	}
	// Old and new IDs of records that were renumbered, so that old links still lead to them.
	_, err = c.pool.Exec(c.ctx, `
	CREATE TABLE IF NOT EXISTS public.sake_content_id_renumber (
		game_id integer NOT NULL, table_id character varying NOT NULL, old_id integer NOT NULL, new_id integer NOT NULL,
		PRIMARY KEY (game_id, table_id, old_id))`)
	if err != nil {
		logging.Error("DATABASE", "Failed to create the renumbered ID list:", err)
	}
}
