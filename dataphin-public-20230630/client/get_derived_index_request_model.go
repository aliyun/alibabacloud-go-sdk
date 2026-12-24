// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDerivedIndexRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEnv(v string) *GetDerivedIndexRequest
	GetEnv() *string
	SetId(v int64) *GetDerivedIndexRequest
	GetId() *int64
	SetOpTenantId(v int64) *GetDerivedIndexRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *GetDerivedIndexRequest
	GetOpUserId() *string
	SetProjectId(v int64) *GetDerivedIndexRequest
	GetProjectId() *int64
	SetQueryDraft(v bool) *GetDerivedIndexRequest
	GetQueryDraft() *bool
}

type GetDerivedIndexRequest struct {
	// The environment to query. For a dual-environment project, set this parameter to DEV to query the development environment or PROD to query the production environment. For a basic project, set this parameter only to PROD. Default value: PROD.
	//
	// example:
	//
	// DEV
	Env *string `json:"Env,omitempty" xml:"Env,omitempty"`
	// Required. The ID of the derived metric. You can obtain this value from the Data.Data[].Id field returned by ListDerivedIndex.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223556
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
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
	// Required. The ID of the project to which the target object belongs. The project and environment must be the same as those used when the object was retrieved.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// Specifies whether to query the draft. Set this parameter to true to query the current working version. Use this value for objects that are created but not submitted. If this parameter is omitted or set to false, the submitted version in the selected environment is queried.
	//
	// example:
	//
	// true
	QueryDraft *bool `json:"QueryDraft,omitempty" xml:"QueryDraft,omitempty"`
}

func (s GetDerivedIndexRequest) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexRequest) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexRequest) GetEnv() *string {
	return s.Env
}

func (s *GetDerivedIndexRequest) GetId() *int64 {
	return s.Id
}

func (s *GetDerivedIndexRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *GetDerivedIndexRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *GetDerivedIndexRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetDerivedIndexRequest) GetQueryDraft() *bool {
	return s.QueryDraft
}

func (s *GetDerivedIndexRequest) SetEnv(v string) *GetDerivedIndexRequest {
	s.Env = &v
	return s
}

func (s *GetDerivedIndexRequest) SetId(v int64) *GetDerivedIndexRequest {
	s.Id = &v
	return s
}

func (s *GetDerivedIndexRequest) SetOpTenantId(v int64) *GetDerivedIndexRequest {
	s.OpTenantId = &v
	return s
}

func (s *GetDerivedIndexRequest) SetOpUserId(v string) *GetDerivedIndexRequest {
	s.OpUserId = &v
	return s
}

func (s *GetDerivedIndexRequest) SetProjectId(v int64) *GetDerivedIndexRequest {
	s.ProjectId = &v
	return s
}

func (s *GetDerivedIndexRequest) SetQueryDraft(v bool) *GetDerivedIndexRequest {
	s.QueryDraft = &v
	return s
}

func (s *GetDerivedIndexRequest) Validate() error {
	return dara.Validate(s)
}
