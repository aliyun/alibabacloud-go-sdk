// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRunMissionTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDigitalEmployeeName(v string) *RunMissionTaskResponseBody
	GetDigitalEmployeeName() *string
	SetRequestId(v string) *RunMissionTaskResponseBody
	GetRequestId() *string
	SetTaskId(v string) *RunMissionTaskResponseBody
	GetTaskId() *string
	SetThreadId(v string) *RunMissionTaskResponseBody
	GetThreadId() *string
}

type RunMissionTaskResponseBody struct {
	// The name of the digital employee that executes the Mission task.
	//
	// example:
	//
	// ops-bot
	DigitalEmployeeName *string `json:"digitalEmployeeName,omitempty" xml:"digitalEmployeeName,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 0E5B3C2A-1D4F-4A6B-8C9D-7E1F2A3B4C5D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The ID of the task created by this run.
	//
	// example:
	//
	// task-20260601080000-001
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
	// The ID of the session created by this run.
	//
	// example:
	//
	// thread-1a2b3c4d5e6f
	ThreadId *string `json:"threadId,omitempty" xml:"threadId,omitempty"`
}

func (s RunMissionTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RunMissionTaskResponseBody) GoString() string {
	return s.String()
}

func (s *RunMissionTaskResponseBody) GetDigitalEmployeeName() *string {
	return s.DigitalEmployeeName
}

func (s *RunMissionTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RunMissionTaskResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *RunMissionTaskResponseBody) GetThreadId() *string {
	return s.ThreadId
}

func (s *RunMissionTaskResponseBody) SetDigitalEmployeeName(v string) *RunMissionTaskResponseBody {
	s.DigitalEmployeeName = &v
	return s
}

func (s *RunMissionTaskResponseBody) SetRequestId(v string) *RunMissionTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *RunMissionTaskResponseBody) SetTaskId(v string) *RunMissionTaskResponseBody {
	s.TaskId = &v
	return s
}

func (s *RunMissionTaskResponseBody) SetThreadId(v string) *RunMissionTaskResponseBody {
	s.ThreadId = &v
	return s
}

func (s *RunMissionTaskResponseBody) Validate() error {
	return dara.Validate(s)
}
