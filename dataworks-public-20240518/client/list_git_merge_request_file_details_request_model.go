// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListGitMergeRequestFileDetailsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGitMergeRequestId(v string) *ListGitMergeRequestFileDetailsRequest
	GetGitMergeRequestId() *string
	SetGitRepositoryId(v string) *ListGitMergeRequestFileDetailsRequest
	GetGitRepositoryId() *string
	SetLogicalNames(v string) *ListGitMergeRequestFileDetailsRequest
	GetLogicalNames() *string
	SetProjectId(v int64) *ListGitMergeRequestFileDetailsRequest
	GetProjectId() *int64
}

type ListGitMergeRequestFileDetailsRequest struct {
	// The merge request identifier.
	//
	// This parameter is required.
	//
	// example:
	//
	// example
	GitMergeRequestId *string `json:"GitMergeRequestId,omitempty" xml:"GitMergeRequestId,omitempty"`
	// The configuration identifier of the repository to which the merge request belongs.
	//
	// This parameter is required.
	//
	// example:
	//
	// 8b723a9e8bd443af920b77e39aeb4f63
	GitRepositoryId *string `json:"GitRepositoryId,omitempty" xml:"GitRepositoryId,omitempty"`
	// The comma-separated logical identifiers of the objects. You can specify up to 50 identifiers at a time.
	//
	// This parameter is required.
	//
	// example:
	//
	// example
	LogicalNames *string `json:"LogicalNames,omitempty" xml:"LogicalNames,omitempty"`
	// The workspace identifier used for execution context and permission validation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12345
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s ListGitMergeRequestFileDetailsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListGitMergeRequestFileDetailsRequest) GoString() string {
	return s.String()
}

func (s *ListGitMergeRequestFileDetailsRequest) GetGitMergeRequestId() *string {
	return s.GitMergeRequestId
}

func (s *ListGitMergeRequestFileDetailsRequest) GetGitRepositoryId() *string {
	return s.GitRepositoryId
}

func (s *ListGitMergeRequestFileDetailsRequest) GetLogicalNames() *string {
	return s.LogicalNames
}

func (s *ListGitMergeRequestFileDetailsRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListGitMergeRequestFileDetailsRequest) SetGitMergeRequestId(v string) *ListGitMergeRequestFileDetailsRequest {
	s.GitMergeRequestId = &v
	return s
}

func (s *ListGitMergeRequestFileDetailsRequest) SetGitRepositoryId(v string) *ListGitMergeRequestFileDetailsRequest {
	s.GitRepositoryId = &v
	return s
}

func (s *ListGitMergeRequestFileDetailsRequest) SetLogicalNames(v string) *ListGitMergeRequestFileDetailsRequest {
	s.LogicalNames = &v
	return s
}

func (s *ListGitMergeRequestFileDetailsRequest) SetProjectId(v int64) *ListGitMergeRequestFileDetailsRequest {
	s.ProjectId = &v
	return s
}

func (s *ListGitMergeRequestFileDetailsRequest) Validate() error {
	return dara.Validate(s)
}
