package main

import (
	"log"

	"burung-api/internal/config"
	"burung-api/internal/database"
	"burung-api/internal/models"

	"github.com/google/uuid"
)

func main() {
	// Load configuration
	if err := config.Load(); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Connect to database
	if err := database.Connect(); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto migrate
	if err := database.AutoMigrate(); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	log.Println("Seeding database...")

	// Seed Merchants
	merchants := []models.Merchant{
		{
			ID:            uuid.New().String(),
			Name:          "Kopi Kenangan",
			LocationName:  "Mall Grand Indonesia",
			Type:          "Cafe",
			Status:        "Available",
			CupsAvailable: 15,
		},
		{
			ID:            uuid.New().String(),
			Name:          "Starbucks",
			LocationName:  "Plaza Indonesia",
			Type:          "Cafe",
			Status:        "Available",
			CupsAvailable: 20,
		},
		{
			ID:            uuid.New().String(),
			Name:          "Janji Jiwa",
			LocationName:  "Senayan City",
			Type:          "Cafe",
			Status:        "Available",
			CupsAvailable: 12,
		},
		{
			ID:            uuid.New().String(),
			Name:          "DropBox Central Park",
			LocationName:  "Central Park Mall Lt. 1",
			Type:          "DropBox",
			Status:        "Available",
			CupsAvailable: 25,
		},
		{
			ID:            uuid.New().String(),
			Name:          "DropBox SCBD",
			LocationName:  "Pacific Place SCBD",
			Type:          "DropBox",
			Status:        "Full",
			CupsAvailable: 0,
		},
	}

	for _, m := range merchants {
		database.DB.FirstOrCreate(&m, models.Merchant{Name: m.Name})
	}
	log.Println("✓ Merchants seeded")

	// Seed Cups
	cups := []models.Cup{
		{ID: uuid.New().String(), QRCode: "CUP-001", Status: "available"},
		{ID: uuid.New().String(), QRCode: "CUP-002", Status: "available"},
		{ID: uuid.New().String(), QRCode: "CUP-003", Status: "available"},
		{ID: uuid.New().String(), QRCode: "CUP-004", Status: "available"},
		{ID: uuid.New().String(), QRCode: "CUP-005", Status: "available"},
	}

	for _, c := range cups {
		database.DB.FirstOrCreate(&c, models.Cup{QRCode: c.QRCode})
	}
	log.Println("✓ Cups seeded")

	// Seed Challenges
	desc1 := "Gunakan gelas SIRKEL 7x dalam seminggu"
	desc2 := "Ajak 3 teman untuk menggunakan SIRKEL"
	desc3 := "Gunakan gelas SIRKEL 30x dalam sebulan"
	icon1 := "flame"
	icon2 := "users"
	icon3 := "trophy"

	challenges := []models.Challenge{
		{
			ID:           uuid.New().String(),
			Title:        "Streak Mingguan",
			Description:  &desc1,
			TargetCups:   7,
			RewardPoints: 50,
			DurationDays: 7,
			Icon:         &icon1,
		},
		{
			ID:           uuid.New().String(),
			Title:        "Ajak Teman",
			Description:  &desc2,
			TargetCups:   3,
			RewardPoints: 100,
			DurationDays: 30,
			Icon:         &icon2,
		},
		{
			ID:           uuid.New().String(),
			Title:        "Eco Champion",
			Description:  &desc3,
			TargetCups:   30,
			RewardPoints: 200,
			DurationDays: 30,
			Icon:         &icon3,
		},
	}

	for _, ch := range challenges {
		database.DB.FirstOrCreate(&ch, models.Challenge{Title: ch.Title})
	}
	log.Println("✓ Challenges seeded")

	log.Println("Database seeding completed successfully! 🌱")
}
