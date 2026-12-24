// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDerivedIndexShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizUnitId(v int64) *ListDerivedIndexShrinkRequest
	GetBizUnitId() *int64
	SetDerivedIndexFilterCriteriaShrink(v string) *ListDerivedIndexShrinkRequest
	GetDerivedIndexFilterCriteriaShrink() *string
	SetEnv(v string) *ListDerivedIndexShrinkRequest
	GetEnv() *string
	SetOpTenantId(v int64) *ListDerivedIndexShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *ListDerivedIndexShrinkRequest
	GetOpUserId() *string
	SetPaginationCriteriaShrink(v string) *ListDerivedIndexShrinkRequest
	GetPaginationCriteriaShrink() *string
	SetProjectId(v int64) *ListDerivedIndexShrinkRequest
	GetProjectId() *int64
	SetSearchCriteriaShrink(v string) *ListDerivedIndexShrinkRequest
	GetSearchCriteriaShrink() *string
}

type ListDerivedIndexShrinkRequest struct {
	// Required. The ID of the business unit to query. If ProjectId is also specified, the project must belong to this business unit.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// Optional. A JSON object used to filter derived metrics by parent atomic metric, business condition, statistical granularity, and other attributes. Each sub-item is an array of strings. Numeric IDs must also be enclosed in double quotation marks. We recommend that you omit SummaryIds for now.
	DerivedIndexFilterCriteriaShrink *string `json:"DerivedIndexFilterCriteria,omitempty" xml:"DerivedIndexFilterCriteria,omitempty"`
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
	// The ID of the operator.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Optional. A JSON object. To query by page, use Page and PageSize. To query by offset, use Offset and PageSize. By default, 10 records are retrieved starting from the first record.
	PaginationCriteriaShrink *string `json:"PaginationCriteria,omitempty" xml:"PaginationCriteria,omitempty"`
	// Optional. If specified, the project must belong to the business unit specified by BizUnitId and you must have view permissions on the project. If omitted, only projects in the business unit that the current user can view are queried.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// Optional. A JSON object used to perform fuzzy search on names by using the Keyword field. To filter by owner, use DerivedIndexFilterCriteria.Creator.
	SearchCriteriaShrink *string `json:"SearchCriteria,omitempty" xml:"SearchCriteria,omitempty"`
}

func (s ListDerivedIndexShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListDerivedIndexShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListDerivedIndexShrinkRequest) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *ListDerivedIndexShrinkRequest) GetDerivedIndexFilterCriteriaShrink() *string {
	return s.DerivedIndexFilterCriteriaShrink
}

func (s *ListDerivedIndexShrinkRequest) GetEnv() *string {
	return s.Env
}

func (s *ListDerivedIndexShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *ListDerivedIndexShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *ListDerivedIndexShrinkRequest) GetPaginationCriteriaShrink() *string {
	return s.PaginationCriteriaShrink
}

func (s *ListDerivedIndexShrinkRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListDerivedIndexShrinkRequest) GetSearchCriteriaShrink() *string {
	return s.SearchCriteriaShrink
}

func (s *ListDerivedIndexShrinkRequest) SetBizUnitId(v int64) *ListDerivedIndexShrinkRequest {
	s.BizUnitId = &v
	return s
}

func (s *ListDerivedIndexShrinkRequest) SetDerivedIndexFilterCriteriaShrink(v string) *ListDerivedIndexShrinkRequest {
	s.DerivedIndexFilterCriteriaShrink = &v
	return s
}

func (s *ListDerivedIndexShrinkRequest) SetEnv(v string) *ListDerivedIndexShrinkRequest {
	s.Env = &v
	return s
}

func (s *ListDerivedIndexShrinkRequest) SetOpTenantId(v int64) *ListDerivedIndexShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *ListDerivedIndexShrinkRequest) SetOpUserId(v string) *ListDerivedIndexShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *ListDerivedIndexShrinkRequest) SetPaginationCriteriaShrink(v string) *ListDerivedIndexShrinkRequest {
	s.PaginationCriteriaShrink = &v
	return s
}

func (s *ListDerivedIndexShrinkRequest) SetProjectId(v int64) *ListDerivedIndexShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *ListDerivedIndexShrinkRequest) SetSearchCriteriaShrink(v string) *ListDerivedIndexShrinkRequest {
	s.SearchCriteriaShrink = &v
	return s
}

func (s *ListDerivedIndexShrinkRequest) Validate() error {
	return dara.Validate(s)
}
