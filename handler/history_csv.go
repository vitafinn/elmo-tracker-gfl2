package handler

import (
	"encoding/csv"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// ExportFilteredHistoryCSV saves every matching row from the selected account.
// It returns false when the user dismisses the native save dialog.
func (a *App) ExportFilteredHistoryCSV(userID int64, filter HistoryFilter) (bool, error) {
	if !filter.valid() || userID <= 0 {
		return false, errors.New("invalid history filters")
	}
	if a.ctx == nil {
		return false, errors.New("save dialog is unavailable")
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		DefaultFilename: "elmo-history.csv",
		Filters:         []runtime.FileFilter{{DisplayName: "CSV (*.csv)", Pattern: "*.csv"}},
	})
	if err != nil {
		return false, errors.New("could not open save dialog")
	}
	if path == "" {
		return false, nil
	}
	if filepath.Ext(path) == "" {
		path += ".csv"
	}
	if !strings.EqualFold(filepath.Ext(path), ".csv") {
		return false, errors.New("select a CSV filename")
	}
	result, err := a.filteredHistory(userID, filter, 0)
	if err != nil {
		return false, err
	}
	if err := saveHistoryCSV(path, result.Records); err != nil {
		return false, errors.New("could not save history CSV")
	}
	return true, nil
}

func saveHistoryCSV(path string, rows []HistoryPull) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".elmo-history-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	writeErr := writeHistoryCSV(file, rows)
	if writeErr == nil {
		writeErr = file.Sync()
	}
	if closeErr := file.Close(); writeErr == nil {
		writeErr = closeErr
	}
	if writeErr != nil {
		return writeErr
	}
	return os.Rename(file.Name(), path)
}

func writeHistoryCSV(output io.Writer, rows []HistoryPull) error {
	// The BOM helps spreadsheet applications open localized names as UTF-8.
	if _, err := io.WriteString(output, "\ufeff"); err != nil {
		return err
	}
	writer := csv.NewWriter(output)
	writer.UseCRLF = true
	if err := writer.Write([]string{"record_id", "pool_type", "banner_id", "banner", "item_id", "reward", "rarity", "box_tier", "outfit_category", "outcome", "date_utc", "target_id", "target"}); err != nil {
		return err
	}
	for _, row := range rows {
		var date string
		if validPullTimestamp(row.Timestamp) {
			date = time.Unix(row.Timestamp, 0).UTC().Format(time.RFC3339)
		}
		var targetID string
		if row.Rank == 5 && row.TargetID >= 0 {
			targetID = strconv.FormatInt(row.TargetID, 10)
		}
		if err := writer.Write([]string{
			// CSV quoting alone does not stop spreadsheet rounding of long identifiers.
			"'" + row.ID, strconv.FormatInt(row.PoolType, 10), "'" + strconv.FormatInt(row.BannerID, 10),
			csvText(row.BannerName), "'" + strconv.FormatInt(row.ItemID, 10), csvText(row.Name),
			csvRank(row.Rank), csvRank(row.DropTier), csvText(row.OutfitCategory), csvText(row.Outcome), date, targetID, csvText(row.TargetName),
		}); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}

func csvRank(rank int) string {
	if rank < 2 || rank > 5 {
		return ""
	}
	return strconv.Itoa(rank)
}

func csvText(value string) string {
	if value == "" {
		return value
	}
	trimmed := strings.TrimLeftFunc(value, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r) || unicode.Is(unicode.Cf, r)
	})
	if strings.ContainsRune("\t\r\n", rune(value[0])) ||
		(trimmed != "" && strings.ContainsRune("=+-@＝＋－＠", []rune(trimmed)[0])) {
		return "'" + value
	}
	return value
}
