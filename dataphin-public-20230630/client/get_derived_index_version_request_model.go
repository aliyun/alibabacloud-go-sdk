// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDerivedIndexVersionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEnv(v string) *GetDerivedIndexVersionRequest
	GetEnv() *string
	SetId(v int64) *GetDerivedIndexVersionRequest
	GetId() *int64
	SetModelVersion(v string) *GetDerivedIndexVersionRequest
	GetModelVersion() *string
	SetOpTenantId(v int64) *GetDerivedIndexVersionRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *GetDerivedIndexVersionRequest
	GetOpUserId() *string
	SetProjectId(v int64) *GetDerivedIndexVersionRequest
	GetProjectId() *int64
}

type GetDerivedIndexVersionRequest struct {
	// For dual-environment projects, set this parameter to DEV to query the development environment or PROD to query the production environment. For basic projects, set this parameter only to PROD. Default value: PROD.
	//
	// example:
	//
	// DEV
	Env *string `json:"Env,omitempty" xml:"Env,omitempty"`
	// Required. The value can be obtained from the Data.Data[].Id field returned by ListDerivedIndex. Alternatively, you can use the Data[].ModelId field returned by GetObjectVersions. Do not pass the Id of the version record.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223556
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// Required. First, call GetObjectVersions and select the Data[].Version field for the same object and environment. Pass the value exactly as a string. Do not pass the Id of the version record.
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
	// The ID of the operator.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Required. The ID of the project to which the target object belongs. This must be consistent with the project and environment used when retrieving the object.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s GetDerivedIndexVersionRequest) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexVersionRequest) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexVersionRequest) GetEnv() *string {
	return s.Env
}

func (s *GetDerivedIndexVersionRequest) GetId() *int64 {
	return s.Id
}

func (s *GetDerivedIndexVersionRequest) GetModelVersion() *string {
	return s.ModelVersion
}

func (s *GetDerivedIndexVersionRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *GetDerivedIndexVersionRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *GetDerivedIndexVersionRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetDerivedIndexVersionRequest) SetEnv(v string) *GetDerivedIndexVersionRequest {
	s.Env = &v
	return s
}

func (s *GetDerivedIndexVersionRequest) SetId(v int64) *GetDerivedIndexVersionRequest {
	s.Id = &v
	return s
}

func (s *GetDerivedIndexVersionRequest) SetModelVersion(v string) *GetDerivedIndexVersionRequest {
	s.ModelVersion = &v
	return s
}

func (s *GetDerivedIndexVersionRequest) SetOpTenantId(v int64) *GetDerivedIndexVersionRequest {
	s.OpTenantId = &v
	return s
}

func (s *GetDerivedIndexVersionRequest) SetOpUserId(v string) *GetDerivedIndexVersionRequest {
	s.OpUserId = &v
	return s
}

func (s *GetDerivedIndexVersionRequest) SetProjectId(v int64) *GetDerivedIndexVersionRequest {
	s.ProjectId = &v
	return s
}

func (s *GetDerivedIndexVersionRequest) Validate() error {
	return dara.Validate(s)
}
