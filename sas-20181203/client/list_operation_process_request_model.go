// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListOperationProcessRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCheckId(v int64) *ListOperationProcessRequest
	GetCheckId() *int64
	SetCurrentPage(v int32) *ListOperationProcessRequest
	GetCurrentPage() *int32
	SetEndTime(v int64) *ListOperationProcessRequest
	GetEndTime() *int64
	SetInstanceId(v string) *ListOperationProcessRequest
	GetInstanceId() *string
	SetPageSize(v int32) *ListOperationProcessRequest
	GetPageSize() *int32
	SetRealtime(v bool) *ListOperationProcessRequest
	GetRealtime() *bool
	SetResourceDirectoryAccountId(v int64) *ListOperationProcessRequest
	GetResourceDirectoryAccountId() *int64
	SetServiceName(v string) *ListOperationProcessRequest
	GetServiceName() *string
	SetStartTime(v int64) *ListOperationProcessRequest
	GetStartTime() *int64
	SetStatusCodes(v []*int32) *ListOperationProcessRequest
	GetStatusCodes() []*int32
	SetTaskIds(v []*string) *ListOperationProcessRequest
	GetTaskIds() []*string
	SetTaskSources(v []*string) *ListOperationProcessRequest
	GetTaskSources() []*string
	SetTaskTypes(v []*string) *ListOperationProcessRequest
	GetTaskTypes() []*string
}

type ListOperationProcessRequest struct {
	// The ID of the check item filtered in real-time mode. This parameter takes effect only when Realtime is set to true.
	//
	// example:
	//
	// 133
	CheckId *int64 `json:"CheckId,omitempty" xml:"CheckId,omitempty"`
	// The page number of the current page displayed during paging in a paged query.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The end time of the query based on the task completion time. Unit: milliseconds.
	//
	// example:
	//
	// 1635575219000
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The instance ID of the asset filtered in real-time mode. This parameter takes effect only when Realtime is set to true.
	//
	// example:
	//
	// i-example001
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The page size.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// Specifies whether to query real-time check tasks. A value of true indicates that real-time tasks are queried. A value of false or an empty value indicates that the original task query is used.
	//
	// example:
	//
	// true
	Realtime *bool `json:"Realtime,omitempty" xml:"Realtime,omitempty"`
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The identifier of the cloud service that triggers the filter in real-time mode. This parameter takes effect only when Realtime is set to true.
	//
	// example:
	//
	// Ecs
	ServiceName *string `json:"ServiceName,omitempty" xml:"ServiceName,omitempty"`
	// The start time of the query based on the task creation time. Unit: milliseconds.
	//
	// example:
	//
	// 1680919232000
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The list of task status codes.
	StatusCodes []*int32 `json:"StatusCodes,omitempty" xml:"StatusCodes,omitempty" type:"Repeated"`
	// The list of task IDs.
	TaskIds []*string `json:"TaskIds,omitempty" xml:"TaskIds,omitempty" type:"Repeated"`
	// The list of task sources.
	TaskSources []*string `json:"TaskSources,omitempty" xml:"TaskSources,omitempty" type:"Repeated"`
	// The task type. Valid values:
	//
	// - CHECK_ALL: Full check.
	//
	// - CHECK_POLICY: Check executed based on the check items of the configured policy.
	//
	// - CHECK_SCHEDULE: Scheduled check.
	//
	// - CHECK_ITEM: Check executed based on specified check items.
	//
	// - CHECK_INSTANCE: Check executed based on specified check items and instances.
	TaskTypes []*string `json:"TaskTypes,omitempty" xml:"TaskTypes,omitempty" type:"Repeated"`
}

func (s ListOperationProcessRequest) String() string {
	return dara.Prettify(s)
}

func (s ListOperationProcessRequest) GoString() string {
	return s.String()
}

func (s *ListOperationProcessRequest) GetCheckId() *int64 {
	return s.CheckId
}

func (s *ListOperationProcessRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListOperationProcessRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *ListOperationProcessRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListOperationProcessRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListOperationProcessRequest) GetRealtime() *bool {
	return s.Realtime
}

func (s *ListOperationProcessRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListOperationProcessRequest) GetServiceName() *string {
	return s.ServiceName
}

func (s *ListOperationProcessRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *ListOperationProcessRequest) GetStatusCodes() []*int32 {
	return s.StatusCodes
}

func (s *ListOperationProcessRequest) GetTaskIds() []*string {
	return s.TaskIds
}

func (s *ListOperationProcessRequest) GetTaskSources() []*string {
	return s.TaskSources
}

func (s *ListOperationProcessRequest) GetTaskTypes() []*string {
	return s.TaskTypes
}

func (s *ListOperationProcessRequest) SetCheckId(v int64) *ListOperationProcessRequest {
	s.CheckId = &v
	return s
}

func (s *ListOperationProcessRequest) SetCurrentPage(v int32) *ListOperationProcessRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListOperationProcessRequest) SetEndTime(v int64) *ListOperationProcessRequest {
	s.EndTime = &v
	return s
}

func (s *ListOperationProcessRequest) SetInstanceId(v string) *ListOperationProcessRequest {
	s.InstanceId = &v
	return s
}

func (s *ListOperationProcessRequest) SetPageSize(v int32) *ListOperationProcessRequest {
	s.PageSize = &v
	return s
}

func (s *ListOperationProcessRequest) SetRealtime(v bool) *ListOperationProcessRequest {
	s.Realtime = &v
	return s
}

func (s *ListOperationProcessRequest) SetResourceDirectoryAccountId(v int64) *ListOperationProcessRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListOperationProcessRequest) SetServiceName(v string) *ListOperationProcessRequest {
	s.ServiceName = &v
	return s
}

func (s *ListOperationProcessRequest) SetStartTime(v int64) *ListOperationProcessRequest {
	s.StartTime = &v
	return s
}

func (s *ListOperationProcessRequest) SetStatusCodes(v []*int32) *ListOperationProcessRequest {
	s.StatusCodes = v
	return s
}

func (s *ListOperationProcessRequest) SetTaskIds(v []*string) *ListOperationProcessRequest {
	s.TaskIds = v
	return s
}

func (s *ListOperationProcessRequest) SetTaskSources(v []*string) *ListOperationProcessRequest {
	s.TaskSources = v
	return s
}

func (s *ListOperationProcessRequest) SetTaskTypes(v []*string) *ListOperationProcessRequest {
	s.TaskTypes = v
	return s
}

func (s *ListOperationProcessRequest) Validate() error {
	return dara.Validate(s)
}
