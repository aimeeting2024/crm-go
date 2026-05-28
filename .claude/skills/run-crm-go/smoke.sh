#!/usr/bin/env bash
# Smoke-test driver for crm-go. Builds, launches, curls every CRUD endpoint,
# checks linked-data detail pages, then shuts down.
set -euo pipefail

PORT="${1:-8088}"
BASE="http://localhost:${PORT}"
DB_FILE="$HOME/.crm-go/crm.db"
PASS=0
FAIL=0

cleanup() {
  if [ -n "${SERVER_PID:-}" ]; then
    kill "$SERVER_PID" 2>/dev/null || true
    wait "$SERVER_PID" 2>/dev/null || true
  fi
}
trap cleanup EXIT

# ── helpers ──────────────────────────────────────────────
check() {
  local desc="$1" expected="$2" actual="$3"
  if [ "$actual" = "$expected" ]; then
    PASS=$((PASS + 1))
    printf "  \033[32mPASS\033[0m %s\n" "$desc"
  else
    FAIL=$((FAIL + 1))
    printf "  \033[31mFAIL\033[0m %s (wanted %s, got %s)\n" "$desc" "$expected" "$actual"
  fi
}
http_code() { curl -s -o /dev/null -w "%{http_code}" "$@"; }
post()   { curl -s -o /dev/null -w "%{http_code}" -X POST "$@"; }

# ── build ────────────────────────────────────────────────
echo "=== BUILD ==="
cd "$(dirname "$0")/../../.."
go build -o crm.exe . || { echo "BUILD FAILED"; exit 1; }
echo "  build ok"

# ── launch ───────────────────────────────────────────────
echo "=== LAUNCH ==="
rm -f "$DB_FILE"
./crm.exe &
SERVER_PID=$!

# Wait until healthy (max 15 s)
for i in $(seq 1 30); do
  if curl -s -o /dev/null -w "%{http_code}" "$BASE/" 2>/dev/null | grep -q 200; then
    break
  fi
  sleep 0.5
done
echo "  server pid=$SERVER_PID port=$PORT"

# ── dashboard ────────────────────────────────────────────
echo ""
echo "=== DASHBOARD ==="
check "GET /" 200 "$(http_code "$BASE/")"

# ── customers CRUD ───────────────────────────────────────
echo ""
echo "=== CUSTOMERS ==="
check "list"     200 "$(http_code "$BASE/customers")"
check "new form" 200 "$(http_code "$BASE/customers/new")"
check "create"   303 "$(post -d "name=Acme&industry=Tech&phone=123&email=a@b.com" "$BASE/customers")"
check "detail"   200 "$(http_code "$BASE/customers/1")"
check "edit"     200 "$(http_code "$BASE/customers/1/edit")"
check "update"   303 "$(post -d "name=Acme+Updated&industry=Tech&phone=111&email=u@b.com" "$BASE/customers/1")"
check "verify"   "3" "$(curl -s "$BASE/customers/1" | grep -c 'Acme Updated' || echo 0)"

# second customer for multi-record list
post -d "name=Globex&industry=Defense" "$BASE/customers" > /dev/null

# check linked data on customer detail
body=$(curl -s "$BASE/customers/2")
post -d "customer_id=2&name=Homer&title=CEO&phone=555-0100" "$BASE/contacts" > /dev/null
post -d "customer_id=2&name=Project X&status=active" "$BASE/projects" > /dev/null
post -d "name=Widget&unit_price=99" "$BASE/products" > /dev/null
post -d "customer_id=2&contract_no=C-001&name=Contract X&amount=50000&status=active" "$BASE/contracts" > /dev/null
post -d "customer_id=2&invoice_no=INV-001&amount=10000&tax_amount=1300&status=issued" "$BASE/invoices" > /dev/null
post -d "customer_id=2&amount=10000&status=pending&due_date=2026-12-31" "$BASE/receivables" > /dev/null

body=$(curl -s "$BASE/customers/2")
check "detail-contact"  "1" "$(echo "$body" | grep -c Homer || echo 0)"
check "detail-project"  "1" "$(echo "$body" | grep -c 'Project X' || echo 0)"
check "detail-contract" "1" "$(echo "$body" | grep -c 'C-001' || echo 0)"
check "detail-invoice"  "1" "$(echo "$body" | grep -c 'INV-001' || echo 0)"
check "detail-recv"     "1" "$(echo "$body" | grep -c pending || echo 0)"

check "delete"   303 "$(curl -s -o /dev/null -w "%{http_code}" -X DELETE "$BASE/customers/1")"
check "gone"     404 "$(http_code "$BASE/customers/1")"

# ── contacts CRUD ────────────────────────────────────────
echo ""
echo "=== CONTACTS ==="
check "list"    200 "$(http_code "$BASE/contacts")"
check "create"  303 "$(post -d "customer_id=2&name=Lisa&title=Scientist" "$BASE/contacts")"
check "detail"  200 "$(http_code "$BASE/contacts/2")"
check "update"  303 "$(post -d "customer_id=2&name=Lisa+Updated&title=Sr+Scientist" "$BASE/contacts/2")"
check "delete"  303 "$(curl -s -o /dev/null -w "%{http_code}" -X DELETE "$BASE/contacts/2")"

# ── projects CRUD ────────────────────────────────────────
echo ""
echo "=== PROJECTS ==="
check "list"    200 "$(http_code "$BASE/projects")"
check "create"  303 "$(post -d "customer_id=2&name=Phoenix&status=active&budget=200000" "$BASE/projects")"
check "detail"  200 "$(http_code "$BASE/projects/2")"
check "update"  303 "$(post -d "customer_id=2&name=Phoenix+v2&status=completed&budget=250000" "$BASE/projects/2")"
check "delete"  303 "$(curl -s -o /dev/null -w "%{http_code}" -X DELETE "$BASE/projects/2")"

# ── products CRUD ────────────────────────────────────────
echo ""
echo "=== PRODUCTS ==="
check "list"    200 "$(http_code "$BASE/products")"
check "create"  303 "$(post -d "name=Doohickey&category=Hardware&unit_price=49.99&unit=个" "$BASE/products")"
check "detail"  200 "$(http_code "$BASE/products/2")"
check "update"  303 "$(post -d "name=Doohickey+Pro&category=Hardware&unit_price=79.99&unit=个" "$BASE/products/2")"
check "delete"  303 "$(curl -s -o /dev/null -w "%{http_code}" -X DELETE "$BASE/products/2")"

# ── contracts CRUD ───────────────────────────────────────
echo ""
echo "=== CONTRACTS ==="
check "list"    200 "$(http_code "$BASE/contracts")"
check "create"  303 "$(post -d "customer_id=2&contract_no=C-002&name=Support&amount=30000&status=draft" "$BASE/contracts")"
check "detail"  200 "$(http_code "$BASE/contracts/2")"
check "update"  303 "$(post -d "customer_id=2&contract_no=C-002&name=Support+v2&amount=35000&status=active" "$BASE/contracts/2")"
check "delete"  303 "$(curl -s -o /dev/null -w "%{http_code}" -X DELETE "$BASE/contracts/2")"

# ── invoices CRUD ────────────────────────────────────────
echo ""
echo "=== INVOICES ==="
check "list"    200 "$(http_code "$BASE/invoices")"
check "create"  303 "$(post -d "customer_id=2&invoice_no=INV-002&amount=20000&tax_amount=2600&status=issued" "$BASE/invoices")"
check "detail"  200 "$(http_code "$BASE/invoices/2")"
check "update"  303 "$(post -d "customer_id=2&invoice_no=INV-002&amount=22000&tax_amount=2860&status=paid" "$BASE/invoices/2")"
check "delete"  303 "$(curl -s -o /dev/null -w "%{http_code}" -X DELETE "$BASE/invoices/2")"

# ── receivables CRUD ─────────────────────────────────────
echo ""
echo "=== RECEIVABLES ==="
check "list"    200 "$(http_code "$BASE/receivables")"
check "create"  303 "$(post -d "customer_id=2&amount=15000&received_amount=5000&status=partial&due_date=2026-08-01" "$BASE/receivables")"
check "detail"  200 "$(http_code "$BASE/receivables/2")"
check "update"  303 "$(post -d "customer_id=2&amount=15000&received_amount=15000&status=received&due_date=2026-08-01&received_date=2026-05-25" "$BASE/receivables/2")"
check "delete"  303 "$(curl -s -o /dev/null -w "%{http_code}" -X DELETE "$BASE/receivables/2")"

# ── cross-module nav ─────────────────────────────────────
echo ""
echo "=== CROSS-MODULE ==="
body=$(curl -s "$BASE/customers/2")
check "nav-contact"    "1" "$(echo "$body" | grep -c '/contacts/1' || echo 0)"
check "nav-contract"   "1" "$(echo "$body" | grep -c '/contracts/1' || echo 0)"
check "nav-invoice"    "1" "$(echo "$body" | grep -c '/invoices/1' || echo 0)"

# ── results ──────────────────────────────────────────────
echo ""
echo "========================================="
if [ "$FAIL" -eq 0 ]; then
  printf "  \033[32mALL %d TESTS PASSED\033[0m\n" "$PASS"
else
  printf "  \033[31m%d passed, %d FAILED\033[0m\n" "$PASS" "$FAIL"
fi
echo "========================================="

exit $FAIL
