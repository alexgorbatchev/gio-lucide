---
created_on: 2026-08-22 16:15
last_modified: 2026-08-22 16:15
status: current
---

# `gio-lucide` Library Specification & Governance Policy

Native Go vector icon package for Gio (gioui.org) implementing the complete 1,700+ Lucide icon set (https://lucide.dev).

---

## Commands
- **Run Unit Tests:** `just test` (or `go test -v ./...`)
- **Run Static Analysis:** `just vet` (or `go vet ./...`)
- **Regenerate Icons:** `just generate` (or `go run ./cmd/generate`)

---

## Architecture & Conventions

1. **GPU Vector Pipeline:**
   - Every icon is an instance of `*lucide.Icon` holding a `DrawFn` callback.
   - Drawing operations MUST use `clip.Path`, `clip.Ellipse`, `clip.UniformRRect`, and `clip.Stroke`.
   - Drawing operations MUST never introduce per-frame heap allocations on `gtx.Ops`.

2. **Scaling Contract:**
   - Coordinate paths are normalized to Lucide's 24x24 viewBox.
   - The scaling factor `scale := float32(sizePx) / 24.0` scales all point coordinates and stroke widths proportionally.

3. **Dynamic Path Parsing:**
   - `FromPath(name, d)` provides dynamic SVG path parsing at runtime.

---

## Boundaries
- **Always:** Automatically record all new user instructions in `AGENTS.md` immediately upon receipt (check with user if existing instructions conflict).
- **Always:** Any time code is changed such that results from running that code are changed, a test file must be changed as well; 90% code coverage is required (the `scripts/` folder is excluded from this rule).
- **Always:** Pass all tests and static analysis with zero warnings before publishing.
- **Never:** Render icons using raster bitmaps or CPU image conversions when GPU vector paths are available.

---

## References
- Core Type Definitions: `lucide.go`
- Generated Icon Bindings: `icons.go`
- Dynamic SVG Parser: `svg.go`
- Code Generator: `cmd/generate/main.go`
- Unit Test Suite: `lucide_test.go`
