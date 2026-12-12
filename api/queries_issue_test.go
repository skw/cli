package api

import (
	"testing"

	"github.com/cli/cli/v2/pkg/httpmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIssueRepositoryDatabaseID(t *testing.T) {
	tests := []struct {
		name  string
		issue Issue
		want  int64
	}{
		{
			name:  "the repository field was requested",
			issue: Issue{Repository: &PRRepository{DatabaseID: 1234}},
			want:  1234,
		},
		{
			name:  "the repository field was not requested",
			issue: Issue{},
			want:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.issue.RepositoryDatabaseID())
		})
	}
}

func TestIssueRepositoryViewerPermission(t *testing.T) {
	tests := []struct {
		name  string
		issue Issue
		want  string
	}{
		{
			name:  "the repository field was requested",
			issue: Issue{Repository: &PRRepository{ViewerPermission: "WRITE"}},
			want:  "WRITE",
		},
		{
			name:  "the repository field was not requested",
			issue: Issue{},
			want:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.issue.RepositoryViewerPermission())
		})
	}
}

func TestDeferredUpdateIssue_RelatesTo(t *testing.T) {
	relatesToMatcher := func(mutation, relatedID string) httpmock.Matcher {
		return httpmock.GraphQLMutationMatcher(`mutation `+mutation+`\b`, func(input map[string]any) bool {
			return input["issueId"] == "ISSUE_ID" && input["relatedIssueId"] == relatedID
		})
	}

	tests := []struct {
		name      string
		opts      DeferredUpdateIssueOptions
		httpStubs func(*httpmock.Registry)
		wantErrs  []string
	}{
		{
			name: "adds and removes links",
			opts: DeferredUpdateIssueOptions{
				AddRelatesToIDs:    []string{"I_A", "I_B"},
				RemoveRelatesToIDs: []string{"I_C"},
			},
			httpStubs: func(reg *httpmock.Registry) {
				reg.Register(relatesToMatcher("AddRelatesTo", "I_A"),
					httpmock.StringResponse(`{"data":{"addRelatesTo":{"issue":{"id":"ISSUE_ID"}}}}`))
				reg.Register(relatesToMatcher("AddRelatesTo", "I_B"),
					httpmock.StringResponse(`{"data":{"addRelatesTo":{"issue":{"id":"ISSUE_ID"}}}}`))
				reg.Register(relatesToMatcher("RemoveRelatesTo", "I_C"),
					httpmock.StringResponse(`{"data":{"removeRelatesTo":{"issue":{"id":"ISSUE_ID"}}}}`))
			},
		},
		{
			name: "joins errors when links fail",
			opts: DeferredUpdateIssueOptions{
				AddRelatesToIDs:    []string{"I_A", "I_B"},
				RemoveRelatesToIDs: []string{"I_C"},
			},
			httpStubs: func(reg *httpmock.Registry) {
				reg.Register(relatesToMatcher("AddRelatesTo", "I_A"),
					httpmock.StringResponse(`{"errors":[{"message":"cannot link I_A"}]}`))
				reg.Register(relatesToMatcher("AddRelatesTo", "I_B"),
					httpmock.StringResponse(`{"data":{"addRelatesTo":{"issue":{"id":"ISSUE_ID"}}}}`))
				reg.Register(relatesToMatcher("RemoveRelatesTo", "I_C"),
					httpmock.StringResponse(`{"errors":[{"message":"cannot unlink I_C"}]}`))
			},
			wantErrs: []string{"cannot link I_A", "cannot unlink I_C"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reg := &httpmock.Registry{}
			defer reg.Verify(t)
			tt.httpStubs(reg)
			client := newTestClient(reg)

			opts := tt.opts
			opts.IssueID = "ISSUE_ID"
			opts.Hostname = "github.com"
			err := DeferredUpdateIssue(client, opts)

			if len(tt.wantErrs) == 0 {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			for _, want := range tt.wantErrs {
				assert.ErrorContains(t, err, want)
			}
		})
	}
}
