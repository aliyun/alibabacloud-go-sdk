// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribePerformanceViewAttributeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *DescribePerformanceViewAttributeResponseBody
	GetAccessDeniedDetail() *string
	SetCreateFromViewType(v string) *DescribePerformanceViewAttributeResponseBody
	GetCreateFromViewType() *string
	SetDBClusterId(v string) *DescribePerformanceViewAttributeResponseBody
	GetDBClusterId() *string
	SetFillOriginViewKeys(v bool) *DescribePerformanceViewAttributeResponseBody
	GetFillOriginViewKeys() *bool
	SetRequestId(v string) *DescribePerformanceViewAttributeResponseBody
	GetRequestId() *string
	SetViewDetail(v *DescribePerformanceViewAttributeResponseBodyViewDetail) *DescribePerformanceViewAttributeResponseBody
	GetViewDetail() *DescribePerformanceViewAttributeResponseBodyViewDetail
	SetViewName(v string) *DescribePerformanceViewAttributeResponseBody
	GetViewName() *string
}

type DescribePerformanceViewAttributeResponseBody struct {
	// The details of the access denial. This field is returned only when RAM authentication fails.
	//
	// example:
	//
	// {
	//
	//     "PolicyType": "AccountLevelIdentityBasedPolicy",
	//
	//     "AuthPrincipalOwnerId": "1*****************7",
	//
	//     "EncodedDiagnosticMessage": "AQIBIAAAAOPdwKY2QLOvgMEc7SkkoJfj1kvZwsaRqNYMh10Tv0wTe0fCzaCdrvgazfNb0EnJKETgXyhR+3BIQjx9WAqZryejBsp1Bl4qI5En/D9dEhcXAtKCxCmE2kZCiEzpy8BoEUt+bs0DmlaGWO5xkEpttypLIB4rUhDvZd+zwPg4EXk4KSSWSWsurxtqDkKEMshKlQFBTKvJcKwyhk62IeYly4hQ+5IpXjkh1GQXuDRCQ==",
	//
	//     "AuthPrincipalType": "SubUser",
	//
	//     "AuthPrincipalDisplayName": "2***************9",
	//
	//     "NoPermissionType": "ImplicitDeny",
	//
	//     "AuthAction": "adb:DescribeExcessivePrimaryKeys"
	//
	// }
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The type of the source for the original chart. Valid values:
	//
	// - **Basic**: basic view
	//
	// - **Advanced**: advanced view
	//
	// example:
	//
	// Basic
	CreateFromViewType *string `json:"CreateFromViewType,omitempty" xml:"CreateFromViewType,omitempty"`
	// The cluster ID.
	//
	// example:
	//
	// amv-bp198m028ih55xxxx
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// Specifies whether to populate the keys from the original monitoring view when querying the monitoring view. Valid values:
	//
	// - true
	//
	// - false
	//
	// example:
	//
	// true
	FillOriginViewKeys *bool `json:"FillOriginViewKeys,omitempty" xml:"FillOriginViewKeys,omitempty"`
	// The request ID.
	//
	// example:
	//
	// E031AABF-BD56-5966-A063-4283EF18DB45
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The monitoring view details.
	ViewDetail *DescribePerformanceViewAttributeResponseBodyViewDetail `json:"ViewDetail,omitempty" xml:"ViewDetail,omitempty" type:"Struct"`
	// The name of the monitoring view.
	//
	// example:
	//
	// Custom-All metrics-2 columns-linked
	ViewName *string `json:"ViewName,omitempty" xml:"ViewName,omitempty"`
}

func (s DescribePerformanceViewAttributeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribePerformanceViewAttributeResponseBody) GoString() string {
	return s.String()
}

func (s *DescribePerformanceViewAttributeResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *DescribePerformanceViewAttributeResponseBody) GetCreateFromViewType() *string {
	return s.CreateFromViewType
}

func (s *DescribePerformanceViewAttributeResponseBody) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *DescribePerformanceViewAttributeResponseBody) GetFillOriginViewKeys() *bool {
	return s.FillOriginViewKeys
}

func (s *DescribePerformanceViewAttributeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribePerformanceViewAttributeResponseBody) GetViewDetail() *DescribePerformanceViewAttributeResponseBodyViewDetail {
	return s.ViewDetail
}

func (s *DescribePerformanceViewAttributeResponseBody) GetViewName() *string {
	return s.ViewName
}

func (s *DescribePerformanceViewAttributeResponseBody) SetAccessDeniedDetail(v string) *DescribePerformanceViewAttributeResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *DescribePerformanceViewAttributeResponseBody) SetCreateFromViewType(v string) *DescribePerformanceViewAttributeResponseBody {
	s.CreateFromViewType = &v
	return s
}

func (s *DescribePerformanceViewAttributeResponseBody) SetDBClusterId(v string) *DescribePerformanceViewAttributeResponseBody {
	s.DBClusterId = &v
	return s
}

func (s *DescribePerformanceViewAttributeResponseBody) SetFillOriginViewKeys(v bool) *DescribePerformanceViewAttributeResponseBody {
	s.FillOriginViewKeys = &v
	return s
}

func (s *DescribePerformanceViewAttributeResponseBody) SetRequestId(v string) *DescribePerformanceViewAttributeResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribePerformanceViewAttributeResponseBody) SetViewDetail(v *DescribePerformanceViewAttributeResponseBodyViewDetail) *DescribePerformanceViewAttributeResponseBody {
	s.ViewDetail = v
	return s
}

func (s *DescribePerformanceViewAttributeResponseBody) SetViewName(v string) *DescribePerformanceViewAttributeResponseBody {
	s.ViewName = &v
	return s
}

func (s *DescribePerformanceViewAttributeResponseBody) Validate() error {
	if s.ViewDetail != nil {
		if err := s.ViewDetail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribePerformanceViewAttributeResponseBodyViewDetail struct {
	// The list of metric categories.
	Categories []*DescribePerformanceViewAttributeResponseBodyViewDetailCategories `json:"Categories,omitempty" xml:"Categories,omitempty" type:"Repeated"`
	// Specifies whether it is a linkage chart. Valid values:
	//
	// - true
	//
	// - false
	//
	// example:
	//
	// true
	ChartLinked *bool `json:"ChartLinked,omitempty" xml:"ChartLinked,omitempty"`
	// The number of charts displayed in each row.
	//
	// example:
	//
	// 2
	ChartsPerLine *int32 `json:"ChartsPerLine,omitempty" xml:"ChartsPerLine,omitempty"`
}

func (s DescribePerformanceViewAttributeResponseBodyViewDetail) String() string {
	return dara.Prettify(s)
}

func (s DescribePerformanceViewAttributeResponseBodyViewDetail) GoString() string {
	return s.String()
}

func (s *DescribePerformanceViewAttributeResponseBodyViewDetail) GetCategories() []*DescribePerformanceViewAttributeResponseBodyViewDetailCategories {
	return s.Categories
}

func (s *DescribePerformanceViewAttributeResponseBodyViewDetail) GetChartLinked() *bool {
	return s.ChartLinked
}

func (s *DescribePerformanceViewAttributeResponseBodyViewDetail) GetChartsPerLine() *int32 {
	return s.ChartsPerLine
}

func (s *DescribePerformanceViewAttributeResponseBodyViewDetail) SetCategories(v []*DescribePerformanceViewAttributeResponseBodyViewDetailCategories) *DescribePerformanceViewAttributeResponseBodyViewDetail {
	s.Categories = v
	return s
}

func (s *DescribePerformanceViewAttributeResponseBodyViewDetail) SetChartLinked(v bool) *DescribePerformanceViewAttributeResponseBodyViewDetail {
	s.ChartLinked = &v
	return s
}

func (s *DescribePerformanceViewAttributeResponseBodyViewDetail) SetChartsPerLine(v int32) *DescribePerformanceViewAttributeResponseBodyViewDetail {
	s.ChartsPerLine = &v
	return s
}

func (s *DescribePerformanceViewAttributeResponseBodyViewDetail) Validate() error {
	if s.Categories != nil {
		for _, item := range s.Categories {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribePerformanceViewAttributeResponseBodyViewDetailCategories struct {
	// The name of the metric category. Valid values:
	//
	// 	- **Node**: node resource metrics
	//
	// 	- **DiskData**: disk metrics
	//
	// 	- **WorkLoad**: workload metrics
	//
	// 	- **ResourceGroup**: resource group metrics
	//
	// example:
	//
	// Node
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// The list of metrics.
	Keys []*DescribePerformanceViewAttributeResponseBodyViewDetailCategoriesKeys `json:"Keys,omitempty" xml:"Keys,omitempty" type:"Repeated"`
}

func (s DescribePerformanceViewAttributeResponseBodyViewDetailCategories) String() string {
	return dara.Prettify(s)
}

func (s DescribePerformanceViewAttributeResponseBodyViewDetailCategories) GoString() string {
	return s.String()
}

func (s *DescribePerformanceViewAttributeResponseBodyViewDetailCategories) GetCategory() *string {
	return s.Category
}

func (s *DescribePerformanceViewAttributeResponseBodyViewDetailCategories) GetKeys() []*DescribePerformanceViewAttributeResponseBodyViewDetailCategoriesKeys {
	return s.Keys
}

func (s *DescribePerformanceViewAttributeResponseBodyViewDetailCategories) SetCategory(v string) *DescribePerformanceViewAttributeResponseBodyViewDetailCategories {
	s.Category = &v
	return s
}

func (s *DescribePerformanceViewAttributeResponseBodyViewDetailCategories) SetKeys(v []*DescribePerformanceViewAttributeResponseBodyViewDetailCategoriesKeys) *DescribePerformanceViewAttributeResponseBodyViewDetailCategories {
	s.Keys = v
	return s
}

func (s *DescribePerformanceViewAttributeResponseBodyViewDetailCategories) Validate() error {
	if s.Keys != nil {
		for _, item := range s.Keys {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribePerformanceViewAttributeResponseBodyViewDetailCategoriesKeys struct {
	// The multi-cluster automatic scaling (AutoMC) status of the resource groups to which the monitoring metrics apply.
	//
	// - `true`: matches resource groups with AutoMC enabled.
	//
	// - `false`: matches resource groups with AutoMC disabled.
	//
	// If this field is not returned, the metrics are not filtered by AutoMC status. The chart for this metric is displayed only when `Selected` is `true` and all configured filter conditions are met.
	EnableAutoMc *bool `json:"EnableAutoMc,omitempty" xml:"EnableAutoMc,omitempty"`
	// The list of applicable cluster engines.
	Engine []*string `json:"Engine,omitempty" xml:"Engine,omitempty" type:"Repeated"`
	// The list of applicable resource group types.
	GroupType []*string `json:"GroupType,omitempty" xml:"GroupType,omitempty" type:"Repeated"`
	// The key of the metric.
	//
	// example:
	//
	// AnalyticDB_CPU
	KeyName *string `json:"KeyName,omitempty" xml:"KeyName,omitempty"`
	// Specifies whether the metric is selected. Valid values:
	//
	// - true
	//
	// - false
	//
	// example:
	//
	// true
	Selected *bool `json:"Selected,omitempty" xml:"Selected,omitempty"`
}

func (s DescribePerformanceViewAttributeResponseBodyViewDetailCategoriesKeys) String() string {
	return dara.Prettify(s)
}

func (s DescribePerformanceViewAttributeResponseBodyViewDetailCategoriesKeys) GoString() string {
	return s.String()
}

func (s *DescribePerformanceViewAttributeResponseBodyViewDetailCategoriesKeys) GetEnableAutoMc() *bool {
	return s.EnableAutoMc
}

func (s *DescribePerformanceViewAttributeResponseBodyViewDetailCategoriesKeys) GetEngine() []*string {
	return s.Engine
}

func (s *DescribePerformanceViewAttributeResponseBodyViewDetailCategoriesKeys) GetGroupType() []*string {
	return s.GroupType
}

func (s *DescribePerformanceViewAttributeResponseBodyViewDetailCategoriesKeys) GetKeyName() *string {
	return s.KeyName
}

func (s *DescribePerformanceViewAttributeResponseBodyViewDetailCategoriesKeys) GetSelected() *bool {
	return s.Selected
}

func (s *DescribePerformanceViewAttributeResponseBodyViewDetailCategoriesKeys) SetEnableAutoMc(v bool) *DescribePerformanceViewAttributeResponseBodyViewDetailCategoriesKeys {
	s.EnableAutoMc = &v
	return s
}

func (s *DescribePerformanceViewAttributeResponseBodyViewDetailCategoriesKeys) SetEngine(v []*string) *DescribePerformanceViewAttributeResponseBodyViewDetailCategoriesKeys {
	s.Engine = v
	return s
}

func (s *DescribePerformanceViewAttributeResponseBodyViewDetailCategoriesKeys) SetGroupType(v []*string) *DescribePerformanceViewAttributeResponseBodyViewDetailCategoriesKeys {
	s.GroupType = v
	return s
}

func (s *DescribePerformanceViewAttributeResponseBodyViewDetailCategoriesKeys) SetKeyName(v string) *DescribePerformanceViewAttributeResponseBodyViewDetailCategoriesKeys {
	s.KeyName = &v
	return s
}

func (s *DescribePerformanceViewAttributeResponseBodyViewDetailCategoriesKeys) SetSelected(v bool) *DescribePerformanceViewAttributeResponseBodyViewDetailCategoriesKeys {
	s.Selected = &v
	return s
}

func (s *DescribePerformanceViewAttributeResponseBodyViewDetailCategoriesKeys) Validate() error {
	return dara.Validate(s)
}
