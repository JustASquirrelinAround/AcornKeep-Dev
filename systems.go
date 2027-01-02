package main

import (
	"database/sql"
	"strings"
)

// Oldest first so the newest spelling wins without rewriting entry bodies.
func migrateSystems(tx *sql.Tx) error {
	rows, err := tx.Query("SELECT id,json_extract(body,'$.Server') FROM entries ORDER BY modified,id")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var server sql.NullString
		if err := rows.Scan(&id, &server); err != nil {
			return err
		}
		if normalized(server.String) != "" {
			if err := linkSystem(tx, id, server.String); err != nil {
				return err
			}
		}
	}
	return rows.Err()
}

func linkSystem(tx *sql.Tx, id int64, name string) error {
	name = strings.Join(strings.Fields(name), " ")
	if name == "" {
		_, err := tx.Exec("DELETE FROM entry_systems WHERE entry_id=?", id)
		return err
	}
	var systemID int64
	err := tx.QueryRow(`INSERT INTO systems(name,normalized) VALUES(?,?)
 ON CONFLICT(normalized) DO UPDATE SET name=excluded.name RETURNING id`, name, normalized(name)).Scan(&systemID)
	if err != nil {
		return err
	}
	_, err = tx.Exec(`INSERT INTO entry_systems(entry_id,system_id) VALUES(?,?)
 ON CONFLICT(entry_id) DO UPDATE SET system_id=excluded.system_id`, id, systemID)
	return err
}
