package handlers

import (
	"regexp"
	"strings"

	"github.com/KaioBrenner/zagenda/backend/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var nonAlphanumeric = regexp.MustCompile(`[^a-z0-9]+`)

var accentReplacer = strings.NewReplacer(
	"á", "a", "à", "a", "ã", "a", "â", "a", "ä", "a",
	"é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i",
	"ó", "o", "ò", "o", "õ", "o", "ô", "o", "ö", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u",
	"ç", "c", "ñ", "n",
	"Á", "a", "À", "a", "Ã", "a", "Â", "a", "Ä", "a",
	"É", "e", "È", "e", "Ê", "e", "Ë", "e",
	"Í", "i", "Ì", "i", "Î", "i", "Ï", "i",
	"Ó", "o", "Ò", "o", "Õ", "o", "Ô", "o", "Ö", "o",
	"Ú", "u", "Ù", "u", "Û", "u", "Ü", "u",
	"Ç", "c", "Ñ", "n",
)

// slugify converts a business name into a URL-safe slug. Empty input falls back
// to "loja" so the slug column can never violate the NOT NULL constraint.
func slugify(name string) string {
	s := strings.TrimSpace(name)
	s = accentReplacer.Replace(s)
	s = strings.ToLower(s)
	s = nonAlphanumeric.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		return "loja"
	}
	return s
}

// generateUniqueSlug builds a slug from the tenant name and retries with a
// short UUID suffix if it already exists.
func generateUniqueSlug(db *gorm.DB, name string) string {
	base := slugify(name)
	candidate := base
	for i := 0; i < 10; i++ {
		var count int64
		db.Model(&models.Tenant{}).Where("slug = ?", candidate).Count(&count)
		if count == 0 {
			return candidate
		}
		candidate = base + "-" + uuidShortSuffix()
	}
	// Final deterministic fallback using a full UUID segment.
	return base + "-" + uuidShortSuffix()
}

func uuidShortSuffix() string {
	return uuid.Must(uuid.NewRandom()).String()[:8]
}
