package seeder

import (
	"log"
	"os"
	"path/filepath"

	"gorm.io/gorm"
)

func RunSQLSeed(db *gorm.DB, path string) {
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		log.Printf("could not resolve seed path %s: %v", path, err)
		return
	}

	content, err := os.ReadFile(absolutePath)
	if err != nil {
		log.Printf("seed file not found or unreadable: %s", absolutePath)
		return
	}

	if err := db.Exec(string(content)).Error; err != nil {
		log.Printf("could not execute seed file %s: %v", absolutePath, err)
		return
	}

	log.Printf("seed executed successfully: %s", absolutePath)
}