// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetHomoAtomicIndexRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEnv(v string) *GetHomoAtomicIndexRequest
	GetEnv() *string
	SetId(v int64) *GetHomoAtomicIndexRequest
	GetId() *int64
	SetOpTenantId(v int64) *GetHomoAtomicIndexRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *GetHomoAtomicIndexRequest
	GetOpUserId() *string
	SetProjectId(v int64) *GetHomoAtomicIndexRequest
	GetProjectId() *int64
	SetQueryDraft(v bool) *GetHomoAtomicIndexRequest
	GetQueryDraft() *bool
}

type GetHomoAtomicIndexRequest struct {
	// The query environment.
	//
	// example:
	//
	// DEV
	Env *string `json:"Env,omitempty" xml:"Env,omitempty"`
	// The ID of the atomic metric.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223528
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
	// Specifies whether to start from a draft.
	//
	// example:
	//
	// true
	QueryDraft *bool `json:"QueryDraft,omitempty" xml:"QueryDraft,omitempty"`
}

func (s GetHomoAtomicIndexRequest) String() string {
	return dara.Prettify(s)
}

func (s GetHomoAtomicIndexRequest) GoString() string {
	return s.String()
}

func (s *GetHomoAtomicIndexRequest) GetEnv() *string {
	return s.Env
}

func (s *GetHomoAtomicIndexRequest) GetId() *int64 {
	return s.Id
}

func (s *GetHomoAtomicIndexRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *GetHomoAtomicIndexRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *GetHomoAtomicIndexRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetHomoAtomicIndexRequest) GetQueryDraft() *bool {
	return s.QueryDraft
}

func (s *GetHomoAtomicIndexRequest) SetEnv(v string) *GetHomoAtomicIndexRequest {
	s.Env = &v
	return s
}

func (s *GetHomoAtomicIndexRequest) SetId(v int64) *GetHomoAtomicIndexRequest {
	s.Id = &v
	return s
}

func (s *GetHomoAtomicIndexRequest) SetOpTenantId(v int64) *GetHomoAtomicIndexRequest {
	s.OpTenantId = &v
	return s
}

func (s *GetHomoAtomicIndexRequest) SetOpUserId(v string) *GetHomoAtomicIndexRequest {
	s.OpUserId = &v
	return s
}

func (s *GetHomoAtomicIndexRequest) SetProjectId(v int64) *GetHomoAtomicIndexRequest {
	s.ProjectId = &v
	return s
}

func (s *GetHomoAtomicIndexRequest) SetQueryDraft(v bool) *GetHomoAtomicIndexRequest {
	s.QueryDraft = &v
	return s
}

func (s *GetHomoAtomicIndexRequest) Validate() error {
	return dara.Validate(s)
}
