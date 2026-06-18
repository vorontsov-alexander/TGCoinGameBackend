package model

import "time"

type User struct {
	Login        string
	Password     string
	Salt         []byte
	Name         string
	RegisterDate time.Time
	LastSeenDate time.Time
}
