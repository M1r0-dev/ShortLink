// package entity defines main structures for business logic
package entity

import (
	"crypto/sha256"
	"encoding/hex"
	"time"
)

// Unit struct - Link
type Link struct {
	Id          int64     `db:"id" json:"id"`
	Hash        string    `db:"hash" json:"hash"`
	OriginalURL string    `db:"original_url" json:"original_url"`
	Shortlink   string    `db:"short_link", json:"short_link"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
	Clicks      int64     `db:"clicks" json:"clicks"`
}

// Constructor
func NewLink(sourceURL string) *Link {
	return &Link{
		Hash:        generateHash(sourceURL)[:10],
		OriginalURL: sourceURL,
		CreatedAt:   time.Now(),
		Clicks:      0,
	}
}

// hash func
func generateHash(url string) string {
	hasher := sha256.New()
	hasher.Write([]byte(url))
	return hex.EncodeToString(hasher.Sum(nil))
}
