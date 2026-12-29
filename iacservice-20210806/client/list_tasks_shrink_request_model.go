// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTasksShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGroupId(v string) *ListTasksShrinkRequest
	GetGroupId() *string
	SetKeyword(v string) *ListTasksShrinkRequest
	GetKeyword() *string
	SetKmsKeyId(v string) *ListTasksShrinkRequest
	GetKmsKeyId() *string
	SetModuleId(v string) *ListTasksShrinkRequest
	GetModuleId() *string
	SetPageNumber(v int32) *ListTasksShrinkRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListTasksShrinkRequest
	GetPageSize() *int32
	SetProjectId(v string) *ListTasksShrinkRequest
	GetProjectId() *string
	SetStatus(v string) *ListTasksShrinkRequest
	GetStatus() *string
	SetTagShrink(v string) *ListTasksShrinkRequest
	GetTagShrink() *string
	SetTaskId(v string) *ListTasksShrinkRequest
	GetTaskId() *string
}

type ListTasksShrinkRequest struct {
	// The group ID.
	//
	// example:
	//
	// g-59d8d22e78792ffe3d3eb6154d727
	GroupId *string `json:"groupId,omitempty" xml:"groupId,omitempty"`
	// The keyword used to perform a fuzzy search by task ID or task name.
	//
	// example:
	//
	// key
	Keyword *string `json:"keyword,omitempty" xml:"keyword,omitempty"`
	// The KMS key ID.
	//
	// example:
	//
	// 21a90f5d-a469-4ac4-a8ea-f6e1e7470e6f
	KmsKeyId *string `json:"kmsKeyId,omitempty" xml:"kmsKeyId,omitempty"`
	// The module ID.
	//
	// example:
	//
	// mod-1525e992f1b62139d1c437d64ae
	ModuleId *string `json:"moduleId,omitempty" xml:"moduleId,omitempty"`
	// The page number. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of results to return per page. Default value: 20. Minimum value: 1. Maximum value: 100.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The project ID.
	//
	// example:
	//
	// p-433aead7560572f8d95b25775c
	ProjectId *string `json:"projectId,omitempty" xml:"projectId,omitempty"`
	// The job status. Valid values:
	//
	// - Planning: The job is in the plan execution phase.
	//
	// - Planned: The job has completed the plan execution.
	//
	// - PlannedAndFinished: The job is in the final state because no differences are found after the plan execution.
	//
	// - Applying: The job is in the apply execution phase.
	//
	// - Applied: The job has completed the apply execution.
	//
	// - Errored: The job has encountered an error during execution and entered the final state.
	//
	// example:
	//
	// Errored
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The list of task tags.
	TagShrink *string `json:"tag,omitempty" xml:"tag,omitempty"`
	// The task ID.
	//
	// example:
	//
	// task-433aead756057fffeaba4828f5195
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
}

func (s ListTasksShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListTasksShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListTasksShrinkRequest) GetGroupId() *string {
	return s.GroupId
}

func (s *ListTasksShrinkRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListTasksShrinkRequest) GetKmsKeyId() *string {
	return s.KmsKeyId
}

func (s *ListTasksShrinkRequest) GetModuleId() *string {
	return s.ModuleId
}

func (s *ListTasksShrinkRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListTasksShrinkRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListTasksShrinkRequest) GetProjectId() *string {
	return s.ProjectId
}

func (s *ListTasksShrinkRequest) GetStatus() *string {
	return s.Status
}

func (s *ListTasksShrinkRequest) GetTagShrink() *string {
	return s.TagShrink
}

func (s *ListTasksShrinkRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *ListTasksShrinkRequest) SetGroupId(v string) *ListTasksShrinkRequest {
	s.GroupId = &v
	return s
}

func (s *ListTasksShrinkRequest) SetKeyword(v string) *ListTasksShrinkRequest {
	s.Keyword = &v
	return s
}

func (s *ListTasksShrinkRequest) SetKmsKeyId(v string) *ListTasksShrinkRequest {
	s.KmsKeyId = &v
	return s
}

func (s *ListTasksShrinkRequest) SetModuleId(v string) *ListTasksShrinkRequest {
	s.ModuleId = &v
	return s
}

func (s *ListTasksShrinkRequest) SetPageNumber(v int32) *ListTasksShrinkRequest {
	s.PageNumber = &v
	return s
}

func (s *ListTasksShrinkRequest) SetPageSize(v int32) *ListTasksShrinkRequest {
	s.PageSize = &v
	return s
}

func (s *ListTasksShrinkRequest) SetProjectId(v string) *ListTasksShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *ListTasksShrinkRequest) SetStatus(v string) *ListTasksShrinkRequest {
	s.Status = &v
	return s
}

func (s *ListTasksShrinkRequest) SetTagShrink(v string) *ListTasksShrinkRequest {
	s.TagShrink = &v
	return s
}

func (s *ListTasksShrinkRequest) SetTaskId(v string) *ListTasksShrinkRequest {
	s.TaskId = &v
	return s
}

func (s *ListTasksShrinkRequest) Validate() error {
	return dara.Validate(s)
}
