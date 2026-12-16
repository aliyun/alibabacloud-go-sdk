// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListGitMergeRequestsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGitRepositoryId(v string) *ListGitMergeRequestsRequest
	GetGitRepositoryId() *string
	SetPageNumber(v int32) *ListGitMergeRequestsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListGitMergeRequestsRequest
	GetPageSize() *int32
	SetProjectId(v int64) *ListGitMergeRequestsRequest
	GetProjectId() *int64
	SetStatus(v string) *ListGitMergeRequestsRequest
	GetStatus() *string
}

type ListGitMergeRequestsRequest struct {
	// The code repository configuration ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// example
	GitRepositoryId *string `json:"GitRepositoryId,omitempty" xml:"GitRepositoryId,omitempty"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Maximum value: 100.
	//
	// example:
	//
	// 1
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The workspace ID used for execution context and permission validation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12345
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The status used to filter merge requests.
	//
	// example:
	//
	// Success
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ListGitMergeRequestsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListGitMergeRequestsRequest) GoString() string {
	return s.String()
}

func (s *ListGitMergeRequestsRequest) GetGitRepositoryId() *string {
	return s.GitRepositoryId
}

func (s *ListGitMergeRequestsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListGitMergeRequestsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListGitMergeRequestsRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListGitMergeRequestsRequest) GetStatus() *string {
	return s.Status
}

func (s *ListGitMergeRequestsRequest) SetGitRepositoryId(v string) *ListGitMergeRequestsRequest {
	s.GitRepositoryId = &v
	return s
}

func (s *ListGitMergeRequestsRequest) SetPageNumber(v int32) *ListGitMergeRequestsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListGitMergeRequestsRequest) SetPageSize(v int32) *ListGitMergeRequestsRequest {
	s.PageSize = &v
	return s
}

func (s *ListGitMergeRequestsRequest) SetProjectId(v int64) *ListGitMergeRequestsRequest {
	s.ProjectId = &v
	return s
}

func (s *ListGitMergeRequestsRequest) SetStatus(v string) *ListGitMergeRequestsRequest {
	s.Status = &v
	return s
}

func (s *ListGitMergeRequestsRequest) Validate() error {
	return dara.Validate(s)
}
