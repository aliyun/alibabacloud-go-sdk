// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStreamAgentEventsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetContent(v []*AgentEventContent) *StreamAgentEventsResponseBody
	GetContent() []*AgentEventContent
	SetContentType(v string) *StreamAgentEventsResponseBody
	GetContentType() *string
	SetDelta(v *StreamAgentEventsResponseBodyDelta) *StreamAgentEventsResponseBody
	GetDelta() *StreamAgentEventsResponseBodyDelta
	SetEventId(v string) *StreamAgentEventsResponseBody
	GetEventId() *string
	SetFileId(v string) *StreamAgentEventsResponseBody
	GetFileId() *string
	SetInput(v string) *StreamAgentEventsResponseBody
	GetInput() *string
	SetIsError(v bool) *StreamAgentEventsResponseBody
	GetIsError() *bool
	SetMcpToolUseId(v string) *StreamAgentEventsResponseBody
	GetMcpToolUseId() *string
	SetModelRequestStartId(v string) *StreamAgentEventsResponseBody
	GetModelRequestStartId() *string
	SetName(v string) *StreamAgentEventsResponseBody
	GetName() *string
	SetOriginalFilename(v string) *StreamAgentEventsResponseBody
	GetOriginalFilename() *string
	SetProcessedTime(v int64) *StreamAgentEventsResponseBody
	GetProcessedTime() *int64
	SetRequestId(v string) *StreamAgentEventsResponseBody
	GetRequestId() *string
	SetSize(v int64) *StreamAgentEventsResponseBody
	GetSize() *int64
	SetSkillPath(v string) *StreamAgentEventsResponseBody
	GetSkillPath() *string
	SetStopReason(v *AgentEventStopReason) *StreamAgentEventsResponseBody
	GetStopReason() *AgentEventStopReason
	SetToolUseId(v string) *StreamAgentEventsResponseBody
	GetToolUseId() *string
	SetType(v string) *StreamAgentEventsResponseBody
	GetType() *string
}

type StreamAgentEventsResponseBody struct {
	// The list of message content blocks.
	Content []*AgentEventContent `json:"Content,omitempty" xml:"Content,omitempty" type:"Repeated"`
	// The content type of the file. This field is returned only for file-related events.
	//
	// example:
	//
	// application/pdf
	ContentType *string `json:"ContentType,omitempty" xml:"ContentType,omitempty"`
	// The incremental output content.
	Delta *StreamAgentEventsResponseBodyDelta `json:"Delta,omitempty" xml:"Delta,omitempty" type:"Struct"`
	// The event ID.
	//
	// example:
	//
	// evt_00***2gh8
	EventId *string `json:"EventId,omitempty" xml:"EventId,omitempty"`
	// The file ID. This field is returned only for file-related events.
	//
	// example:
	//
	// file_01***0565
	FileId *string `json:"FileId,omitempty" xml:"FileId,omitempty"`
	// The parameters for the tool invocation in JSON string format. This field is returned only for tool invocation events.
	//
	// example:
	//
	// {"command":"aliyun hbr DescribeRegions"}
	Input *string `json:"Input,omitempty" xml:"Input,omitempty"`
	// Specifies whether an error occurred during tool execution. This field is returned only for tool result events.
	IsError *bool `json:"IsError,omitempty" xml:"IsError,omitempty"`
	// The ID of the MCP tool invocation. This field is returned only for MCP tool invocation events.
	//
	// example:
	//
	// evt_01***d914
	McpToolUseId *string `json:"McpToolUseId,omitempty" xml:"McpToolUseId,omitempty"`
	// The ID of the associated model_request_start event. This field is returned only for span.model_request_end events.
	//
	// example:
	//
	// evt_01***d914
	ModelRequestStartId *string `json:"ModelRequestStartId,omitempty" xml:"ModelRequestStartId,omitempty"`
	// The name of the tool. This field is returned only for tool invocation events.
	//
	// example:
	//
	// Bash
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The original file name. This field is returned only for file-related events.
	//
	// example:
	//
	// report.pdf
	OriginalFilename *string `json:"OriginalFilename,omitempty" xml:"OriginalFilename,omitempty"`
	// The time when the event was processed. The value is a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1764835200
	ProcessedTime *int64 `json:"ProcessedTime,omitempty" xml:"ProcessedTime,omitempty"`
	// The unique identifier of the request.
	//
	// example:
	//
	// 700683DE-***-7DF9
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The size of the file in bytes. This field is returned only for file-related events.
	//
	// example:
	//
	// 1234
	Size *int64 `json:"Size,omitempty" xml:"Size,omitempty"`
	// The logical path of the skill. The format is skill name or skill name/document name, such as alibabacloud-hbr-assistant/ecs_file_backup_standard_edition. This field is returned only for events that read skill documents.
	//
	// example:
	//
	// alibabacloud-cloudbackup-skill/ecs_file_backup_standard_edition
	SkillPath *string `json:"SkillPath,omitempty" xml:"SkillPath,omitempty"`
	// The stop reason object. Valid values for the type field: end_turn (normal end), requires_action (waiting for user response), max_tokens (maximum length reached), max_turns (maximum turns reached), cancelled (cancelled), error (execution error), retries_exhausted (retries exhausted), and budget_reached (budget limit reached).
	StopReason *AgentEventStopReason `json:"StopReason,omitempty" xml:"StopReason,omitempty"`
	// The ID of the tool invocation. This field is returned only for tool invocation events.
	//
	// example:
	//
	// evt_00***2gh8
	ToolUseId *string `json:"ToolUseId,omitempty" xml:"ToolUseId,omitempty"`
	// The event type. Valid values: user.message (user message), text (agent reply), tool_use (tool invocation), tool_result (tool execution result), session.status_idle (session idle), and session.status_running (session running).
	//
	// example:
	//
	// user.message
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s StreamAgentEventsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s StreamAgentEventsResponseBody) GoString() string {
	return s.String()
}

func (s *StreamAgentEventsResponseBody) GetContent() []*AgentEventContent {
	return s.Content
}

func (s *StreamAgentEventsResponseBody) GetContentType() *string {
	return s.ContentType
}

func (s *StreamAgentEventsResponseBody) GetDelta() *StreamAgentEventsResponseBodyDelta {
	return s.Delta
}

func (s *StreamAgentEventsResponseBody) GetEventId() *string {
	return s.EventId
}

func (s *StreamAgentEventsResponseBody) GetFileId() *string {
	return s.FileId
}

func (s *StreamAgentEventsResponseBody) GetInput() *string {
	return s.Input
}

func (s *StreamAgentEventsResponseBody) GetIsError() *bool {
	return s.IsError
}

func (s *StreamAgentEventsResponseBody) GetMcpToolUseId() *string {
	return s.McpToolUseId
}

func (s *StreamAgentEventsResponseBody) GetModelRequestStartId() *string {
	return s.ModelRequestStartId
}

func (s *StreamAgentEventsResponseBody) GetName() *string {
	return s.Name
}

func (s *StreamAgentEventsResponseBody) GetOriginalFilename() *string {
	return s.OriginalFilename
}

func (s *StreamAgentEventsResponseBody) GetProcessedTime() *int64 {
	return s.ProcessedTime
}

func (s *StreamAgentEventsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *StreamAgentEventsResponseBody) GetSize() *int64 {
	return s.Size
}

func (s *StreamAgentEventsResponseBody) GetSkillPath() *string {
	return s.SkillPath
}

func (s *StreamAgentEventsResponseBody) GetStopReason() *AgentEventStopReason {
	return s.StopReason
}

func (s *StreamAgentEventsResponseBody) GetToolUseId() *string {
	return s.ToolUseId
}

func (s *StreamAgentEventsResponseBody) GetType() *string {
	return s.Type
}

func (s *StreamAgentEventsResponseBody) SetContent(v []*AgentEventContent) *StreamAgentEventsResponseBody {
	s.Content = v
	return s
}

func (s *StreamAgentEventsResponseBody) SetContentType(v string) *StreamAgentEventsResponseBody {
	s.ContentType = &v
	return s
}

func (s *StreamAgentEventsResponseBody) SetDelta(v *StreamAgentEventsResponseBodyDelta) *StreamAgentEventsResponseBody {
	s.Delta = v
	return s
}

func (s *StreamAgentEventsResponseBody) SetEventId(v string) *StreamAgentEventsResponseBody {
	s.EventId = &v
	return s
}

func (s *StreamAgentEventsResponseBody) SetFileId(v string) *StreamAgentEventsResponseBody {
	s.FileId = &v
	return s
}

func (s *StreamAgentEventsResponseBody) SetInput(v string) *StreamAgentEventsResponseBody {
	s.Input = &v
	return s
}

func (s *StreamAgentEventsResponseBody) SetIsError(v bool) *StreamAgentEventsResponseBody {
	s.IsError = &v
	return s
}

func (s *StreamAgentEventsResponseBody) SetMcpToolUseId(v string) *StreamAgentEventsResponseBody {
	s.McpToolUseId = &v
	return s
}

func (s *StreamAgentEventsResponseBody) SetModelRequestStartId(v string) *StreamAgentEventsResponseBody {
	s.ModelRequestStartId = &v
	return s
}

func (s *StreamAgentEventsResponseBody) SetName(v string) *StreamAgentEventsResponseBody {
	s.Name = &v
	return s
}

func (s *StreamAgentEventsResponseBody) SetOriginalFilename(v string) *StreamAgentEventsResponseBody {
	s.OriginalFilename = &v
	return s
}

func (s *StreamAgentEventsResponseBody) SetProcessedTime(v int64) *StreamAgentEventsResponseBody {
	s.ProcessedTime = &v
	return s
}

func (s *StreamAgentEventsResponseBody) SetRequestId(v string) *StreamAgentEventsResponseBody {
	s.RequestId = &v
	return s
}

func (s *StreamAgentEventsResponseBody) SetSize(v int64) *StreamAgentEventsResponseBody {
	s.Size = &v
	return s
}

func (s *StreamAgentEventsResponseBody) SetSkillPath(v string) *StreamAgentEventsResponseBody {
	s.SkillPath = &v
	return s
}

func (s *StreamAgentEventsResponseBody) SetStopReason(v *AgentEventStopReason) *StreamAgentEventsResponseBody {
	s.StopReason = v
	return s
}

func (s *StreamAgentEventsResponseBody) SetToolUseId(v string) *StreamAgentEventsResponseBody {
	s.ToolUseId = &v
	return s
}

func (s *StreamAgentEventsResponseBody) SetType(v string) *StreamAgentEventsResponseBody {
	s.Type = &v
	return s
}

func (s *StreamAgentEventsResponseBody) Validate() error {
	if s.Content != nil {
		for _, item := range s.Content {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Delta != nil {
		if err := s.Delta.Validate(); err != nil {
			return err
		}
	}
	if s.StopReason != nil {
		if err := s.StopReason.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type StreamAgentEventsResponseBodyDelta struct {
	// The message content block. The type field indicates the content block type, such as text for a text block, and the text field contains the text content.
	Content *AgentEventContent `json:"Content,omitempty" xml:"Content,omitempty"`
}

func (s StreamAgentEventsResponseBodyDelta) String() string {
	return dara.Prettify(s)
}

func (s StreamAgentEventsResponseBodyDelta) GoString() string {
	return s.String()
}

func (s *StreamAgentEventsResponseBodyDelta) GetContent() *AgentEventContent {
	return s.Content
}

func (s *StreamAgentEventsResponseBodyDelta) SetContent(v *AgentEventContent) *StreamAgentEventsResponseBodyDelta {
	s.Content = v
	return s
}

func (s *StreamAgentEventsResponseBodyDelta) Validate() error {
	if s.Content != nil {
		if err := s.Content.Validate(); err != nil {
			return err
		}
	}
	return nil
}
