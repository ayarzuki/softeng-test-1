# Smart Inventory Core System

Sistem manajemen stok (inventory) yang dibangun dengan arsitektur modern fullstack menggunakan **Go (Gin)** untuk Backend dan **React (Vite + Zustand)** untuk Frontend, serta **PostgreSQL** sebagai database dan **Docker** untuk containerization.

## Cara Menjalankan Aplikasi

### Prasyarat
- [Docker](https://www.docker.com/get-started) & Docker Compose terinstall

### Menjalankan dengan Docker (Recommended)

```bash
# Clone repository
git clone <repository-url>
cd tclgroup

# Jalankan seluruh stack (PostgreSQL + Backend + Frontend)
docker-compose up --build

# Akses aplikasi:
# Frontend: http://localhost:3000
# Backend API: http://localhost:8080/api
```

### Menghentikan Aplikasi

```bash
docker-compose down

# Untuk menghapus data database juga:
docker-compose down -v
```

---

##  Arsitektur

### Arsitektur Keseluruhan

```
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│    Frontend      │     │    Backend       │     │   PostgreSQL    │
│  React + Vite    │────▶│   Go + Gin      │────▶│   Database      │
│  Port: 3000      │     │   Port: 8080    │     │   Port: 5432    │
│  (Nginx Proxy)   │     │                 │     │                 │
└─────────────────┘     └─────────────────┘     └─────────────────┘
       │                        │
       │  /api/* proxy ────────▶│
       │                        │
```

### Backend Architecture (Layered / Clean Architecture)

```
backend/
├── cmd/main.go                    # Entry point
├── internal/
│   ├── config/                    # Konfigurasi DB & Environment
│   │   ├── config.go              # Environment loader
│   │   └── database.go            # DB connection + migrations
│   ├── model/                     # Domain models & DTOs
│   │   └── model.go
│   ├── middleware/                 # HTTP middleware
│   │   └── cors.go
│   ├── repository/                # Data access layer (SQL queries)
│   │   ├── inventory_repo.go
│   │   ├── stock_in_repo.go
│   │   ├── stock_out_repo.go
│   │   └── report_repo.go
│   ├── service/                   # Business logic layer
│   │   ├── errors.go
│   │   ├── inventory_svc.go
│   │   ├── stock_in_svc.go        # State machine: CREATED→IN_PROGRESS→DONE
│   │   ├── stock_out_svc.go       # Two-Phase Commit implementation
│   │   └── report_svc.go
│   └── handler/                   # HTTP handlers (controllers)
│       ├── inventory_handler.go
│       ├── stock_in_handler.go
│       ├── stock_out_handler.go
│       └── report_handler.go
```

**Prinsip yang diterapkan:**
- **SOLID**: Single Responsibility (setiap layer punya tanggung jawab jelas), Dependency Inversion (handler → service → repository)
- **DRY**: Shared models, reusable transactional methods di repository layer

### Frontend Architecture

```
frontend/
├── src/
│   ├── main.jsx           # React entry point
│   ├── App.jsx            # Router + Layout (Sidebar navigation)
│   ├── index.css          # Design system (CSS variables, dark theme)
│   ├── api.js             # Axios API client layer
│   ├── store.js           # Zustand state management (4 stores)
│   └── pages/
│       ├── InventoryPage.jsx   # CRUD + filter + stock adjustment
│       ├── StockInPage.jsx     # Status transitions UI
│       ├── StockOutPage.jsx    # Two-phase commit UI
│       └── ReportPage.jsx      # Transaction reports + detail modal
```

### Database Schema

```sql
-- inventory: Master data barang
-- stock_in: Transaksi barang masuk (CREATED → IN_PROGRESS → DONE)
-- stock_in_log: History perubahan status stock_in
-- stock_out: Transaksi barang keluar (DRAFT → IN_PROGRESS → DONE)
-- stock_out_log: History perubahan status stock_out
```

Key concepts:
- **Physical Stock** = total barang fisik di gudang
- **Reserved Stock** = barang yang sudah dialokasikan (stock out DRAFT/IN_PROGRESS)
- **Available Stock** = Physical Stock - Reserved Stock (yang bisa diambil)

### Alur Bisnis Stock Out (Two-Phase Commitment)

```
Stage 1 - Allocation:
  ┌───────┐     Check available stock     ┌──────────┐
  │CREATE │────────────────────────────▶  │  DRAFT   │
  └───────┘     Reserve stock             │(Allocated)│
                                          └──────────┘
Stage 2 - Execution:
  ┌──────────┐                    ┌─────────────┐
  │  DRAFT   │───────────────────▶│ IN_PROGRESS │
  └──────────┘                    └─────────────┘
                                         │
                    ┌────────────────────┤
                    │                     │
              ┌─────▼─────┐        ┌─────▼─────┐
              │    DONE    │        │ CANCELLED │
              │(deduct     │        │(rollback  │
              │ stock)     │        │ reserved) │
              └───────────┘        └───────────┘
```

---

##  API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/inventory` | List inventory (filter: name, sku, customer) |
| GET | `/api/inventory/:id` | Get inventory detail |
| POST | `/api/inventory` | Create inventory item |
| PUT | `/api/inventory/:id` | Update inventory item |
| PUT | `/api/inventory/:id/adjust` | Adjust stock quantity |
| GET | `/api/stock-in` | List stock in transactions |
| POST | `/api/stock-in` | Create stock in |
| PUT | `/api/stock-in/:id/progress` | Move to IN_PROGRESS |
| PUT | `/api/stock-in/:id/done` | Move to DONE (add physical stock) |
| PUT | `/api/stock-in/:id/cancel` | Cancel stock in |
| GET | `/api/stock-out` | List stock out transactions |
| POST | `/api/stock-out` | Create stock out (DRAFT + reserve) |
| PUT | `/api/stock-out/:id/progress` | Move to IN_PROGRESS |
| PUT | `/api/stock-out/:id/done` | Move to DONE (deduct stock) |
| PUT | `/api/stock-out/:id/cancel` | Cancel (rollback reserved) |
| GET | `/api/reports/stock-in` | Stock in report (DONE only) |
| GET | `/api/reports/stock-out` | Stock out report (DONE only) |
| GET | `/api/reports/transactions/:id` | Transaction detail with logs |

---

##  Docker Architecture

```yaml
Services:
  postgres:    PostgreSQL 15 (Alpine) - Database
  backend:     Go 1.21 (Alpine) - REST API server
  frontend:    Node 18 (build) + Nginx (serve) - SPA + API proxy
```

Semua service terhubung dalam Docker network `inventory-net`. Frontend nginx melakukan proxy pass ke backend untuk `/api/*` routes.
