// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSummaryTablesShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizUnitId(v int64) *ListSummaryTablesShrinkRequest
	GetBizUnitId() *int64
	SetEnv(v string) *ListSummaryTablesShrinkRequest
	GetEnv() *string
	SetOpTenantId(v int64) *ListSummaryTablesShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *ListSummaryTablesShrinkRequest
	GetOpUserId() *string
	SetQueryShrink(v string) *ListSummaryTablesShrinkRequest
	GetQueryShrink() *string
}

type ListSummaryTablesShrinkRequest struct {
	// Required. The business unit ID. Only aggregate tables in visible projects under this unit in the current environment are returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// Optional. Default value: PROD. The basic mode uses only PROD (production environment). The standard mode supports DEV (development environment) or PROD (production environment). List and detail queries use the same environment.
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
	// Optional. Pass pagination and filter conditions as a JSON object. If omitted, the first page with 20 entries per page is queried. Example: {"PeriodTypes":["DAY"],"Page":1,"PageSize":20}.
	QueryShrink *string `json:"Query,omitempty" xml:"Query,omitempty"`
}

func (s ListSummaryTablesShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSummaryTablesShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListSummaryTablesShrinkRequest) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *ListSummaryTablesShrinkRequest) GetEnv() *string {
	return s.Env
}

func (s *ListSummaryTablesShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *ListSummaryTablesShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *ListSummaryTablesShrinkRequest) GetQueryShrink() *string {
	return s.QueryShrink
}

func (s *ListSummaryTablesShrinkRequest) SetBizUnitId(v int64) *ListSummaryTablesShrinkRequest {
	s.BizUnitId = &v
	return s
}

func (s *ListSummaryTablesShrinkRequest) SetEnv(v string) *ListSummaryTablesShrinkRequest {
	s.Env = &v
	return s
}

func (s *ListSummaryTablesShrinkRequest) SetOpTenantId(v int64) *ListSummaryTablesShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *ListSummaryTablesShrinkRequest) SetOpUserId(v string) *ListSummaryTablesShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *ListSummaryTablesShrinkRequest) SetQueryShrink(v string) *ListSummaryTablesShrinkRequest {
	s.QueryShrink = &v
	return s
}

func (s *ListSummaryTablesShrinkRequest) Validate() error {
	return dara.Validate(s)
}
