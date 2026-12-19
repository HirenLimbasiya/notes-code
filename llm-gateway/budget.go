package gateway

import (
	"context"
	"database/sql"
	"errors"
)

var ErrOverBudget = errors.New("llm budget exceeded")

// llm_budgets(scope, id, limit_micros, spent_micros, reserved_micros), one
// row per tenant and one per user for the current period.
//
// Reserve holds the most a call could cost against both the tenant and the
// user, or neither. The UPDATE checks and increments in one statement, so
// two concurrent calls can't both squeeze under the limit.
func Reserve(ctx context.Context, db *sql.DB, tenantID, userID string, maxMicros int64) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, s := range [][2]string{{"tenant", tenantID}, {"user", userID}} {
		res, err := tx.ExecContext(ctx, `
			UPDATE llm_budgets
			   SET reserved_micros = reserved_micros + $3
			 WHERE scope = $1 AND id = $2
			   AND spent_micros + reserved_micros + $3 <= limit_micros`,
			s[0], s[1], maxMicros)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrOverBudget
		}
	}
	return tx.Commit()
}

// Settle swaps the reservation for what the call really cost. Call it after
// every reserved call, including failed ones (with the cost so far, often 0).
func Settle(ctx context.Context, db *sql.DB, tenantID, userID string, maxMicros, actualMicros int64) error {
	_, err := db.ExecContext(ctx, `
		UPDATE llm_budgets
		   SET reserved_micros = reserved_micros - $3,
		       spent_micros    = spent_micros + $4
		 WHERE (scope = 'tenant' AND id = $1) OR (scope = 'user' AND id = $2)`,
		tenantID, userID, maxMicros, actualMicros)
	return err
}

// The most a call can cost: its input estimate plus max_tokens of output,
// all at full price. Deliberately pessimistic.
func MaxCostMicros(estimatedInputTokens int64, maxTokens int, p Price) int64 {
	return CostMicros(Usage{Input: estimatedInputTokens, Output: int64(maxTokens)}, p)
}
