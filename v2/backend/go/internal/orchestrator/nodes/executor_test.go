package nodes

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"sage-ai-v2/internal/types"
)

func TestExecutorNormalizesPlaceholderTableAndAggregatesCSV(t *testing.T) {
	tempDir := t.TempDir()
	csvPath := filepath.Join(tempDir, "sales.csv")
	csvData := `region,revenue,return_status
West,100,Kept
West,50,Returned
South,90,Kept
West,25,Kept
`

	if err := os.WriteFile(csvPath, []byte(csvData), 0644); err != nil {
		t.Fatalf("failed to write test CSV: %v", err)
	}

	state := &types.State{
		CSVPath: csvPath,
		GeneratedQuery: `SELECT region, SUM(revenue) AS total_revenue
FROM your_table_name
WHERE return_status = 'Kept'
GROUP BY region
ORDER BY total_revenue DESC
LIMIT 1`,
	}

	executor := CreateExecutor()
	if err := executor.Execute(context.Background(), state); err != nil {
		t.Fatalf("executor failed: %v", err)
	}

	results, ok := state.ExecutionResult.([]map[string]interface{})
	if !ok {
		t.Fatalf("unexpected execution result type: %T", state.ExecutionResult)
	}
	if len(results) != 1 {
		t.Fatalf("expected one result, got %d", len(results))
	}
	if results[0]["region"] != "West" {
		t.Fatalf("expected West, got %v", results[0]["region"])
	}
	if results[0]["total_revenue"] != int64(125) {
		t.Fatalf("expected total revenue 125, got %v", results[0]["total_revenue"])
	}
}
