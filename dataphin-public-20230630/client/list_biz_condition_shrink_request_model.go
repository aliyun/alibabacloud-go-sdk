// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListBizConditionShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizConditionFilterCriteriaShrink(v string) *ListBizConditionShrinkRequest
	GetBizConditionFilterCriteriaShrink() *string
	SetBizUnitId(v int64) *ListBizConditionShrinkRequest
	GetBizUnitId() *int64
	SetEnv(v string) *ListBizConditionShrinkRequest
	GetEnv() *string
	SetOpTenantId(v int64) *ListBizConditionShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *ListBizConditionShrinkRequest
	GetOpUserId() *string
	SetPaginationCriteriaShrink(v string) *ListBizConditionShrinkRequest
	GetPaginationCriteriaShrink() *string
	SetProjectId(v int64) *ListBizConditionShrinkRequest
	GetProjectId() *int64
	SetSearchCriteriaShrink(v string) *ListBizConditionShrinkRequest
	GetSearchCriteriaShrink() *string
}

type ListBizConditionShrinkRequest struct {
	// Optional. A JSON object used to filter business conditions by business entity and development status. If omitted, no restrictions are applied to these two items.
	BizConditionFilterCriteriaShrink *string `json:"BizConditionFilterCriteria,omitempty" xml:"BizConditionFilterCriteria,omitempty"`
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
	// Optional. If specified, the project must belong to the business unit specified by BizUnitId and you must have view permissions on the project. If omitted, only projects in the business unit that the current user can view are queried.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// Optional. A JSON object used to provide name keywords or a range of owners. If both are specified, the system matches by name or owner.
	SearchCriteriaShrink *string `json:"SearchCriteria,omitempty" xml:"SearchCriteria,omitempty"`
}

func (s ListBizConditionShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListBizConditionShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListBizConditionShrinkRequest) GetBizConditionFilterCriteriaShrink() *string {
	return s.BizConditionFilterCriteriaShrink
}

func (s *ListBizConditionShrinkRequest) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *ListBizConditionShrinkRequest) GetEnv() *string {
	return s.Env
}

func (s *ListBizConditionShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *ListBizConditionShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *ListBizConditionShrinkRequest) GetPaginationCriteriaShrink() *string {
	return s.PaginationCriteriaShrink
}

func (s *ListBizConditionShrinkRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListBizConditionShrinkRequest) GetSearchCriteriaShrink() *string {
	return s.SearchCriteriaShrink
}

func (s *ListBizConditionShrinkRequest) SetBizConditionFilterCriteriaShrink(v string) *ListBizConditionShrinkRequest {
	s.BizConditionFilterCriteriaShrink = &v
	return s
}

func (s *ListBizConditionShrinkRequest) SetBizUnitId(v int64) *ListBizConditionShrinkRequest {
	s.BizUnitId = &v
	return s
}

func (s *ListBizConditionShrinkRequest) SetEnv(v string) *ListBizConditionShrinkRequest {
	s.Env = &v
	return s
}

func (s *ListBizConditionShrinkRequest) SetOpTenantId(v int64) *ListBizConditionShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *ListBizConditionShrinkRequest) SetOpUserId(v string) *ListBizConditionShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *ListBizConditionShrinkRequest) SetPaginationCriteriaShrink(v string) *ListBizConditionShrinkRequest {
	s.PaginationCriteriaShrink = &v
	return s
}

func (s *ListBizConditionShrinkRequest) SetProjectId(v int64) *ListBizConditionShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *ListBizConditionShrinkRequest) SetSearchCriteriaShrink(v string) *ListBizConditionShrinkRequest {
	s.SearchCriteriaShrink = &v
	return s
}

func (s *ListBizConditionShrinkRequest) Validate() error {
	return dara.Validate(s)
}
