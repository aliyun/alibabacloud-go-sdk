// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetRdGlobalOnceTaskResultInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCollectTime(v int64) *GetRdGlobalOnceTaskResultInfoResponseBody
	GetCollectTime() *int64
	SetFinishCount(v int32) *GetRdGlobalOnceTaskResultInfoResponseBody
	GetFinishCount() *int32
	SetRequestId(v string) *GetRdGlobalOnceTaskResultInfoResponseBody
	GetRequestId() *string
	SetTaskId(v string) *GetRdGlobalOnceTaskResultInfoResponseBody
	GetTaskId() *string
	SetTaskInfo(v *GetRdGlobalOnceTaskResultInfoResponseBodyTaskInfo) *GetRdGlobalOnceTaskResultInfoResponseBody
	GetTaskInfo() *GetRdGlobalOnceTaskResultInfoResponseBodyTaskInfo
	SetTotalCount(v int32) *GetRdGlobalOnceTaskResultInfoResponseBody
	GetTotalCount() *int32
}

type GetRdGlobalOnceTaskResultInfoResponseBody struct {
	// The start time of the task. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1671184531000
	CollectTime *int64 `json:"CollectTime,omitempty" xml:"CollectTime,omitempty"`
	// The number of completed subtasks for member accounts.
	//
	// example:
	//
	// 47
	FinishCount *int32 `json:"FinishCount,omitempty" xml:"FinishCount,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// CE500770-42D3-442E-9DDD-156E0F9F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The ID of the global task (root task). The value is a 32-character hexadecimal string.
	//
	// example:
	//
	// 9dfa3a7eb9547781632785b49003****
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The task information object.
	TaskInfo *GetRdGlobalOnceTaskResultInfoResponseBodyTaskInfo `json:"TaskInfo,omitempty" xml:"TaskInfo,omitempty" type:"Struct"`
	// The total number of subtasks for the global task, which is the number of managed member accounts covered by the task.
	//
	// example:
	//
	// 44
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s GetRdGlobalOnceTaskResultInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetRdGlobalOnceTaskResultInfoResponseBody) GoString() string {
	return s.String()
}

func (s *GetRdGlobalOnceTaskResultInfoResponseBody) GetCollectTime() *int64 {
	return s.CollectTime
}

func (s *GetRdGlobalOnceTaskResultInfoResponseBody) GetFinishCount() *int32 {
	return s.FinishCount
}

func (s *GetRdGlobalOnceTaskResultInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetRdGlobalOnceTaskResultInfoResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *GetRdGlobalOnceTaskResultInfoResponseBody) GetTaskInfo() *GetRdGlobalOnceTaskResultInfoResponseBodyTaskInfo {
	return s.TaskInfo
}

func (s *GetRdGlobalOnceTaskResultInfoResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *GetRdGlobalOnceTaskResultInfoResponseBody) SetCollectTime(v int64) *GetRdGlobalOnceTaskResultInfoResponseBody {
	s.CollectTime = &v
	return s
}

func (s *GetRdGlobalOnceTaskResultInfoResponseBody) SetFinishCount(v int32) *GetRdGlobalOnceTaskResultInfoResponseBody {
	s.FinishCount = &v
	return s
}

func (s *GetRdGlobalOnceTaskResultInfoResponseBody) SetRequestId(v string) *GetRdGlobalOnceTaskResultInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetRdGlobalOnceTaskResultInfoResponseBody) SetTaskId(v string) *GetRdGlobalOnceTaskResultInfoResponseBody {
	s.TaskId = &v
	return s
}

func (s *GetRdGlobalOnceTaskResultInfoResponseBody) SetTaskInfo(v *GetRdGlobalOnceTaskResultInfoResponseBodyTaskInfo) *GetRdGlobalOnceTaskResultInfoResponseBody {
	s.TaskInfo = v
	return s
}

func (s *GetRdGlobalOnceTaskResultInfoResponseBody) SetTotalCount(v int32) *GetRdGlobalOnceTaskResultInfoResponseBody {
	s.TotalCount = &v
	return s
}

func (s *GetRdGlobalOnceTaskResultInfoResponseBody) Validate() error {
	if s.TaskInfo != nil {
		if err := s.TaskInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetRdGlobalOnceTaskResultInfoResponseBodyTaskInfo struct {
	// The status of the root task. Valid values:
	//
	// - **INIT**: Pending.
	//
	// - **START**: Started.
	//
	// - **PUSH_SUCCESS**: Delivered.
	//
	// - **SUCCESS**: Completed.
	//
	// - **FAIL**: Failed.
	//
	// - **TIMEOUT**: Timed out.
	//
	// - **CANCEL**: Canceled.
	//
	// example:
	//
	// SUCCESS
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s GetRdGlobalOnceTaskResultInfoResponseBodyTaskInfo) String() string {
	return dara.Prettify(s)
}

func (s GetRdGlobalOnceTaskResultInfoResponseBodyTaskInfo) GoString() string {
	return s.String()
}

func (s *GetRdGlobalOnceTaskResultInfoResponseBodyTaskInfo) GetStatus() *string {
	return s.Status
}

func (s *GetRdGlobalOnceTaskResultInfoResponseBodyTaskInfo) SetStatus(v string) *GetRdGlobalOnceTaskResultInfoResponseBodyTaskInfo {
	s.Status = &v
	return s
}

func (s *GetRdGlobalOnceTaskResultInfoResponseBodyTaskInfo) Validate() error {
	return dara.Validate(s)
}
