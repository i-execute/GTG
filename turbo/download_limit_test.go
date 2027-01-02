package turbo

import (
	"context"
	"errors"
	"testing"
)

func TestDownloadBudgetRejectsBeforeDial(t *testing.T) {
	for _, r := range []struct {
		name        string
		size, limit int64
	}{{"under_budget", 1025, 1024}, {"invalid_budget", 100, -1}, {"negative_size", -1, 0}} {
		t.Run(r.name, func(t *testing.T) {
			d := phaseDial{func(context.Context, int32) (FileClient, error) {
				t.Fatal("dial after invalid result size")
				return nil, nil
			}}
			_, _, e := Download(t.Context(), d, DownloadTarget{DC: 1, Size: r.size}, Options{MaxResultBytes: r.limit})
			if !errors.Is(e, ErrSize) {
				t.Fatal(e)
			}
		})
	}
}
