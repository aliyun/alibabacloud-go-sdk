// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetGitMergeRequestRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGitRepositoryId(v string) *GetGitMergeRequestRequest
	GetGitRepositoryId() *string
	SetId(v string) *GetGitMergeRequestRequest
	GetId() *string
	SetProjectId(v int64) *GetGitMergeRequestRequest
	GetProjectId() *int64
}

type GetGitMergeRequestRequest struct {
	// The configuration ID of the Git repository to which the merge request belongs.
	//
	// This parameter is required.
	//
	// example:
	//
	// 8b723a9e8bd443af920b77e39aeb4f63
	GitRepositoryId *string `json:"GitRepositoryId,omitempty" xml:"GitRepositoryId,omitempty"`
	// The resource ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// example
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The workspace ID used for execution context and permission validation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12345
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s GetGitMergeRequestRequest) String() string {
	return dara.Prettify(s)
}

func (s GetGitMergeRequestRequest) GoString() string {
	return s.String()
}

func (s *GetGitMergeRequestRequest) GetGitRepositoryId() *string {
	return s.GitRepositoryId
}

func (s *GetGitMergeRequestRequest) GetId() *string {
	return s.Id
}

func (s *GetGitMergeRequestRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetGitMergeRequestRequest) SetGitRepositoryId(v string) *GetGitMergeRequestRequest {
	s.GitRepositoryId = &v
	return s
}

func (s *GetGitMergeRequestRequest) SetId(v string) *GetGitMergeRequestRequest {
	s.Id = &v
	return s
}

func (s *GetGitMergeRequestRequest) SetProjectId(v int64) *GetGitMergeRequestRequest {
	s.ProjectId = &v
	return s
}

func (s *GetGitMergeRequestRequest) Validate() error {
	return dara.Validate(s)
}
