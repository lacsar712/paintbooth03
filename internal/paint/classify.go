package paint

import (
	"errors"
	"fmt"
	"strings"
)

var ErrRetryable = errors.New("paintbooth retryable")

func WrapRetryable(op string, err error) error {
	if err == nil {
		return nil
	}
	if strings.TrimSpace(op) == "" {
		op = "op"
	}
	// Preserve the original error chain so callers can detect the cause
	// (e.g. context.Canceled) via errors.Is while still matching ErrRetryable.
	return fmt.Errorf("%s: %w: %w", op, ErrRetryable, err)
}

func IsRetryable(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrRetryable) {
		return true
	}
	return false
}

func ClassifyOutcome(err error) string {
	if err == nil {
		return "ok"
	}
	if IsRetryable(err) {
		return "retry"
	}
	if errors.Is(err, ErrRetryable) {
		return "retry"
	}
	return "terminal"
}
