# 🎬 Cinema Booking System (MVP)

A backend-focused cinema booking system built in Go, designed with **clean architecture principles**, **domain-driven thinking**, and **real-world system constraints** in mind.

This project is not just about features — it is about **correct modeling of state, concurrency, and consistency**.

---

## 🚀 Project Goals

* Build a realistic cinema booking backend from scratch
* Model **domain boundaries clearly**
* Handle **seat locking and booking correctly under concurrency**
* Understand **transactions vs side effects**
* Modular monolith, microservice-ready

---

## 🧠 Core Design Philosophy

> Service = orchestration
> Repository = consistency
> Database = source of truth

---

## 🏗️ Project Structure

```
cinema-booking-system/
├── cmd/                # Application entry points
│   └── api/
│       └── main.go
│
├── internal/           # Core business logic
│   ├── movies/
│   ├── shows/
│   ├── seats/
│   ├── booking/
│   └── platform/
│
├── docs/               # Architecture notes
├── migrations/         # DB schema (future)
├── go.mod
└── README.md
```

### Why this layout?

* `cmd/` → deployable applications
* `internal/` → protected domain logic
* `platform/` → shared infrastructure

---

## ⚠️ Concurrency & Consistency

### The Core Problem

Without proper design:

```
Request A: sees seat free
Request B: sees seat free
→ both book the same seat ❌
```

This is a **race condition (TOCTOU)**.

---

## ✅ Solution: Database-Level Atomicity

Seat locking is handled **atomically in the repository layer**.

```sql
UPDATE seats
SET status = 'LOCKED'
WHERE ...
```

Inside a transaction:

```
BEGIN
UPDATE seats ...
CHECK RowsAffected
IF mismatch → ROLLBACK
ELSE → COMMIT
```

### Guarantees:

* ✅ Atomicity — all seats locked or none
* ✅ Isolation — concurrent requests are safe
* ✅ Consistency — no partial updates
* ✅ Durability — changes persist after commit

---

## ⚙️ Transactions vs External Side Effects

### What transactions handle well:

* booking creation
* seat locking
* internal state updates

### What transactions CANNOT handle:

* payment providers
* emails
* external services

---

## 🔁 Compensation Strategy (MVP)

Since external systems cannot be rolled back:

* Payment fails → unlock seats
* Booking fails → mark as FAILED
* Cancel booking → release seats

---


## 🔥 Key Learnings

* State machines are more important than CRUD
* Transactions solve **database consistency**, not everything
* Concurrency must be handled at the **data layer**
* Domain boundaries matter more than frameworks
* Simplicity > premature abstraction

---

## 📌 Final Takeaway

> A cinema booking system is not about storing data —
> it is about **correctly managing state under concurrency**.

---

## 📎 Source Notes

This README is based on the full design and implementation notes documented during development. 
