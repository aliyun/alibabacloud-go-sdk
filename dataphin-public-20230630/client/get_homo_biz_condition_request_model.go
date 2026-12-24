// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetHomoBizConditionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEnv(v string) *GetHomoBizConditionRequest
	GetEnv() *string
	SetId(v int64) *GetHomoBizConditionRequest
	GetId() *int64
	SetOpTenantId(v int64) *GetHomoBizConditionRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *GetHomoBizConditionRequest
	GetOpUserId() *string
	SetProjectId(v int64) *GetHomoBizConditionRequest
	GetProjectId() *int64
	SetQueryDraft(v bool) *GetHomoBizConditionRequest
	GetQueryDraft() *bool
}

type GetHomoBizConditionRequest struct {
	// The environment to query.
	//
	// example:
	//
	// DEV
	Env *string `json:"Env,omitempty" xml:"Env,omitempty"`
	// The business condition ID.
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
	// The ID of the project to query.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// Specifies whether to use the draft as the starting point.
	//
	// example:
	//
	// true
	QueryDraft *bool `json:"QueryDraft,omitempty" xml:"QueryDraft,omitempty"`
}

func (s GetHomoBizConditionRequest) String() string {
	return dara.Prettify(s)
}

func (s GetHomoBizConditionRequest) GoString() string {
	return s.String()
}

func (s *GetHomoBizConditionRequest) GetEnv() *string {
	return s.Env
}

func (s *GetHomoBizConditionRequest) GetId() *int64 {
	return s.Id
}

func (s *GetHomoBizConditionRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *GetHomoBizConditionRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *GetHomoBizConditionRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetHomoBizConditionRequest) GetQueryDraft() *bool {
	return s.QueryDraft
}

func (s *GetHomoBizConditionRequest) SetEnv(v string) *GetHomoBizConditionRequest {
	s.Env = &v
	return s
}

func (s *GetHomoBizConditionRequest) SetId(v int64) *GetHomoBizConditionRequest {
	s.Id = &v
	return s
}

func (s *GetHomoBizConditionRequest) SetOpTenantId(v int64) *GetHomoBizConditionRequest {
	s.OpTenantId = &v
	return s
}

func (s *GetHomoBizConditionRequest) SetOpUserId(v string) *GetHomoBizConditionRequest {
	s.OpUserId = &v
	return s
}

func (s *GetHomoBizConditionRequest) SetProjectId(v int64) *GetHomoBizConditionRequest {
	s.ProjectId = &v
	return s
}

func (s *GetHomoBizConditionRequest) SetQueryDraft(v bool) *GetHomoBizConditionRequest {
	s.QueryDraft = &v
	return s
}

func (s *GetHomoBizConditionRequest) Validate() error {
	return dara.Validate(s)
}
