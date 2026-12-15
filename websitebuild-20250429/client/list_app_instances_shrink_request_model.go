// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAppInstancesShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetApplicationType(v string) *ListAppInstancesShrinkRequest
	GetApplicationType() *string
	SetBizId(v string) *ListAppInstancesShrinkRequest
	GetBizId() *string
	SetBizIdsShrink(v string) *ListAppInstancesShrinkRequest
	GetBizIdsShrink() *string
	SetDomain(v string) *ListAppInstancesShrinkRequest
	GetDomain() *string
	SetEndTimeBegin(v string) *ListAppInstancesShrinkRequest
	GetEndTimeBegin() *string
	SetEndTimeEnd(v string) *ListAppInstancesShrinkRequest
	GetEndTimeEnd() *string
	SetExtend(v string) *ListAppInstancesShrinkRequest
	GetExtend() *string
	SetMaxResults(v int32) *ListAppInstancesShrinkRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListAppInstancesShrinkRequest
	GetNextToken() *string
	SetOrderColumn(v string) *ListAppInstancesShrinkRequest
	GetOrderColumn() *string
	SetOrderType(v string) *ListAppInstancesShrinkRequest
	GetOrderType() *string
	SetPageNum(v int32) *ListAppInstancesShrinkRequest
	GetPageNum() *int32
	SetPageSize(v int32) *ListAppInstancesShrinkRequest
	GetPageSize() *int32
	SetQuery(v string) *ListAppInstancesShrinkRequest
	GetQuery() *string
	SetQueryMode(v string) *ListAppInstancesShrinkRequest
	GetQueryMode() *string
	SetStatusListShrink(v string) *ListAppInstancesShrinkRequest
	GetStatusListShrink() *string
}

type ListAppInstancesShrinkRequest struct {
	// The application type. Valid values: PC_WebSite for web applications and Mini_Program for mini programs. If this parameter is not specified or is left empty, no filtering by type is performed. Historical missing, NULL, or empty types are treated as PC_WebSite.
	//
	// example:
	//
	// PC_WebSite
	ApplicationType *string `json:"ApplicationType,omitempty" xml:"ApplicationType,omitempty"`
	// The business ID.
	//
	// example:
	//
	// WS20250731233102000001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The list of business IDs for the application instances.
	BizIdsShrink *string `json:"BizIds,omitempty" xml:"BizIds,omitempty"`
	// The attached domain name. Used only in the CONTENT_CREATION pattern. This parameter requires an exact match for the fully attached domain name, and is mutually exclusive with Query. It does not include the protocol, port, or path.
	//
	// example:
	//
	// www.example.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// The expiration start time.
	//
	// example:
	//
	// 2025-12-18T14:30:00Z
	EndTimeBegin *string `json:"EndTimeBegin,omitempty" xml:"EndTimeBegin,omitempty"`
	// The expiration end time.
	//
	// example:
	//
	// 2025-12-31T14:30:00Z
	EndTimeEnd *string `json:"EndTimeEnd,omitempty" xml:"EndTimeEnd,omitempty"`
	// The extended information.
	//
	// example:
	//
	// {}
	Extend *string `json:"Extend,omitempty" xml:"Extend,omitempty"`
	// The number of results per query. Valid values: 10 to 100. Default value: 20.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token used to start the next query. This parameter is empty if no subsequent query is required.
	//
	// example:
	//
	// AAAAARbaCuN6hiD08qrLdwJ9Fh3BFw8paIJ7ylB6A7Qn9JjM
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The sort field.
	//
	// example:
	//
	// gmtCreated
	OrderColumn *string `json:"OrderColumn,omitempty" xml:"OrderColumn,omitempty"`
	// The sort order. Valid values: ASC and DESC.
	//
	// example:
	//
	// DOWNGRADE
	OrderType *string `json:"OrderType,omitempty" xml:"OrderType,omitempty"`
	// The page number. Default value: 1.
	//
	// example:
	//
	// 0
	PageNum *int32 `json:"PageNum,omitempty" xml:"PageNum,omitempty"`
	// The page size. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The query parameter. In CONTENT_CREATION mode, this parameter matches the application name or keywords of valid bound domain names, and is mutually exclusive with Domain.
	//
	// example:
	//
	// {\"RequestId\":\"\"}
	Query *string `json:"Query,omitempty" xml:"Query,omitempty"`
	// The query mode. CONTENT_CREATION is used for SEO and content creation site selection. BRAND_KNOWLEDGE is used for brand knowledge base site selection and returns the preferred public domain name and its type. Both modes are lightweight queries that only query published sites and do not load aggregated information such as profiles, services, and AI staff.
	//
	// example:
	//
	// CONTENT_CREATION
	QueryMode *string `json:"QueryMode,omitempty" xml:"QueryMode,omitempty"`
	// The status range.
	StatusListShrink *string `json:"StatusList,omitempty" xml:"StatusList,omitempty"`
}

func (s ListAppInstancesShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAppInstancesShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListAppInstancesShrinkRequest) GetApplicationType() *string {
	return s.ApplicationType
}

func (s *ListAppInstancesShrinkRequest) GetBizId() *string {
	return s.BizId
}

func (s *ListAppInstancesShrinkRequest) GetBizIdsShrink() *string {
	return s.BizIdsShrink
}

func (s *ListAppInstancesShrinkRequest) GetDomain() *string {
	return s.Domain
}

func (s *ListAppInstancesShrinkRequest) GetEndTimeBegin() *string {
	return s.EndTimeBegin
}

func (s *ListAppInstancesShrinkRequest) GetEndTimeEnd() *string {
	return s.EndTimeEnd
}

func (s *ListAppInstancesShrinkRequest) GetExtend() *string {
	return s.Extend
}

func (s *ListAppInstancesShrinkRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAppInstancesShrinkRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAppInstancesShrinkRequest) GetOrderColumn() *string {
	return s.OrderColumn
}

func (s *ListAppInstancesShrinkRequest) GetOrderType() *string {
	return s.OrderType
}

func (s *ListAppInstancesShrinkRequest) GetPageNum() *int32 {
	return s.PageNum
}

func (s *ListAppInstancesShrinkRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListAppInstancesShrinkRequest) GetQuery() *string {
	return s.Query
}

func (s *ListAppInstancesShrinkRequest) GetQueryMode() *string {
	return s.QueryMode
}

func (s *ListAppInstancesShrinkRequest) GetStatusListShrink() *string {
	return s.StatusListShrink
}

func (s *ListAppInstancesShrinkRequest) SetApplicationType(v string) *ListAppInstancesShrinkRequest {
	s.ApplicationType = &v
	return s
}

func (s *ListAppInstancesShrinkRequest) SetBizId(v string) *ListAppInstancesShrinkRequest {
	s.BizId = &v
	return s
}

func (s *ListAppInstancesShrinkRequest) SetBizIdsShrink(v string) *ListAppInstancesShrinkRequest {
	s.BizIdsShrink = &v
	return s
}

func (s *ListAppInstancesShrinkRequest) SetDomain(v string) *ListAppInstancesShrinkRequest {
	s.Domain = &v
	return s
}

func (s *ListAppInstancesShrinkRequest) SetEndTimeBegin(v string) *ListAppInstancesShrinkRequest {
	s.EndTimeBegin = &v
	return s
}

func (s *ListAppInstancesShrinkRequest) SetEndTimeEnd(v string) *ListAppInstancesShrinkRequest {
	s.EndTimeEnd = &v
	return s
}

func (s *ListAppInstancesShrinkRequest) SetExtend(v string) *ListAppInstancesShrinkRequest {
	s.Extend = &v
	return s
}

func (s *ListAppInstancesShrinkRequest) SetMaxResults(v int32) *ListAppInstancesShrinkRequest {
	s.MaxResults = &v
	return s
}

func (s *ListAppInstancesShrinkRequest) SetNextToken(v string) *ListAppInstancesShrinkRequest {
	s.NextToken = &v
	return s
}

func (s *ListAppInstancesShrinkRequest) SetOrderColumn(v string) *ListAppInstancesShrinkRequest {
	s.OrderColumn = &v
	return s
}

func (s *ListAppInstancesShrinkRequest) SetOrderType(v string) *ListAppInstancesShrinkRequest {
	s.OrderType = &v
	return s
}

func (s *ListAppInstancesShrinkRequest) SetPageNum(v int32) *ListAppInstancesShrinkRequest {
	s.PageNum = &v
	return s
}

func (s *ListAppInstancesShrinkRequest) SetPageSize(v int32) *ListAppInstancesShrinkRequest {
	s.PageSize = &v
	return s
}

func (s *ListAppInstancesShrinkRequest) SetQuery(v string) *ListAppInstancesShrinkRequest {
	s.Query = &v
	return s
}

func (s *ListAppInstancesShrinkRequest) SetQueryMode(v string) *ListAppInstancesShrinkRequest {
	s.QueryMode = &v
	return s
}

func (s *ListAppInstancesShrinkRequest) SetStatusListShrink(v string) *ListAppInstancesShrinkRequest {
	s.StatusListShrink = &v
	return s
}

func (s *ListAppInstancesShrinkRequest) Validate() error {
	return dara.Validate(s)
}
