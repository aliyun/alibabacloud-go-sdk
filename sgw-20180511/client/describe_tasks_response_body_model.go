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
	SetTotalCount(v int32) *DescribeTasksResponseBody
	GetTotalCount() *int32
}

type DescribeTasksResponseBody struct {
	// The HTTP status code. A status code of 200 indicates that the request is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The description of the request result.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The page number of the returned tasks.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries returned per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 8E9C6D43-4603-4F05-BE76-677A05EDFB7A
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool                           `json:"Success,omitempty" xml:"Success,omitempty"`
	Tasks   *DescribeTasksResponseBodyTasks `json:"Tasks,omitempty" xml:"Tasks,omitempty" type:"Struct"`
	// The total number of tasks.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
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

func (s *DescribeTasksResponseBody) GetTotalCount() *int32 {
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

func (s *DescribeTasksResponseBody) SetTotalCount(v int32) *DescribeTasksResponseBody {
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
	SimpleTask []*DescribeTasksResponseBodyTasksSimpleTask `json:"SimpleTask,omitempty" xml:"SimpleTask,omitempty" type:"Repeated"`
}

func (s DescribeTasksResponseBodyTasks) String() string {
	return dara.Prettify(s)
}

func (s DescribeTasksResponseBodyTasks) GoString() string {
	return s.String()
}

func (s *DescribeTasksResponseBodyTasks) GetSimpleTask() []*DescribeTasksResponseBodyTasksSimpleTask {
	return s.SimpleTask
}

func (s *DescribeTasksResponseBodyTasks) SetSimpleTask(v []*DescribeTasksResponseBodyTasksSimpleTask) *DescribeTasksResponseBodyTasks {
	s.SimpleTask = v
	return s
}

func (s *DescribeTasksResponseBodyTasks) Validate() error {
	if s.SimpleTask != nil {
		for _, item := range s.SimpleTask {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeTasksResponseBodyTasksSimpleTask struct {
	CreatedTime       *int64  `json:"CreatedTime,omitempty" xml:"CreatedTime,omitempty"`
	MessageKey        *string `json:"MessageKey,omitempty" xml:"MessageKey,omitempty"`
	Name              *string `json:"Name,omitempty" xml:"Name,omitempty"`
	Progress          *int32  `json:"Progress,omitempty" xml:"Progress,omitempty"`
	RelatedResourceId *string `json:"RelatedResourceId,omitempty" xml:"RelatedResourceId,omitempty"`
	StateCode         *string `json:"StateCode,omitempty" xml:"StateCode,omitempty"`
	TaskId            *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	UpdatedTime       *int64  `json:"UpdatedTime,omitempty" xml:"UpdatedTime,omitempty"`
}

func (s DescribeTasksResponseBodyTasksSimpleTask) String() string {
	return dara.Prettify(s)
}

func (s DescribeTasksResponseBodyTasksSimpleTask) GoString() string {
	return s.String()
}

func (s *DescribeTasksResponseBodyTasksSimpleTask) GetCreatedTime() *int64 {
	return s.CreatedTime
}

func (s *DescribeTasksResponseBodyTasksSimpleTask) GetMessageKey() *string {
	return s.MessageKey
}

func (s *DescribeTasksResponseBodyTasksSimpleTask) GetName() *string {
	return s.Name
}

func (s *DescribeTasksResponseBodyTasksSimpleTask) GetProgress() *int32 {
	return s.Progress
}

func (s *DescribeTasksResponseBodyTasksSimpleTask) GetRelatedResourceId() *string {
	return s.RelatedResourceId
}

func (s *DescribeTasksResponseBodyTasksSimpleTask) GetStateCode() *string {
	return s.StateCode
}

func (s *DescribeTasksResponseBodyTasksSimpleTask) GetTaskId() *string {
	return s.TaskId
}

func (s *DescribeTasksResponseBodyTasksSimpleTask) GetUpdatedTime() *int64 {
	return s.UpdatedTime
}

func (s *DescribeTasksResponseBodyTasksSimpleTask) SetCreatedTime(v int64) *DescribeTasksResponseBodyTasksSimpleTask {
	s.CreatedTime = &v
	return s
}

func (s *DescribeTasksResponseBodyTasksSimpleTask) SetMessageKey(v string) *DescribeTasksResponseBodyTasksSimpleTask {
	s.MessageKey = &v
	return s
}

func (s *DescribeTasksResponseBodyTasksSimpleTask) SetName(v string) *DescribeTasksResponseBodyTasksSimpleTask {
	s.Name = &v
	return s
}

func (s *DescribeTasksResponseBodyTasksSimpleTask) SetProgress(v int32) *DescribeTasksResponseBodyTasksSimpleTask {
	s.Progress = &v
	return s
}

func (s *DescribeTasksResponseBodyTasksSimpleTask) SetRelatedResourceId(v string) *DescribeTasksResponseBodyTasksSimpleTask {
	s.RelatedResourceId = &v
	return s
}

func (s *DescribeTasksResponseBodyTasksSimpleTask) SetStateCode(v string) *DescribeTasksResponseBodyTasksSimpleTask {
	s.StateCode = &v
	return s
}

func (s *DescribeTasksResponseBodyTasksSimpleTask) SetTaskId(v string) *DescribeTasksResponseBodyTasksSimpleTask {
	s.TaskId = &v
	return s
}

func (s *DescribeTasksResponseBodyTasksSimpleTask) SetUpdatedTime(v int64) *DescribeTasksResponseBodyTasksSimpleTask {
	s.UpdatedTime = &v
	return s
}

func (s *DescribeTasksResponseBodyTasksSimpleTask) Validate() error {
	return dara.Validate(s)
}
