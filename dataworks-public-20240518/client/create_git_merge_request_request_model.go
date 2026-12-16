// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGitMergeRequestRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGitRepositoryId(v string) *CreateGitMergeRequestRequest
	GetGitRepositoryId() *string
	SetProjectId(v int64) *CreateGitMergeRequestRequest
	GetProjectId() *int64
	SetSourceBranchName(v string) *CreateGitMergeRequestRequest
	GetSourceBranchName() *string
}

type CreateGitMergeRequestRequest struct {
	// The code repository configuration identifier.
	//
	// This parameter is required.
	//
	// example:
	//
	// example
	GitRepositoryId *string `json:"GitRepositoryId,omitempty" xml:"GitRepositoryId,omitempty"`
	// The workspace identifier used for execution context and permission validation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12345
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The source feature branch name.
	//
	// This parameter is required.
	//
	// example:
	//
	// example
	SourceBranchName *string `json:"SourceBranchName,omitempty" xml:"SourceBranchName,omitempty"`
}

func (s CreateGitMergeRequestRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateGitMergeRequestRequest) GoString() string {
	return s.String()
}

func (s *CreateGitMergeRequestRequest) GetGitRepositoryId() *string {
	return s.GitRepositoryId
}

func (s *CreateGitMergeRequestRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *CreateGitMergeRequestRequest) GetSourceBranchName() *string {
	return s.SourceBranchName
}

func (s *CreateGitMergeRequestRequest) SetGitRepositoryId(v string) *CreateGitMergeRequestRequest {
	s.GitRepositoryId = &v
	return s
}

func (s *CreateGitMergeRequestRequest) SetProjectId(v int64) *CreateGitMergeRequestRequest {
	s.ProjectId = &v
	return s
}

func (s *CreateGitMergeRequestRequest) SetSourceBranchName(v string) *CreateGitMergeRequestRequest {
	s.SourceBranchName = &v
	return s
}

func (s *CreateGitMergeRequestRequest) Validate() error {
	return dara.Validate(s)
}
