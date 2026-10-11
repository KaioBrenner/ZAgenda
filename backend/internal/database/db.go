package database

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/KaioBrenner/zagenda/backend/internal/models"
	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func BuildDSN() string {
	host := envOrDefault("DB_HOST", "localhost")
	port := envOrDefault("DB_PORT", "5432")
	user := envOrDefault("DB_USER", "zagenda")
	password := envOrDefault("DB_PASSWORD", "zagenda")
	dbname := envOrDefault("DB_NAME", "zagenda_db")
	sslmode := envOrDefault("DB_SSLMODE", "disable")

	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbname, sslmode,
	)
}

func Connect(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql db: %w", err)
	}

	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	return db, nil
}

func AutoMigrate(db *gorm.DB) error {
	if err := renameWhatsAppColumns(db); err != nil {
		return err
	}

	// Pre-add the slug column as nullable so existing rows can be backfilled
	// before GORM enforces the NOT NULL constraint.
	if err := ensureTenantSlugColumn(db); err != nil {
		return err
	}

	if err := backfillTenantSlugs(db); err != nil {
		return err
	}

	return db.AutoMigrate(
		&models.Tenant{},
		&models.Professional{},
		&models.Service{},
		&models.Customer{},
		&models.Appointment{},
	)
}

// ensureTenantSlugColumn adds the slug column as nullable when it does not
// exist yet. GORM will later enforce NOT NULL and the unique index once the
// backfill has run.
func ensureTenantSlugColumn(db *gorm.DB) error {
	hasSlug, err := postgresColumnExists(db, "tenants", "slug")
	if err != nil {
		return err
	}
	if hasSlug {
		return nil
	}
	return db.Exec(`ALTER TABLE tenants ADD COLUMN slug text`).Error
}

// backfillTenantSlugs generates slugs for existing rows that were created before
// the slug column existed. This keeps the unique index from colliding on empty
// strings during the first migration.
func backfillTenantSlugs(db *gorm.DB) error {
	var tenants []models.Tenant
	if err := db.Where("slug = ? OR slug IS NULL", "").Find(&tenants).Error; err != nil {
		return fmt.Errorf("load tenants without slug: %w", err)
	}

	for _, tenant := range tenants {
		slug := generateUniqueTenantSlug(db, tenant.Name)
		if err := db.Model(&tenant).Update("slug", slug).Error; err != nil {
			return fmt.Errorf("backfill slug for tenant %s: %w", tenant.ID, err)
		}
	}

	return nil
}

// generateUniqueTenantSlug is a minimal copy of handlers.generateUniqueSlug so
// the migration package does not depend on the handlers package.
func generateUniqueTenantSlug(db *gorm.DB, name string) string {
	base := fallbackSlugify(name)
	candidate := base
	for i := 0; i < 10; i++ {
		var count int64
		db.Model(&models.Tenant{}).Where("slug = ?", candidate).Count(&count)
		if count == 0 {
			return candidate
		}
		candidate = base + "-" + uuidShortSuffix()
	}
	return base + "-" + uuidShortSuffix()
}

func fallbackSlugify(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	s = strings.NewReplacer(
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
	).Replace(s)
	re := regexp.MustCompile(`[^a-z0-9]+`)
	s = re.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		return "loja"
	}
	return s
}

func uuidShortSuffix() string {
	return uuid.Must(uuid.NewRandom()).String()[:8]
}

// GORM inflects WhatsApp as whats_app_*; rename leftover columns from the first migrate.
func renameWhatsAppColumns(db *gorm.DB) error {
	renames := [][2]string{
		{"whats_app_instance_name", "whatsapp_instance_name"},
		{"whats_app_connected", "whatsapp_connected"},
	}
	for _, pair := range renames {
		oldName, newName := pair[0], pair[1]
		hasOld, err := postgresColumnExists(db, "tenants", oldName)
		if err != nil {
			return err
		}
		hasNew, err := postgresColumnExists(db, "tenants", newName)
		if err != nil {
			return err
		}
		if hasOld && !hasNew {
			stmt := fmt.Sprintf("ALTER TABLE tenants RENAME COLUMN %s TO %s", oldName, newName)
			if err := db.Exec(stmt).Error; err != nil {
				return fmt.Errorf("rename %s: %w", newName, err)
			}
		}
	}
	return nil
}

func postgresColumnExists(db *gorm.DB, table, column string) (bool, error) {
	var count int64
	err := db.Raw(
		`SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = CURRENT_SCHEMA() AND table_name = ? AND column_name = ?`,
		table, column,
	).Scan(&count).Error
	if err != nil {
		return false, fmt.Errorf("check column %s.%s: %w", table, column, err)
	}
	return count > 0, nil
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
