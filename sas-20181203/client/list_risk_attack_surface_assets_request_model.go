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
	// The advanced filter conditions in JSON string format. The structure is {"combinator":"AND or OR","rules":[{"name":"filter key","value":"filter value"}]}. Rules can be nested. Supported filter keys:
	//
	// - **publicIpConnection**: The public IP address connection.
	//
	// - **vendor**: The vendor code.
	//
	// - **instanceName**: The instance name. Fuzzy match is supported.
	//
	// - **instanceId**: The instance ID. Fuzzy match is supported.
	//
	// - **AssetTypeKey**: The asset type key in the format of vendor_@_assetType.
	//
	// - **regionId**: The region ID.
	//
	// - **Tags**: The risk tag names. Separate multiple tags with commas (,).
	//
	// - **id**: The ID of the risky asset record.
	//
	// - **vertexPkey**: The primary key of the graph vertex.
	//
	// example:
	//
	// {"combinator":"AND","rules":[{"name":"vendor","value":"0"}]}
	Criteria *string `json:"Criteria,omitempty" xml:"Criteria,omitempty"`
	// The number of the page to return. Default value: 1.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The reserved parameter. The server does not use this parameter in the current version. Specifying this parameter does not take effect or affect the filtering results.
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
	// Values are case-insensitive. If OrderBy or Order is empty or invalid, the default sort order applies. The default sort order sorts results by asset score in descending order and then by record ID in ascending order.
	//
	// example:
	//
	// DESC
	Order *string `json:"Order,omitempty" xml:"Order,omitempty"`
	// The sort field. Only **PathCnt*	- is supported. This value sorts results by the number of reachable attack paths. Other values fall back to the default sort order, which sorts results by asset score in descending order and then by record ID in ascending order.
	//
	// example:
	//
	// PathCnt
	OrderBy *string `json:"OrderBy,omitempty" xml:"OrderBy,omitempty"`
	// The maximum number of entries to return per page in a paging query. Default value: **10**. Maximum value: 200.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The reserved parameter. The server does not use this parameter in the current version. Specifying this parameter does not take effect or affect the filtering results.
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
