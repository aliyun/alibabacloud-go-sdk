// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGitRepositoryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConnectionProperties(v string) *CreateGitRepositoryRequest
	GetConnectionProperties() *string
	SetConnectionPropertiesMode(v string) *CreateGitRepositoryRequest
	GetConnectionPropertiesMode() *string
	SetProjectId(v int64) *CreateGitRepositoryRequest
	GetProjectId() *int64
}

type CreateGitRepositoryRequest struct {
	// The connection configuration in JSON format, which includes the SSH private key.
	//
	// This parameter is required.
	//
	// example:
	//
	// {}
	ConnectionProperties *string `json:"ConnectionProperties,omitempty" xml:"ConnectionProperties,omitempty"`
	// The authentication mode. Only SshKeyMode is supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// SshKeyMode
	ConnectionPropertiesMode *string `json:"ConnectionPropertiesMode,omitempty" xml:"ConnectionPropertiesMode,omitempty"`
	// The workspace ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s CreateGitRepositoryRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateGitRepositoryRequest) GoString() string {
	return s.String()
}

func (s *CreateGitRepositoryRequest) GetConnectionProperties() *string {
	return s.ConnectionProperties
}

func (s *CreateGitRepositoryRequest) GetConnectionPropertiesMode() *string {
	return s.ConnectionPropertiesMode
}

func (s *CreateGitRepositoryRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *CreateGitRepositoryRequest) SetConnectionProperties(v string) *CreateGitRepositoryRequest {
	s.ConnectionProperties = &v
	return s
}

func (s *CreateGitRepositoryRequest) SetConnectionPropertiesMode(v string) *CreateGitRepositoryRequest {
	s.ConnectionPropertiesMode = &v
	return s
}

func (s *CreateGitRepositoryRequest) SetProjectId(v int64) *CreateGitRepositoryRequest {
	s.ProjectId = &v
	return s
}

func (s *CreateGitRepositoryRequest) Validate() error {
	return dara.Validate(s)
}
