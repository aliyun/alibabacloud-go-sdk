// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListRiskAttackSurfaceAssetsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCriteria(v string) *ListRiskAttackSurfaceAssetsRequest
	GetCriteria() *string
	SetCurrentPage(v int32) *ListRiskAttackSurfaceAssetsRequest
	GetCurrentPage() *int32
	SetEndTime(v int64) *ListRiskAttackSurfaceAssetsRequest
	GetEndTime() *int64
	SetOrder(v string) *ListRiskAttackSurfaceAssetsRequest
	GetOrder() *string
	SetOrderBy(v string) *ListRiskAttackSurfaceAssetsRequest
	GetOrderBy() *string
	SetPageSize(v int32) *ListRiskAttackSurfaceAssetsRequest
	GetPageSize() *int32
	SetStartTime(v int64) *ListRiskAttackSurfaceAssetsRequest
	GetStartTime() *int64
}

type ListRiskAttackSurfaceAssetsRequest struct {
	// The advanced filter conditions. The value is a JSON string in the following format: {"combinator":"AND or OR","rules":[{"name":"Filter key","value":"Filter value"}]}. The rules array can be nested. Supported filter keys:
	//
	// - **publicIpConnection**: Public IP address connection.
	//
	// - **vendor**: Vendor code.
	//
	// - **instanceName**: Instance name (fuzzy match).
	//
	// - **instanceId**: Instance ID (fuzzy match).
	//
	// - **AssetTypeKey**: Asset type key, in the format of vendor_@_assetType.
	//
	// - **regionId**: Region ID.
	//
	// - **Tags**: Risk tag names. Separate multiple tags with commas (,).
	//
	// - **id**: Risky asset record ID.
	//
	// - **vertexPkey**: Graph vertex primary key.
	//
	// example:
	//
	// {"combinator":"AND","rules":[{"name":"vendor","value":"0"}]}
	Criteria *string `json:"Criteria,omitempty" xml:"Criteria,omitempty"`
	// The page number of the page to return. Default value: 1.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// Reserved. The server in the current version does not use this parameter. Specifying this parameter does not take effect and is not used for filtering.
	//
	// example:
	//
	// 0
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The sort order. This parameter is used together with OrderBy. Valid values:
	//
	// - **ASC**: Ascending order.
	//
	// - **DESC**: Descending order.
	//
	// The value is case-insensitive. If OrderBy or Order is empty or invalid, the default sort order is used, which sorts assets by asset score in descending order and then by record ID in ascending order.
	//
	// example:
	//
	// DESC
	Order *string `json:"Order,omitempty" xml:"Order,omitempty"`
	// The field by which to sort. Only PathCnt (sort by the number of reachable attack paths) is supported. Other values fall back to the default sort order, which sorts assets by asset score in descending order and then by record ID in ascending order.
	//
	// example:
	//
	// PathCnt
	OrderBy *string `json:"OrderBy,omitempty" xml:"OrderBy,omitempty"`
	// The maximum number of entries to return on each page during a paged query. Default value: **10**. Maximum value: 200.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// Reserved. The server in the current version does not use this parameter. Specifying this parameter does not take effect and is not used for filtering.
	//
	// example:
	//
	// 0
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s ListRiskAttackSurfaceAssetsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListRiskAttackSurfaceAssetsRequest) GoString() string {
	return s.String()
}

func (s *ListRiskAttackSurfaceAssetsRequest) GetCriteria() *string {
	return s.Criteria
}

func (s *ListRiskAttackSurfaceAssetsRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListRiskAttackSurfaceAssetsRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *ListRiskAttackSurfaceAssetsRequest) GetOrder() *string {
	return s.Order
}

func (s *ListRiskAttackSurfaceAssetsRequest) GetOrderBy() *string {
	return s.OrderBy
}

func (s *ListRiskAttackSurfaceAssetsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListRiskAttackSurfaceAssetsRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *ListRiskAttackSurfaceAssetsRequest) SetCriteria(v string) *ListRiskAttackSurfaceAssetsRequest {
	s.Criteria = &v
	return s
}

func (s *ListRiskAttackSurfaceAssetsRequest) SetCurrentPage(v int32) *ListRiskAttackSurfaceAssetsRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListRiskAttackSurfaceAssetsRequest) SetEndTime(v int64) *ListRiskAttackSurfaceAssetsRequest {
	s.EndTime = &v
	return s
}

func (s *ListRiskAttackSurfaceAssetsRequest) SetOrder(v string) *ListRiskAttackSurfaceAssetsRequest {
	s.Order = &v
	return s
}

func (s *ListRiskAttackSurfaceAssetsRequest) SetOrderBy(v string) *ListRiskAttackSurfaceAssetsRequest {
	s.OrderBy = &v
	return s
}

func (s *ListRiskAttackSurfaceAssetsRequest) SetPageSize(v int32) *ListRiskAttackSurfaceAssetsRequest {
	s.PageSize = &v
	return s
}

func (s *ListRiskAttackSurfaceAssetsRequest) SetStartTime(v int64) *ListRiskAttackSurfaceAssetsRequest {
	s.StartTime = &v
	return s
}

func (s *ListRiskAttackSurfaceAssetsRequest) Validate() error {
	return dara.Validate(s)
}
