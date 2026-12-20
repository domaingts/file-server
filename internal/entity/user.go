package entity

import "time"

type User struct {
	ID        int
	HashKey   []byte
	CreatedAt time.Time
}
