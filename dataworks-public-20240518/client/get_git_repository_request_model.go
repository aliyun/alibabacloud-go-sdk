// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetGitRepositoryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v string) *GetGitRepositoryRequest
	GetId() *string
	SetProjectId(v int64) *GetGitRepositoryRequest
	GetProjectId() *int64
}

type GetGitRepositoryRequest struct {
	// The resource identifier.
	//
	// This parameter is required.
	//
	// example:
	//
	// example
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The workspace identifier used for execution context and permission validation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12345
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s GetGitRepositoryRequest) String() string {
	return dara.Prettify(s)
}

func (s GetGitRepositoryRequest) GoString() string {
	return s.String()
}

func (s *GetGitRepositoryRequest) GetId() *string {
	return s.Id
}

func (s *GetGitRepositoryRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetGitRepositoryRequest) SetId(v string) *GetGitRepositoryRequest {
	s.Id = &v
	return s
}

func (s *GetGitRepositoryRequest) SetProjectId(v int64) *GetGitRepositoryRequest {
	s.ProjectId = &v
	return s
}

func (s *GetGitRepositoryRequest) Validate() error {
	return dara.Validate(s)
}
