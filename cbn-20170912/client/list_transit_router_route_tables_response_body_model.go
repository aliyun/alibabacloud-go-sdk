// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTransitRouterRouteTablesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListTransitRouterRouteTablesResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListTransitRouterRouteTablesResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListTransitRouterRouteTablesResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListTransitRouterRouteTablesResponseBody
	GetTotalCount() *int32
	SetTransitRouterRouteTables(v []*ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables) *ListTransitRouterRouteTablesResponseBody
	GetTransitRouterRouteTables() []*ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables
}

type ListTransitRouterRouteTablesResponseBody struct {
	// The number of entries returned per page.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token for the next query. Valid values:
	//
	// - If **NextToken*	- is empty, no subsequent query is available.
	//
	// - If **NextToken*	- returns a value, the value is the token for the next query.
	//
	// example:
	//
	// dd20****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 82678F4A-C9F7-4CC1-8BF0-D619A63BFC57
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
	// The list of route tables.
	TransitRouterRouteTables []*ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables `json:"TransitRouterRouteTables,omitempty" xml:"TransitRouterRouteTables,omitempty" type:"Repeated"`
}

func (s ListTransitRouterRouteTablesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListTransitRouterRouteTablesResponseBody) GoString() string {
	return s.String()
}

func (s *ListTransitRouterRouteTablesResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListTransitRouterRouteTablesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListTransitRouterRouteTablesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListTransitRouterRouteTablesResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListTransitRouterRouteTablesResponseBody) GetTransitRouterRouteTables() []*ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables {
	return s.TransitRouterRouteTables
}

func (s *ListTransitRouterRouteTablesResponseBody) SetMaxResults(v int32) *ListTransitRouterRouteTablesResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListTransitRouterRouteTablesResponseBody) SetNextToken(v string) *ListTransitRouterRouteTablesResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListTransitRouterRouteTablesResponseBody) SetRequestId(v string) *ListTransitRouterRouteTablesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListTransitRouterRouteTablesResponseBody) SetTotalCount(v int32) *ListTransitRouterRouteTablesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListTransitRouterRouteTablesResponseBody) SetTransitRouterRouteTables(v []*ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables) *ListTransitRouterRouteTablesResponseBody {
	s.TransitRouterRouteTables = v
	return s
}

func (s *ListTransitRouterRouteTablesResponseBody) Validate() error {
	if s.TransitRouterRouteTables != nil {
		for _, item := range s.TransitRouterRouteTables {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables struct {
	// The time when the route table was created.
	//
	// The time follows the ISO 8601 standard in the YYYY-MM-DDThh:mmZ format. The time is displayed in UTC.
	//
	// example:
	//
	// 2021-03-15T09:39Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The region ID of the Enterprise Edition transit router.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The route table options.
	RouteTableOptions *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTablesRouteTableOptions `json:"RouteTableOptions,omitempty" xml:"RouteTableOptions,omitempty" type:"Struct"`
	// The list of tags.
	Tags []*ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTablesTags `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
	// The instance ID of the transit router, which provides forward routing capabilities.
	//
	// example:
	//
	// tr-8vb8bie2koduo5awz****
	TransitRouterId *string `json:"TransitRouterId,omitempty" xml:"TransitRouterId,omitempty"`
	// The description of the route table.
	//
	// example:
	//
	// testdesc
	TransitRouterRouteTableDescription *string `json:"TransitRouterRouteTableDescription,omitempty" xml:"TransitRouterRouteTableDescription,omitempty"`
	// The ID of the route table.
	//
	// example:
	//
	// vtb-bp1dudbh2d5na6b50****
	TransitRouterRouteTableId *string `json:"TransitRouterRouteTableId,omitempty" xml:"TransitRouterRouteTableId,omitempty"`
	// The name of the route table.
	//
	// example:
	//
	// testname
	TransitRouterRouteTableName *string `json:"TransitRouterRouteTableName,omitempty" xml:"TransitRouterRouteTableName,omitempty"`
	// The status of the route table.
	//
	// - **Creating**: The route table is being created.
	//
	// - **Deleting**: The route table is being deleted.
	//
	// - **Active**: The route table is available.
	//
	// example:
	//
	// Active
	TransitRouterRouteTableStatus *string `json:"TransitRouterRouteTableStatus,omitempty" xml:"TransitRouterRouteTableStatus,omitempty"`
	// The type of the route table.
	//
	// - **Custom**: custom route table.
	//
	// - **System**: system default route table.
	//
	// example:
	//
	// System
	TransitRouterRouteTableType *string `json:"TransitRouterRouteTableType,omitempty" xml:"TransitRouterRouteTableType,omitempty"`
}

func (s ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables) String() string {
	return dara.Prettify(s)
}

func (s ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables) GoString() string {
	return s.String()
}

func (s *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables) GetRegionId() *string {
	return s.RegionId
}

func (s *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables) GetRouteTableOptions() *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTablesRouteTableOptions {
	return s.RouteTableOptions
}

func (s *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables) GetTags() []*ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTablesTags {
	return s.Tags
}

func (s *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables) GetTransitRouterId() *string {
	return s.TransitRouterId
}

func (s *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables) GetTransitRouterRouteTableDescription() *string {
	return s.TransitRouterRouteTableDescription
}

func (s *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables) GetTransitRouterRouteTableId() *string {
	return s.TransitRouterRouteTableId
}

func (s *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables) GetTransitRouterRouteTableName() *string {
	return s.TransitRouterRouteTableName
}

func (s *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables) GetTransitRouterRouteTableStatus() *string {
	return s.TransitRouterRouteTableStatus
}

func (s *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables) GetTransitRouterRouteTableType() *string {
	return s.TransitRouterRouteTableType
}

func (s *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables) SetCreateTime(v string) *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables {
	s.CreateTime = &v
	return s
}

func (s *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables) SetRegionId(v string) *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables {
	s.RegionId = &v
	return s
}

func (s *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables) SetRouteTableOptions(v *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTablesRouteTableOptions) *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables {
	s.RouteTableOptions = v
	return s
}

func (s *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables) SetTags(v []*ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTablesTags) *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables {
	s.Tags = v
	return s
}

func (s *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables) SetTransitRouterId(v string) *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables {
	s.TransitRouterId = &v
	return s
}

func (s *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables) SetTransitRouterRouteTableDescription(v string) *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables {
	s.TransitRouterRouteTableDescription = &v
	return s
}

func (s *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables) SetTransitRouterRouteTableId(v string) *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables {
	s.TransitRouterRouteTableId = &v
	return s
}

func (s *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables) SetTransitRouterRouteTableName(v string) *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables {
	s.TransitRouterRouteTableName = &v
	return s
}

func (s *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables) SetTransitRouterRouteTableStatus(v string) *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables {
	s.TransitRouterRouteTableStatus = &v
	return s
}

func (s *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables) SetTransitRouterRouteTableType(v string) *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables {
	s.TransitRouterRouteTableType = &v
	return s
}

func (s *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTables) Validate() error {
	if s.RouteTableOptions != nil {
		if err := s.RouteTableOptions.Validate(); err != nil {
			return err
		}
	}
	if s.Tags != nil {
		for _, item := range s.Tags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTablesRouteTableOptions struct {
	// The multi-region equal-cost multi-path (ECMP) routing feature. Valid values:
	//
	// - **disable**: disables multi-region ECMP routing. After you disable this feature, if routes with the same prefix are learned from different regions and have the same route attributes, the transit router with the smallest region ID (sorted alphabetically) is preferred as the next hop. This changes the traffic latency and the bandwidth consumed between regions. Make sure that you fully evaluate the impact before you disable this feature.
	//
	// - **enable**: enables multi-region ECMP routing. After you enable this feature, if routes with the same prefix are learned from different regions and have the same route attributes, ECMP routing is formed. This changes the traffic latency and the bandwidth consumed between regions. Make sure that you fully evaluate the impact before you enable this feature.
	//
	// example:
	//
	// disable
	MultiRegionECMP *string `json:"MultiRegionECMP,omitempty" xml:"MultiRegionECMP,omitempty"`
}

func (s ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTablesRouteTableOptions) String() string {
	return dara.Prettify(s)
}

func (s ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTablesRouteTableOptions) GoString() string {
	return s.String()
}

func (s *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTablesRouteTableOptions) GetMultiRegionECMP() *string {
	return s.MultiRegionECMP
}

func (s *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTablesRouteTableOptions) SetMultiRegionECMP(v string) *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTablesRouteTableOptions {
	s.MultiRegionECMP = &v
	return s
}

func (s *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTablesRouteTableOptions) Validate() error {
	return dara.Validate(s)
}

type ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTablesTags struct {
	// The tag key.
	//
	// example:
	//
	// test
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value.
	//
	// example:
	//
	// test
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTablesTags) String() string {
	return dara.Prettify(s)
}

func (s ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTablesTags) GoString() string {
	return s.String()
}

func (s *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTablesTags) GetKey() *string {
	return s.Key
}

func (s *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTablesTags) GetValue() *string {
	return s.Value
}

func (s *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTablesTags) SetKey(v string) *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTablesTags {
	s.Key = &v
	return s
}

func (s *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTablesTags) SetValue(v string) *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTablesTags {
	s.Value = &v
	return s
}

func (s *ListTransitRouterRouteTablesResponseBodyTransitRouterRouteTablesTags) Validate() error {
	return dara.Validate(s)
}
