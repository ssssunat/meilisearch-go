package meilisearch

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetSearchRuleTarget(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
		want *SearchRuleTarget
	}{
		{
			name: "rule waiting to be created",
			body: `{"current": null, "target": {"active": true}, "taskUids": [6],
			"needsProcessing": true}`,
			want: &SearchRuleTarget{
				Current:         nil,
				Target:          &SearchRulesRequest{Active: BoolPtr(true)},
				TaskUids:        []int64{6},
				NeedsProcessing: true,
			},
		},
		{
			name: "no pending changes",
			body: `{"current": {"active": true}, "target":{}, "taskUids": [], "needsProcessing": false}`,
			want: &SearchRuleTarget{
				Current:         &SearchRulesRequest{Active: BoolPtr(true)},
				Target:          &SearchRulesRequest{},
				TaskUids:        []int64{},
				NeedsProcessing: false,
			},
		},
		{
			name: "rule waiting to be deleted",
			body: `{"current": {"active": true}, "target": null, "taskUids": [7], "needsProcessing": true}`,
			want: &SearchRuleTarget{
				Current:         &SearchRulesRequest{Active: BoolPtr(true)},
				Target:          nil,
				TaskUids:        []int64{7},
				NeedsProcessing: true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				require.Equal(t, http.MethodGet, r.Method)
				require.Equal(t, "/dynamic-search-rules/black-friday/target", r.URL.Path)
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tt.body))
			}))
			defer srv.Close()

			got, err := New(srv.URL).GetSearchRuleTarget(context.Background(), "black-friday")
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}
