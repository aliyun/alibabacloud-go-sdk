// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMessagesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConversationId(v string) *GetMessagesRequest
	GetConversationId() *string
	SetEventMode(v string) *GetMessagesRequest
	GetEventMode() *string
	SetFirstId(v string) *GetMessagesRequest
	GetFirstId() *string
	SetFlowId(v string) *GetMessagesRequest
	GetFlowId() *string
	SetLimit(v int64) *GetMessagesRequest
	GetLimit() *int64
	SetScheduleId(v string) *GetMessagesRequest
	GetScheduleId() *string
	SetWorkspaceId(v string) *GetMessagesRequest
	GetWorkspaceId() *string
}

type GetMessagesRequest struct {
	// The conversation ID.
	//
	// example:
	//
	// 941c6f59-acf5-4e11-9adc-31e52e1f****
	ConversationId *string `json:"ConversationId,omitempty" xml:"ConversationId,omitempty"`
	// The event output type. Valid values: inline and separate. Default value: inline. When this parameter is set to inline, tool invocation events, subtask events, and document events are unified into the answer field of the message event. When this parameter is set to separate, tool invocation events, subtask events, and document events have their own event fields.
	//
	// example:
	//
	// inline
	EventMode *string `json:"EventMode,omitempty" xml:"EventMode,omitempty"`
	// The ID of the first message.
	//
	// example:
	//
	// 038866af-a050-4bc5-bfad-b7bfc838****
	FirstId *string `json:"FirstId,omitempty" xml:"FirstId,omitempty"`
	// The flow instance ID.
	//
	// example:
	//
	// flow-90ea18a8254645968325
	FlowId *string `json:"FlowId,omitempty" xml:"FlowId,omitempty"`
	// The number of rows per page in a paged query. Valid values: 1 to 100. Default value: 100.
	//
	// example:
	//
	// 10
	Limit *int64 `json:"Limit,omitempty" xml:"Limit,omitempty"`
	// The scheduled task UUID.
	//
	// example:
	//
	// 68c91a09-59e0-4050-b477-5188653c82d4
	ScheduleId *string `json:"ScheduleId,omitempty" xml:"ScheduleId,omitempty"`
	// The ContextDB workspace ID.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s GetMessagesRequest) String() string {
	return dara.Prettify(s)
}

func (s GetMessagesRequest) GoString() string {
	return s.String()
}

func (s *GetMessagesRequest) GetConversationId() *string {
	return s.ConversationId
}

func (s *GetMessagesRequest) GetEventMode() *string {
	return s.EventMode
}

func (s *GetMessagesRequest) GetFirstId() *string {
	return s.FirstId
}

func (s *GetMessagesRequest) GetFlowId() *string {
	return s.FlowId
}

func (s *GetMessagesRequest) GetLimit() *int64 {
	return s.Limit
}

func (s *GetMessagesRequest) GetScheduleId() *string {
	return s.ScheduleId
}

func (s *GetMessagesRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetMessagesRequest) SetConversationId(v string) *GetMessagesRequest {
	s.ConversationId = &v
	return s
}

func (s *GetMessagesRequest) SetEventMode(v string) *GetMessagesRequest {
	s.EventMode = &v
	return s
}

func (s *GetMessagesRequest) SetFirstId(v string) *GetMessagesRequest {
	s.FirstId = &v
	return s
}

func (s *GetMessagesRequest) SetFlowId(v string) *GetMessagesRequest {
	s.FlowId = &v
	return s
}

func (s *GetMessagesRequest) SetLimit(v int64) *GetMessagesRequest {
	s.Limit = &v
	return s
}

func (s *GetMessagesRequest) SetScheduleId(v string) *GetMessagesRequest {
	s.ScheduleId = &v
	return s
}

func (s *GetMessagesRequest) SetWorkspaceId(v string) *GetMessagesRequest {
	s.WorkspaceId = &v
	return s
}

func (s *GetMessagesRequest) Validate() error {
	return dara.Validate(s)
}
