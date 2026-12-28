package models

type Location struct {
	CabinetNumber int `gorm:"type:int;not null"`
	DrawerNumber  int `gorm:"type:int;not null"`
}
