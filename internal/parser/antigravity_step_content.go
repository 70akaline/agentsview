package parser

import "strings"

// Field paths are defined by trajectory.proto, cortex.proto and
// codeium_common.proto embedded in the official Antigravity CLI binary.
// Decode the typed bodies before considering the legacy string walker: its
// metadata and tool outputs are not assistant dialogue.
func decodeAntigravityPlannerStep(step antigravityStep, fields []agProtoField) (ParsedMessage, bool) {
	msg := ParsedMessage{Role: RoleAssistant, Timestamp: step.timestamp, SourceType: "PLANNER_RESPONSE"}
	for _, field := range fields {
		switch field.Number {
		case 1:
			msg.Content, _ = agProtoString(field)
		case 3:
			msg.ThinkingText, _ = agProtoString(field)
		case 7:
			var call ParsedToolCall
			for _, part := range field.Nested {
				switch part.Number {
				case 1:
					call.ToolUseID, _ = agProtoString(part)
				case 2:
					call.ToolName, _ = agProtoString(part)
				case 3:
					call.InputJSON, _ = agProtoString(part)
				}
			}
			if call.ToolName != "" {
				call.Category = NormalizeToolCategory(call.ToolName)
				msg.ToolCalls = append(msg.ToolCalls, call)
			}
		}
	}
	msg.Content = strings.ReplaceAll(msg.Content, "\x00", "\uFFFD")
	msg.ThinkingText = strings.ReplaceAll(msg.ThinkingText, "\x00", "\uFFFD")
	msg.ContentLength = len(msg.Content)
	msg.HasThinking = msg.ThinkingText != ""
	msg.HasToolUse = len(msg.ToolCalls) > 0
	return msg, msg.Content != "" || msg.HasThinking || msg.HasToolUse
}

func decodeAntigravityGenericStep(step antigravityStep, fields []agProtoField) (ParsedMessage, bool) {
	result, ok := agProtoFind(fields, 2)
	text, _ := agProtoFind(result.Nested, 1)
	content, _ := agProtoString(text)
	stepError, hasError := agProtoFind(step.fields, 31)
	if !ok && !hasError {
		return ParsedMessage{}, false
	}
	if hasError {
		// Failed executions can have no GenericStepResult at all. Keep the
		// producer's full error, or its shorter display message when absent.
		for _, number := range []int{3, 2, 1} {
			field, _ := agProtoFind(stepError.Nested, number)
			if message, _ := agProtoString(field); message != "" {
				if content != "" {
					content += "\n\n"
				}
				content += message
				break
			}
		}
	}
	content = strings.ReplaceAll(content, "\x00", "\uFFFD")
	metadata, _ := agProtoFind(step.fields, 5)
	call, _ := agProtoFind(metadata.Nested, 4)
	id, _ := agProtoFind(call.Nested, 1)
	toolUseID, _ := agProtoString(id)
	if toolUseID == "" {
		// A standalone result still has tool semantics, but without a native
		// call ID there is no safe association to a previous invocation.
		return ParsedMessage{
			Role: RoleTool, Content: content, ContentLength: len(content), Timestamp: step.timestamp, SourceType: "GENERIC",
		}, content != ""
	}
	// Empty user rows are the ingest contract for result carriers: attach the
	// result to its native call ID and remove the carrier from the transcript.
	toolResult := ParsedToolResult{ToolUseID: toolUseID, ContentText: content, ContentLength: len(content)}
	status, _ := agProtoFind(step.fields, 4)
	switch status.Varint {
	case 3:
		toolResult.Source, toolResult.Status = "antigravity", "completed"
	case 4, 7:
		toolResult.Source, toolResult.Status = "antigravity", "failed"
	}
	if content == "" {
		toolResult.ContentRaw = `""`
	}
	return ParsedMessage{
		Role: RoleUser, Timestamp: step.timestamp, SourceType: "GENERIC",
		ToolResults: []ParsedToolResult{toolResult},
	}, true
}
