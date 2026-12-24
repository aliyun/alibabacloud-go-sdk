// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDimTableRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEnv(v string) *GetDimTableRequest
	GetEnv() *string
	SetModelId(v int64) *GetDimTableRequest
	GetModelId() *int64
	SetOpTenantId(v int64) *GetDimTableRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *GetDimTableRequest
	GetOpUserId() *string
	SetProjectId(v int64) *GetDimTableRequest
	GetProjectId() *int64
	SetQueryDraft(v bool) *GetDimTableRequest
	GetQueryDraft() *bool
}

type GetDimTableRequest struct {
	// The query environment.
	//
	// example:
	//
	// DEV
	Env *string `json:"Env,omitempty" xml:"Env,omitempty"`
	// The ID of the dimension table.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223396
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
	// The project ID.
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

func (s GetDimTableRequest) String() string {
	return dara.Prettify(s)
}

func (s GetDimTableRequest) GoString() string {
	return s.String()
}

func (s *GetDimTableRequest) GetEnv() *string {
	return s.Env
}

func (s *GetDimTableRequest) GetModelId() *int64 {
	return s.ModelId
}

func (s *GetDimTableRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *GetDimTableRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *GetDimTableRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetDimTableRequest) GetQueryDraft() *bool {
	return s.QueryDraft
}

func (s *GetDimTableRequest) SetEnv(v string) *GetDimTableRequest {
	s.Env = &v
	return s
}

func (s *GetDimTableRequest) SetModelId(v int64) *GetDimTableRequest {
	s.ModelId = &v
	return s
}

func (s *GetDimTableRequest) SetOpTenantId(v int64) *GetDimTableRequest {
	s.OpTenantId = &v
	return s
}

func (s *GetDimTableRequest) SetOpUserId(v string) *GetDimTableRequest {
	s.OpUserId = &v
	return s
}

func (s *GetDimTableRequest) SetProjectId(v int64) *GetDimTableRequest {
	s.ProjectId = &v
	return s
}

func (s *GetDimTableRequest) SetQueryDraft(v bool) *GetDimTableRequest {
	s.QueryDraft = &v
	return s
}

func (s *GetDimTableRequest) Validate() error {
	return dara.Validate(s)
}
