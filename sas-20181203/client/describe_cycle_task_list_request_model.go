// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCycleTaskListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConfigId(v string) *DescribeCycleTaskListRequest
	GetConfigId() *string
	SetCurrentPage(v int32) *DescribeCycleTaskListRequest
	GetCurrentPage() *int32
	SetPageSize(v int32) *DescribeCycleTaskListRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *DescribeCycleTaskListRequest
	GetResourceDirectoryAccountId() *int64
	SetTaskName(v string) *DescribeCycleTaskListRequest
	GetTaskName() *string
	SetTaskType(v string) *DescribeCycleTaskListRequest
	GetTaskType() *string
}

type DescribeCycleTaskListRequest struct {
	// The ID of the configuration.
	//
	// > You can call the [CreateCycleTask](~~CreateCycleTask~~) operation to obtain this parameter.
	//
	// example:
	//
	// f93b6ee24cfd0aad44b897ad5051****
	ConfigId *string `json:"ConfigId,omitempty" xml:"ConfigId,omitempty"`
	// The page number of the current page in a paging query.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The maximum number of entries to return on each page in a paging query. Default value: 20.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The node name. Valid values:
	//
	// - **VIRUS_VUL_SCHEDULE_SCAN**: virus scanning.
	//
	// - **IMAGE_SCAN**: image scanning.
	//
	// - **EMG_VUL_SCHEDULE_SCAN**: emergency vulnerability scanning.
	//
	// example:
	//
	// IMAGE_SCAN
	TaskName *string `json:"TaskName,omitempty" xml:"TaskName,omitempty"`
	// The node type. Valid values:
	//
	// - **VIRUS_VUL_SCHEDULE_SCAN**: virus scanning.
	//
	// - **IMAGE_SCAN**: image scanning.
	//
	// - **EMG_VUL_SCHEDULE_SCAN**: emergency vulnerability scanning.
	//
	// example:
	//
	// IMAGE_SCAN
	TaskType *string `json:"TaskType,omitempty" xml:"TaskType,omitempty"`
}

func (s DescribeCycleTaskListRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeCycleTaskListRequest) GoString() string {
	return s.String()
}

func (s *DescribeCycleTaskListRequest) GetConfigId() *string {
	return s.ConfigId
}

func (s *DescribeCycleTaskListRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeCycleTaskListRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeCycleTaskListRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeCycleTaskListRequest) GetTaskName() *string {
	return s.TaskName
}

func (s *DescribeCycleTaskListRequest) GetTaskType() *string {
	return s.TaskType
}

func (s *DescribeCycleTaskListRequest) SetConfigId(v string) *DescribeCycleTaskListRequest {
	s.ConfigId = &v
	return s
}

func (s *DescribeCycleTaskListRequest) SetCurrentPage(v int32) *DescribeCycleTaskListRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeCycleTaskListRequest) SetPageSize(v int32) *DescribeCycleTaskListRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeCycleTaskListRequest) SetResourceDirectoryAccountId(v int64) *DescribeCycleTaskListRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeCycleTaskListRequest) SetTaskName(v string) *DescribeCycleTaskListRequest {
	s.TaskName = &v
	return s
}

func (s *DescribeCycleTaskListRequest) SetTaskType(v string) *DescribeCycleTaskListRequest {
	s.TaskType = &v
	return s
}

func (s *DescribeCycleTaskListRequest) Validate() error {
	return dara.Validate(s)
}
