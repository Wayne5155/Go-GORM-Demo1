package models

import "time"

type User struct {
	Id       int
	Name     string
	Age      int
	Birthday time.Time
	AddTime  time.Time
}

func (user User) TableName() string {
	return "user"
}
