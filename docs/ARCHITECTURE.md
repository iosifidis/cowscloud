# Αρχιτεκτονική Συστήματος — CowsCloud

## 1. Tech Stack & Runtime
- **Backend:** Go 1.23+, HTTP router (`chi` ή stdlib `net/http`), JWT/Session cookie auth (bcrypt passwords), `modernc.org/sqlite` ή `mattn/go-sqlite3` (WAL mode, `busy_timeout=5000`, foreign keys ON).
- **Frontend:** React 19 + TypeScript + Vite + Tailwind CSS + Recharts (γραφήματα KPI) + Lucide icons. Το built frontend (`dist/`) σερβίρεται απευθείας από το Go binary ή μέσω Caddy.
- **Containerization:** Multi-stage `Dockerfile` (non-root user, υποστήριξη `linux/amd64` και `linux/arm64` για Raspberry Pi). `docker-compose.yml` με bind mount `/mnt/data/cowscloud:/data` για τη SQLite DB και εξωτερικό δίκτυο `web` για Caddy.

## 2. Κλειδωμένο Data Model (SQLite Schema)

```sql
CREATE TABLE users (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  username TEXT UNIQUE NOT NULL,
  password_hash TEXT NOT NULL,
  full_name TEXT NOT NULL,
  role TEXT NOT NULL CHECK (role IN ('admin','farmer','worker','vet')),
  is_active INTEGER NOT NULL DEFAULT 1,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE cows (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  ear_tag TEXT UNIQUE NOT NULL,         -- Κωδικός ζώου (KOD#)
  name TEXT,
  breed_code INTEGER,
  birth_date TEXT NOT NULL,             -- YYYY-MM-DD
  status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active','dry','archived')),
  sire_code TEXT,
  sire_name TEXT,
  dam_code TEXT,
  dam_name TEXT,
  archived_at DATETIME,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE pedigree (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  cow_id INTEGER NOT NULL REFERENCES cows(id) ON DELETE CASCADE,
  relation TEXT NOT NULL CHECK (relation IN ('sire','paternal_grandsire','paternal_granddam','dam','maternal_grandsire','maternal_granddam')),
  code TEXT,
  name TEXT,
  breed_code INTEGER,
  birth_date TEXT,
  genetic_index REAL,
  UNIQUE(cow_id, relation)
);

CREATE TABLE calvings (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  cow_id INTEGER NOT NULL REFERENCES cows(id) ON DELETE CASCADE,
  cycle_number INTEGER NOT NULL,
  calving_date TEXT NOT NULL,           -- YYYY-MM-DD
  multiplicity INTEGER NOT NULL DEFAULT 1,
  male_calf_1_code TEXT,
  male_calf_2_code TEXT,
  female_calf_1_code TEXT,
  female_calf_2_code TEXT,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  UNIQUE(cow_id, cycle_number)
);

CREATE TABLE inseminations (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  cow_id INTEGER NOT NULL REFERENCES cows(id) ON DELETE CASCADE,
  cycle_number INTEGER NOT NULL,        -- 1 = μοσχίδα, k+1 = μετά τον k-οστό τοκετό
  ai_date TEXT NOT NULL,                -- YYYY-MM-DD
  bull_code TEXT,
  bull_name TEXT,
  pregnancy_result TEXT DEFAULT 'pending' CHECK (pregnancy_result IN ('pending','confirmed','negative')),
  recorded_by INTEGER REFERENCES users(id),
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE lactations (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  cow_id INTEGER NOT NULL REFERENCES cows(id) ON DELETE CASCADE,
  lactation_number INTEGER NOT NULL,    -- 1, 2, 3...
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
);

CREATE TABLE notes (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  cow_id INTEGER NOT NULL REFERENCES cows(id) ON DELETE CASCADE,
  author_id INTEGER REFERENCES users(id),
  content TEXT NOT NULL,
  note_date TEXT NOT NULL,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE farm_settings (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);
