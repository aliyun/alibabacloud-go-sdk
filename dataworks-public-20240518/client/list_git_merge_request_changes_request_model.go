// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListGitMergeRequestChangesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGitMergeRequestId(v string) *ListGitMergeRequestChangesRequest
	GetGitMergeRequestId() *string
	SetGitRepositoryId(v string) *ListGitMergeRequestChangesRequest
	GetGitRepositoryId() *string
	SetPageNumber(v int32) *ListGitMergeRequestChangesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListGitMergeRequestChangesRequest
	GetPageSize() *int32
	SetProjectId(v int64) *ListGitMergeRequestChangesRequest
	GetProjectId() *int64
}

type ListGitMergeRequestChangesRequest struct {
	// The merge request ID.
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
	// The workspace identifier, used for execution context and permission verification.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12345
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s ListGitMergeRequestChangesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListGitMergeRequestChangesRequest) GoString() string {
	return s.String()
}

func (s *ListGitMergeRequestChangesRequest) GetGitMergeRequestId() *string {
	return s.GitMergeRequestId
}

func (s *ListGitMergeRequestChangesRequest) GetGitRepositoryId() *string {
	return s.GitRepositoryId
}

func (s *ListGitMergeRequestChangesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListGitMergeRequestChangesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListGitMergeRequestChangesRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListGitMergeRequestChangesRequest) SetGitMergeRequestId(v string) *ListGitMergeRequestChangesRequest {
	s.GitMergeRequestId = &v
	return s
}

func (s *ListGitMergeRequestChangesRequest) SetGitRepositoryId(v string) *ListGitMergeRequestChangesRequest {
	s.GitRepositoryId = &v
	return s
}

func (s *ListGitMergeRequestChangesRequest) SetPageNumber(v int32) *ListGitMergeRequestChangesRequest {
	s.PageNumber = &v
	return s
}

func (s *ListGitMergeRequestChangesRequest) SetPageSize(v int32) *ListGitMergeRequestChangesRequest {
	s.PageSize = &v
	return s
}

func (s *ListGitMergeRequestChangesRequest) SetProjectId(v int64) *ListGitMergeRequestChangesRequest {
	s.ProjectId = &v
	return s
}

func (s *ListGitMergeRequestChangesRequest) Validate() error {
	return dara.Validate(s)
}
