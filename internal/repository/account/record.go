package account

import "time"

type Record struct {
	Login     string    `db:"login"`
	Hash      string    `db:"hash"`
	CreatedAt time.Time `db:"created_at"`
}
