package database

// TV Show King 2's player-written questions (see gameloft/).

func (c *Connection) createTVShowKingTable() {
	_, _ = c.pool.Exec(c.ctx, `
	CREATE TABLE IF NOT EXISTS public.tvshowking_questions (
		id serial PRIMARY KEY,
		lang character varying NOT NULL,
		category character varying NOT NULL,
		question character varying NOT NULL,
		answers character varying[] NOT NULL,
		level integer NOT NULL DEFAULT 0,
		author character varying NOT NULL DEFAULT '',
		hidden boolean NOT NULL DEFAULT false,
		changed timestamp without time zone NOT NULL DEFAULT (now() AT TIME ZONE 'utc')
	);
	CREATE INDEX IF NOT EXISTS tvshowking_questions_pack ON public.tvshowking_questions (lang, category);`)
}

type TVShowKingQuestion struct {
	ID       int
	Question string
	Answers  []string // the right answer first
}

func (c *Connection) AddTVShowKingQuestion(lang, category, question string, answers []string, level int, author string, hidden bool) error {
	_, err := c.pool.Exec(c.ctx, `
		INSERT INTO tvshowking_questions (lang, category, question, answers, level, author, hidden)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`, lang, category, question, answers, level, author, hidden)
	return err
}

// TVShowKingQuestions returns the newest visible questions of one language and category, and the pack's version:
// the latest change to any of its rows, hidden ones included, so hiding a question also makes consoles download again.
func (c *Connection) TVShowKingQuestions(lang, category string, limit int) ([]TVShowKingQuestion, int64, error) {
	var version int64
	err := c.pool.QueryRow(c.ctx, `
		SELECT COALESCE(EXTRACT(EPOCH FROM MAX(changed))::bigint, 0) FROM tvshowking_questions
		WHERE lang = $1 AND category = $2`, lang, category).Scan(&version)
	if err != nil {
		return nil, 0, err
	}
	rows, err := c.pool.Query(c.ctx, `
		SELECT id, question, answers FROM tvshowking_questions
		WHERE lang = $1 AND category = $2 AND NOT hidden ORDER BY id DESC LIMIT $3`, lang, category, limit)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var qs []TVShowKingQuestion
	for rows.Next() {
		var q TVShowKingQuestion
		if err := rows.Scan(&q.ID, &q.Question, &q.Answers); err != nil {
			return nil, 0, err
		}
		qs = append(qs, q)
	}
	return qs, version, rows.Err()
}
