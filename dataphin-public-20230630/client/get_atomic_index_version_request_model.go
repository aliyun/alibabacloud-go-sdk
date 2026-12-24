// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAtomicIndexVersionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEnv(v string) *GetAtomicIndexVersionRequest
	GetEnv() *string
	SetId(v int64) *GetAtomicIndexVersionRequest
	GetId() *int64
	SetModelVersion(v string) *GetAtomicIndexVersionRequest
	GetModelVersion() *string
	SetOpTenantId(v int64) *GetAtomicIndexVersionRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *GetAtomicIndexVersionRequest
	GetOpUserId() *string
	SetProjectId(v int64) *GetAtomicIndexVersionRequest
	GetProjectId() *int64
}

type GetAtomicIndexVersionRequest struct {
	// For dual-environment projects, set this parameter to DEV to query the development environment or PROD to query the production environment. For basic projects, only PROD is supported. If this parameter is omitted, the default value is PROD.
	//
	// example:
	//
	// DEV
	Env *string `json:"Env,omitempty" xml:"Env,omitempty"`
	// Required. The value can be obtained from Data.Data[].Id returned by ListAtomicIndex, or from Data[].ModelId returned by GetObjectVersions. Do not pass the Id of the version record.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223528
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// Required. Call GetObjectVersions first, select Data[].Version for the same object and environment, and pass the value as a string exactly as returned. Do not pass the Id of the version record.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	ModelVersion *string `json:"ModelVersion,omitempty" xml:"ModelVersion,omitempty"`
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The ID of the operator user.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Required. Specify the ID of the project to which the target object belongs. The project and environment must be consistent with those used when the object was obtained.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s GetAtomicIndexVersionRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAtomicIndexVersionRequest) GoString() string {
	return s.String()
}

func (s *GetAtomicIndexVersionRequest) GetEnv() *string {
	return s.Env
}

func (s *GetAtomicIndexVersionRequest) GetId() *int64 {
	return s.Id
}

func (s *GetAtomicIndexVersionRequest) GetModelVersion() *string {
	return s.ModelVersion
}

func (s *GetAtomicIndexVersionRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *GetAtomicIndexVersionRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *GetAtomicIndexVersionRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetAtomicIndexVersionRequest) SetEnv(v string) *GetAtomicIndexVersionRequest {
	s.Env = &v
	return s
}

func (s *GetAtomicIndexVersionRequest) SetId(v int64) *GetAtomicIndexVersionRequest {
	s.Id = &v
	return s
}

func (s *GetAtomicIndexVersionRequest) SetModelVersion(v string) *GetAtomicIndexVersionRequest {
	s.ModelVersion = &v
	return s
}

func (s *GetAtomicIndexVersionRequest) SetOpTenantId(v int64) *GetAtomicIndexVersionRequest {
	s.OpTenantId = &v
	return s
}

func (s *GetAtomicIndexVersionRequest) SetOpUserId(v string) *GetAtomicIndexVersionRequest {
	s.OpUserId = &v
	return s
}

func (s *GetAtomicIndexVersionRequest) SetProjectId(v int64) *GetAtomicIndexVersionRequest {
	s.ProjectId = &v
	return s
}

func (s *GetAtomicIndexVersionRequest) Validate() error {
	return dara.Validate(s)
}
