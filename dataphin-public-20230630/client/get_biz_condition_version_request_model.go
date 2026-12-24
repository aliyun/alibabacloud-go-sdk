// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetBizConditionVersionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEnv(v string) *GetBizConditionVersionRequest
	GetEnv() *string
	SetId(v int64) *GetBizConditionVersionRequest
	GetId() *int64
	SetModelVersion(v string) *GetBizConditionVersionRequest
	GetModelVersion() *string
	SetOpTenantId(v int64) *GetBizConditionVersionRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *GetBizConditionVersionRequest
	GetOpUserId() *string
	SetProjectId(v int64) *GetBizConditionVersionRequest
	GetProjectId() *int64
}

type GetBizConditionVersionRequest struct {
	// For dual-environment projects, pass DEV to query the development environment and PROD to query the production environment. For basic projects, only use PROD. If omitted, the default value is PROD.
	//
	// example:
	//
	// DEV
	Env *string `json:"Env,omitempty" xml:"Env,omitempty"`
	// Required. You can obtain this value from the Data.Data[].Id parameter returned by ListBizCondition. You can also use the Data[].ModelId parameter returned by GetObjectVersions. Do not pass the Id of the version record.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223535
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// Required. First, call GetObjectVersions, select Data[].Version for the same object and environment, and pass it as a string exactly as returned. Do not pass the Id of the version record.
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
	// The operator user ID.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Required. Specify the ID of the project to which the target object belongs. Keep the project and environment consistent with those used when obtaining the object.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s GetBizConditionVersionRequest) String() string {
	return dara.Prettify(s)
}

func (s GetBizConditionVersionRequest) GoString() string {
	return s.String()
}

func (s *GetBizConditionVersionRequest) GetEnv() *string {
	return s.Env
}

func (s *GetBizConditionVersionRequest) GetId() *int64 {
	return s.Id
}

func (s *GetBizConditionVersionRequest) GetModelVersion() *string {
	return s.ModelVersion
}

func (s *GetBizConditionVersionRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *GetBizConditionVersionRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *GetBizConditionVersionRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetBizConditionVersionRequest) SetEnv(v string) *GetBizConditionVersionRequest {
	s.Env = &v
	return s
}

func (s *GetBizConditionVersionRequest) SetId(v int64) *GetBizConditionVersionRequest {
	s.Id = &v
	return s
}

func (s *GetBizConditionVersionRequest) SetModelVersion(v string) *GetBizConditionVersionRequest {
	s.ModelVersion = &v
	return s
}

func (s *GetBizConditionVersionRequest) SetOpTenantId(v int64) *GetBizConditionVersionRequest {
	s.OpTenantId = &v
	return s
}

func (s *GetBizConditionVersionRequest) SetOpUserId(v string) *GetBizConditionVersionRequest {
	s.OpUserId = &v
	return s
}

func (s *GetBizConditionVersionRequest) SetProjectId(v int64) *GetBizConditionVersionRequest {
	s.ProjectId = &v
	return s
}

func (s *GetBizConditionVersionRequest) Validate() error {
	return dara.Validate(s)
}
