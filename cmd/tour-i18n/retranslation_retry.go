package main

import (
	"flag"
	"fmt"
	"io"
	"strconv"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func retranslationRetryCommand(root string, catalog *i18n.Catalog, contentPackage string, args []string, out io.Writer) error {
	fs := flag.NewFlagSet("retranslation retry", flag.ContinueOnError)
	locale := fs.String("locale", "", "target locale")
	batchID := fs.String("batch-id", "", "包含失败翻译单元的批次 ID")
	var unitIDs repeatedStrings
	fs.Var(&unitIDs, "unit-id", "失败翻译单元 ID，可重复指定 exact scope")
	var attempt int
	attemptSpecified := false
	fs.Func("attempt", "批量 retry 的共同下一 attempt", func(value string) error {
		if attemptSpecified {
			return fmt.Errorf("duplicate --attempt")
		}
		var err error
		attempt, err = strconv.Atoi(value)
		attemptSpecified = true
		return err
	})
	jsonOutput := fs.Bool("json", false, "输出完整 machine-readable JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *locale == "" || *batchID == "" || len(unitIDs) == 0 || fs.NArg() != 0 {
		return fmt.Errorf("--locale、--batch-id 和 --unit-id 为必填，不能有位置参数")
	}
	seen := map[string]bool{}
	for _, id := range unitIDs {
		if id == "" || seen[id] {
			return fmt.Errorf("empty or duplicate --unit-id %q", id)
		}
		seen[id] = true
	}
	if len(unitIDs) == 1 {
		if attemptSpecified {
			return fmt.Errorf("--attempt requires multiple --unit-id values")
		}
		result, err := i18n.ProcessRetranslationRetry(root, catalog, i18n.RetranslationRetryOptions{Locale: *locale, BatchID: *batchID, UnitID: unitIDs[0]})
		if err != nil {
			return err
		}
		return writeRetranslationRetryOutput(out, result, unitIDs[0], *jsonOutput)
	}
	if contentPackage == "" || attempt < 2 || attempt > 999 || len(unitIDs) > i18n.MaxRetranslationExportLimit {
		return fmt.Errorf("batch retry requires explicit --content-package, 2–%d Unit IDs and --attempt in 2–999", i18n.MaxRetranslationExportLimit)
	}
	result, err := i18n.ProcessRetranslationRetryBatch(root, catalog, *locale, *batchID, unitIDs, attempt)
	if err != nil {
		return err
	}
	if *jsonOutput {
		if err := writeJSON(out, result); err != nil {
			return fmt.Errorf("retry published, JSON output failed: %w", err)
		}
		return nil
	}
	for _, id := range unitIDs {
		if err := writeRetranslationRetryOutput(out, result, id, false); err != nil {
			return err
		}
	}
	return nil
}
