package models

import "gorm.io/gorm"

type Bank struct {
	gorm.Model
	BankNo   string
	BanKName string
	BankPwd  string
	Amt      float32
}
