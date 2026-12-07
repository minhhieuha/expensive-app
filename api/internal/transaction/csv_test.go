package transaction_test

import (
	"bytes"
	"encoding/csv"
	"net/http"
	"strings"
	"testing"

	"expense-app/api/internal/transaction"
)

func TestWriteCSV_TableDriven(t *testing.T) {
	bom := []byte{0xEF, 0xBB, 0xBF}

	tests := []struct {
		name         string
		items        []transaction.Transaction
		wantRecords  [][]string
		wantContains []string
	}{
		{
			name: "empty_list_only_bom_and_header",
			items: []transaction.Transaction{},
			wantRecords: [][]string{
				{"date", "type", "category", "amount", "note"},
			},
		},
		{
			name: "vietnamese_utf8_characters",
			items: []transaction.Transaction{
				{
					OccurredOn:   "2026-11-20",
					Type:         "expense",
					CategoryName: "Ăn uống",
					Amount:       50000,
					Note:         "Cà phê sáng",
				},
			},
			wantRecords: [][]string{
				{"date", "type", "category", "amount", "note"},
				{"2026-11-20", "expense", "Ăn uống", "50000", "Cà phê sáng"},
			},
		},
		{
			name: "commas_and_double_quotes",
			items: []transaction.Transaction{
				{
					OccurredOn:   "2026-11-21",
					Type:         "expense",
					CategoryName: "Ăn, uống",
					Amount:       75000,
					Note:         `Phở "đặc biệt", thêm quẩy`,
				},
			},
			wantRecords: [][]string{
				{"date", "type", "category", "amount", "note"},
				{"2026-11-21", "expense", "Ăn, uống", "75000", `Phở "đặc biệt", thêm quẩy`},
			},
			wantContains: []string{
				`"Ăn, uống"`,
				`"Phở ""đặc biệt"", thêm quẩy"`,
			},
		},
		{
			name: "csv_injection_prevention",
			items: []transaction.Transaction{
				{OccurredOn: "2026-11-22", Type: "expense", CategoryName: "=CMD()", Amount: 1000, Note: "=1+1"},
				{OccurredOn: "2026-11-22", Type: "expense", CategoryName: "+CAT", Amount: 2000, Note: "+SUM(A1:A2)"},
				{OccurredOn: "2026-11-22", Type: "expense", CategoryName: "-CAT", Amount: 3000, Note: "-2+3"},
				{OccurredOn: "2026-11-22", Type: "income", CategoryName: "@CAT", Amount: 4000, Note: "@SUM(1,2)"},
			},
			wantRecords: [][]string{
				{"date", "type", "category", "amount", "note"},
				{"2026-11-22", "expense", "'=CMD()", "1000", "'=1+1"},
				{"2026-11-22", "expense", "'+CAT", "2000", "'+SUM(A1:A2)"},
				{"2026-11-22", "expense", "'-CAT", "3000", "'-2+3"},
				{"2026-11-22", "income", "'@CAT", "4000", "'@SUM(1,2)"},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := transaction.WriteCSV(&buf, tc.items); err != nil {
				t.Fatalf("WriteCSV failed: %v", err)
			}

			raw := buf.Bytes()
			if len(raw) < 3 || !bytes.Equal(raw[:3], bom) {
				t.Fatalf("expected UTF-8 BOM prefix, got %v", raw[:min(3, len(raw))])
			}

			csvContent := string(raw[3:])
			for _, substr := range tc.wantContains {
				if !strings.Contains(csvContent, substr) {
					t.Errorf("expected CSV output to contain %q, got:\n%s", substr, csvContent)
				}
			}

			r := csv.NewReader(bytes.NewReader(raw[3:]))
			gotRecords, err := r.ReadAll()
			if err != nil {
				t.Fatalf("csv.Reader.ReadAll failed: %v", err)
			}

			if len(gotRecords) != len(tc.wantRecords) {
				t.Fatalf("expected %d rows, got %d (%v)", len(tc.wantRecords), len(gotRecords), gotRecords)
			}
			for i := range tc.wantRecords {
				if len(gotRecords[i]) != len(tc.wantRecords[i]) {
					t.Fatalf("row %d: expected %d cols, got %d", i, len(tc.wantRecords[i]), len(gotRecords[i]))
				}
				for j := range tc.wantRecords[i] {
					if gotRecords[i][j] != tc.wantRecords[i][j] {
						t.Errorf("row %d col %d: expected %q, got %q", i, j, tc.wantRecords[i][j], gotRecords[i][j])
					}
				}
			}
		})
	}
}

func TestExportHandler_UserIsolationAndFilter(t *testing.T) {
	env := setupTestEnv(t)

	// 1. Unauthenticated -> 401
	recUnauth := doRequest(env.mux, http.MethodGet, "/api/transactions/export", "", nil)
	if recUnauth.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated export, got %d", recUnauth.Code)
	}

	// 2. User A tạo 2 giao dịch, User B tạo 1 giao dịch
	doRequest(env.mux, http.MethodPost, "/api/transactions", env.tokenA, map[string]interface{}{
		"category_id": env.catExpenseA,
		"type":        "expense",
		"amount":      50000,
		"occurred_on": "2026-11-20",
		"note":        `Cà phê, "bánh mì"`,
	})
	doRequest(env.mux, http.MethodPost, "/api/transactions", env.tokenA, map[string]interface{}{
		"category_id": env.catIncomeA,
		"type":        "income",
		"amount":      2000000,
		"occurred_on": "2026-11-21",
		"note":        "=1+1",
	})
	doRequest(env.mux, http.MethodPost, "/api/transactions", env.tokenB, map[string]interface{}{
		"category_id": env.catExpenseB,
		"type":        "expense",
		"amount":      999999,
		"occurred_on": "2026-11-20",
		"note":        "Bí mật của User B",
	})

	// 3. User A export tất cả -> không chứa dữ liệu User B, có BOM và header đúng
	recA := doRequest(env.mux, http.MethodGet, "/api/transactions/export", env.tokenA, nil)
	if recA.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recA.Code, recA.Body.String())
	}
	if ct := recA.Header().Get("Content-Type"); !strings.Contains(ct, "text/csv") {
		t.Errorf("expected Content-Type text/csv, got %q", ct)
	}
	if cd := recA.Header().Get("Content-Disposition"); !strings.Contains(cd, "transactions.csv") {
		t.Errorf("expected Content-Disposition attachment filename=transactions.csv, got %q", cd)
	}

	raw := recA.Body.Bytes()
	bom := []byte{0xEF, 0xBB, 0xBF}
	if len(raw) < 3 || !bytes.Equal(raw[:3], bom) {
		t.Fatalf("expected UTF-8 BOM prefix")
	}

	r := csv.NewReader(bytes.NewReader(raw[3:]))
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatalf("parse CSV: %v", err)
	}
	if len(rows) != 3 { // header + 2 rows của User A
		t.Fatalf("expected 3 rows (header + 2 A's txs), got %d: %v", len(rows), rows)
	}
	if strings.Contains(string(raw), "Bí mật của User B") {
		t.Errorf("user isolation violated: User A export contains User B data")
	}
	// Kiểm tra injection đã được escape
	if rows[1][4] != "'=1+1" {
		t.Errorf("expected sanitized note '=1+1, got %q", rows[1][4])
	}

	// 4. Filter theo type=expense
	recFiltered := doRequest(env.mux, http.MethodGet, "/api/transactions/export?type=expense", env.tokenA, nil)
	if recFiltered.Code != http.StatusOK {
		t.Fatalf("expected 200 for filtered export, got %d", recFiltered.Code)
	}
	rawF := recFiltered.Body.Bytes()
	rowsF, err := csv.NewReader(bytes.NewReader(rawF[3:])).ReadAll()
	if err != nil {
		t.Fatalf("parse filtered CSV: %v", err)
	}
	if len(rowsF) != 2 { // header + 1 expense row
		t.Fatalf("expected 2 rows for expense filter, got %d: %v", len(rowsF), rowsF)
	}
	if rowsF[1][4] != `Cà phê, "bánh mì"` {
		t.Errorf("unexpected note in filtered row: %q", rowsF[1][4])
	}
}