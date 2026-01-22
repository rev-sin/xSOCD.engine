package models

import "time"

type Set struct {
	ID          uint `gorm:"primaryKey"`
	Active      bool `gorm:"default:false"`
	Description string
}

type GlobalConfig struct {
	Key   string `gorm:"primaryKey"`
	Value string
}

type Submission struct {
	ID        uint   `gorm:"primaryKey"`
	Roll      string `gorm:"index"`
	SetID     uint   `gorm:"index"`
	Status    string
	Filename  string
	FilePath  string
	CreatedAt time.Time
}
