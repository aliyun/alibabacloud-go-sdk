// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitAgentToolResultRequest interface {
	dara.Model
	String() string
	GoString() string
	SetContent(v string) *SubmitAgentToolResultRequest
	GetContent() *string
	SetCustomToolUseId(v string) *SubmitAgentToolResultRequest
	GetCustomToolUseId() *string
	SetIsError(v bool) *SubmitAgentToolResultRequest
	GetIsError() *bool
}

type SubmitAgentToolResultRequest struct {
	// The text of the tool result, which is the user\"s response to the follow-up question. Maximum length: 8,000 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// Select Option 1: Use the basic edition of Cloud Backup for ECS file backup
	Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
	// The event ID of the associated custom tool calling invoke (the event ID of agent.custom_tool_use).
	//
	// This parameter is required.
	//
	// example:
	//
	// evt_00***2gh8
	CustomToolUseId *string `json:"CustomToolUseId,omitempty" xml:"CustomToolUseId,omitempty"`
	// Specifies whether the tool execution encountered an error. Default value: false.
	IsError *bool `json:"IsError,omitempty" xml:"IsError,omitempty"`
}

func (s SubmitAgentToolResultRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitAgentToolResultRequest) GoString() string {
	return s.String()
}

func (s *SubmitAgentToolResultRequest) GetContent() *string {
	return s.Content
}

func (s *SubmitAgentToolResultRequest) GetCustomToolUseId() *string {
	return s.CustomToolUseId
}

func (s *SubmitAgentToolResultRequest) GetIsError() *bool {
	return s.IsError
}

func (s *SubmitAgentToolResultRequest) SetContent(v string) *SubmitAgentToolResultRequest {
	s.Content = &v
	return s
}

func (s *SubmitAgentToolResultRequest) SetCustomToolUseId(v string) *SubmitAgentToolResultRequest {
	s.CustomToolUseId = &v
	return s
}

func (s *SubmitAgentToolResultRequest) SetIsError(v bool) *SubmitAgentToolResultRequest {
	s.IsError = &v
	return s
}

func (s *SubmitAgentToolResultRequest) Validate() error {
	return dara.Validate(s)
}
