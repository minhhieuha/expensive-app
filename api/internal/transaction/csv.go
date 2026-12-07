package transaction

import (
	"encoding/csv"
	"io"
	"strconv"
)

// utf8BOM bytes to allow Excel to properly display UTF-8 Vietnamese characters
var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// sanitizeForCSV prevents CSV injection by prefixing dangerous characters with single quote
func sanitizeForCSV(s string) string {
	if s == "" {
		return ""
	}
	first := s[0]
	if first == '=' || first == '+' || first == '-' || first == '@' {
		return "'" + s
	}
	return s
}

// WriteCSV writes transactions to an io.Writer with UTF-8 BOM and headers
// Headers: date,type,category,amount,note
func WriteCSV(w io.Writer, items []Transaction) error {
	if _, err := w.Write(utf8BOM); err != nil {
		return err
	}

	cw := csv.NewWriter(w)
	header := []string{"date", "type", "category", "amount", "note"}
	if err := cw.Write(header); err != nil {
		return err
	}

	for _, tx := range items {
		record := []string{
			tx.OccurredOn,
			tx.Type,
			sanitizeForCSV(tx.CategoryName),
			strconv.FormatInt(tx.Amount, 10),
			sanitizeForCSV(tx.Note),
		}
		if err := cw.Write(record); err != nil {
			return err
		}
	}

	cw.Flush()
	return cw.Error()
}