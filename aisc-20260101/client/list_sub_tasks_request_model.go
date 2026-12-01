// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSubTasksRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *ListSubTasksRequest
	GetCurrentPage() *int32
	SetOnlyRunning(v bool) *ListSubTasksRequest
	GetOnlyRunning() *bool
	SetPageSize(v int32) *ListSubTasksRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *ListSubTasksRequest
	GetResourceDirectoryAccountId() *int64
	SetRootTaskId(v string) *ListSubTasksRequest
	GetRootTaskId() *string
	SetTaskType(v string) *ListSubTasksRequest
	GetTaskType() *string
}

type ListSubTasksRequest struct {
	// The current page number.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// Specifies whether to query only running subtasks. If set to true, all running subtasks of the current tenant are queried across root tasks. In this case, RootTaskId is not required.
	OnlyRunning *bool `json:"OnlyRunning,omitempty" xml:"OnlyRunning,omitempty"`
	// The page size.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the resource directory account.
	//
	// example:
	//
	// 123456789
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The ID of the root task returned upon task submission.
	//
	// example:
	//
	// 110146ac282314fe4f7cd11afc7540eb
	RootTaskId *string `json:"RootTaskId,omitempty" xml:"RootTaskId,omitempty"`
	// The task type.
	//
	// example:
	//
	// SKILL_CHECK
	TaskType *string `json:"TaskType,omitempty" xml:"TaskType,omitempty"`
}

func (s ListSubTasksRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSubTasksRequest) GoString() string {
	return s.String()
}

func (s *ListSubTasksRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListSubTasksRequest) GetOnlyRunning() *bool {
	return s.OnlyRunning
}

func (s *ListSubTasksRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListSubTasksRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListSubTasksRequest) GetRootTaskId() *string {
	return s.RootTaskId
}

func (s *ListSubTasksRequest) GetTaskType() *string {
	return s.TaskType
}

func (s *ListSubTasksRequest) SetCurrentPage(v int32) *ListSubTasksRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListSubTasksRequest) SetOnlyRunning(v bool) *ListSubTasksRequest {
	s.OnlyRunning = &v
	return s
}

func (s *ListSubTasksRequest) SetPageSize(v int32) *ListSubTasksRequest {
	s.PageSize = &v
	return s
}

func (s *ListSubTasksRequest) SetResourceDirectoryAccountId(v int64) *ListSubTasksRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListSubTasksRequest) SetRootTaskId(v string) *ListSubTasksRequest {
	s.RootTaskId = &v
	return s
}

func (s *ListSubTasksRequest) SetTaskType(v string) *ListSubTasksRequest {
	s.TaskType = &v
	return s
}

func (s *ListSubTasksRequest) Validate() error {
	return dara.Validate(s)
}
