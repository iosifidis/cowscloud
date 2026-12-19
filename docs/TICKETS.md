# Backlog Υλοποίησης — CowsCloud

Κάθε ticket εκτελείται σειριακά στο Antigravity IDE με υποχρεωτικό κύκλο **Code <-> QA (tests + build)**.

- [ ] **TICKET-01: Project Setup, SQLite Schema & `/health`**
  - Δομή `backend/` (Go) και `frontend/` (Vite/React/TS/Tailwind).
  - SQLite migrations από `ARCHITECTURE.md`, WAL mode, seed προεπιλεγμένων `farm_settings` και αρχικού `admin` user.
  - Endpoint `GET /health` και βασικά integration tests.
- [ ] **TICKET-02: Authentication & RBAC Middleware**
  - Password hashing (`bcrypt`), login/logout/me endpoints, RBAC middleware για `admin`, `farmer`, `worker`, `vet`.
  - Διαχείριση χρηστών (`/api/v1/users`) για τον `admin`.
- [ ] **TICKET-03: Cows, Pedigree & Notes API**
  - CRUD + search + soft-archive για αγελάδες, αποθήκευση γενεαλογίας 2 γενεών, καταχώρηση/ανάκτηση παρατηρήσεων.
- [ ] **TICKET-04: Reproduction & Lactation Events API**
  - Endpoints για τοκετούς (`calvings`), Τ.Σ. (`inseminations` + ενημέρωση αποτελέσματος εγκυμοσύνης) και γαλακτικές περιόδους (`lactations`) με χρονολογικούς ελέγχους.
- [ ] **TICKET-05: Daily Alerts Engine (9 Κανόνες)**
  - Υλοποίηση `GET /api/v1/alerts` με ακριβείς ημερολογιακές διαφορές (δίσεκτα έτη) και unit tests για κάθε μια από τις 9 κατηγορίες.
- [ ] **TICKET-06: Reproductive KPIs & Analytics Engine**
  - Υλοποίηση `historical` και `projected` δεικτών (`MDTSP`, `MDTS`, `SPS`, `CI`, χαμένες ημέρες, ηλικία 1ου τοκετού, ποσοστό σύλληψης, κατανομή `SI` με σωστά κλειστά όρια) + unit tests.
- [ ] **TICKET-07: CSV Exports & Settings API**
  - Endpoints εξαγωγής CSV (`cows.csv`, `alerts.csv`) και διαμόρφωσης ορίων ειδοποιήσεων (`farm_settings`).
- [ ] **TICKET-08: Frontend UI Shell, Auth & Mobile-First Navigation**
  - Ενσωμάτωση mockups από `docs/mockups/`, login screen, responsive bottom bar (mobile) / sidebar (desktop) με μεγάλα touch buttons.
- [ ] **TICKET-09: Frontend Dashboard, Cows List & Cow Detail**
  - Οθόνες ημερήσιων ειδοποιήσεων, λίστα/αναζήτηση αγελάδων, πλήρης καρτέλα ζώου με γρήγορες φόρμες καταχώρησης Τ.Σ./τοκετού/γαλακτομέτρησης/παρατήρησης.
- [ ] **TICKET-10: Frontend Analytics, Print/PDF & Admin Settings**
  - Γραφήματα KPI (Recharts), print-friendly CSS για αναφορές PDF, σελίδες χρηστών & ρυθμίσεων.
- [ ] **TICKET-11: Docker, Caddy & Release Readiness**
  - Multi-stage `Dockerfile` (`amd64`/`arm64`), `docker-compose.yml`, `.env.example`, `README.md`.
