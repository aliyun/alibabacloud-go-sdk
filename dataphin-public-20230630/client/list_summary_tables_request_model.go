// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSummaryTablesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizUnitId(v int64) *ListSummaryTablesRequest
	GetBizUnitId() *int64
	SetEnv(v string) *ListSummaryTablesRequest
	GetEnv() *string
	SetOpTenantId(v int64) *ListSummaryTablesRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *ListSummaryTablesRequest
	GetOpUserId() *string
	SetQuery(v *ListSummaryTablesRequestQuery) *ListSummaryTablesRequest
	GetQuery() *ListSummaryTablesRequestQuery
}

type ListSummaryTablesRequest struct {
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
	Query *ListSummaryTablesRequestQuery `json:"Query,omitempty" xml:"Query,omitempty" type:"Struct"`
}

func (s ListSummaryTablesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSummaryTablesRequest) GoString() string {
	return s.String()
}

func (s *ListSummaryTablesRequest) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *ListSummaryTablesRequest) GetEnv() *string {
	return s.Env
}

func (s *ListSummaryTablesRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *ListSummaryTablesRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *ListSummaryTablesRequest) GetQuery() *ListSummaryTablesRequestQuery {
	return s.Query
}

func (s *ListSummaryTablesRequest) SetBizUnitId(v int64) *ListSummaryTablesRequest {
	s.BizUnitId = &v
	return s
}

func (s *ListSummaryTablesRequest) SetEnv(v string) *ListSummaryTablesRequest {
	s.Env = &v
	return s
}

func (s *ListSummaryTablesRequest) SetOpTenantId(v int64) *ListSummaryTablesRequest {
	s.OpTenantId = &v
	return s
}

func (s *ListSummaryTablesRequest) SetOpUserId(v string) *ListSummaryTablesRequest {
	s.OpUserId = &v
	return s
}

func (s *ListSummaryTablesRequest) SetQuery(v *ListSummaryTablesRequestQuery) *ListSummaryTablesRequest {
	s.Query = v
	return s
}

func (s *ListSummaryTablesRequest) Validate() error {
	if s.Query != nil {
		if err := s.Query.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListSummaryTablesRequestQuery struct {
	// Optional. Enter a part of the English or Chinese name for fuzzy match. If omitted or only blank spaces are passed, no name filtering is applied.
	//
	// example:
	//
	// c21c3ac0a
	Keyword *string `json:"Keyword,omitempty" xml:"Keyword,omitempty"`
	// Optional. The page number starts from 1. Default value: 1. Increment Page by 1 for each subsequent page while keeping other filter conditions unchanged.
	//
	// example:
	//
	// 1
	Page *int32 `json:"Page,omitempty" xml:"Page,omitempty"`
	// Optional. The number of entries per page. Default value: 20. Both Page and PageSize must be positive integers, and their product must not exceed 2147483647.
	//
	// example:
	//
	// 100
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// Optional. Pass an array of time granularity strings. Valid values: DAY (day), HOUR (hour), and MINUTE (minute). Example: ["DAY","HOUR"]. If omitted or an empty array [] is passed, no time granularity filtering is applied.
	PeriodTypes []*string `json:"PeriodTypes,omitempty" xml:"PeriodTypes,omitempty" type:"Repeated"`
}

func (s ListSummaryTablesRequestQuery) String() string {
	return dara.Prettify(s)
}

func (s ListSummaryTablesRequestQuery) GoString() string {
	return s.String()
}

func (s *ListSummaryTablesRequestQuery) GetKeyword() *string {
	return s.Keyword
}

func (s *ListSummaryTablesRequestQuery) GetPage() *int32 {
	return s.Page
}

func (s *ListSummaryTablesRequestQuery) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListSummaryTablesRequestQuery) GetPeriodTypes() []*string {
	return s.PeriodTypes
}

func (s *ListSummaryTablesRequestQuery) SetKeyword(v string) *ListSummaryTablesRequestQuery {
	s.Keyword = &v
	return s
}

func (s *ListSummaryTablesRequestQuery) SetPage(v int32) *ListSummaryTablesRequestQuery {
	s.Page = &v
	return s
}

func (s *ListSummaryTablesRequestQuery) SetPageSize(v int32) *ListSummaryTablesRequestQuery {
	s.PageSize = &v
	return s
}

func (s *ListSummaryTablesRequestQuery) SetPeriodTypes(v []*string) *ListSummaryTablesRequestQuery {
	s.PeriodTypes = v
	return s
}

func (s *ListSummaryTablesRequestQuery) Validate() error {
	return dara.Validate(s)
}
