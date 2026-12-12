package api

import (
	"fmt"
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

func TestCloseIssueReferences(t *testing.T) {
	mutations := []struct {
		name     string
		mutation string
		call     func(*Client, string, string, []string) error
		limitErr string
	}{
		{
			name:     "add",
			mutation: "AddCloseIssueReferences",
			call:     AddCloseIssueReferences,
			limitErr: "cannot link more than 10 pull requests to an issue at once",
		},
		{
			name:     "remove",
			mutation: "RemoveCloseIssueReferences",
			call:     RemoveCloseIssueReferences,
			limitErr: "cannot unlink more than 10 pull requests from an issue at once",
		},
	}

	for _, m := range mutations {
		t.Run(m.name+" sends the issue and pull request IDs", func(t *testing.T) {
			reg := &httpmock.Registry{}
			defer reg.Verify(t)
			reg.Register(
				httpmock.GraphQL(fmt.Sprintf(`mutation %s\b`, m.mutation)),
				httpmock.GraphQLMutation(`{"data":{}}`, func(inputs map[string]any) {
					assert.Equal(t, "ISSUE-ID", inputs["issueId"])
					assert.Equal(t, []any{"PR-1", "PR-2"}, inputs["pullRequestIds"])
				}),
			)

			err := m.call(newTestClient(reg), "github.com", "ISSUE-ID", []string{"PR-1", "PR-2"})
			require.NoError(t, err)
		})

		t.Run(m.name+" rejects more than 10 pull requests without a request", func(t *testing.T) {
			reg := &httpmock.Registry{}
			defer reg.Verify(t)

			ids := make([]string, 11)
			for i := range ids {
				ids[i] = fmt.Sprintf("PR-%d", i)
			}

			err := m.call(newTestClient(reg), "github.com", "ISSUE-ID", ids)
			require.EqualError(t, err, m.limitErr)
		})
	}
}
