package database

import (
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"xSOCD.engine/internal/models"
)

var DB *gorm.DB

func Init() {
	var err error
	DB, err = gorm.Open(sqlite.Open("system.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	DB.AutoMigrate(&models.Set{}, &models.GlobalConfig{}, &models.Submission{})

	var count int64
	DB.Model(&models.Set{}).Count(&count)
	if count == 0 {
		DB.Create(&models.Set{ID: 0, Active: true, Description: "Default Practice Set"})
		DB.Create(&models.Set{ID: 1, Active: false, Description: "Lab Exam 1"})
		DB.Create(&models.Set{ID: 2, Active: true, Description: "Internal Assessment"})
	}

	DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&models.GlobalConfig{
		Key: "window_end", Value: "2026-01-23T20:00:00Z",
	})
	DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&models.GlobalConfig{
		Key: "naming_pattern", Value: "{roll}_{set}_{index}.{ext}",
	})
}
