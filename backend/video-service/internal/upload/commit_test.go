package upload

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
)

type commitResult struct {
	pgx.Tx
	err error
}

func (tx commitResult) Commit(context.Context) error { return tx.err }

func TestCommitOutcome(t *testing.T) {
	for _, tc := range []struct {
		name    string
		err     error
		unknown bool
	}{
		{name: "confirmed success"},
		{name: "confirmed rollback", err: pgx.ErrTxCommitRollback},
		{name: "lost acknowledgement", err: errors.New("connection reset"), unknown: true},
		{name: "commit cancelled", err: context.Canceled, unknown: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := commitUpload(t.Context(), commitResult{err: tc.err})
			if errors.Is(err, ErrSaveOutcomeUnknown) != tc.unknown {
				t.Fatalf("unexpected classification: %v", err)
			}
			if tc.err == nil && err != nil {
				t.Fatal(err)
			}
			if tc.err != nil && !errors.Is(err, tc.err) {
				t.Fatalf("original error lost: %v", err)
			}
		})
	}
}
