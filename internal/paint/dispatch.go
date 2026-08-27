package paint

import (
	"context"
	"fmt"
	"strings"
)

func HandleDispatch(ctx context.Context, endpoint string, payload []byte) error {
	if strings.TrimSpace(endpoint) == "" {
		return fmt.Errorf("empty Paint endpoint")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return PostOutbound(ctx, endpoint, payload)
}
