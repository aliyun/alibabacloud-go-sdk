// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLastOnceTaskInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCollectTime(v int64) *GetLastOnceTaskInfoResponseBody
	GetCollectTime() *int64
	SetFinishCount(v int32) *GetLastOnceTaskInfoResponseBody
	GetFinishCount() *int32
	SetRequestId(v string) *GetLastOnceTaskInfoResponseBody
	GetRequestId() *string
	SetTaskId(v int64) *GetLastOnceTaskInfoResponseBody
	GetTaskId() *int64
	SetTaskInfo(v *GetLastOnceTaskInfoResponseBodyTaskInfo) *GetLastOnceTaskInfoResponseBody
	GetTaskInfo() *GetLastOnceTaskInfoResponseBodyTaskInfo
	SetTotalCount(v int32) *GetLastOnceTaskInfoResponseBody
	GetTotalCount() *int32
}

type GetLastOnceTaskInfoResponseBody struct {
	// The execution time of the task. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1671184531000
	CollectTime *int64 `json:"CollectTime,omitempty" xml:"CollectTime,omitempty"`
	// The number of completed tasks.
	//
	// example:
	//
	// 67
	FinishCount *int32 `json:"FinishCount,omitempty" xml:"FinishCount,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// BE120DAB-F4E7-4C53-ADC3-A97578AB****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The ID of the latest scan task.
	//
	// example:
	//
	// 123456
	TaskId *int64 `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The information about the latest task.
	TaskInfo *GetLastOnceTaskInfoResponseBodyTaskInfo `json:"TaskInfo,omitempty" xml:"TaskInfo,omitempty" type:"Struct"`
	// The total number of entries.
	//
	// example:
	//
	// 44
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s GetLastOnceTaskInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetLastOnceTaskInfoResponseBody) GoString() string {
	return s.String()
}

func (s *GetLastOnceTaskInfoResponseBody) GetCollectTime() *int64 {
	return s.CollectTime
}

func (s *GetLastOnceTaskInfoResponseBody) GetFinishCount() *int32 {
	return s.FinishCount
}

func (s *GetLastOnceTaskInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetLastOnceTaskInfoResponseBody) GetTaskId() *int64 {
	return s.TaskId
}

func (s *GetLastOnceTaskInfoResponseBody) GetTaskInfo() *GetLastOnceTaskInfoResponseBodyTaskInfo {
	return s.TaskInfo
}

func (s *GetLastOnceTaskInfoResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *GetLastOnceTaskInfoResponseBody) SetCollectTime(v int64) *GetLastOnceTaskInfoResponseBody {
	s.CollectTime = &v
	return s
}

func (s *GetLastOnceTaskInfoResponseBody) SetFinishCount(v int32) *GetLastOnceTaskInfoResponseBody {
	s.FinishCount = &v
	return s
}

func (s *GetLastOnceTaskInfoResponseBody) SetRequestId(v string) *GetLastOnceTaskInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetLastOnceTaskInfoResponseBody) SetTaskId(v int64) *GetLastOnceTaskInfoResponseBody {
	s.TaskId = &v
	return s
}

func (s *GetLastOnceTaskInfoResponseBody) SetTaskInfo(v *GetLastOnceTaskInfoResponseBodyTaskInfo) *GetLastOnceTaskInfoResponseBody {
	s.TaskInfo = v
	return s
}

func (s *GetLastOnceTaskInfoResponseBody) SetTotalCount(v int32) *GetLastOnceTaskInfoResponseBody {
	s.TotalCount = &v
	return s
}

func (s *GetLastOnceTaskInfoResponseBody) Validate() error {
	if s.TaskInfo != nil {
		if err := s.TaskInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetLastOnceTaskInfoResponseBodyTaskInfo struct {
	// The progress percentage of the task.
	//
	// example:
	//
	// 69
	Progress *int32 `json:"Progress,omitempty" xml:"Progress,omitempty"`
	// The execution result of the scan task. Valid values:
	//
	// - **SUCCESS**: The scan task is executed successfully.
	//
	// - **TASK_NOT_SUPPORT_REGION**: The image is in a region that does not support scanning.
	//
	// - **TASK_NOT_EXISTS**: The task does not exist.
	//
	// example:
	//
	// SUCCESS
	Result *string `json:"Result,omitempty" xml:"Result,omitempty"`
	// The status of the task. Valid values:
	//
	// - **INIT**: Pending.
	//
	// - **START**: Started.
	//
	// - **SUCCESS**: Completed.
	//
	// - **TIMEOUT**: Timed out.
	//
	// example:
	//
	// SUCCESS
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s GetLastOnceTaskInfoResponseBodyTaskInfo) String() string {
	return dara.Prettify(s)
}

func (s GetLastOnceTaskInfoResponseBodyTaskInfo) GoString() string {
	return s.String()
}

func (s *GetLastOnceTaskInfoResponseBodyTaskInfo) GetProgress() *int32 {
	return s.Progress
}

func (s *GetLastOnceTaskInfoResponseBodyTaskInfo) GetResult() *string {
	return s.Result
}

func (s *GetLastOnceTaskInfoResponseBodyTaskInfo) GetStatus() *string {
	return s.Status
}

func (s *GetLastOnceTaskInfoResponseBodyTaskInfo) SetProgress(v int32) *GetLastOnceTaskInfoResponseBodyTaskInfo {
	s.Progress = &v
	return s
}

func (s *GetLastOnceTaskInfoResponseBodyTaskInfo) SetResult(v string) *GetLastOnceTaskInfoResponseBodyTaskInfo {
	s.Result = &v
	return s
}

func (s *GetLastOnceTaskInfoResponseBodyTaskInfo) SetStatus(v string) *GetLastOnceTaskInfoResponseBodyTaskInfo {
	s.Status = &v
	return s
}

func (s *GetLastOnceTaskInfoResponseBodyTaskInfo) Validate() error {
	return dara.Validate(s)
}
