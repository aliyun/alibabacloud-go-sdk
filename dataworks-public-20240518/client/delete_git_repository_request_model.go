// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteGitRepositoryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v string) *DeleteGitRepositoryRequest
	GetId() *string
	SetProjectId(v int64) *DeleteGitRepositoryRequest
	GetProjectId() *int64
}

type DeleteGitRepositoryRequest struct {
	// The resource ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// example
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The workspace ID used for execution context and permission verification.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12345
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s DeleteGitRepositoryRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteGitRepositoryRequest) GoString() string {
	return s.String()
}

func (s *DeleteGitRepositoryRequest) GetId() *string {
	return s.Id
}

func (s *DeleteGitRepositoryRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *DeleteGitRepositoryRequest) SetId(v string) *DeleteGitRepositoryRequest {
	s.Id = &v
	return s
}

func (s *DeleteGitRepositoryRequest) SetProjectId(v int64) *DeleteGitRepositoryRequest {
	s.ProjectId = &v
	return s
}

func (s *DeleteGitRepositoryRequest) Validate() error {
	return dara.Validate(s)
}
