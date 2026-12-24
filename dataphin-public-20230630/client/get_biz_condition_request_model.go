// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetBizConditionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEnv(v string) *GetBizConditionRequest
	GetEnv() *string
	SetId(v int64) *GetBizConditionRequest
	GetId() *int64
	SetOpTenantId(v int64) *GetBizConditionRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *GetBizConditionRequest
	GetOpUserId() *string
	SetProjectId(v int64) *GetBizConditionRequest
	GetProjectId() *int64
	SetQueryDraft(v bool) *GetBizConditionRequest
	GetQueryDraft() *bool
}

type GetBizConditionRequest struct {
	// The query environment. For a dual-environment project, set this parameter to DEV to query the development environment or PROD to query the production environment. For a basic project, only PROD is supported. If this parameter is omitted, the default value is PROD.
	//
	// example:
	//
	// DEV
	Env *string `json:"Env,omitempty" xml:"Env,omitempty"`
	// Required. The ID of the business filter. You can set this parameter to the value of Data.Data[].Id returned by ListBizCondition.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223535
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
	// Required. The ID of the project to which the target object belongs. Make sure that the project and environment are the same as those used when you obtained the object.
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

func (s GetBizConditionRequest) String() string {
	return dara.Prettify(s)
}

func (s GetBizConditionRequest) GoString() string {
	return s.String()
}

func (s *GetBizConditionRequest) GetEnv() *string {
	return s.Env
}

func (s *GetBizConditionRequest) GetId() *int64 {
	return s.Id
}

func (s *GetBizConditionRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *GetBizConditionRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *GetBizConditionRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetBizConditionRequest) GetQueryDraft() *bool {
	return s.QueryDraft
}

func (s *GetBizConditionRequest) SetEnv(v string) *GetBizConditionRequest {
	s.Env = &v
	return s
}

func (s *GetBizConditionRequest) SetId(v int64) *GetBizConditionRequest {
	s.Id = &v
	return s
}

func (s *GetBizConditionRequest) SetOpTenantId(v int64) *GetBizConditionRequest {
	s.OpTenantId = &v
	return s
}

func (s *GetBizConditionRequest) SetOpUserId(v string) *GetBizConditionRequest {
	s.OpUserId = &v
	return s
}

func (s *GetBizConditionRequest) SetProjectId(v int64) *GetBizConditionRequest {
	s.ProjectId = &v
	return s
}

func (s *GetBizConditionRequest) SetQueryDraft(v bool) *GetBizConditionRequest {
	s.QueryDraft = &v
	return s
}

func (s *GetBizConditionRequest) Validate() error {
	return dara.Validate(s)
}
