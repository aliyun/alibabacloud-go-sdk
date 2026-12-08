// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgentEventsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListAgentEventsResponseBodyData) *ListAgentEventsResponseBody
	GetData() *ListAgentEventsResponseBodyData
	SetRequestId(v string) *ListAgentEventsResponseBody
	GetRequestId() *string
}

type ListAgentEventsResponseBody struct {
	// The response data.
	Data *ListAgentEventsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 700683DE-***-7DF9
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListAgentEventsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAgentEventsResponseBody) GoString() string {
	return s.String()
}

func (s *ListAgentEventsResponseBody) GetData() *ListAgentEventsResponseBodyData {
	return s.Data
}

func (s *ListAgentEventsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAgentEventsResponseBody) SetData(v *ListAgentEventsResponseBodyData) *ListAgentEventsResponseBody {
	s.Data = v
	return s
}

func (s *ListAgentEventsResponseBody) SetRequestId(v string) *ListAgentEventsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAgentEventsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAgentEventsResponseBodyData struct {
	// The response content.
	Content []*ListAgentEventsResponseBodyDataContent `json:"Content,omitempty" xml:"Content,omitempty" type:"Repeated"`
	// The maximum number of results requested.
	//
	// example:
	//
	// 50
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token.
	//
	// example:
	//
	// ZXZ0OmV2***MmdoOA
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
}

func (s ListAgentEventsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListAgentEventsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListAgentEventsResponseBodyData) GetContent() []*ListAgentEventsResponseBodyDataContent {
	return s.Content
}

func (s *ListAgentEventsResponseBodyData) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAgentEventsResponseBodyData) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAgentEventsResponseBodyData) SetContent(v []*ListAgentEventsResponseBodyDataContent) *ListAgentEventsResponseBodyData {
	s.Content = v
	return s
}

func (s *ListAgentEventsResponseBodyData) SetMaxResults(v int32) *ListAgentEventsResponseBodyData {
	s.MaxResults = &v
	return s
}

func (s *ListAgentEventsResponseBodyData) SetNextToken(v string) *ListAgentEventsResponseBodyData {
	s.NextToken = &v
	return s
}

func (s *ListAgentEventsResponseBodyData) Validate() error {
	if s.Content != nil {
		for _, item := range s.Content {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAgentEventsResponseBodyDataContent struct {
	// The message content blocks.
	Content []*AgentEventContent `json:"Content,omitempty" xml:"Content,omitempty" type:"Repeated"`
	// The file content type. This parameter is returned only for file-related events.
	//
	// example:
	//
	// application/pdf
	ContentType *string `json:"ContentType,omitempty" xml:"ContentType,omitempty"`
	// The event ID.
	//
	// example:
	//
	// evt_00***2gh8
	EventId *string `json:"EventId,omitempty" xml:"EventId,omitempty"`
	// The file ID. This parameter is returned only for file-related events.
	//
	// example:
	//
	// file_01***0565
	FileId *string `json:"FileId,omitempty" xml:"FileId,omitempty"`
	// The tool calling parameters in JSON string format. This parameter is returned only for tool calling events.
	//
	// example:
	//
	// {"command":"aliyun hbr DescribeRegions"}
	Input *string `json:"Input,omitempty" xml:"Input,omitempty"`
	// Indicates whether the tool execution failed. This parameter is returned only for tool result events.
	IsError *bool `json:"IsError,omitempty" xml:"IsError,omitempty"`
	// The MCP tool calling ID. This parameter is returned only for MCP tool calling events.
	//
	// example:
	//
	// evt_01***d914
	McpToolUseId *string `json:"McpToolUseId,omitempty" xml:"McpToolUseId,omitempty"`
	// The ID of the associated model_request_start event. This parameter is returned only for span.model_request_end events.
	//
	// example:
	//
	// evt_01***d914
	ModelRequestStartId *string `json:"ModelRequestStartId,omitempty" xml:"ModelRequestStartId,omitempty"`
	// The tool name. This parameter is returned only for tool calling events.
	//
	// example:
	//
	// Bash
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The original file name. This parameter is returned only for file-related events.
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
	// The file size in bytes. This parameter is returned only for file-related events.
	//
	// example:
	//
	// 1234
	Size *int64 `json:"Size,omitempty" xml:"Size,omitempty"`
	// The logical path of the skill. The format is skill name or skill name/document name, such as alibabacloud-hbr-assistant/ecs_file_backup_standard_edition. This parameter is returned only for events that read skill documents.
	//
	// example:
	//
	// alibabacloud-cloudbackup-skill/ecs_file_backup_standard_edition
	SkillPath *string `json:"SkillPath,omitempty" xml:"SkillPath,omitempty"`
	// The stop reason object. Valid values of the type field: end_turn (normal end), requires_action (waiting for user input), max_tokens (maximum length reached), max_turns (maximum turns reached), cancelled (cancelled), error (execution error), retries_exhausted (retries exhausted), and budget_reached (budget limit reached).
	StopReason *AgentEventStopReason `json:"StopReason,omitempty" xml:"StopReason,omitempty"`
	// The tool calling ID. This parameter is returned only for tool calling events.
	//
	// example:
	//
	// evt_00***2gh8
	ToolUseId *string `json:"ToolUseId,omitempty" xml:"ToolUseId,omitempty"`
	// The event type. Valid values: user.message (user message), text (agent reply), tool_use (tool calling), tool_result (tool execution result), session.status_idle (session idle), and session.status_running (session running).
	//
	// example:
	//
	// user.message
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListAgentEventsResponseBodyDataContent) String() string {
	return dara.Prettify(s)
}

func (s ListAgentEventsResponseBodyDataContent) GoString() string {
	return s.String()
}

func (s *ListAgentEventsResponseBodyDataContent) GetContent() []*AgentEventContent {
	return s.Content
}

func (s *ListAgentEventsResponseBodyDataContent) GetContentType() *string {
	return s.ContentType
}

func (s *ListAgentEventsResponseBodyDataContent) GetEventId() *string {
	return s.EventId
}

func (s *ListAgentEventsResponseBodyDataContent) GetFileId() *string {
	return s.FileId
}

func (s *ListAgentEventsResponseBodyDataContent) GetInput() *string {
	return s.Input
}

func (s *ListAgentEventsResponseBodyDataContent) GetIsError() *bool {
	return s.IsError
}

func (s *ListAgentEventsResponseBodyDataContent) GetMcpToolUseId() *string {
	return s.McpToolUseId
}

func (s *ListAgentEventsResponseBodyDataContent) GetModelRequestStartId() *string {
	return s.ModelRequestStartId
}

func (s *ListAgentEventsResponseBodyDataContent) GetName() *string {
	return s.Name
}

func (s *ListAgentEventsResponseBodyDataContent) GetOriginalFilename() *string {
	return s.OriginalFilename
}

func (s *ListAgentEventsResponseBodyDataContent) GetProcessedTime() *int64 {
	return s.ProcessedTime
}

func (s *ListAgentEventsResponseBodyDataContent) GetSize() *int64 {
	return s.Size
}

func (s *ListAgentEventsResponseBodyDataContent) GetSkillPath() *string {
	return s.SkillPath
}

func (s *ListAgentEventsResponseBodyDataContent) GetStopReason() *AgentEventStopReason {
	return s.StopReason
}

func (s *ListAgentEventsResponseBodyDataContent) GetToolUseId() *string {
	return s.ToolUseId
}

func (s *ListAgentEventsResponseBodyDataContent) GetType() *string {
	return s.Type
}

func (s *ListAgentEventsResponseBodyDataContent) SetContent(v []*AgentEventContent) *ListAgentEventsResponseBodyDataContent {
	s.Content = v
	return s
}

func (s *ListAgentEventsResponseBodyDataContent) SetContentType(v string) *ListAgentEventsResponseBodyDataContent {
	s.ContentType = &v
	return s
}

func (s *ListAgentEventsResponseBodyDataContent) SetEventId(v string) *ListAgentEventsResponseBodyDataContent {
	s.EventId = &v
	return s
}

func (s *ListAgentEventsResponseBodyDataContent) SetFileId(v string) *ListAgentEventsResponseBodyDataContent {
	s.FileId = &v
	return s
}

func (s *ListAgentEventsResponseBodyDataContent) SetInput(v string) *ListAgentEventsResponseBodyDataContent {
	s.Input = &v
	return s
}

func (s *ListAgentEventsResponseBodyDataContent) SetIsError(v bool) *ListAgentEventsResponseBodyDataContent {
	s.IsError = &v
	return s
}

func (s *ListAgentEventsResponseBodyDataContent) SetMcpToolUseId(v string) *ListAgentEventsResponseBodyDataContent {
	s.McpToolUseId = &v
	return s
}

func (s *ListAgentEventsResponseBodyDataContent) SetModelRequestStartId(v string) *ListAgentEventsResponseBodyDataContent {
	s.ModelRequestStartId = &v
	return s
}

func (s *ListAgentEventsResponseBodyDataContent) SetName(v string) *ListAgentEventsResponseBodyDataContent {
	s.Name = &v
	return s
}

func (s *ListAgentEventsResponseBodyDataContent) SetOriginalFilename(v string) *ListAgentEventsResponseBodyDataContent {
	s.OriginalFilename = &v
	return s
}

func (s *ListAgentEventsResponseBodyDataContent) SetProcessedTime(v int64) *ListAgentEventsResponseBodyDataContent {
	s.ProcessedTime = &v
	return s
}

func (s *ListAgentEventsResponseBodyDataContent) SetSize(v int64) *ListAgentEventsResponseBodyDataContent {
	s.Size = &v
	return s
}

func (s *ListAgentEventsResponseBodyDataContent) SetSkillPath(v string) *ListAgentEventsResponseBodyDataContent {
	s.SkillPath = &v
	return s
}

func (s *ListAgentEventsResponseBodyDataContent) SetStopReason(v *AgentEventStopReason) *ListAgentEventsResponseBodyDataContent {
	s.StopReason = v
	return s
}

func (s *ListAgentEventsResponseBodyDataContent) SetToolUseId(v string) *ListAgentEventsResponseBodyDataContent {
	s.ToolUseId = &v
	return s
}

func (s *ListAgentEventsResponseBodyDataContent) SetType(v string) *ListAgentEventsResponseBodyDataContent {
	s.Type = &v
	return s
}

func (s *ListAgentEventsResponseBodyDataContent) Validate() error {
	if s.Content != nil {
		for _, item := range s.Content {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.StopReason != nil {
		if err := s.StopReason.Validate(); err != nil {
			return err
		}
	}
	return nil
}
