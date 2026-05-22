package nodes

import (
	"context"
	"database/sql"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"regexp"
	"sage-ai-v2/internal/types"
	"sage-ai-v2/pkg/logger"
	"strconv"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

// Executor executes SQL queries against CSV data
type Executor struct{}

// CreateExecutor initializes a new executor node
func CreateExecutor() NodeExecutor {
	return &Executor{}
}

func (e *Executor) parseSQL(sql string) (map[string]interface{}, error) {
	// Simplified parser for SELECT statements
	sql = strings.TrimSpace(sql)

	// Basic structure check - ensure it's a SELECT statement
	if !strings.HasPrefix(strings.ToUpper(sql), "SELECT") {
		return nil, fmt.Errorf("only SELECT statements are supported")
	}

	query := map[string]interface{}{
		"type": "select",
	}

	// Extract columns - handle different SQL dialects and formats
	fromIdx := strings.Index(strings.ToUpper(sql), " FROM ")
	if fromIdx <= 0 {
		// Try alternate format without space
		fromIdx = strings.Index(strings.ToUpper(sql), "FROM")
		if fromIdx <= 0 {
			return nil, fmt.Errorf("invalid SELECT statement format, cannot find FROM clause")
		}
	}

	columnsStr := sql[6:fromIdx]
	columnsStr = strings.TrimSpace(columnsStr)

	if columnsStr == "*" {
		query["columns"] = []string{"*"}
	} else {
		// Split by commas, handle functions and aliases
		columns := []string{}
		for _, col := range strings.Split(columnsStr, ",") {
			col = strings.TrimSpace(col)
			columns = append(columns, col)
		}
		query["columns"] = columns
	}

	// Extract table
	remainingSQL := sql[fromIdx+5:] // +5 for "FROM "
	remainingSQL = strings.TrimSpace(remainingSQL)

	// If there's a WHERE, LIMIT, etc.
	endPos := len(remainingSQL)
	for _, keyword := range []string{" WHERE ", " ORDER BY ", " LIMIT ", " GROUP BY "} {
		if pos := strings.Index(strings.ToUpper(remainingSQL), keyword); pos > 0 && pos < endPos {
			endPos = pos
		}
	}

	tableName := remainingSQL[:endPos]
	tableName = strings.TrimSpace(tableName)
	query["from"] = tableName

	// Extract LIMIT if exists
	if limitPos := strings.Index(strings.ToUpper(sql), " LIMIT "); limitPos > 0 {
		limitStr := sql[limitPos+7:]
		limitStr = strings.TrimSpace(limitStr)

		// Remove trailing semicolon if any
		limitStr = strings.TrimSuffix(limitStr, ";")

		// Handle potential trailing clauses
		if spacePos := strings.Index(limitStr, " "); spacePos > 0 {
			limitStr = limitStr[:spacePos]
		}

		if limit, err := strconv.Atoi(limitStr); err == nil {
			query["limit"] = limit
		}
	}

	return query, nil
}

// Update the Execute method to include better error handling
func (e *Executor) Execute(ctx context.Context, state *types.State) error {
	logger.InfoLogger.Printf("Executor Node: Starting query execution")

	if state.GeneratedQuery == "" {
		logger.ErrorLogger.Printf("Executor Node: No query available to execute")
		return fmt.Errorf("no query available to execute")
	}

	// Preprocess the query to ensure it's a valid SELECT statement
	query := state.GeneratedQuery
	query = strings.TrimSpace(query)

	// Clean up the query - remove any leading or trailing quotes, backticks, etc.
	query = strings.Trim(query, "'\"`;")

	// Ensure the query is a SELECT statement
	if !strings.HasPrefix(strings.ToUpper(query), "SELECT") {
		logger.ErrorLogger.Printf("Executor Node: Query must be a SELECT statement: %s", query)
		return fmt.Errorf("only SELECT statements are supported: %s", query)
	}

	// Execute the query with the preprocessed statement
	results, err := e.executeQuery(state.CSVPath, query)
	if err != nil {
		logger.ErrorLogger.Printf("Executor Node: Query execution failed: %v", err)
		return fmt.Errorf("query execution failed: %w", err)
	}

	logger.InfoLogger.Printf("Executor Node: Query executed successfully")
	state.ExecutionResult = results
	return nil
}

// executeQuery executes a SQL-like query against CSV data
func (e *Executor) executeQuery(csvPath string, sqlQuery string) ([]map[string]interface{}, error) {
	// Open CSV file
	file, err := os.Open(csvPath)
	if err != nil {
		return nil, fmt.Errorf("error opening CSV file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)

	// Read headers
	headers, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("error reading CSV headers: %w", err)
	}

	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		return nil, fmt.Errorf("error creating in-memory database: %w", err)
	}
	defer db.Close()

	quotedColumns := make([]string, 0, len(headers))
	for _, header := range headers {
		quotedColumns = append(quotedColumns, quoteIdent(header)+" TEXT")
	}

	if _, err := db.Exec("CREATE TABLE csv_data (" + strings.Join(quotedColumns, ", ") + ")"); err != nil {
		return nil, fmt.Errorf("error creating CSV table: %w", err)
	}

	placeholders := make([]string, len(headers))
	insertColumns := make([]string, len(headers))
	for i, header := range headers {
		placeholders[i] = "?"
		insertColumns[i] = quoteIdent(header)
	}

	insertSQL := fmt.Sprintf(
		"INSERT INTO csv_data (%s) VALUES (%s)",
		strings.Join(insertColumns, ", "),
		strings.Join(placeholders, ", "),
	)

	tx, err := db.Begin()
	if err != nil {
		return nil, fmt.Errorf("error starting CSV load transaction: %w", err)
	}

	stmt, err := tx.Prepare(insertSQL)
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("error preparing CSV insert: %w", err)
	}
	defer stmt.Close()

	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("error reading CSV row: %w", err)
		}

		values := make([]interface{}, len(headers))
		for i := range headers {
			if i < len(row) {
				values[i] = row[i]
			} else {
				values[i] = nil
			}
		}

		if _, err := stmt.Exec(values...); err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("error inserting CSV row: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("error committing CSV load: %w", err)
	}

	normalizedQuery := normalizeCSVSQL(sqlQuery)
	rows, err := db.Query(normalizedQuery)
	if err != nil {
		return nil, fmt.Errorf("error executing SQL: %w", err)
	}
	defer rows.Close()

	resultColumns, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("error reading result columns: %w", err)
	}

	results := []map[string]interface{}{}
	for rows.Next() {
		values := make([]interface{}, len(resultColumns))
		valuePtrs := make([]interface{}, len(resultColumns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, fmt.Errorf("error scanning result row: %w", err)
		}

		result := make(map[string]interface{}, len(resultColumns))
		for i, column := range resultColumns {
			result[column] = normalizeSQLiteValue(values[i])
		}
		results = append(results, result)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating result rows: %w", err)
	}

	return results, nil
}

func quoteIdent(identifier string) string {
	return `"` + strings.ReplaceAll(identifier, `"`, `""`) + `"`
}

func normalizeSQLiteValue(value interface{}) interface{} {
	switch v := value.(type) {
	case []byte:
		text := string(v)
		if intVal, err := strconv.ParseInt(text, 10, 64); err == nil {
			return intVal
		}
		if floatVal, err := strconv.ParseFloat(text, 64); err == nil {
			return floatVal
		}
		return text
	default:
		return v
	}
}

func normalizeCSVSQL(query string) string {
	query = strings.TrimSpace(strings.Trim(query, "`'\";"))
	tablePattern := regexp.MustCompile(`(?i)\bFROM\s+["'\` + "`" + `]?([A-Za-z_][A-Za-z0-9_]*)["'\` + "`" + `]?`)
	return tablePattern.ReplaceAllString(query, "FROM csv_data")
}

// evaluateCondition checks if a row matches a condition
func (e *Executor) evaluateCondition(condition string, row []string, headers []string, colMap map[string]int) bool {
	// Simple condition evaluator for LIKE and comparison operators
	condition = strings.TrimSpace(condition)

	// Handle LIKE operator
	if strings.Contains(condition, " LIKE ") {
		parts := strings.Split(condition, " LIKE ")
		if len(parts) != 2 {
			return true // Invalid condition, assume it passes
		}

		colName := strings.TrimSpace(parts[0])
		pattern := strings.TrimSpace(parts[1])
		pattern = strings.Trim(pattern, "'\"") // Remove quotes

		// Check if column exists
		colIdx, exists := colMap[colName]
		if !exists || colIdx >= len(row) {
			return true // Column doesn't exist, assume it passes
		}

		// Simple pattern matching (% is wildcard)
		value := row[colIdx]
		if pattern == "%" || pattern == "%%" {
			return true // Matches anything
		} else if strings.HasPrefix(pattern, "%") && strings.HasSuffix(pattern, "%") {
			substring := pattern[1 : len(pattern)-1]
			return strings.Contains(value, substring)
		} else if strings.HasPrefix(pattern, "%") {
			suffix := pattern[1:]
			return strings.HasSuffix(value, suffix)
		} else if strings.HasSuffix(pattern, "%") {
			prefix := pattern[:len(pattern)-1]
			return strings.HasPrefix(value, prefix)
		} else {
			return value == pattern
		}
	}

	// Handle comparison operators (=, >, <, >=, <=, !=)
	for _, op := range []string{">=", "<=", "!=", "=", ">", "<"} {
		if strings.Contains(condition, op) {
			parts := strings.Split(condition, op)
			if len(parts) != 2 {
				return true // Invalid condition, assume it passes
			}

			colName := strings.TrimSpace(parts[0])
			valStr := strings.TrimSpace(parts[1])
			valStr = strings.Trim(valStr, "'\"") // Remove quotes

			// Check if column exists
			colIdx, exists := colMap[colName]
			if !exists || colIdx >= len(row) {
				return true // Column doesn't exist, assume it passes
			}

			// Get the value from the row
			value := row[colIdx]

			// Try to parse numbers for numeric comparisons
			valFloat, valIsFloat := e.parseFloat(valStr)
			valueFloat, valueIsFloat := e.parseFloat(value)

			if valIsFloat && valueIsFloat {
				// Numeric comparison
				switch op {
				case "=":
					return valueFloat == valFloat
				case "!=":
					return valueFloat != valFloat
				case ">":
					return valueFloat > valFloat
				case "<":
					return valueFloat < valFloat
				case ">=":
					return valueFloat >= valFloat
				case "<=":
					return valueFloat <= valFloat
				}
			} else {
				// String comparison
				switch op {
				case "=":
					return value == valStr
				case "!=":
					return value != valStr
				case ">":
					return value > valStr
				case "<":
					return value < valStr
				case ">=":
					return value >= valStr
				case "<=":
					return value <= valStr
				}
			}

			break // Found and processed an operator
		}
	}

	// If we get here, condition format wasn't recognized
	return true // Assume it passes
}

// parseFloat attempts to parse a string as a float
func (e *Executor) parseFloat(s string) (float64, bool) {
	val, err := strconv.ParseFloat(s, 64)
	return val, err == nil
}
