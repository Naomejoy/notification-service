package utils

import (
	"bufio"
	"email-service/internal/models"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gorm.io/gorm"

	"github.com/google/uuid"
)

// SeedTemplates loads all HTML templates from folder and inserts into DB if not exists
func SeedTemplates(db *gorm.DB, templateDir string) error {

	files, err := os.ReadDir(templateDir)
	if err != nil {
		return fmt.Errorf("failed to read template directory: %w", err)
	}

	for _, file := range files {

		// Only process .html files
		if filepath.Ext(file.Name()) != ".html" {
			continue
		}

		filePath := filepath.Join(templateDir, file.Name())

		content, err := os.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("failed to read file %s: %w", file.Name(), err)
		}

		// Parse subject and body
		scanner := bufio.NewScanner(strings.NewReader(string(content)))

		var subject string
		var bodyLines []string

		lineCount := 0
		for scanner.Scan() {
			if lineCount == 0 {
				subject = scanner.Text()
			} else {
				bodyLines = append(bodyLines, scanner.Text())
			}
			lineCount++
		}

		body := strings.Join(bodyLines, "\n")

		// Template name = file name without extension
		name := strings.TrimSuffix(file.Name(), ".html")

		// Check if template already exists
		var existing models.Template
		err = db.Where("name = ?", name).First(&existing).Error

		if err == gorm.ErrRecordNotFound {

			newTemplate := models.Template{
				ID:       uuid.New(),
				Name:     name,
				Title:    subject,
				HtmlBody: body,
				Status:   "ACTIVE",
			}

			if err := db.Create(&newTemplate).Error; err != nil {
				return fmt.Errorf("failed to insert template %s: %w", name, err)
			}

			fmt.Printf("✅ Seeded template: %s\n", name)

		} else if err != nil {
			return fmt.Errorf("database error checking template %s: %w", name, err)
		}
	}

	fmt.Println("🎉 Template seeding completed")
	return nil
}
