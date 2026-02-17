package adapter

import (
	"errors"
	"mime/multipart"
	"strconv"
	"strings"

	"github.com/fatihrizqon/tax-control-engine/internal/entity"

	"github.com/xuri/excelize/v2"
)

type ExcelTrialBalanceAdapter struct{}

func NewExcelTrialBalanceAdapter() *ExcelTrialBalanceAdapter {
	return &ExcelTrialBalanceAdapter{}
}

func (a *ExcelTrialBalanceAdapter) Parse(file multipart.File) ([]entity.TrialBalanceRow, error) {
	f, err := excelize.OpenReader(file)
	if err != nil {
		return nil, err
	}

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, errors.New("no sheet found")
	}

	rows, err := f.GetRows(sheets[0])
	if err != nil {
		return nil, err
	}

	if len(rows) < 2 {
		return nil, errors.New("empty trial balance")
	}

	var result []entity.TrialBalanceRow

	for i, row := range rows {
		if i == 0 {
			continue // skip header
		}

		if len(row) < 4 {
			continue
		}

		debit := parseFloat(row[2])
		credit := parseFloat(row[3])

		result = append(result, entity.TrialBalanceRow{
			AccountCode: row[0],
			AccountName: strings.ToLower(row[1]),
			Debit:       debit,
			Credit:      credit,
		})
	}

	return result, nil
}

func parseFloat(value string) float64 {
	value = strings.TrimSpace(value)

	if value == "" {
		return 0
	}

	value = strings.ReplaceAll(value, ",", "")

	f, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0
	}

	return f
}
