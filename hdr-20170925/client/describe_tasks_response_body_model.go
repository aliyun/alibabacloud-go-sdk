// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeTasksResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeTasksResponseBody
	GetCode() *string
	SetMessage(v string) *DescribeTasksResponseBody
	GetMessage() *string
	SetPageNumber(v int32) *DescribeTasksResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeTasksResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *DescribeTasksResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeTasksResponseBody
	GetSuccess() *bool
	SetTasks(v *DescribeTasksResponseBodyTasks) *DescribeTasksResponseBody
	GetTasks() *DescribeTasksResponseBodyTasks
	SetTotalCount(v int64) *DescribeTasksResponseBody
	GetTotalCount() *int64
}

type DescribeTasksResponseBody struct {
	// Error code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// Error message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Page number of the paged query.
	//
	// example:
	//
	// 3
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// Number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// ID of the request.
	//
	// example:
	//
	// 86FFBA6E-D087-53E0-8593-4575925CB9DC
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call succeeded.
	//
	// example:
	//
	// True
	Success *bool                           `json:"Success,omitempty" xml:"Success,omitempty"`
	Tasks   *DescribeTasksResponseBodyTasks `json:"Tasks,omitempty" xml:"Tasks,omitempty" type:"Struct"`
	// Total number of entries.
	//
	// example:
	//
	// 53
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeTasksResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeTasksResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeTasksResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeTasksResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeTasksResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeTasksResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeTasksResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeTasksResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeTasksResponseBody) GetTasks() *DescribeTasksResponseBodyTasks {
	return s.Tasks
}

func (s *DescribeTasksResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *DescribeTasksResponseBody) SetCode(v string) *DescribeTasksResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeTasksResponseBody) SetMessage(v string) *DescribeTasksResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeTasksResponseBody) SetPageNumber(v int32) *DescribeTasksResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribeTasksResponseBody) SetPageSize(v int32) *DescribeTasksResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeTasksResponseBody) SetRequestId(v string) *DescribeTasksResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeTasksResponseBody) SetSuccess(v bool) *DescribeTasksResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeTasksResponseBody) SetTasks(v *DescribeTasksResponseBodyTasks) *DescribeTasksResponseBody {
	s.Tasks = v
	return s
}

func (s *DescribeTasksResponseBody) SetTotalCount(v int64) *DescribeTasksResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeTasksResponseBody) Validate() error {
	if s.Tasks != nil {
		if err := s.Tasks.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeTasksResponseBodyTasks struct {
	Task []*DescribeTasksResponseBodyTasksTask `json:"task,omitempty" xml:"task,omitempty" type:"Repeated"`
}

func (s DescribeTasksResponseBodyTasks) String() string {
	return dara.Prettify(s)
}

func (s DescribeTasksResponseBodyTasks) GoString() string {
	return s.String()
}

func (s *DescribeTasksResponseBodyTasks) GetTask() []*DescribeTasksResponseBodyTasksTask {
	return s.Task
}

func (s *DescribeTasksResponseBodyTasks) SetTask(v []*DescribeTasksResponseBodyTasksTask) *DescribeTasksResponseBodyTasks {
	s.Task = v
	return s
}

func (s *DescribeTasksResponseBodyTasks) Validate() error {
	if s.Task != nil {
		for _, item := range s.Task {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeTasksResponseBodyTasksTask struct {
	CreatedTime *int64  `json:"CreatedTime,omitempty" xml:"CreatedTime,omitempty"`
	Name        *string `json:"Name,omitempty" xml:"Name,omitempty"`
	Progress    *int32  `json:"Progress,omitempty" xml:"Progress,omitempty"`
	StatusCode  *string `json:"StatusCode,omitempty" xml:"StatusCode,omitempty"`
	TargetName  *string `json:"TargetName,omitempty" xml:"TargetName,omitempty"`
	TaskId      *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	UpdatedTime *int64  `json:"UpdatedTime,omitempty" xml:"UpdatedTime,omitempty"`
}

func (s DescribeTasksResponseBodyTasksTask) String() string {
	return dara.Prettify(s)
}

func (s DescribeTasksResponseBodyTasksTask) GoString() string {
	return s.String()
}

func (s *DescribeTasksResponseBodyTasksTask) GetCreatedTime() *int64 {
	return s.CreatedTime
}

func (s *DescribeTasksResponseBodyTasksTask) GetName() *string {
	return s.Name
}

func (s *DescribeTasksResponseBodyTasksTask) GetProgress() *int32 {
	return s.Progress
}

func (s *DescribeTasksResponseBodyTasksTask) GetStatusCode() *string {
	return s.StatusCode
}

func (s *DescribeTasksResponseBodyTasksTask) GetTargetName() *string {
	return s.TargetName
}

func (s *DescribeTasksResponseBodyTasksTask) GetTaskId() *string {
	return s.TaskId
}

func (s *DescribeTasksResponseBodyTasksTask) GetUpdatedTime() *int64 {
	return s.UpdatedTime
}

func (s *DescribeTasksResponseBodyTasksTask) SetCreatedTime(v int64) *DescribeTasksResponseBodyTasksTask {
	s.CreatedTime = &v
	return s
}

func (s *DescribeTasksResponseBodyTasksTask) SetName(v string) *DescribeTasksResponseBodyTasksTask {
	s.Name = &v
	return s
}

func (s *DescribeTasksResponseBodyTasksTask) SetProgress(v int32) *DescribeTasksResponseBodyTasksTask {
	s.Progress = &v
	return s
}

func (s *DescribeTasksResponseBodyTasksTask) SetStatusCode(v string) *DescribeTasksResponseBodyTasksTask {
	s.StatusCode = &v
	return s
}

func (s *DescribeTasksResponseBodyTasksTask) SetTargetName(v string) *DescribeTasksResponseBodyTasksTask {
	s.TargetName = &v
	return s
}

func (s *DescribeTasksResponseBodyTasksTask) SetTaskId(v string) *DescribeTasksResponseBodyTasksTask {
	s.TaskId = &v
	return s
}

func (s *DescribeTasksResponseBodyTasksTask) SetUpdatedTime(v int64) *DescribeTasksResponseBodyTasksTask {
	s.UpdatedTime = &v
	return s
}

func (s *DescribeTasksResponseBodyTasksTask) Validate() error {
	return dara.Validate(s)
}
