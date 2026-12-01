package parser_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.kenn.io/agentsview/internal/ingest"
	"go.kenn.io/agentsview/internal/parser"
)

func TestAntigravityTypedContentThroughIngest(t *testing.T) {
	const id = "dddd1111-2222-3333-4444-555555555555"
	const transcript = `{"step_index":0,"source":"USER_EXPLICIT","type":"USER_INPUT","content":"Count the lines."}
{"step_index":1,"source":"MODEL","type":"PLANNER_RESPONSE","tool_calls":[{"name":"read_file","args":{"Path":"\"/w/sample.txt\""}},{"name":"run_command","args":{"CommandLine":"\"wc -l /w/sample.txt\""}}]}
{"step_index":2,"source":"MODEL","type":"GENERIC","content":"Duplicated brain rendering of alpha and beta"}
{"step_index":3,"source":"MODEL","type":"GENERIC","content":"Duplicated brain rendering of line count"}
{"step_index":4,"source":"MODEL","type":"PLANNER_RESPONSE","content":"Two lines."}
`
	for _, agent := range []parser.AgentType{parser.AgentAntigravity, parser.AgentAntigravityCLI} {
		for _, brain := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/brain=%t", agent, brain), func(t *testing.T) {
				root := t.TempDir()
				path := filepath.Join(root, "conversations", id+".db")
				require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
				data, err := os.ReadFile(filepath.Join("testdata", "data-version-corpus", string(agent), "conversations", id+".db"))
				require.NoError(t, err)
				require.NoError(t, os.WriteFile(path, data, 0o600))
				if brain {
					logPath := filepath.Join(root, "brain", id, ".system_generated", "logs", "transcript.jsonl")
					require.NoError(t, os.MkdirAll(filepath.Dir(logPath), 0o755))
					require.NoError(t, os.WriteFile(logPath, []byte(transcript), 0o600))
				}
				provider, ok := parser.NewProvider(agent, parser.ProviderConfig{Roots: []string{root}})
				require.True(t, ok)
				sources, err := provider.Discover(t.Context())
				require.NoError(t, err)
				require.Len(t, sources, 1)
				assert.Equal(t, path, sources[0].FingerprintKey, "source identity does not depend on transcript projection")
				outcome, err := provider.Parse(parser.WithoutFilesystemProjectDiscovery(t.Context()), parser.ParseRequest{Source: sources[0], Machine: "test"})
				require.NoError(t, err)
				require.Len(t, outcome.Results, 1)
				parsed := outcome.Results[0].Result
				assert.Equal(t, string(agent)+":"+id, parsed.Session.ID)
				assert.Equal(t, path, parsed.Session.File.Path)
				assert.Equal(t, 1, parsed.Session.UserMessageCount)
				require.Len(t, parsed.Messages, 5, "brain and SQLite share step identities")
				candidate, err := ingest.PrepareCandidate(t.Context(), parsed, ingest.ContentOptions{})
				require.NoError(t, err)
				prepared, err := ingest.FinalizeRows(t.Context(), candidate, ingest.ContentOptions{})
				require.NoError(t, err)
				require.Len(t, prepared.Messages, 3, "tool results are attached, not assistant messages")
				planner := prepared.Messages[1]
				assert.Equal(t, "assistant", planner.Role)
				assert.Equal(t, "Checking.", planner.Content)
				assert.True(t, planner.HasThinking)
				assert.Equal(t, "Need both results.", planner.ThinkingText)
				require.Len(t, planner.ToolCalls, 2)
				assert.Equal(t, "call_read", planner.ToolCalls[0].ToolUseID)
				assert.Equal(t, `{"Path":"/w/sample.txt"}`, planner.ToolCalls[0].InputJSON)
				assert.Equal(t, "alpha\nbeta\n", planner.ToolCalls[0].ResultContent)
				assert.Equal(t, "call_run", planner.ToolCalls[1].ToolUseID)
				assert.Equal(t, "2 /w/sample.txt", planner.ToolCalls[1].ResultContent)
				assert.Equal(t, "Two lines.", prepared.Messages[2].Content)
			})
		}
	}
}
