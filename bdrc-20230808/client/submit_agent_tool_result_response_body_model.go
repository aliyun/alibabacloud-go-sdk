// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitAgentToolResultResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *SubmitAgentToolResultResponseBodyData) *SubmitAgentToolResultResponseBody
	GetData() *SubmitAgentToolResultResponseBodyData
	SetRequestId(v string) *SubmitAgentToolResultResponseBody
	GetRequestId() *string
}

type SubmitAgentToolResultResponseBody struct {
	// The response data.
	Data *SubmitAgentToolResultResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The unique ID of the request.
	//
	// example:
	//
	// 700683DE-***-7DF9
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s SubmitAgentToolResultResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SubmitAgentToolResultResponseBody) GoString() string {
	return s.String()
}

func (s *SubmitAgentToolResultResponseBody) GetData() *SubmitAgentToolResultResponseBodyData {
	return s.Data
}

func (s *SubmitAgentToolResultResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SubmitAgentToolResultResponseBody) SetData(v *SubmitAgentToolResultResponseBodyData) *SubmitAgentToolResultResponseBody {
	s.Data = v
	return s
}

func (s *SubmitAgentToolResultResponseBody) SetRequestId(v string) *SubmitAgentToolResultResponseBody {
	s.RequestId = &v
	return s
}

func (s *SubmitAgentToolResultResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SubmitAgentToolResultResponseBodyData struct {
	// The list of message content blocks.
	Content []*SubmitAgentToolResultResponseBodyDataContent `json:"Content,omitempty" xml:"Content,omitempty" type:"Repeated"`
	// The event ID of the associated custom tool calling invoke.
	//
	// example:
	//
	// evt_00***2gh8
	CustomToolUseId *string `json:"CustomToolUseId,omitempty" xml:"CustomToolUseId,omitempty"`
	// The event ID.
	//
	// example:
	//
	// evt_00***2gh8
	EventId *string `json:"EventId,omitempty" xml:"EventId,omitempty"`
	// Indicates whether an execution error occurred.
	IsError *bool `json:"IsError,omitempty" xml:"IsError,omitempty"`
	// The event ID of the associated model_request_start event.
	//
	// example:
	//
	// evt_01***d914
	ModelRequestStartId *string `json:"ModelRequestStartId,omitempty" xml:"ModelRequestStartId,omitempty"`
	// The time when the event processing was completed, in epoch seconds.
	//
	// example:
	//
	// 1764835200
	ProcessedTime *int64 `json:"ProcessedTime,omitempty" xml:"ProcessedTime,omitempty"`
	// The session ID.
	//
	// example:
	//
	// sess_00***i62s
	SessionId *string `json:"SessionId,omitempty" xml:"SessionId,omitempty"`
	// The event type.
	//
	// example:
	//
	// user.custom_tool_result
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s SubmitAgentToolResultResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s SubmitAgentToolResultResponseBodyData) GoString() string {
	return s.String()
}

func (s *SubmitAgentToolResultResponseBodyData) GetContent() []*SubmitAgentToolResultResponseBodyDataContent {
	return s.Content
}

func (s *SubmitAgentToolResultResponseBodyData) GetCustomToolUseId() *string {
	return s.CustomToolUseId
}

func (s *SubmitAgentToolResultResponseBodyData) GetEventId() *string {
	return s.EventId
}

func (s *SubmitAgentToolResultResponseBodyData) GetIsError() *bool {
	return s.IsError
}

func (s *SubmitAgentToolResultResponseBodyData) GetModelRequestStartId() *string {
	return s.ModelRequestStartId
}

func (s *SubmitAgentToolResultResponseBodyData) GetProcessedTime() *int64 {
	return s.ProcessedTime
}

func (s *SubmitAgentToolResultResponseBodyData) GetSessionId() *string {
	return s.SessionId
}

func (s *SubmitAgentToolResultResponseBodyData) GetType() *string {
	return s.Type
}

func (s *SubmitAgentToolResultResponseBodyData) SetContent(v []*SubmitAgentToolResultResponseBodyDataContent) *SubmitAgentToolResultResponseBodyData {
	s.Content = v
	return s
}

func (s *SubmitAgentToolResultResponseBodyData) SetCustomToolUseId(v string) *SubmitAgentToolResultResponseBodyData {
	s.CustomToolUseId = &v
	return s
}

func (s *SubmitAgentToolResultResponseBodyData) SetEventId(v string) *SubmitAgentToolResultResponseBodyData {
	s.EventId = &v
	return s
}

func (s *SubmitAgentToolResultResponseBodyData) SetIsError(v bool) *SubmitAgentToolResultResponseBodyData {
	s.IsError = &v
	return s
}

func (s *SubmitAgentToolResultResponseBodyData) SetModelRequestStartId(v string) *SubmitAgentToolResultResponseBodyData {
	s.ModelRequestStartId = &v
	return s
}

func (s *SubmitAgentToolResultResponseBodyData) SetProcessedTime(v int64) *SubmitAgentToolResultResponseBodyData {
	s.ProcessedTime = &v
	return s
}

func (s *SubmitAgentToolResultResponseBodyData) SetSessionId(v string) *SubmitAgentToolResultResponseBodyData {
	s.SessionId = &v
	return s
}

func (s *SubmitAgentToolResultResponseBodyData) SetType(v string) *SubmitAgentToolResultResponseBodyData {
	s.Type = &v
	return s
}

func (s *SubmitAgentToolResultResponseBodyData) Validate() error {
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

type SubmitAgentToolResultResponseBodyDataContent struct {
	// The text content.
	//
	// example:
	//
	// Select Option 1: Use the basic edition of Cloud Backup for ECS file backup
	Text *string `json:"Text,omitempty" xml:"Text,omitempty"`
	// The content block type.
	//
	// example:
	//
	// text
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s SubmitAgentToolResultResponseBodyDataContent) String() string {
	return dara.Prettify(s)
}

func (s SubmitAgentToolResultResponseBodyDataContent) GoString() string {
	return s.String()
}

func (s *SubmitAgentToolResultResponseBodyDataContent) GetText() *string {
	return s.Text
}

func (s *SubmitAgentToolResultResponseBodyDataContent) GetType() *string {
	return s.Type
}

func (s *SubmitAgentToolResultResponseBodyDataContent) SetText(v string) *SubmitAgentToolResultResponseBodyDataContent {
	s.Text = &v
	return s
}

func (s *SubmitAgentToolResultResponseBodyDataContent) SetType(v string) *SubmitAgentToolResultResponseBodyDataContent {
	s.Type = &v
	return s
}

func (s *SubmitAgentToolResultResponseBodyDataContent) Validate() error {
	return dara.Validate(s)
}
