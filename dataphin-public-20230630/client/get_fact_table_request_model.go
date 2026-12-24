// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFactTableRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEnv(v string) *GetFactTableRequest
	GetEnv() *string
	SetModelId(v int64) *GetFactTableRequest
	GetModelId() *int64
	SetOpTenantId(v int64) *GetFactTableRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *GetFactTableRequest
	GetOpUserId() *string
	SetProjectId(v int64) *GetFactTableRequest
	GetProjectId() *int64
	SetQueryDraft(v bool) *GetFactTableRequest
	GetQueryDraft() *bool
}

type GetFactTableRequest struct {
	// The query environment.
	//
	// example:
	//
	// DEV
	Env *string `json:"Env,omitempty" xml:"Env,omitempty"`
	// The ID of the fact table.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223390
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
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
	// The ID of the project.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// Specifies whether to query the draft.
	//
	// example:
	//
	// true
	QueryDraft *bool `json:"QueryDraft,omitempty" xml:"QueryDraft,omitempty"`
}

func (s GetFactTableRequest) String() string {
	return dara.Prettify(s)
}

func (s GetFactTableRequest) GoString() string {
	return s.String()
}

func (s *GetFactTableRequest) GetEnv() *string {
	return s.Env
}

func (s *GetFactTableRequest) GetModelId() *int64 {
	return s.ModelId
}

func (s *GetFactTableRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *GetFactTableRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *GetFactTableRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetFactTableRequest) GetQueryDraft() *bool {
	return s.QueryDraft
}

func (s *GetFactTableRequest) SetEnv(v string) *GetFactTableRequest {
	s.Env = &v
	return s
}

func (s *GetFactTableRequest) SetModelId(v int64) *GetFactTableRequest {
	s.ModelId = &v
	return s
}

func (s *GetFactTableRequest) SetOpTenantId(v int64) *GetFactTableRequest {
	s.OpTenantId = &v
	return s
}

func (s *GetFactTableRequest) SetOpUserId(v string) *GetFactTableRequest {
	s.OpUserId = &v
	return s
}

func (s *GetFactTableRequest) SetProjectId(v int64) *GetFactTableRequest {
	s.ProjectId = &v
	return s
}

func (s *GetFactTableRequest) SetQueryDraft(v bool) *GetFactTableRequest {
	s.QueryDraft = &v
	return s
}

func (s *GetFactTableRequest) Validate() error {
	return dara.Validate(s)
}
