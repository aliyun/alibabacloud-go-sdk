// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDiscoveryAssetsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCategory(v int32) *ListDiscoveryAssetsRequest
	GetCategory() *int32
	SetCriteria(v string) *ListDiscoveryAssetsRequest
	GetCriteria() *string
	SetCurrentPage(v int32) *ListDiscoveryAssetsRequest
	GetCurrentPage() *int32
	SetGroupByRoot(v bool) *ListDiscoveryAssetsRequest
	GetGroupByRoot() *bool
	SetLang(v string) *ListDiscoveryAssetsRequest
	GetLang() *string
	SetPageSize(v int32) *ListDiscoveryAssetsRequest
	GetPageSize() *int32
}

type ListDiscoveryAssetsRequest struct {
	// The asset category. Valid values:
	//
	// - **0**: Subdomain.
	//
	// - **1**: IP address.
	//
	// - **2**: Certificate.
	//
	// - **3**: Domain name details.
	//
	// - **4**: IP address details.
	//
	// - **5**: Cloud resource.
	//
	// - **6**: Cloud asset associated with an IP address.
	//
	// - **7**: Website. For domain name resources with values from 20 to 24, use the GetDiscoveryAsset operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	Category *int32 `json:"Category,omitempty" xml:"Category,omitempty"`
	// The filter conditions. This parameter is a JSON array string. Each element contains name, value, and logicalExp (AND or OR, default is AND). The supported name values vary based on the Category. In the subdomain scenario, supported names include Scope, Source, Status, SubDomain, RootDomain, RelatedIp, Reg, CreateTime, ExpireTime, Grouped, OrderBy, Order, TagIdList, and IdList. In other scenarios, supported names include RootDomain, SubDomain, RelatedIp, IP, Port, ISP, Status, LicenseStatus, CreateTime, ExpireTime, OrderBy, Order, InstanceId, TagIdList, WebUrl, and WebName. The value for CreateTime and ExpireTime is a binary array of start and end millisecond timestamps.
	//
	// example:
	//
	// [{"name":"SubDomain","value":"www.example.test"}]
	Criteria *string `json:"Criteria,omitempty" xml:"Criteria,omitempty"`
	// The current page number for pagination. Default value: 1.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// Specifies whether to group assets by root domain name. The server in the current version does not consume this parameter. The actual grouping is controlled by the Grouped condition in Criteria.
	GroupByRoot *bool `json:"GroupByRoot,omitempty" xml:"GroupByRoot,omitempty"`
	// The language type for the request and response messages. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The number of entries to return on each page for pagination. Valid values: 1 to 200. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
}

func (s ListDiscoveryAssetsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListDiscoveryAssetsRequest) GoString() string {
	return s.String()
}

func (s *ListDiscoveryAssetsRequest) GetCategory() *int32 {
	return s.Category
}

func (s *ListDiscoveryAssetsRequest) GetCriteria() *string {
	return s.Criteria
}

func (s *ListDiscoveryAssetsRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListDiscoveryAssetsRequest) GetGroupByRoot() *bool {
	return s.GroupByRoot
}

func (s *ListDiscoveryAssetsRequest) GetLang() *string {
	return s.Lang
}

func (s *ListDiscoveryAssetsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListDiscoveryAssetsRequest) SetCategory(v int32) *ListDiscoveryAssetsRequest {
	s.Category = &v
	return s
}

func (s *ListDiscoveryAssetsRequest) SetCriteria(v string) *ListDiscoveryAssetsRequest {
	s.Criteria = &v
	return s
}

func (s *ListDiscoveryAssetsRequest) SetCurrentPage(v int32) *ListDiscoveryAssetsRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListDiscoveryAssetsRequest) SetGroupByRoot(v bool) *ListDiscoveryAssetsRequest {
	s.GroupByRoot = &v
	return s
}

func (s *ListDiscoveryAssetsRequest) SetLang(v string) *ListDiscoveryAssetsRequest {
	s.Lang = &v
	return s
}

func (s *ListDiscoveryAssetsRequest) SetPageSize(v int32) *ListDiscoveryAssetsRequest {
	s.PageSize = &v
	return s
}

func (s *ListDiscoveryAssetsRequest) Validate() error {
	return dara.Validate(s)
}
