// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAggregateAuditLogsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceId(v string) *AggregateAuditLogsShrinkRequest
	GetDBInstanceId() *string
	SetDryRun(v bool) *AggregateAuditLogsShrinkRequest
	GetDryRun() *bool
	SetEndTime(v string) *AggregateAuditLogsShrinkRequest
	GetEndTime() *string
	SetFilterShrink(v string) *AggregateAuditLogsShrinkRequest
	GetFilterShrink() *string
	SetGroupByShrink(v string) *AggregateAuditLogsShrinkRequest
	GetGroupByShrink() *string
	SetLimit(v int32) *AggregateAuditLogsShrinkRequest
	GetLimit() *int32
	SetMeasuresShrink(v string) *AggregateAuditLogsShrinkRequest
	GetMeasuresShrink() *string
	SetNextToken(v string) *AggregateAuditLogsShrinkRequest
	GetNextToken() *string
	SetNodeId(v string) *AggregateAuditLogsShrinkRequest
	GetNodeId() *string
	SetOrderByShrink(v string) *AggregateAuditLogsShrinkRequest
	GetOrderByShrink() *string
	SetRegionId(v string) *AggregateAuditLogsShrinkRequest
	GetRegionId() *string
	SetRequireCommitted(v bool) *AggregateAuditLogsShrinkRequest
	GetRequireCommitted() *bool
	SetStartTime(v string) *AggregateAuditLogsShrinkRequest
	GetStartTime() *string
	SetTimeBucketShrink(v string) *AggregateAuditLogsShrinkRequest
	GetTimeBucketShrink() *string
}

type AggregateAuditLogsShrinkRequest struct {
	// The instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// ra-supabase-7kox9010itfcn1
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// Specifies whether to perform only validation and scan volume estimation without actual execution.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The end time of the query in ISO 8601 format.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-07-21T00:00:00Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The filter conditions. A single condition supports all operators. AND, OR, and NOT support one level of scalar subconditions. Split complex expressions into multiple structured QueryAuditLogs or AggregateAuditLogs requests.
	//
	// example:
	//
	// {"Operator":"EQ","Field":"account","Value":"example_user","Filters":[{"Operator":"EQ","Field":"account","Value":"example_user"}],"Values":["example_user"]}
	FilterShrink *string `json:"Filter,omitempty" xml:"Filter,omitempty"`
	// The list of dimensions for aggregation grouping.
	//
	// example:
	//
	// ["account"]
	GroupByShrink *string `json:"GroupBy,omitempty" xml:"GroupBy,omitempty"`
	// The maximum number of aggregation results to return.
	//
	// example:
	//
	// 100
	Limit *int32 `json:"Limit,omitempty" xml:"Limit,omitempty"`
	// The list of measure definitions for aggregation.
	//
	// example:
	//
	// [{"Function":"COUNT","Field":"account","Alias":"execution_count","Percentile":95,"Filter":{"Operator":"EQ","Field":"account","Value":"example_user","Filters":[{"Operator":"EQ","Field":"account","Value":"example_user"}],"Values":["example_user"]}}]
	MeasuresShrink *string `json:"Measures,omitempty" xml:"Measures,omitempty"`
	// The cursor for the next page. This token is bound to the fixed snapshot selected in the initial request, along with its filter, group by, measure, and order by conditions. These conditions must remain unchanged during pagination.
	//
	// example:
	//
	// opaque-token-from-previous-response
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The client-facing node of the MySQL cluster, such as rn-xxx. Filters events within filtered query time window based on the host and port of the current node, without tracing historical node ownership. If omitted, filtered query remains at the instance level.
	//
	// example:
	//
	// rn-example
	NodeId *string `json:"NodeId,omitempty" xml:"NodeId,omitempty"`
	// The list of sorting rules.
	//
	// example:
	//
	// [{"Field":"account","Direction":"DESC"}]
	OrderByShrink *string `json:"OrderBy,omitempty" xml:"OrderBy,omitempty"`
	// The ID of the region where the instance resides. The request uses the ApsaraDB RDS endpoint of this region.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// Specifies whether to read only committed and stable data. Set this parameter to true for tasks that require complete pagination, such as directory building.
	//
	// example:
	//
	// true
	RequireCommitted *bool `json:"RequireCommitted,omitempty" xml:"RequireCommitted,omitempty"`
	// The start time of the query in ISO 8601 format.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-07-20T00:00:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The configuration for time bucket aggregation.
	//
	// example:
	//
	// {"Field":"account","Interval":"1h","Alias":"execution_count"}
	TimeBucketShrink *string `json:"TimeBucket,omitempty" xml:"TimeBucket,omitempty"`
}

func (s AggregateAuditLogsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s AggregateAuditLogsShrinkRequest) GoString() string {
	return s.String()
}

func (s *AggregateAuditLogsShrinkRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *AggregateAuditLogsShrinkRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *AggregateAuditLogsShrinkRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *AggregateAuditLogsShrinkRequest) GetFilterShrink() *string {
	return s.FilterShrink
}

func (s *AggregateAuditLogsShrinkRequest) GetGroupByShrink() *string {
	return s.GroupByShrink
}

func (s *AggregateAuditLogsShrinkRequest) GetLimit() *int32 {
	return s.Limit
}

func (s *AggregateAuditLogsShrinkRequest) GetMeasuresShrink() *string {
	return s.MeasuresShrink
}

func (s *AggregateAuditLogsShrinkRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *AggregateAuditLogsShrinkRequest) GetNodeId() *string {
	return s.NodeId
}

func (s *AggregateAuditLogsShrinkRequest) GetOrderByShrink() *string {
	return s.OrderByShrink
}

func (s *AggregateAuditLogsShrinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *AggregateAuditLogsShrinkRequest) GetRequireCommitted() *bool {
	return s.RequireCommitted
}

func (s *AggregateAuditLogsShrinkRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *AggregateAuditLogsShrinkRequest) GetTimeBucketShrink() *string {
	return s.TimeBucketShrink
}

func (s *AggregateAuditLogsShrinkRequest) SetDBInstanceId(v string) *AggregateAuditLogsShrinkRequest {
	s.DBInstanceId = &v
	return s
}

func (s *AggregateAuditLogsShrinkRequest) SetDryRun(v bool) *AggregateAuditLogsShrinkRequest {
	s.DryRun = &v
	return s
}

func (s *AggregateAuditLogsShrinkRequest) SetEndTime(v string) *AggregateAuditLogsShrinkRequest {
	s.EndTime = &v
	return s
}

func (s *AggregateAuditLogsShrinkRequest) SetFilterShrink(v string) *AggregateAuditLogsShrinkRequest {
	s.FilterShrink = &v
	return s
}

func (s *AggregateAuditLogsShrinkRequest) SetGroupByShrink(v string) *AggregateAuditLogsShrinkRequest {
	s.GroupByShrink = &v
	return s
}

func (s *AggregateAuditLogsShrinkRequest) SetLimit(v int32) *AggregateAuditLogsShrinkRequest {
	s.Limit = &v
	return s
}

func (s *AggregateAuditLogsShrinkRequest) SetMeasuresShrink(v string) *AggregateAuditLogsShrinkRequest {
	s.MeasuresShrink = &v
	return s
}

func (s *AggregateAuditLogsShrinkRequest) SetNextToken(v string) *AggregateAuditLogsShrinkRequest {
	s.NextToken = &v
	return s
}

func (s *AggregateAuditLogsShrinkRequest) SetNodeId(v string) *AggregateAuditLogsShrinkRequest {
	s.NodeId = &v
	return s
}

func (s *AggregateAuditLogsShrinkRequest) SetOrderByShrink(v string) *AggregateAuditLogsShrinkRequest {
	s.OrderByShrink = &v
	return s
}

func (s *AggregateAuditLogsShrinkRequest) SetRegionId(v string) *AggregateAuditLogsShrinkRequest {
	s.RegionId = &v
	return s
}

func (s *AggregateAuditLogsShrinkRequest) SetRequireCommitted(v bool) *AggregateAuditLogsShrinkRequest {
	s.RequireCommitted = &v
	return s
}

func (s *AggregateAuditLogsShrinkRequest) SetStartTime(v string) *AggregateAuditLogsShrinkRequest {
	s.StartTime = &v
	return s
}

func (s *AggregateAuditLogsShrinkRequest) SetTimeBucketShrink(v string) *AggregateAuditLogsShrinkRequest {
	s.TimeBucketShrink = &v
	return s
}

func (s *AggregateAuditLogsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
