// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateGitRepositoryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConnectionProperties(v string) *UpdateGitRepositoryRequest
	GetConnectionProperties() *string
	SetConnectionPropertiesMode(v string) *UpdateGitRepositoryRequest
	GetConnectionPropertiesMode() *string
	SetId(v string) *UpdateGitRepositoryRequest
	GetId() *string
	SetProjectId(v int64) *UpdateGitRepositoryRequest
	GetProjectId() *int64
}

type UpdateGitRepositoryRequest struct {
	// The connection configuration in JSON format, including the SSH private key.
	//
	// example:
	//
	// {}
	ConnectionProperties *string `json:"ConnectionProperties,omitempty" xml:"ConnectionProperties,omitempty"`
	// The authentication mode. Only SshKeyMode is supported.
	//
	// example:
	//
	// SshKeyMode
	ConnectionPropertiesMode *string `json:"ConnectionPropertiesMode,omitempty" xml:"ConnectionPropertiesMode,omitempty"`
	// The resource identifier.
	//
	// This parameter is required.
	//
	// example:
	//
	// example
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The workspace identifier used for execution context and permission verification.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12345
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s UpdateGitRepositoryRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateGitRepositoryRequest) GoString() string {
	return s.String()
}

func (s *UpdateGitRepositoryRequest) GetConnectionProperties() *string {
	return s.ConnectionProperties
}

func (s *UpdateGitRepositoryRequest) GetConnectionPropertiesMode() *string {
	return s.ConnectionPropertiesMode
}

func (s *UpdateGitRepositoryRequest) GetId() *string {
	return s.Id
}

func (s *UpdateGitRepositoryRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *UpdateGitRepositoryRequest) SetConnectionProperties(v string) *UpdateGitRepositoryRequest {
	s.ConnectionProperties = &v
	return s
}

func (s *UpdateGitRepositoryRequest) SetConnectionPropertiesMode(v string) *UpdateGitRepositoryRequest {
	s.ConnectionPropertiesMode = &v
	return s
}

func (s *UpdateGitRepositoryRequest) SetId(v string) *UpdateGitRepositoryRequest {
	s.Id = &v
	return s
}

func (s *UpdateGitRepositoryRequest) SetProjectId(v int64) *UpdateGitRepositoryRequest {
	s.ProjectId = &v
	return s
}

func (s *UpdateGitRepositoryRequest) Validate() error {
	return dara.Validate(s)
}
