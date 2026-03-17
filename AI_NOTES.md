# AI Usage Report

## AI Tools yang Digunakan

- **Google Gemini (Antigravity)** — AI coding assistant untuk pair programming, digunakan untuk scaffolding struktur awal project, pembuatan boilerplate CRUD, dan drafting CSS design system.

---

## 1 Prompt Paling Kompleks yang Digunakan

```
Buatkan implementasi lengkap fitur Stock Out dengan Two-Phase Commitment pattern untuk inventory system.

Requirements:
1. Stage 1 (Allocation/Draft): Ketika user membuat stock out baru, sistem harus:
   - Menerima inventory_id dan quantity sebagai input
   - Melakukan pengecekan apakah available stock (physical_stock - reserved_stock) mencukupi
   - Jika cukup, buat record stock_out dengan status DRAFT dan tambahkan reserved_stock pada inventory
   - Seluruh operasi harus atomic dalam satu database transaction dengan row-level locking (SELECT FOR UPDATE)
   - Jika salah satu step gagal, seluruh perubahan harus di-rollback

2. Stage 2 (Execution): Implement dua transisi:
   - DRAFT → IN_PROGRESS: Validasi status saat ini harus DRAFT, update status saja
   - IN_PROGRESS → DONE: Kurangi physical_stock dan reserved_stock secara bersamaan dalam satu transaction

3. Cancel/Rollback: Jika stock out di-cancel pada status apapun selain DONE:
   - Kembalikan reserved_stock ke inventory (rollback)
   - Update status ke CANCELLED
   - Pastikan tidak bisa cancel jika sudah DONE

4. Semua perubahan status harus:
   - Dicatat di tabel stock_out_log dengan from_status, to_status, dan timestamp
   - Menggunakan database transaction (sql.Tx) yang di-pass dari service ke repository
   - Row-level locking pada inventory row untuk mencegah race condition

5. Backend architecture: Gunakan pattern Repository + Service + Handler (Clean Architecture).
   Repository menerima *sql.Tx untuk operasi transaksional, Service yang memulai dan mengelola transaction lifecycle.

6. Frontend: Buat React page yang menampilkan:
   - Tabel stock out dengan status badge berwarna
   - Action buttons yang muncul sesuai status (DRAFT: Progress/Cancel, IN_PROGRESS: Done/Cancel)
   - Modal create yang menampilkan available stock dari inventory yang dipilih
   - Toast notification untuk success/error feedback

Gunakan Go (Gin framework) untuk backend, PostgreSQL, React dengan Zustand untuk state management.
```

**Mengapa prompt ini kompleks:**
Prompt ini mencakup multiple concern sekaligus — database transaction management, business logic (state machine), data integrity (row locking), error handling (rollback), dan full-stack implementation (backend + frontend). Ini membutuhkan pemahaman mendalam tentang Two-Phase Commitment pattern dan bagaimana mengimplementasikannya secara transaksional di level database.

---

## Modifikasi Manual untuk Best Practice

### Bagian yang Dimodifikasi: Transaction Handling pada Stock Out Service

**Masalah:** Kode awal yang dihasilkan AI untuk fungsi `StockOutService.Create()` **tidak** menggunakan database transaction. AI menjalankan operasi-operasi berikut secara terpisah (non-atomic):

```go
//  KODE AWAL AI (tanpa transaction - BERBAHAYA)
func (s *StockOutService) Create(req *model.CreateStockOutRequest) (*model.StockOut, error) {
    // 1. Cek inventory
    inv, err := s.inventoryRepo.GetByID(req.InventoryID)
    if err != nil {
        return nil, err
    }

    // 2. Cek available stock
    if inv.AvailableStock < req.Quantity {
        return nil, ErrInsufficientStock
    }

    // 3. Buat stock out record
    item, err := s.stockOutRepo.Create(req)
    if err != nil {
        return nil, err
    }

    // 4. Reserve stock
    err = s.inventoryRepo.AddReservedStock(req.InventoryID, req.Quantity)
    if err != nil {
        return nil, err  // Stock out sudah terbuat tapi reserved belum terupdate!
    }

    return item, nil
}
```

**Masalah Critical:**
1. **Race Condition:** Antara pengecekan stok (step 2) dan pembuatan record (step 3), thread lain bisa mengambil stok yang sama — menyebabkan **overselling**.
2. **Partial Failure:** Jika step 4 (`AddReservedStock`) gagal, stock out record sudah terbuat di step 3 tapi inventory belum terupdate — data menjadi **inkonsisten**.
3. **Tidak ada Row Locking:** Tanpa `SELECT FOR UPDATE`, multiple concurrent requests bisa membaca available stock yang sama dan membuat duplikat reservasi.

**Solusi yang Saya Terapkan:**

```go
//  KODE SETELAH MODIFIKASI (dengan transaction + row locking)
func (s *StockOutService) Create(req *model.CreateStockOutRequest) (*model.StockOut, error) {
    tx, err := s.db.Begin()
    if err != nil {
        return nil, fmt.Errorf("failed to begin transaction: %w", err)
    }
    defer func() {
        if err != nil {
            tx.Rollback()  // Automatic rollback jika ada error
        }
    }()

    // 1. Lock inventory row dan cek available stock (SELECT FOR UPDATE)
    inv, err := s.inventoryRepo.GetByIDTx(tx, req.InventoryID)
    if err != nil {
        return nil, fmt.Errorf("inventory not found: %w", err)
    }

    // 2. Cek available stock (dalam konteks transaction yang sama)
    if inv.AvailableStock < req.Quantity {
        return nil, ErrInsufficientStock
    }

    // 3. Buat DRAFT stock out (dalam transaction)
    item, err := s.stockOutRepo.CreateTx(tx, req)
    if err != nil {
        return nil, fmt.Errorf("failed to create stock out: %w", err)
    }

    // 4. Reserve stock (dalam transaction yang sama)
    err = s.inventoryRepo.AddReservedStockTx(tx, req.InventoryID, req.Quantity)
    if err != nil {
        return nil, fmt.Errorf("failed to reserve stock: %w", err)
    }

    // 5. Log creation (dalam transaction)
    err = s.stockOutRepo.CreateLogTx(tx, item.ID, "", "DRAFT", "Stock out draft created, stock reserved")
    if err != nil {
        return nil, fmt.Errorf("failed to create log: %w", err)
    }

    // Semua berhasil, commit transaction
    if err = tx.Commit(); err != nil {
        return nil, fmt.Errorf("failed to commit transaction: %w", err)
    }

    return item, nil
}
```

**Perubahan kunci yang diterapkan:**

| Aspek | Sebelum (AI) | Sesudah (Manual) |
|-------|-------------|-----------------|
| Transaction | Tidak ada | `db.Begin()` + `tx.Commit()` / `tx.Rollback()` |
| Row Locking | Tidak ada | `SELECT ... FOR UPDATE` via `GetByIDTx(tx, id)` |
| Atomicity | Operasi terpisah | Semua dalam 1 transaction |
| Error Handling | Return error saja | `defer tx.Rollback()` otomatis |
| Repository Methods | Non-transaksional | Method `*Tx()` menerima `*sql.Tx` parameter |

**Best Practice yang diterapkan:**
1. **Database Transaction** — Semua operasi yang harus atomik dibungkus dalam `sql.Tx`
2. **Pessimistic Locking** — `SELECT FOR UPDATE` mencegah concurrent read yang bisa menyebabkan race condition
3. **Deferred Rollback** — `defer tx.Rollback()` memastikan rollback otomatis jika ada panic atau error yang tidak ter-handle
4. **Transaction Propagation** — `*sql.Tx` di-pass ke repository layer agar semua operasi berjalan dalam konteks transaction yang sama
