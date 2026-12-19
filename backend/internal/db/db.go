package db

import (
	"context"
	"crypto/rand"
	"database/sql"
	"database/sql/driver"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"modernc.org/sqlite"
)

func init() {
	_ = sqlite.RegisterDeterministicScalarFunction("ulower", 1, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		if len(args) == 0 || args[0] == nil {
			return "", nil
		}
		if s, ok := args[0].(string); ok {
			return strings.ToLower(s), nil
		}
		return fmt.Sprint(args[0]), nil
	})
}

const defaultDBPath = "./data/cowscloud.db"

// setting represents a key-value pair in farm_settings.
type setting struct {
	Key   string
	Value string
}

// defaultSettings holds the 9 daily alert thresholds and gestation defaults from SPEC.md.
var defaultSettings = []setting{
	{Key: "heifer_estrus_min_days", Value: "420"},
	{Key: "postpartum_estrus_min_days", Value: "25"},
	{Key: "postpartum_estrus_max_days", Value: "35"},
	{Key: "post_ai_estrus_min_days", Value: "18"},
	{Key: "post_ai_estrus_max_days", Value: "24"},
	{Key: "first_ai_min_days", Value: "45"},
	{Key: "first_ai_max_days", Value: "71"},
	{Key: "delayed_ai_min_days", Value: "72"},
	{Key: "delayed_ai_max_days", Value: "110"},
	{Key: "preg_check_min_days", Value: "60"},
	{Key: "preg_check_max_days", Value: "75"},
	{Key: "abnormal_cycle_min_days", Value: "18"},
	{Key: "abnormal_cycle_max_days", Value: "24"},
	{Key: "dry_off_min_days", Value: "210"},
	{Key: "dry_off_max_days", Value: "270"},
	{Key: "calving_due_min_days", Value: "250"},
	{Key: "calving_due_max_days", Value: "290"},
	{Key: "gestation_days", Value: "270"},
}

// Open opens a SQLite database at dbPath (or DB_PATH env var, defaulting to ./data/cowscloud.db),
// creates its parent directory if needed, and configures WAL mode, busy_timeout, and foreign keys.
func Open(dbPath string) (*sql.DB, error) {
	if dbPath == "" {
		dbPath = os.Getenv("DB_PATH")
	}
	if dbPath == "" {
		dbPath = defaultDBPath
	}

	dir := filepath.Dir(dbPath)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create db directory: %w", err)
		}
	}

	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)", dbPath)
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	// Single writer connection prevents SQLITE_BUSY under concurrent writes.
	conn.SetMaxOpenConns(1)

	if err := conn.Ping(); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	// Explicitly apply pragmas to ensure active state.
	for _, pragma := range []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA busy_timeout=5000;",
		"PRAGMA foreign_keys=ON;",
	} {
		if _, err := conn.Exec(pragma); err != nil {
			_ = conn.Close()
			return nil, fmt.Errorf("exec %s: %w", pragma, err)
		}
	}

	return conn, nil
}

// Migrate runs idempotent DDL statements for all tables defined in docs/ARCHITECTURE.md.
func Migrate(ctx context.Context, conn *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT UNIQUE NOT NULL,
			password_hash TEXT NOT NULL,
			full_name TEXT NOT NULL,
			role TEXT NOT NULL CHECK (role IN ('admin','farmer','worker','vet')),
			is_active INTEGER NOT NULL DEFAULT 1,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS cows (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			ear_tag TEXT UNIQUE NOT NULL,
			name TEXT,
			breed_code INTEGER,
			birth_date TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active','dry','archived')),
			sire_code TEXT,
			sire_name TEXT,
			dam_code TEXT,
			dam_name TEXT,
			archived_at DATETIME,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS pedigree (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			cow_id INTEGER NOT NULL REFERENCES cows(id) ON DELETE CASCADE,
			relation TEXT NOT NULL CHECK (relation IN ('sire','paternal_grandsire','paternal_granddam','dam','maternal_grandsire','maternal_granddam')),
			code TEXT,
			name TEXT,
			breed_code INTEGER,
			birth_date TEXT,
			genetic_index REAL,
			UNIQUE(cow_id, relation)
		);`,
		`CREATE TABLE IF NOT EXISTS calvings (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			cow_id INTEGER NOT NULL REFERENCES cows(id) ON DELETE CASCADE,
			cycle_number INTEGER NOT NULL,
			calving_date TEXT NOT NULL,
			multiplicity INTEGER NOT NULL DEFAULT 1,
			male_calf_1_code TEXT,
			male_calf_2_code TEXT,
			female_calf_1_code TEXT,
			female_calf_2_code TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(cow_id, cycle_number)
		);`,
		`CREATE TABLE IF NOT EXISTS inseminations (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			cow_id INTEGER NOT NULL REFERENCES cows(id) ON DELETE CASCADE,
			cycle_number INTEGER NOT NULL,
			ai_date TEXT NOT NULL,
			bull_code TEXT,
			bull_name TEXT,
			pregnancy_result TEXT DEFAULT 'pending' CHECK (pregnancy_result IN ('pending','confirmed','negative')),
			recorded_by INTEGER REFERENCES users(id),
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS lactations (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			cow_id INTEGER NOT NULL REFERENCES cows(id) ON DELETE CASCADE,
			lactation_number INTEGER NOT NULL,
			milk_305_kg REAL,
			fat_305_kg REAL,
			fat_305_pct REAL,
			protein_305_kg REAL,
			protein_305_pct REAL,
			actual_days INTEGER,
			actual_milk_kg REAL,
			actual_fat_kg REAL,
			actual_fat_pct REAL,
			actual_protein_kg REAL,
			actual_protein_pct REAL,
			UNIQUE(cow_id, lactation_number)
		);`,
		`CREATE TABLE IF NOT EXISTS notes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			cow_id INTEGER NOT NULL REFERENCES cows(id) ON DELETE CASCADE,
			author_id INTEGER REFERENCES users(id),
			content TEXT NOT NULL,
			note_date TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS farm_settings (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		);`,
	}

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin migration tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	for _, stmt := range stmts {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("exec migration: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migration tx: %w", err)
	}
	return nil
}

// Seed populates default farm_settings (idempotently) and creates an initial admin user
// when the users table is empty.
func Seed(ctx context.Context, conn *sql.DB) error {
	for _, s := range defaultSettings {
		if _, err := conn.ExecContext(
			ctx,
			`INSERT OR IGNORE INTO farm_settings (key, value) VALUES (?, ?)`,
			s.Key, s.Value,
		); err != nil {
			return fmt.Errorf("seed farm_setting %s: %w", s.Key, err)
		}
	}

	var userCount int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&userCount); err != nil {
		return fmt.Errorf("count users: %w", err)
	}
	if userCount > 0 {
		return nil
	}

	username := os.Getenv("ADMIN_USERNAME")
	if username == "" {
		username = "admin"
	}

	password := os.Getenv("ADMIN_PASSWORD")
	generated := false
	if password == "" {
		var err error
		password, err = generateRandomPassword(16)
		if err != nil {
			return fmt.Errorf("generate admin password: %w", err)
		}
		generated = true
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash admin password: %w", err)
	}

	if _, err := conn.ExecContext(
		ctx,
		`INSERT INTO users (username, password_hash, full_name, role, is_active) VALUES (?, ?, ?, 'admin', 1)`,
		username, string(hash), "Διαχειριστής",
	); err != nil {
		return fmt.Errorf("insert admin user: %w", err)
	}

	if generated {
		log.Printf("WARNING: ADMIN_PASSWORD not set. Seeded initial admin user %q with generated one-time password: %s", username, password)
	}
	return nil
}

func generateRandomPassword(numBytes int) (string, error) {
	buf := make([]byte, numBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
