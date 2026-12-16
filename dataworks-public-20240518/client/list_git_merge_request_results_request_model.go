// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListGitMergeRequestResultsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGitMergeRequestId(v string) *ListGitMergeRequestResultsRequest
	GetGitMergeRequestId() *string
	SetGitRepositoryId(v string) *ListGitMergeRequestResultsRequest
	GetGitRepositoryId() *string
	SetPageNumber(v int32) *ListGitMergeRequestResultsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListGitMergeRequestResultsRequest
	GetPageSize() *int32
	SetProjectId(v int64) *ListGitMergeRequestResultsRequest
	GetProjectId() *int64
}

type ListGitMergeRequestResultsRequest struct {
	// The merge request identifier.
	//
	// This parameter is required.
	//
	// example:
	//
	// example
	GitMergeRequestId *string `json:"GitMergeRequestId,omitempty" xml:"GitMergeRequestId,omitempty"`
	// The repository configuration identifier of the merge request.
	//
	// This parameter is required.
	//
	// example:
	//
	// 8b723a9e8bd443af920b77e39aeb4f63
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
	// The workspace identifier used for execution context and permission verification.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12345
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s ListGitMergeRequestResultsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListGitMergeRequestResultsRequest) GoString() string {
	return s.String()
}

func (s *ListGitMergeRequestResultsRequest) GetGitMergeRequestId() *string {
	return s.GitMergeRequestId
}

func (s *ListGitMergeRequestResultsRequest) GetGitRepositoryId() *string {
	return s.GitRepositoryId
}

func (s *ListGitMergeRequestResultsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListGitMergeRequestResultsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListGitMergeRequestResultsRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListGitMergeRequestResultsRequest) SetGitMergeRequestId(v string) *ListGitMergeRequestResultsRequest {
	s.GitMergeRequestId = &v
	return s
}

func (s *ListGitMergeRequestResultsRequest) SetGitRepositoryId(v string) *ListGitMergeRequestResultsRequest {
	s.GitRepositoryId = &v
	return s
}

func (s *ListGitMergeRequestResultsRequest) SetPageNumber(v int32) *ListGitMergeRequestResultsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListGitMergeRequestResultsRequest) SetPageSize(v int32) *ListGitMergeRequestResultsRequest {
	s.PageSize = &v
	return s
}

func (s *ListGitMergeRequestResultsRequest) SetProjectId(v int64) *ListGitMergeRequestResultsRequest {
	s.ProjectId = &v
	return s
}

func (s *ListGitMergeRequestResultsRequest) Validate() error {
	return dara.Validate(s)
}
