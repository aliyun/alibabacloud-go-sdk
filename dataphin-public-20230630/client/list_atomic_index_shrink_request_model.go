// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAtomicIndexShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAtomicIndexFilterCriteriaShrink(v string) *ListAtomicIndexShrinkRequest
	GetAtomicIndexFilterCriteriaShrink() *string
	SetBizUnitId(v int64) *ListAtomicIndexShrinkRequest
	GetBizUnitId() *int64
	SetEnv(v string) *ListAtomicIndexShrinkRequest
	GetEnv() *string
	SetOpTenantId(v int64) *ListAtomicIndexShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *ListAtomicIndexShrinkRequest
	GetOpUserId() *string
	SetPaginationCriteriaShrink(v string) *ListAtomicIndexShrinkRequest
	GetPaginationCriteriaShrink() *string
	SetProjectId(v int64) *ListAtomicIndexShrinkRequest
	GetProjectId() *int64
	SetSearchCriteriaShrink(v string) *ListAtomicIndexShrinkRequest
	GetSearchCriteriaShrink() *string
}

type ListAtomicIndexShrinkRequest struct {
	// Optional. A JSON object that specifies the atomic metric type, business entity, and development status. Specify only the fields that you want to filter by.
	AtomicIndexFilterCriteriaShrink *string `json:"AtomicIndexFilterCriteria,omitempty" xml:"AtomicIndexFilterCriteria,omitempty"`
	// Required. The business unit to query. If ProjectId is also specified, the project must belong to this business unit.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// For dual-environment projects, set this parameter to DEV to query the development environment or PROD to query the production environment. For basic projects, only PROD is supported. If omitted, the default value is PROD.
	//
	// example:
	//
	// DEV
	Env *string `json:"Env,omitempty" xml:"Env,omitempty"`
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The operator ID.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Optional. A JSON object. To query by page, use Page and PageSize. To query by offset, use Offset and PageSize. By default, 10 records are retrieved starting from the first record.
	PaginationCriteriaShrink *string `json:"PaginationCriteria,omitempty" xml:"PaginationCriteria,omitempty"`
	// Optional. If specified, the project must belong to the business unit specified by BizUnitId and you must have view permissions. If omitted, only the projects that the current user can view within the business unit are queried.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// Optional. A JSON object that provides name keywords or a range of owners. If both are specified, the query matches by name or owner.
	SearchCriteriaShrink *string `json:"SearchCriteria,omitempty" xml:"SearchCriteria,omitempty"`
}

func (s ListAtomicIndexShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAtomicIndexShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListAtomicIndexShrinkRequest) GetAtomicIndexFilterCriteriaShrink() *string {
	return s.AtomicIndexFilterCriteriaShrink
}

func (s *ListAtomicIndexShrinkRequest) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *ListAtomicIndexShrinkRequest) GetEnv() *string {
	return s.Env
}

func (s *ListAtomicIndexShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *ListAtomicIndexShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *ListAtomicIndexShrinkRequest) GetPaginationCriteriaShrink() *string {
	return s.PaginationCriteriaShrink
}

func (s *ListAtomicIndexShrinkRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListAtomicIndexShrinkRequest) GetSearchCriteriaShrink() *string {
	return s.SearchCriteriaShrink
}

func (s *ListAtomicIndexShrinkRequest) SetAtomicIndexFilterCriteriaShrink(v string) *ListAtomicIndexShrinkRequest {
	s.AtomicIndexFilterCriteriaShrink = &v
	return s
}

func (s *ListAtomicIndexShrinkRequest) SetBizUnitId(v int64) *ListAtomicIndexShrinkRequest {
	s.BizUnitId = &v
	return s
}

func (s *ListAtomicIndexShrinkRequest) SetEnv(v string) *ListAtomicIndexShrinkRequest {
	s.Env = &v
	return s
}

func (s *ListAtomicIndexShrinkRequest) SetOpTenantId(v int64) *ListAtomicIndexShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *ListAtomicIndexShrinkRequest) SetOpUserId(v string) *ListAtomicIndexShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *ListAtomicIndexShrinkRequest) SetPaginationCriteriaShrink(v string) *ListAtomicIndexShrinkRequest {
	s.PaginationCriteriaShrink = &v
	return s
}

func (s *ListAtomicIndexShrinkRequest) SetProjectId(v int64) *ListAtomicIndexShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *ListAtomicIndexShrinkRequest) SetSearchCriteriaShrink(v string) *ListAtomicIndexShrinkRequest {
	s.SearchCriteriaShrink = &v
	return s
}

func (s *ListAtomicIndexShrinkRequest) Validate() error {
	return dara.Validate(s)
}
