package nodes

import (
	"context"
	"fmt"
	"sage-ai-v2/internal/llm"
	"sage-ai-v2/internal/types"
	"sage-ai-v2/pkg/logger"
	"strings"
)

// Validator verifies the generated SQL query
type Validator struct {
	bridge *llm.Bridge
}

// CreateValidator initializes a new validator node
func CreateValidator(bridge *llm.Bridge) NodeExecutor {
	return &Validator{bridge: bridge}
}

// Execute runs the validator node
func (v *Validator) Execute(ctx context.Context, state *types.State) error {
	logger.InfoLogger.Printf("Validator Node: Starting query validation")

	if state.GeneratedQuery == "" {
		logger.ErrorLogger.Printf("Validator Node: No query available for validation")
		return fmt.Errorf("no query available for validation")
	}

	logger.DebugLogger.Printf("Validator Node: Validating query: %s", state.GeneratedQuery)
	logger.DebugLogger.Printf("Validator Node: Using schema: %+v", state.Schema)

	query := strings.TrimSpace(strings.Trim(state.GeneratedQuery, "`'\";"))
	upperQuery := strings.ToUpper(query)
	if !strings.HasPrefix(upperQuery, "SELECT") {
		return fmt.Errorf("query validation failed: only SELECT statements are supported")
	}

	for _, forbidden := range []string{"INSERT", "UPDATE", "DELETE", "DROP", "ALTER", "CREATE", "TRUNCATE"} {
		if strings.Contains(upperQuery, forbidden+" ") {
			return fmt.Errorf("query validation failed: %s statements are not supported", forbidden)
		}
	}

	state.GeneratedQuery = normalizeCSVSQL(query)
	state.ValidationResult = map[string]interface{}{
		"isValid": true,
		"issues":  []string{},
	}
	logger.InfoLogger.Printf("Validator Node: Query validated successfully")
	return nil
}
