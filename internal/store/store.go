package store

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"time"
)

type DB struct {
	*gorm.DB
}

// KeyModel stores a public key and associated metadata
type KeyModel struct {
	ID        uint `gorm:"primaryKey"`
	Label     string
	PubX      string // big.Int as decimal
	PubY      string // big.Int as decimal (for completeness)
	CreatedAt time.Time
}

// ProofModel stores generated proofs
type ProofModel struct {
	ID        uint `gorm:"primaryKey"`
	KeyID     uint
	Type      string
	Payload   string // JSON or encoded proof
	Valid     bool
	CreatedAt time.Time
}

func NewSQLite(path string) (*DB, error) {
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(&KeyModel{}, &ProofModel{}); err != nil {
		return nil, err
	}
	return &DB{db}, nil
}
