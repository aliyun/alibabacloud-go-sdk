// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFileStorageCredentialWithEnvRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEnv(v string) *GetFileStorageCredentialWithEnvRequest
	GetEnv() *string
	SetOpTenantId(v int64) *GetFileStorageCredentialWithEnvRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *GetFileStorageCredentialWithEnvRequest
	GetOpUserId() *string
	SetProjectId(v int64) *GetFileStorageCredentialWithEnvRequest
	GetProjectId() *int64
	SetPurpose(v string) *GetFileStorageCredentialWithEnvRequest
	GetPurpose() *string
	SetUseVpcEndpoint(v bool) *GetFileStorageCredentialWithEnvRequest
	GetUseVpcEndpoint() *bool
}

type GetFileStorageCredentialWithEnvRequest struct {
	// The environment identifier. Valid values: DEV and PROD. If this parameter is not specified, the default environment logic of the project is used.
	//
	// example:
	//
	// DEV
	Env *string `json:"Env,omitempty" xml:"Env,omitempty"`
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The operator user ID.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// The project ID. This parameter is required when the temporary authorization is used to create a resource file.
	//
	// example:
	//
	// 1030131021
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The purpose of the authorization. Valid values: RESOURCE (used to create a resource file), COMPUTE_SOURCE_SETTING (used to store compute source configurations), and NONE (no specific purpose). Default value: NONE.
	//
	// example:
	//
	// RESOURCE
	Purpose *string `json:"Purpose,omitempty" xml:"Purpose,omitempty"`
	// Specifies whether to use the internal endpoint. Default value: false.
	UseVpcEndpoint *bool `json:"UseVpcEndpoint,omitempty" xml:"UseVpcEndpoint,omitempty"`
}

func (s GetFileStorageCredentialWithEnvRequest) String() string {
	return dara.Prettify(s)
}

func (s GetFileStorageCredentialWithEnvRequest) GoString() string {
	return s.String()
}

func (s *GetFileStorageCredentialWithEnvRequest) GetEnv() *string {
	return s.Env
}

func (s *GetFileStorageCredentialWithEnvRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *GetFileStorageCredentialWithEnvRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *GetFileStorageCredentialWithEnvRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetFileStorageCredentialWithEnvRequest) GetPurpose() *string {
	return s.Purpose
}

func (s *GetFileStorageCredentialWithEnvRequest) GetUseVpcEndpoint() *bool {
	return s.UseVpcEndpoint
}

func (s *GetFileStorageCredentialWithEnvRequest) SetEnv(v string) *GetFileStorageCredentialWithEnvRequest {
	s.Env = &v
	return s
}

func (s *GetFileStorageCredentialWithEnvRequest) SetOpTenantId(v int64) *GetFileStorageCredentialWithEnvRequest {
	s.OpTenantId = &v
	return s
}

func (s *GetFileStorageCredentialWithEnvRequest) SetOpUserId(v string) *GetFileStorageCredentialWithEnvRequest {
	s.OpUserId = &v
	return s
}

func (s *GetFileStorageCredentialWithEnvRequest) SetProjectId(v int64) *GetFileStorageCredentialWithEnvRequest {
	s.ProjectId = &v
	return s
}

func (s *GetFileStorageCredentialWithEnvRequest) SetPurpose(v string) *GetFileStorageCredentialWithEnvRequest {
	s.Purpose = &v
	return s
}

func (s *GetFileStorageCredentialWithEnvRequest) SetUseVpcEndpoint(v bool) *GetFileStorageCredentialWithEnvRequest {
	s.UseVpcEndpoint = &v
	return s
}

func (s *GetFileStorageCredentialWithEnvRequest) Validate() error {
	return dara.Validate(s)
}
