// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAtomicIndexRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEnv(v string) *GetAtomicIndexRequest
	GetEnv() *string
	SetId(v int64) *GetAtomicIndexRequest
	GetId() *int64
	SetOpTenantId(v int64) *GetAtomicIndexRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *GetAtomicIndexRequest
	GetOpUserId() *string
	SetProjectId(v int64) *GetAtomicIndexRequest
	GetProjectId() *int64
	SetQueryDraft(v bool) *GetAtomicIndexRequest
	GetQueryDraft() *bool
}

type GetAtomicIndexRequest struct {
	// The environment to query. Default value: PROD.
	//
	// example:
	//
	// DEV
	Env *string `json:"Env,omitempty" xml:"Env,omitempty"`
	// The ID of the atomic metric to query. You can obtain this ID from the response of ListAtomicIndex.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12356
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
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
	// The ID of the project to which the atomic metric to be queried belongs.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7128268454335680
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// Specifies whether to query drafts. Set this parameter to true when querying a newly created and unsubmitted metric. If this parameter is omitted, the submitted content in the current environment is queried.
	//
	// example:
	//
	// true
	QueryDraft *bool `json:"QueryDraft,omitempty" xml:"QueryDraft,omitempty"`
}

func (s GetAtomicIndexRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAtomicIndexRequest) GoString() string {
	return s.String()
}

func (s *GetAtomicIndexRequest) GetEnv() *string {
	return s.Env
}

func (s *GetAtomicIndexRequest) GetId() *int64 {
	return s.Id
}

func (s *GetAtomicIndexRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *GetAtomicIndexRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *GetAtomicIndexRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetAtomicIndexRequest) GetQueryDraft() *bool {
	return s.QueryDraft
}

func (s *GetAtomicIndexRequest) SetEnv(v string) *GetAtomicIndexRequest {
	s.Env = &v
	return s
}

func (s *GetAtomicIndexRequest) SetId(v int64) *GetAtomicIndexRequest {
	s.Id = &v
	return s
}

func (s *GetAtomicIndexRequest) SetOpTenantId(v int64) *GetAtomicIndexRequest {
	s.OpTenantId = &v
	return s
}

func (s *GetAtomicIndexRequest) SetOpUserId(v string) *GetAtomicIndexRequest {
	s.OpUserId = &v
	return s
}

func (s *GetAtomicIndexRequest) SetProjectId(v int64) *GetAtomicIndexRequest {
	s.ProjectId = &v
	return s
}

func (s *GetAtomicIndexRequest) SetQueryDraft(v bool) *GetAtomicIndexRequest {
	s.QueryDraft = &v
	return s
}

func (s *GetAtomicIndexRequest) Validate() error {
	return dara.Validate(s)
}
