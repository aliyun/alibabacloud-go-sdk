// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iChatMessagesTaskStopRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFlowId(v string) *ChatMessagesTaskStopRequest
	GetFlowId() *string
	SetScheduleId(v string) *ChatMessagesTaskStopRequest
	GetScheduleId() *string
	SetTaskId(v string) *ChatMessagesTaskStopRequest
	GetTaskId() *string
	SetWorkspaceId(v string) *ChatMessagesTaskStopRequest
	GetWorkspaceId() *string
}

type ChatMessagesTaskStopRequest struct {
	// The ID of the connection flow bound to the scheduled task. Pass this parameter together with ScheduleId when accessing the session of a scheduled task run.
	//
	// example:
	//
	// flow-0bf1640de8714271a2d5
	FlowId *string `json:"FlowId,omitempty" xml:"FlowId,omitempty"`
	// The UUID of the scheduled task. Pass this parameter together with FlowId when accessing the session of a scheduled task run.
	//
	// example:
	//
	// 68c91a09-59e0-4050-b477-5188653c82d4
	ScheduleId *string `json:"ScheduleId,omitempty" xml:"ScheduleId,omitempty"`
	// The unique identifier of the task.
	//
	// example:
	//
	// 09a81048-0528-4de5-9dbd-12c8a12b****
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The ContextDB workspace ID.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s ChatMessagesTaskStopRequest) String() string {
	return dara.Prettify(s)
}

func (s ChatMessagesTaskStopRequest) GoString() string {
	return s.String()
}

func (s *ChatMessagesTaskStopRequest) GetFlowId() *string {
	return s.FlowId
}

func (s *ChatMessagesTaskStopRequest) GetScheduleId() *string {
	return s.ScheduleId
}

func (s *ChatMessagesTaskStopRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *ChatMessagesTaskStopRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ChatMessagesTaskStopRequest) SetFlowId(v string) *ChatMessagesTaskStopRequest {
	s.FlowId = &v
	return s
}

func (s *ChatMessagesTaskStopRequest) SetScheduleId(v string) *ChatMessagesTaskStopRequest {
	s.ScheduleId = &v
	return s
}

func (s *ChatMessagesTaskStopRequest) SetTaskId(v string) *ChatMessagesTaskStopRequest {
	s.TaskId = &v
	return s
}

func (s *ChatMessagesTaskStopRequest) SetWorkspaceId(v string) *ChatMessagesTaskStopRequest {
	s.WorkspaceId = &v
	return s
}

func (s *ChatMessagesTaskStopRequest) Validate() error {
	return dara.Validate(s)
}
