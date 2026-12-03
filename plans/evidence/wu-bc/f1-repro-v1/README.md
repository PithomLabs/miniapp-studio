# F1 independent reproductions (read-only probe)

Out-of-repo Go program (module `f1repro`, `replace` to `kernel/`).
Modifies no source. PG legs use tenant `f1` + per-process namespaces
(disjoint from all suite keys) on the retained scratch containers.

Run (from this directory):
```
go mod tidy
F1_PG16="postgres://postgres:kernel@localhost:5546/kernel?sslmode=disable" \
F1_PG18="postgres://postgres:kernel@localhost:5547/kernel?sslmode=disable" \
  go run .
F1_ONLY=r3mem go run .   # single repro (r1mem|r1pg|r2mem|r2pg|r3mem|r3pg)
```

- R1: Continue batch, healthy renewal, handler returns
  `idempotency.ErrFenced` → expect terminal Failed:1 + K6 failed
  (defect: contention certified as business failure).
- R2: tick, healthy renewal, handler returns ErrFenced → expect K6
  failed + control failed (defect: same, tick path).
- R3: outer ctx canceled mid-item (barrier), renewals healthy,
  handler returns plain "boom" → Memory records Failed:1, PG
  returns DriverConflict + undecided K6 (defect: divergence).
