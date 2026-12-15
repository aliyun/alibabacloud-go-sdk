// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAppInstancesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetApplicationType(v string) *ListAppInstancesRequest
	GetApplicationType() *string
	SetBizId(v string) *ListAppInstancesRequest
	GetBizId() *string
	SetBizIds(v []*string) *ListAppInstancesRequest
	GetBizIds() []*string
	SetDomain(v string) *ListAppInstancesRequest
	GetDomain() *string
	SetEndTimeBegin(v string) *ListAppInstancesRequest
	GetEndTimeBegin() *string
	SetEndTimeEnd(v string) *ListAppInstancesRequest
	GetEndTimeEnd() *string
	SetExtend(v string) *ListAppInstancesRequest
	GetExtend() *string
	SetMaxResults(v int32) *ListAppInstancesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListAppInstancesRequest
	GetNextToken() *string
	SetOrderColumn(v string) *ListAppInstancesRequest
	GetOrderColumn() *string
	SetOrderType(v string) *ListAppInstancesRequest
	GetOrderType() *string
	SetPageNum(v int32) *ListAppInstancesRequest
	GetPageNum() *int32
	SetPageSize(v int32) *ListAppInstancesRequest
	GetPageSize() *int32
	SetQuery(v string) *ListAppInstancesRequest
	GetQuery() *string
	SetQueryMode(v string) *ListAppInstancesRequest
	GetQueryMode() *string
	SetStatusList(v []*string) *ListAppInstancesRequest
	GetStatusList() []*string
}

type ListAppInstancesRequest struct {
	// The application type. Valid values:
	//
	// - PC_WebSite: Web application.
	//
	// - Mini_Program: Mini program.
	//
	// If this parameter is not specified or left empty, no filtering by type is performed. Historical missing, NULL, or empty types are compatible with PC_WebSite.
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
	BizIds []*string `json:"BizIds,omitempty" xml:"BizIds,omitempty" type:"Repeated"`
	// The bound domain name. This parameter is used only in CONTENT_CREATION mode for exact matching of the full bound domain name and is mutually exclusive with Query. It does not include the protocol, port, or path.
	//
	// example:
	//
	// www.example.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// The start time of the expiration period.
	//
	// example:
	//
	// 2025-12-18T14:30:00Z
	EndTimeBegin *string `json:"EndTimeBegin,omitempty" xml:"EndTimeBegin,omitempty"`
	// The end time of the expiration period.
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
	// The maximum number of results per query.
	//
	// Valid values: 10 to 100. Default value: 20.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token for the next query. This parameter is empty if no next query exists.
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
	// The number of entries per page. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The query parameter.
	//
	// example:
	//
	// {\"RequestId\":\"\"}
	Query *string `json:"Query,omitempty" xml:"Query,omitempty"`
	// The query mode. CONTENT_CREATION indicates a lightweight query for the content creation site selector, which queries only published sites and does not load aggregated information such as profiles, services, or AI staff.
	//
	// example:
	//
	// CONTENT_CREATION
	QueryMode *string `json:"QueryMode,omitempty" xml:"QueryMode,omitempty"`
	// The status range.
	StatusList []*string `json:"StatusList,omitempty" xml:"StatusList,omitempty" type:"Repeated"`
}

func (s ListAppInstancesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAppInstancesRequest) GoString() string {
	return s.String()
}

func (s *ListAppInstancesRequest) GetApplicationType() *string {
	return s.ApplicationType
}

func (s *ListAppInstancesRequest) GetBizId() *string {
	return s.BizId
}

func (s *ListAppInstancesRequest) GetBizIds() []*string {
	return s.BizIds
}

func (s *ListAppInstancesRequest) GetDomain() *string {
	return s.Domain
}

func (s *ListAppInstancesRequest) GetEndTimeBegin() *string {
	return s.EndTimeBegin
}

func (s *ListAppInstancesRequest) GetEndTimeEnd() *string {
	return s.EndTimeEnd
}

func (s *ListAppInstancesRequest) GetExtend() *string {
	return s.Extend
}

func (s *ListAppInstancesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAppInstancesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAppInstancesRequest) GetOrderColumn() *string {
	return s.OrderColumn
}

func (s *ListAppInstancesRequest) GetOrderType() *string {
	return s.OrderType
}

func (s *ListAppInstancesRequest) GetPageNum() *int32 {
	return s.PageNum
}

func (s *ListAppInstancesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListAppInstancesRequest) GetQuery() *string {
	return s.Query
}

func (s *ListAppInstancesRequest) GetQueryMode() *string {
	return s.QueryMode
}

func (s *ListAppInstancesRequest) GetStatusList() []*string {
	return s.StatusList
}

func (s *ListAppInstancesRequest) SetApplicationType(v string) *ListAppInstancesRequest {
	s.ApplicationType = &v
	return s
}

func (s *ListAppInstancesRequest) SetBizId(v string) *ListAppInstancesRequest {
	s.BizId = &v
	return s
}

func (s *ListAppInstancesRequest) SetBizIds(v []*string) *ListAppInstancesRequest {
	s.BizIds = v
	return s
}

func (s *ListAppInstancesRequest) SetDomain(v string) *ListAppInstancesRequest {
	s.Domain = &v
	return s
}

func (s *ListAppInstancesRequest) SetEndTimeBegin(v string) *ListAppInstancesRequest {
	s.EndTimeBegin = &v
	return s
}

func (s *ListAppInstancesRequest) SetEndTimeEnd(v string) *ListAppInstancesRequest {
	s.EndTimeEnd = &v
	return s
}

func (s *ListAppInstancesRequest) SetExtend(v string) *ListAppInstancesRequest {
	s.Extend = &v
	return s
}

func (s *ListAppInstancesRequest) SetMaxResults(v int32) *ListAppInstancesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListAppInstancesRequest) SetNextToken(v string) *ListAppInstancesRequest {
	s.NextToken = &v
	return s
}

func (s *ListAppInstancesRequest) SetOrderColumn(v string) *ListAppInstancesRequest {
	s.OrderColumn = &v
	return s
}

func (s *ListAppInstancesRequest) SetOrderType(v string) *ListAppInstancesRequest {
	s.OrderType = &v
	return s
}

func (s *ListAppInstancesRequest) SetPageNum(v int32) *ListAppInstancesRequest {
	s.PageNum = &v
	return s
}

func (s *ListAppInstancesRequest) SetPageSize(v int32) *ListAppInstancesRequest {
	s.PageSize = &v
	return s
}

func (s *ListAppInstancesRequest) SetQuery(v string) *ListAppInstancesRequest {
	s.Query = &v
	return s
}

func (s *ListAppInstancesRequest) SetQueryMode(v string) *ListAppInstancesRequest {
	s.QueryMode = &v
	return s
}

func (s *ListAppInstancesRequest) SetStatusList(v []*string) *ListAppInstancesRequest {
	s.StatusList = v
	return s
}

func (s *ListAppInstancesRequest) Validate() error {
	return dara.Validate(s)
}
