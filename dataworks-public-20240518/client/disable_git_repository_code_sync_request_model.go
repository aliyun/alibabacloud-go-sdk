// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableGitRepositoryCodeSyncRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v string) *DisableGitRepositoryCodeSyncRequest
	GetId() *string
	SetProjectId(v int64) *DisableGitRepositoryCodeSyncRequest
	GetProjectId() *int64
}

type DisableGitRepositoryCodeSyncRequest struct {
	// The resource ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// example
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The workspace ID used for execution context and permission checks.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12345
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s DisableGitRepositoryCodeSyncRequest) String() string {
	return dara.Prettify(s)
}

func (s DisableGitRepositoryCodeSyncRequest) GoString() string {
	return s.String()
}

func (s *DisableGitRepositoryCodeSyncRequest) GetId() *string {
	return s.Id
}

func (s *DisableGitRepositoryCodeSyncRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *DisableGitRepositoryCodeSyncRequest) SetId(v string) *DisableGitRepositoryCodeSyncRequest {
	s.Id = &v
	return s
}

func (s *DisableGitRepositoryCodeSyncRequest) SetProjectId(v int64) *DisableGitRepositoryCodeSyncRequest {
	s.ProjectId = &v
	return s
}

func (s *DisableGitRepositoryCodeSyncRequest) Validate() error {
	return dara.Validate(s)
}
