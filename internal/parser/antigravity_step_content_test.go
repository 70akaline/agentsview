package parser

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAntigravityTypedResultStates(t *testing.T) {
	call := encodePB([]pbField{{num: 1, wire: pbWireBytes, bytes: []byte("call_failed")}})
	metadata := encodePB([]pbField{{num: 4, wire: pbWireBytes, bytes: call}})
	for _, tc := range []struct {
		name    string
		fields  []pbField
		role    RoleType
		content string
		result  string
		status  string
	}{
		{
			name: "failed execution without a result body", role: RoleUser, result: "Permission denied", status: "failed",
			fields: []pbField{
				{num: 4, wire: pbWireVarint, varint: 7},
				{num: 5, wire: pbWireBytes, bytes: metadata},
				{num: 31, wire: pbWireBytes, bytes: encodePB([]pbField{{num: 3, wire: pbWireBytes, bytes: []byte("Permission denied")}})},
			},
		},
		{
			name: "successful empty output", role: RoleUser, status: "completed",
			fields: []pbField{
				{num: 4, wire: pbWireVarint, varint: 3},
				{num: 5, wire: pbWireBytes, bytes: metadata},
				{num: 140, wire: pbWireBytes, bytes: encodePB([]pbField{{num: 2, wire: pbWireBytes}})},
			},
		},
		{
			name: "unlinked output retains tool role", role: RoleTool, content: "Unlinked output",
			fields: []pbField{{num: 140, wire: pbWireBytes, bytes: encodePB([]pbField{
				{num: 2, wire: pbWireBytes, bytes: encodePB([]pbField{{num: 1, wire: pbWireBytes, bytes: []byte("Unlinked output")}})},
			})}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			msg, ok := decodeAntigravityStep(2, 132, encodePB(tc.fields))
			require.True(t, ok)
			assert.Equal(t, tc.role, msg.Role)
			assert.Equal(t, tc.content, msg.Content)
			assert.Empty(t, msg.ToolCalls, "a result must not create another invocation")
			if tc.role == RoleTool {
				assert.Empty(t, msg.ToolResults)
				return
			}
			require.Len(t, msg.ToolResults, 1)
			assert.Equal(t, "call_failed", msg.ToolResults[0].ToolUseID)
			assert.Equal(t, tc.result, msg.ToolResults[0].DecodedContent())
			assert.Equal(t, tc.status, msg.ToolResults[0].Status)
		})
	}
}

func TestAntigravityThinkingOnlyPlanner(t *testing.T) {
	payload := encodePB([]pbField{{num: 20, wire: pbWireBytes, bytes: encodePB([]pbField{
		{num: 3, wire: pbWireBytes, bytes: []byte("Think.")},
	})}})
	msg, ok := decodeAntigravityStep(1, 15, payload)
	require.True(t, ok)
	assert.Equal(t, RoleAssistant, msg.Role)
	assert.Empty(t, msg.Content)
	assert.True(t, msg.HasThinking)
	assert.Equal(t, "Think.", msg.ThinkingText)
}
