# CowsCloud

Σύγχρονη, ελαφριά web εφαρμογή διαχείρισης αγελαδοτροφικής μονάδας γαλακτοπαραγωγής, σχεδιασμένη για χρήση τόσο στον στάβλο (mobile-first) όσο και στο γραφείο (tablet/desktop). Αντικαθιστά το legacy σύστημα GW-BASIC (Τ.Ε.Ι. Θεσσαλονίκης), διορθώνοντας τους ημερολογιακούς/μαθηματικούς υπολογισμούς και προσθέτοντας RBAC, οπτικοποίηση KPIs, εξαγωγές CSV (UTF-8 BOM) και εκτύπωση PDF.

## Βασικά Χαρακτηριστικά
- **Διαχείριση Κοπαδιού & Γενεαλογίας 2 Γενεών**: Καταχώρηση, αναζήτηση (με πλήρη υποστήριξη ελληνικών), επεξεργασία και soft-archive αγελάδων.
- **Αναπαραγωγή & Γαλακτοπαραγωγή**: Απεριόριστοι τοκετοί, Τ.Σ. με επιβεβαίωση εγκυμοσύνης, γαλακτικές περίοδοι (305 ημ. & πραγματικές) και χρονολογικοί έλεγχοι.
- **Μηχανή 9 Ημερήσιων Ειδοποιήσεων**: Ακριβής υπολογισμός σε ημερολογιακές ημέρες (συμπεριλαμβανομένων δίσεκτων ετών) με παραμετροποιήσιμα όρια.
- **Αναπαραγωγικοί Δείκτες (KPIs)**: Ιστορικοί και προβλεπόμενοι δείκτες (`Μ.Δ.Τ.Σπ.`, `Σπ/Σ`, `Μ.Δ.Τ.Σ.`, `CI`, χαμένες/κερδισμένες ημέρες, ηλικία 1ου τοκετού, ποσοστό σύλληψης και γράφημα κατανομής `SI`).
- **RBAC & Ασφάλεια**: 4 ρόλοι (`admin`, `farmer`, `worker`, `vet`), bcrypt passwords, HMAC-SHA256 HttpOnly sessions, parameterized SQL queries.
- **Εξαγωγές & Εκτύπωση**: UTF-8 BOM CSV (με προστασία CSV Injection) και print-friendly CSS για PDF.

## Tech Stack
- **Backend**: Go (`net/http`), pure-Go SQLite (`modernc.org/sqlite` σε WAL mode)
- **Frontend**: React 19, TypeScript, Vite, Tailwind CSS (Light & Dark Mode), Recharts, Lucide Icons
- **Deployment**: Multi-stage Docker (`amd64` & `arm64` / Raspberry Pi), Docker Compose, Caddy

## Γρήγορη Εκκίνηση με Docker Compose

### 1. Προετοιμασία `.env`
```bash
cp .env.example .env
# Δημιουργήστε τυχαίο JWT_SECRET:
openssl rand -hex 32
```
Συμπληρώστε `JWT_SECRET` και `ADMIN_PASSWORD` στο `.env`.

### 2α. Cloud VM με Caddy (HTTPS)
1. Δημιουργήστε το εξωτερικό δίκτυο `web` (αν δεν υπάρχει ήδη):
   ```bash
   docker network create web
   ```
2. Προσθέστε το block από το [Caddyfile.example](file:///home/iosifidis/Development/cowscloud/Caddyfile.example) στο `Caddyfile` σας.
3. Εκκινήστε την εφαρμογή:
   ```bash
   docker compose up -d --build
   ```

### 2β. Τοπικό Δίκτυο / Raspberry Pi (HTTP LAN)
1. Στο `.env`, θέστε `COOKIE_SECURE=false`.
2. Στο `docker-compose.yml`, ξεσχολιάστε το `ports: - "8080:8080"`.
3. Εκκινήστε:
   ```bash
   docker compose up -d --build
   ```
   Η εφαρμογή θα είναι διαθέσιμη στο `http://<IP-του-Raspberry-Pi>:8080`.

## Τοπική Ανάπτυξη (Development)

**Backend:**
```bash
cd backend
export ADMIN_PASSWORD="dev-password-123"
go run ./cmd/server
```

**Frontend (σε 2ο τερματικό):**
```bash
cd frontend
npm install
npm run dev
```
Ο Vite dev server (πόρτα `5173`) προωθεί αυτόματα τα `/api` και `/health` στο `http://localhost:8080`.

## Μεταβλητές Περιβάλλοντος

| Μεταβλητή | Προεπιλογή | Περιγραφή |
| :--- | :--- | :--- |
| `PORT` | `8080` | Θύρα ακρόασης HTTP server |
| `DB_PATH` | `./data/cowscloud.db` | Διαδρομή αρχείου SQLite |
| `DATA_DIR` | `./data` | Φάκελος host για Docker bind-mount |
| `STATIC_DIR` | `./static` | Φάκελος στατικών αρχείων frontend |
| `JWT_SECRET` | *(τυχαίο σε dev)* | Μυστικό κλειδί υπογραφής JWT (`>= 32` bytes) |
| `ADMIN_USERNAME` | `admin` | Όνομα αρχικού διαχειριστή |
| `ADMIN_PASSWORD` | *(τυχαίο σε dev)* | Κωδικός αρχικού διαχειριστή |
| `COOKIE_SECURE` | `true` | `true` για HTTPS, `false` για τοπικό HTTP |

## Backup & Restore Βάσης Δεδομένων (WAL Mode)

Επειδή η SQLite λειτουργεί σε `WAL` mode, **μην** αντιγράφετε σκέτο το `.db` αρχείο ενώ γράφει η εφαρμογή (μπορεί να λείπουν δεδομένα από το `-wal`).

- **Ασφαλές Online Backup:**
  ```bash
  sqlite3 ./data/cowscloud.db ".backup './backups/cowscloud-$(date +%F).db'"
  ```
- **Restore:**
  ```bash
  docker compose stop cowscloud
  cp ./backups/cowscloud-YYYY-MM-DD.db ./data/cowscloud.db
  rm -f ./data/cowscloud.db-wal ./data/cowscloud.db-shm
  docker compose start cowscloud
  ```

## Έλεγχοι Ποιότητας (QA)
```bash
cd backend && go vet ./... && go test -v ./...
cd frontend && npm run build
```

## Άδεια Χρήσης
Το CowsCloud διατίθεται υπό την άδεια **GNU Affero General Public License v3.0 (AGPL-3.0)**. Δείτε το αρχείο [LICENSE](file:///home/iosifidis/Development/cowscloud/LICENSE) για περισσότερες λεπτομέρειες.
