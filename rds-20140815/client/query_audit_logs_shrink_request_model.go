// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryAuditLogsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceId(v string) *QueryAuditLogsShrinkRequest
	GetDBInstanceId() *string
	SetDryRun(v bool) *QueryAuditLogsShrinkRequest
	GetDryRun() *bool
	SetEndTime(v string) *QueryAuditLogsShrinkRequest
	GetEndTime() *string
	SetFieldsShrink(v string) *QueryAuditLogsShrinkRequest
	GetFieldsShrink() *string
	SetFilterShrink(v string) *QueryAuditLogsShrinkRequest
	GetFilterShrink() *string
	SetMaxResults(v int32) *QueryAuditLogsShrinkRequest
	GetMaxResults() *int32
	SetNextToken(v string) *QueryAuditLogsShrinkRequest
	GetNextToken() *string
	SetNodeId(v string) *QueryAuditLogsShrinkRequest
	GetNodeId() *string
	SetOrderByShrink(v string) *QueryAuditLogsShrinkRequest
	GetOrderByShrink() *string
	SetRegionId(v string) *QueryAuditLogsShrinkRequest
	GetRegionId() *string
	SetStartTime(v string) *QueryAuditLogsShrinkRequest
	GetStartTime() *string
}

type QueryAuditLogsShrinkRequest struct {
	// The instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// ra-supabase-7kox9010itfcn1
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// Specifies whether to only perform validation and scan volume estimation without actual execution.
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
	// The list of fields to return.
	//
	// example:
	//
	// ["account","db_name","sql_command_type"]
	FieldsShrink *string `json:"Fields,omitempty" xml:"Fields,omitempty"`
	// The filter conditions. Single conditions support all operators. AND, OR, and NOT support one-level scalar sub-conditions. For complex expressions, split them into multiple structured QueryAuditLogs or AggregateAuditLogs requests.
	//
	// example:
	//
	// {"Operator":"EQ","Field":"account","Value":"example_user","Filters":[{"Operator":"EQ","Field":"account","Value":"example_user"}],"Values":["example_user"]}
	FilterShrink *string `json:"Filter,omitempty" xml:"Filter,omitempty"`
	// The maximum number of records to return for a single query. Valid values: 1 to 10000. Default value: 100. The actual number of records that can be returned is limited by the response size.
	//
	// example:
	//
	// 100
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination cursor returned by the previous request.
	//
	// example:
	//
	// opaque-token-from-previous-response
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The customer-facing node of the MySQL cluster, such as rn-xxx. Filters events within filtered query time window by the current node host and port, without tracing historical node ownership. If omitted, filtered query remains at the instance level.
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
	// The ID of the region where the instance resides. The request uses the RDS endpoint of this region.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The start time of the query in ISO 8601 format.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-07-20T00:00:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s QueryAuditLogsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryAuditLogsShrinkRequest) GoString() string {
	return s.String()
}

func (s *QueryAuditLogsShrinkRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *QueryAuditLogsShrinkRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *QueryAuditLogsShrinkRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *QueryAuditLogsShrinkRequest) GetFieldsShrink() *string {
	return s.FieldsShrink
}

func (s *QueryAuditLogsShrinkRequest) GetFilterShrink() *string {
	return s.FilterShrink
}

func (s *QueryAuditLogsShrinkRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *QueryAuditLogsShrinkRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *QueryAuditLogsShrinkRequest) GetNodeId() *string {
	return s.NodeId
}

func (s *QueryAuditLogsShrinkRequest) GetOrderByShrink() *string {
	return s.OrderByShrink
}

func (s *QueryAuditLogsShrinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *QueryAuditLogsShrinkRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *QueryAuditLogsShrinkRequest) SetDBInstanceId(v string) *QueryAuditLogsShrinkRequest {
	s.DBInstanceId = &v
	return s
}

func (s *QueryAuditLogsShrinkRequest) SetDryRun(v bool) *QueryAuditLogsShrinkRequest {
	s.DryRun = &v
	return s
}

func (s *QueryAuditLogsShrinkRequest) SetEndTime(v string) *QueryAuditLogsShrinkRequest {
	s.EndTime = &v
	return s
}

func (s *QueryAuditLogsShrinkRequest) SetFieldsShrink(v string) *QueryAuditLogsShrinkRequest {
	s.FieldsShrink = &v
	return s
}

func (s *QueryAuditLogsShrinkRequest) SetFilterShrink(v string) *QueryAuditLogsShrinkRequest {
	s.FilterShrink = &v
	return s
}

func (s *QueryAuditLogsShrinkRequest) SetMaxResults(v int32) *QueryAuditLogsShrinkRequest {
	s.MaxResults = &v
	return s
}

func (s *QueryAuditLogsShrinkRequest) SetNextToken(v string) *QueryAuditLogsShrinkRequest {
	s.NextToken = &v
	return s
}

func (s *QueryAuditLogsShrinkRequest) SetNodeId(v string) *QueryAuditLogsShrinkRequest {
	s.NodeId = &v
	return s
}

func (s *QueryAuditLogsShrinkRequest) SetOrderByShrink(v string) *QueryAuditLogsShrinkRequest {
	s.OrderByShrink = &v
	return s
}

func (s *QueryAuditLogsShrinkRequest) SetRegionId(v string) *QueryAuditLogsShrinkRequest {
	s.RegionId = &v
	return s
}

func (s *QueryAuditLogsShrinkRequest) SetStartTime(v string) *QueryAuditLogsShrinkRequest {
	s.StartTime = &v
	return s
}

func (s *QueryAuditLogsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
