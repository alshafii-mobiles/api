package modules

import (
	"database/sql"
	"fmt"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

var (
	SqliteFlags = []string{
		`?_foreign_keys=on`,
		`&_journal_mode=WAL`,
		`&_synchronous=NORMAL`,
		`&_busy_timeout=5000`,
		`&_txlock=immediate`,
		`&_cache_size=-65536`,
		`&_stmt_cache_size=64`,
	}
)

type SQLITE struct{ *sql.DB }

func Sqlite(filePath string, flags []string) (db SQLITE, err error) {
	source := fmt.Sprintf("file:%s", filePath)
	if len(flags) > 0 {
		source += strings.Join(flags, "")
	}

	sqlite, err := sql.Open("sqlite3", source)
	if err != nil {
		return db, fmt.Errorf("open database: %w", err)
	}

	if err := sqlite.Ping(); err != nil {
		sqlite.Close()
		return db, fmt.Errorf("connect to SQLite at %q: %w", filePath, err)
	}

	return SQLITE{sqlite}, nil
}

func (db *SQLITE) CheckJSON() error {
	var ok int

	if err := db.QueryRow(`SELECT json_valid('{"a":1}')`).Scan(&ok); err != nil {
		return fmt.Errorf(
			"JSON functions unavailable : %w", err,
		)
	}

	if ok != 1 {
		return fmt.Errorf(
			"json_valid returned %d, expected 1", ok,
		)
	}

	return nil
}
