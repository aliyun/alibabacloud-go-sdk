// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAggregateAuditLogsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceId(v string) *AggregateAuditLogsRequest
	GetDBInstanceId() *string
	SetDryRun(v bool) *AggregateAuditLogsRequest
	GetDryRun() *bool
	SetEndTime(v string) *AggregateAuditLogsRequest
	GetEndTime() *string
	SetFilter(v *AggregateAuditLogsRequestFilter) *AggregateAuditLogsRequest
	GetFilter() *AggregateAuditLogsRequestFilter
	SetGroupBy(v []*string) *AggregateAuditLogsRequest
	GetGroupBy() []*string
	SetLimit(v int32) *AggregateAuditLogsRequest
	GetLimit() *int32
	SetMeasures(v []*AggregateAuditLogsRequestMeasures) *AggregateAuditLogsRequest
	GetMeasures() []*AggregateAuditLogsRequestMeasures
	SetNextToken(v string) *AggregateAuditLogsRequest
	GetNextToken() *string
	SetNodeId(v string) *AggregateAuditLogsRequest
	GetNodeId() *string
	SetOrderBy(v []*AggregateAuditLogsRequestOrderBy) *AggregateAuditLogsRequest
	GetOrderBy() []*AggregateAuditLogsRequestOrderBy
	SetRegionId(v string) *AggregateAuditLogsRequest
	GetRegionId() *string
	SetRequireCommitted(v bool) *AggregateAuditLogsRequest
	GetRequireCommitted() *bool
	SetStartTime(v string) *AggregateAuditLogsRequest
	GetStartTime() *string
	SetTimeBucket(v *AggregateAuditLogsRequestTimeBucket) *AggregateAuditLogsRequest
	GetTimeBucket() *AggregateAuditLogsRequestTimeBucket
}

type AggregateAuditLogsRequest struct {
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
	Filter *AggregateAuditLogsRequestFilter `json:"Filter,omitempty" xml:"Filter,omitempty" type:"Struct"`
	// The list of dimensions for aggregation grouping.
	//
	// example:
	//
	// ["account"]
	GroupBy []*string `json:"GroupBy,omitempty" xml:"GroupBy,omitempty" type:"Repeated"`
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
	Measures []*AggregateAuditLogsRequestMeasures `json:"Measures,omitempty" xml:"Measures,omitempty" type:"Repeated"`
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
	OrderBy []*AggregateAuditLogsRequestOrderBy `json:"OrderBy,omitempty" xml:"OrderBy,omitempty" type:"Repeated"`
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
	TimeBucket *AggregateAuditLogsRequestTimeBucket `json:"TimeBucket,omitempty" xml:"TimeBucket,omitempty" type:"Struct"`
}

func (s AggregateAuditLogsRequest) String() string {
	return dara.Prettify(s)
}

func (s AggregateAuditLogsRequest) GoString() string {
	return s.String()
}

func (s *AggregateAuditLogsRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *AggregateAuditLogsRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *AggregateAuditLogsRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *AggregateAuditLogsRequest) GetFilter() *AggregateAuditLogsRequestFilter {
	return s.Filter
}

func (s *AggregateAuditLogsRequest) GetGroupBy() []*string {
	return s.GroupBy
}

func (s *AggregateAuditLogsRequest) GetLimit() *int32 {
	return s.Limit
}

func (s *AggregateAuditLogsRequest) GetMeasures() []*AggregateAuditLogsRequestMeasures {
	return s.Measures
}

func (s *AggregateAuditLogsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *AggregateAuditLogsRequest) GetNodeId() *string {
	return s.NodeId
}

func (s *AggregateAuditLogsRequest) GetOrderBy() []*AggregateAuditLogsRequestOrderBy {
	return s.OrderBy
}

func (s *AggregateAuditLogsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *AggregateAuditLogsRequest) GetRequireCommitted() *bool {
	return s.RequireCommitted
}

func (s *AggregateAuditLogsRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *AggregateAuditLogsRequest) GetTimeBucket() *AggregateAuditLogsRequestTimeBucket {
	return s.TimeBucket
}

func (s *AggregateAuditLogsRequest) SetDBInstanceId(v string) *AggregateAuditLogsRequest {
	s.DBInstanceId = &v
	return s
}

func (s *AggregateAuditLogsRequest) SetDryRun(v bool) *AggregateAuditLogsRequest {
	s.DryRun = &v
	return s
}

func (s *AggregateAuditLogsRequest) SetEndTime(v string) *AggregateAuditLogsRequest {
	s.EndTime = &v
	return s
}

func (s *AggregateAuditLogsRequest) SetFilter(v *AggregateAuditLogsRequestFilter) *AggregateAuditLogsRequest {
	s.Filter = v
	return s
}

func (s *AggregateAuditLogsRequest) SetGroupBy(v []*string) *AggregateAuditLogsRequest {
	s.GroupBy = v
	return s
}

func (s *AggregateAuditLogsRequest) SetLimit(v int32) *AggregateAuditLogsRequest {
	s.Limit = &v
	return s
}

func (s *AggregateAuditLogsRequest) SetMeasures(v []*AggregateAuditLogsRequestMeasures) *AggregateAuditLogsRequest {
	s.Measures = v
	return s
}

func (s *AggregateAuditLogsRequest) SetNextToken(v string) *AggregateAuditLogsRequest {
	s.NextToken = &v
	return s
}

func (s *AggregateAuditLogsRequest) SetNodeId(v string) *AggregateAuditLogsRequest {
	s.NodeId = &v
	return s
}

func (s *AggregateAuditLogsRequest) SetOrderBy(v []*AggregateAuditLogsRequestOrderBy) *AggregateAuditLogsRequest {
	s.OrderBy = v
	return s
}

func (s *AggregateAuditLogsRequest) SetRegionId(v string) *AggregateAuditLogsRequest {
	s.RegionId = &v
	return s
}

func (s *AggregateAuditLogsRequest) SetRequireCommitted(v bool) *AggregateAuditLogsRequest {
	s.RequireCommitted = &v
	return s
}

func (s *AggregateAuditLogsRequest) SetStartTime(v string) *AggregateAuditLogsRequest {
	s.StartTime = &v
	return s
}

func (s *AggregateAuditLogsRequest) SetTimeBucket(v *AggregateAuditLogsRequestTimeBucket) *AggregateAuditLogsRequest {
	s.TimeBucket = v
	return s
}

func (s *AggregateAuditLogsRequest) Validate() error {
	if s.Filter != nil {
		if err := s.Filter.Validate(); err != nil {
			return err
		}
	}
	if s.Measures != nil {
		for _, item := range s.Measures {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.OrderBy != nil {
		for _, item := range s.OrderBy {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.TimeBucket != nil {
		if err := s.TimeBucket.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type AggregateAuditLogsRequestFilter struct {
	// The name of the filter field. This field is not used for logical operators.
	//
	// example:
	//
	// account
	Field *string `json:"Field,omitempty" xml:"Field,omitempty"`
	// The list of sub-filter conditions used for AND, OR, and NOT operators. Subconditions support scalar operators and do not nest Values or Filters.
	//
	// example:
	//
	// [{"Operator":"EQ","Field":"account","Value":"example_user"}]
	Filters []*AggregateAuditLogsRequestFilterFilters `json:"Filters,omitempty" xml:"Filters,omitempty" type:"Repeated"`
	// The operator. Valid values: EQ, NE, GT, GTE, LT, LTE, IN, NOT_IN, LIKE, PREFIX, IS_NULL, IS_NOT_NULL, BETWEEN, AND, OR, and NOT.
	//
	// example:
	//
	// EQ
	Operator *string `json:"Operator,omitempty" xml:"Operator,omitempty"`
	// The filter value used for single-value operators.
	//
	// example:
	//
	// example_user
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
	// The list of filter values used for IN, NOT_IN, and BETWEEN operators.
	//
	// example:
	//
	// ["example_user"]
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s AggregateAuditLogsRequestFilter) String() string {
	return dara.Prettify(s)
}

func (s AggregateAuditLogsRequestFilter) GoString() string {
	return s.String()
}

func (s *AggregateAuditLogsRequestFilter) GetField() *string {
	return s.Field
}

func (s *AggregateAuditLogsRequestFilter) GetFilters() []*AggregateAuditLogsRequestFilterFilters {
	return s.Filters
}

func (s *AggregateAuditLogsRequestFilter) GetOperator() *string {
	return s.Operator
}

func (s *AggregateAuditLogsRequestFilter) GetValue() *string {
	return s.Value
}

func (s *AggregateAuditLogsRequestFilter) GetValues() []*string {
	return s.Values
}

func (s *AggregateAuditLogsRequestFilter) SetField(v string) *AggregateAuditLogsRequestFilter {
	s.Field = &v
	return s
}

func (s *AggregateAuditLogsRequestFilter) SetFilters(v []*AggregateAuditLogsRequestFilterFilters) *AggregateAuditLogsRequestFilter {
	s.Filters = v
	return s
}

func (s *AggregateAuditLogsRequestFilter) SetOperator(v string) *AggregateAuditLogsRequestFilter {
	s.Operator = &v
	return s
}

func (s *AggregateAuditLogsRequestFilter) SetValue(v string) *AggregateAuditLogsRequestFilter {
	s.Value = &v
	return s
}

func (s *AggregateAuditLogsRequestFilter) SetValues(v []*string) *AggregateAuditLogsRequestFilter {
	s.Values = v
	return s
}

func (s *AggregateAuditLogsRequestFilter) Validate() error {
	if s.Filters != nil {
		for _, item := range s.Filters {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type AggregateAuditLogsRequestFilterFilters struct {
	// The field name allowed by the current schema. This field is not used for logical Filter operators.
	//
	// example:
	//
	// account
	Field *string `json:"Field,omitempty" xml:"Field,omitempty"`
	// The filter operator. Use the SupportedOperators of the field in the current schema. Logical conditions support only one level of scalar subconditions.
	//
	// example:
	//
	// EQ
	Operator *string `json:"Operator,omitempty" xml:"Operator,omitempty"`
	// The value used for single-value filtering, encoded as a string based on the field type. This is not used for IN, NOT_IN, or BETWEEN.
	//
	// example:
	//
	// example_user
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s AggregateAuditLogsRequestFilterFilters) String() string {
	return dara.Prettify(s)
}

func (s AggregateAuditLogsRequestFilterFilters) GoString() string {
	return s.String()
}

func (s *AggregateAuditLogsRequestFilterFilters) GetField() *string {
	return s.Field
}

func (s *AggregateAuditLogsRequestFilterFilters) GetOperator() *string {
	return s.Operator
}

func (s *AggregateAuditLogsRequestFilterFilters) GetValue() *string {
	return s.Value
}

func (s *AggregateAuditLogsRequestFilterFilters) SetField(v string) *AggregateAuditLogsRequestFilterFilters {
	s.Field = &v
	return s
}

func (s *AggregateAuditLogsRequestFilterFilters) SetOperator(v string) *AggregateAuditLogsRequestFilterFilters {
	s.Operator = &v
	return s
}

func (s *AggregateAuditLogsRequestFilterFilters) SetValue(v string) *AggregateAuditLogsRequestFilterFilters {
	s.Value = &v
	return s
}

func (s *AggregateAuditLogsRequestFilterFilters) Validate() error {
	return dara.Validate(s)
}

type AggregateAuditLogsRequestMeasures struct {
	// The alias for the result.
	//
	// example:
	//
	// execution_count
	Alias *string `json:"Alias,omitempty" xml:"Alias,omitempty"`
	// The field to aggregate.
	//
	// example:
	//
	// account
	Field *string `json:"Field,omitempty" xml:"Field,omitempty"`
	// The filter condition for the current measure. In the first phase, only COUNT is supported, which is used to calculate the total number of executions and the number of errors simultaneously within the same group.
	//
	// example:
	//
	// {"Operator":"EQ","Field":"account","Value":"example_user","Filters":[{"Operator":"EQ","Field":"account","Value":"example_user"}],"Values":["example_user"]}
	Filter *AggregateAuditLogsRequestMeasuresFilter `json:"Filter,omitempty" xml:"Filter,omitempty" type:"Struct"`
	// The aggregation functions, such as count, sum, avg, max, min, and percentile.
	//
	// example:
	//
	// COUNT
	Function *string `json:"Function,omitempty" xml:"Function,omitempty"`
	// The percentile value used for the percentile function. The value must be greater than 0 and less than 100. For example, 95 indicates P95.
	//
	// example:
	//
	// 95
	Percentile *float64 `json:"Percentile,omitempty" xml:"Percentile,omitempty"`
}

func (s AggregateAuditLogsRequestMeasures) String() string {
	return dara.Prettify(s)
}

func (s AggregateAuditLogsRequestMeasures) GoString() string {
	return s.String()
}

func (s *AggregateAuditLogsRequestMeasures) GetAlias() *string {
	return s.Alias
}

func (s *AggregateAuditLogsRequestMeasures) GetField() *string {
	return s.Field
}

func (s *AggregateAuditLogsRequestMeasures) GetFilter() *AggregateAuditLogsRequestMeasuresFilter {
	return s.Filter
}

func (s *AggregateAuditLogsRequestMeasures) GetFunction() *string {
	return s.Function
}

func (s *AggregateAuditLogsRequestMeasures) GetPercentile() *float64 {
	return s.Percentile
}

func (s *AggregateAuditLogsRequestMeasures) SetAlias(v string) *AggregateAuditLogsRequestMeasures {
	s.Alias = &v
	return s
}

func (s *AggregateAuditLogsRequestMeasures) SetField(v string) *AggregateAuditLogsRequestMeasures {
	s.Field = &v
	return s
}

func (s *AggregateAuditLogsRequestMeasures) SetFilter(v *AggregateAuditLogsRequestMeasuresFilter) *AggregateAuditLogsRequestMeasures {
	s.Filter = v
	return s
}

func (s *AggregateAuditLogsRequestMeasures) SetFunction(v string) *AggregateAuditLogsRequestMeasures {
	s.Function = &v
	return s
}

func (s *AggregateAuditLogsRequestMeasures) SetPercentile(v float64) *AggregateAuditLogsRequestMeasures {
	s.Percentile = &v
	return s
}

func (s *AggregateAuditLogsRequestMeasures) Validate() error {
	if s.Filter != nil {
		if err := s.Filter.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type AggregateAuditLogsRequestMeasuresFilter struct {
	// The name of the filter field. This field is not used for logical operators.
	//
	// example:
	//
	// account
	Field *string `json:"Field,omitempty" xml:"Field,omitempty"`
	// The list of sub-filter conditions used for AND, OR, and NOT operators. Subconditions support scalar operators and do not nest Values or Filters.
	//
	// example:
	//
	// [{"Operator":"EQ","Field":"account","Value":"example_user"}]
	Filters []*AggregateAuditLogsRequestMeasuresFilterFilters `json:"Filters,omitempty" xml:"Filters,omitempty" type:"Repeated"`
	// The operator. Valid values: EQ, NE, GT, GTE, LT, LTE, IN, NOT_IN, LIKE, PREFIX, IS_NULL, IS_NOT_NULL, BETWEEN, AND, OR, and NOT.
	//
	// example:
	//
	// EQ
	Operator *string `json:"Operator,omitempty" xml:"Operator,omitempty"`
	// The filter value used for single-value operators.
	//
	// example:
	//
	// example_user
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
	// The list of filter values used for IN, NOT_IN, and BETWEEN operators.
	//
	// example:
	//
	// ["example_user"]
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s AggregateAuditLogsRequestMeasuresFilter) String() string {
	return dara.Prettify(s)
}

func (s AggregateAuditLogsRequestMeasuresFilter) GoString() string {
	return s.String()
}

func (s *AggregateAuditLogsRequestMeasuresFilter) GetField() *string {
	return s.Field
}

func (s *AggregateAuditLogsRequestMeasuresFilter) GetFilters() []*AggregateAuditLogsRequestMeasuresFilterFilters {
	return s.Filters
}

func (s *AggregateAuditLogsRequestMeasuresFilter) GetOperator() *string {
	return s.Operator
}

func (s *AggregateAuditLogsRequestMeasuresFilter) GetValue() *string {
	return s.Value
}

func (s *AggregateAuditLogsRequestMeasuresFilter) GetValues() []*string {
	return s.Values
}

func (s *AggregateAuditLogsRequestMeasuresFilter) SetField(v string) *AggregateAuditLogsRequestMeasuresFilter {
	s.Field = &v
	return s
}

func (s *AggregateAuditLogsRequestMeasuresFilter) SetFilters(v []*AggregateAuditLogsRequestMeasuresFilterFilters) *AggregateAuditLogsRequestMeasuresFilter {
	s.Filters = v
	return s
}

func (s *AggregateAuditLogsRequestMeasuresFilter) SetOperator(v string) *AggregateAuditLogsRequestMeasuresFilter {
	s.Operator = &v
	return s
}

func (s *AggregateAuditLogsRequestMeasuresFilter) SetValue(v string) *AggregateAuditLogsRequestMeasuresFilter {
	s.Value = &v
	return s
}

func (s *AggregateAuditLogsRequestMeasuresFilter) SetValues(v []*string) *AggregateAuditLogsRequestMeasuresFilter {
	s.Values = v
	return s
}

func (s *AggregateAuditLogsRequestMeasuresFilter) Validate() error {
	if s.Filters != nil {
		for _, item := range s.Filters {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type AggregateAuditLogsRequestMeasuresFilterFilters struct {
	// The field name allowed by the current schema. This field is not used for logical Filter operators.
	//
	// example:
	//
	// account
	Field *string `json:"Field,omitempty" xml:"Field,omitempty"`
	// The filter operator. Use the SupportedOperators of the field in the current schema. Logical conditions support only one level of scalar subconditions.
	//
	// example:
	//
	// EQ
	Operator *string `json:"Operator,omitempty" xml:"Operator,omitempty"`
	// The value used for single-value filtering, encoded as a string based on the field type. This is not used for IN, NOT_IN, or BETWEEN.
	//
	// example:
	//
	// example_user
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s AggregateAuditLogsRequestMeasuresFilterFilters) String() string {
	return dara.Prettify(s)
}

func (s AggregateAuditLogsRequestMeasuresFilterFilters) GoString() string {
	return s.String()
}

func (s *AggregateAuditLogsRequestMeasuresFilterFilters) GetField() *string {
	return s.Field
}

func (s *AggregateAuditLogsRequestMeasuresFilterFilters) GetOperator() *string {
	return s.Operator
}

func (s *AggregateAuditLogsRequestMeasuresFilterFilters) GetValue() *string {
	return s.Value
}

func (s *AggregateAuditLogsRequestMeasuresFilterFilters) SetField(v string) *AggregateAuditLogsRequestMeasuresFilterFilters {
	s.Field = &v
	return s
}

func (s *AggregateAuditLogsRequestMeasuresFilterFilters) SetOperator(v string) *AggregateAuditLogsRequestMeasuresFilterFilters {
	s.Operator = &v
	return s
}

func (s *AggregateAuditLogsRequestMeasuresFilterFilters) SetValue(v string) *AggregateAuditLogsRequestMeasuresFilterFilters {
	s.Value = &v
	return s
}

func (s *AggregateAuditLogsRequestMeasuresFilterFilters) Validate() error {
	return dara.Validate(s)
}

type AggregateAuditLogsRequestOrderBy struct {
	// The sort direction. Valid values: asc and desc.
	//
	// example:
	//
	// DESC
	Direction *string `json:"Direction,omitempty" xml:"Direction,omitempty"`
	// The field to sort by.
	//
	// example:
	//
	// account
	Field *string `json:"Field,omitempty" xml:"Field,omitempty"`
}

func (s AggregateAuditLogsRequestOrderBy) String() string {
	return dara.Prettify(s)
}

func (s AggregateAuditLogsRequestOrderBy) GoString() string {
	return s.String()
}

func (s *AggregateAuditLogsRequestOrderBy) GetDirection() *string {
	return s.Direction
}

func (s *AggregateAuditLogsRequestOrderBy) GetField() *string {
	return s.Field
}

func (s *AggregateAuditLogsRequestOrderBy) SetDirection(v string) *AggregateAuditLogsRequestOrderBy {
	s.Direction = &v
	return s
}

func (s *AggregateAuditLogsRequestOrderBy) SetField(v string) *AggregateAuditLogsRequestOrderBy {
	s.Field = &v
	return s
}

func (s *AggregateAuditLogsRequestOrderBy) Validate() error {
	return dara.Validate(s)
}

type AggregateAuditLogsRequestTimeBucket struct {
	// The alias for the time bucket result. Default value: time_bucket.
	//
	// example:
	//
	// execution_count
	Alias *string `json:"Alias,omitempty" xml:"Alias,omitempty"`
	// The time bucket field. Default value: event_time.
	//
	// example:
	//
	// account
	Field *string `json:"Field,omitempty" xml:"Field,omitempty"`
	// The time bucket interval. Valid values: 1m, 5m, 15m, 1h, 6h, and 1d.
	//
	// example:
	//
	// 1h
	Interval *string `json:"Interval,omitempty" xml:"Interval,omitempty"`
}

func (s AggregateAuditLogsRequestTimeBucket) String() string {
	return dara.Prettify(s)
}

func (s AggregateAuditLogsRequestTimeBucket) GoString() string {
	return s.String()
}

func (s *AggregateAuditLogsRequestTimeBucket) GetAlias() *string {
	return s.Alias
}

func (s *AggregateAuditLogsRequestTimeBucket) GetField() *string {
	return s.Field
}

func (s *AggregateAuditLogsRequestTimeBucket) GetInterval() *string {
	return s.Interval
}

func (s *AggregateAuditLogsRequestTimeBucket) SetAlias(v string) *AggregateAuditLogsRequestTimeBucket {
	s.Alias = &v
	return s
}

func (s *AggregateAuditLogsRequestTimeBucket) SetField(v string) *AggregateAuditLogsRequestTimeBucket {
	s.Field = &v
	return s
}

func (s *AggregateAuditLogsRequestTimeBucket) SetInterval(v string) *AggregateAuditLogsRequestTimeBucket {
	s.Interval = &v
	return s
}

func (s *AggregateAuditLogsRequestTimeBucket) Validate() error {
	return dara.Validate(s)
}
