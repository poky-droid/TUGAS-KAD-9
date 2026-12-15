package data

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"sync"

	"lab-borrow/backend/models"
)

var Mu sync.RWMutex

var Equipments = []models.Equipment{
	{
		ID:        1,
		Name:      "Multimeter",
		Category:  "Electronics",
		Quantity:  4,
		Condition: "Good",
	},
	{
		ID:        2,
		Name:      "Oscilloscope",
		Category:  "Electronics",
		Quantity:  3,
		Condition: "Good",
	},
}

var Borrowers = []models.Borrower{
	{
		ID:        1,
		Name:      "Ahmad",
		StudentID: "123456",
		Email:     "ahmad@example.com",
		Phone:     "08123456789",
	},
	{
		ID:        2,
		Name:      "Budi",
		StudentID: "123457",
		Email:     "budi@example.com",
		Phone:     "08123456780",
	},
}

var Borrowings = []models.Borrowing{
	{
		ID:          1,
		EquipmentID: 1,
		BorrowerID:  1,
		BorrowDate:  "2026-11-17",
		ReturnDate:  "2026-11-20",
		Status:      "Borrowed",
	},
}

var Users = []models.User{
	{
		ID:           1,
		Name:         "Lab Administrator",
		Email:        "admin@labborrow.com",
		PasswordSalt: "labborrow-default-salt",
		PasswordHash: hashSeedPassword(adminPassword(), "labborrow-default-salt"),
	},
}

func hashSeedPassword(password, salt string) string {
	sum := sha256.Sum256([]byte(password + salt))
	return hex.EncodeToString(sum[:])
}

// adminPassword reads the seed admin password from ADMIN_PASSWORD (config via
// environment), falling back to the development default.
func adminPassword() string {
	if value := os.Getenv("ADMIN_PASSWORD"); value != "" {
		return value
	}
	return "admin123"
}
