// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryAuditLogsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceId(v string) *QueryAuditLogsRequest
	GetDBInstanceId() *string
	SetDryRun(v bool) *QueryAuditLogsRequest
	GetDryRun() *bool
	SetEndTime(v string) *QueryAuditLogsRequest
	GetEndTime() *string
	SetFields(v []*string) *QueryAuditLogsRequest
	GetFields() []*string
	SetFilter(v *QueryAuditLogsRequestFilter) *QueryAuditLogsRequest
	GetFilter() *QueryAuditLogsRequestFilter
	SetMaxResults(v int32) *QueryAuditLogsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *QueryAuditLogsRequest
	GetNextToken() *string
	SetNodeId(v string) *QueryAuditLogsRequest
	GetNodeId() *string
	SetOrderBy(v []*QueryAuditLogsRequestOrderBy) *QueryAuditLogsRequest
	GetOrderBy() []*QueryAuditLogsRequestOrderBy
	SetRegionId(v string) *QueryAuditLogsRequest
	GetRegionId() *string
	SetStartTime(v string) *QueryAuditLogsRequest
	GetStartTime() *string
}

type QueryAuditLogsRequest struct {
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
	Fields []*string `json:"Fields,omitempty" xml:"Fields,omitempty" type:"Repeated"`
	// The filter conditions. Single conditions support all operators. AND, OR, and NOT support one-level scalar sub-conditions. For complex expressions, split them into multiple structured QueryAuditLogs or AggregateAuditLogs requests.
	//
	// example:
	//
	// {"Operator":"EQ","Field":"account","Value":"example_user","Filters":[{"Operator":"EQ","Field":"account","Value":"example_user"}],"Values":["example_user"]}
	Filter *QueryAuditLogsRequestFilter `json:"Filter,omitempty" xml:"Filter,omitempty" type:"Struct"`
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
	OrderBy []*QueryAuditLogsRequestOrderBy `json:"OrderBy,omitempty" xml:"OrderBy,omitempty" type:"Repeated"`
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

func (s QueryAuditLogsRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryAuditLogsRequest) GoString() string {
	return s.String()
}

func (s *QueryAuditLogsRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *QueryAuditLogsRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *QueryAuditLogsRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *QueryAuditLogsRequest) GetFields() []*string {
	return s.Fields
}

func (s *QueryAuditLogsRequest) GetFilter() *QueryAuditLogsRequestFilter {
	return s.Filter
}

func (s *QueryAuditLogsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *QueryAuditLogsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *QueryAuditLogsRequest) GetNodeId() *string {
	return s.NodeId
}

func (s *QueryAuditLogsRequest) GetOrderBy() []*QueryAuditLogsRequestOrderBy {
	return s.OrderBy
}

func (s *QueryAuditLogsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *QueryAuditLogsRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *QueryAuditLogsRequest) SetDBInstanceId(v string) *QueryAuditLogsRequest {
	s.DBInstanceId = &v
	return s
}

func (s *QueryAuditLogsRequest) SetDryRun(v bool) *QueryAuditLogsRequest {
	s.DryRun = &v
	return s
}

func (s *QueryAuditLogsRequest) SetEndTime(v string) *QueryAuditLogsRequest {
	s.EndTime = &v
	return s
}

func (s *QueryAuditLogsRequest) SetFields(v []*string) *QueryAuditLogsRequest {
	s.Fields = v
	return s
}

func (s *QueryAuditLogsRequest) SetFilter(v *QueryAuditLogsRequestFilter) *QueryAuditLogsRequest {
	s.Filter = v
	return s
}

func (s *QueryAuditLogsRequest) SetMaxResults(v int32) *QueryAuditLogsRequest {
	s.MaxResults = &v
	return s
}

func (s *QueryAuditLogsRequest) SetNextToken(v string) *QueryAuditLogsRequest {
	s.NextToken = &v
	return s
}

func (s *QueryAuditLogsRequest) SetNodeId(v string) *QueryAuditLogsRequest {
	s.NodeId = &v
	return s
}

func (s *QueryAuditLogsRequest) SetOrderBy(v []*QueryAuditLogsRequestOrderBy) *QueryAuditLogsRequest {
	s.OrderBy = v
	return s
}

func (s *QueryAuditLogsRequest) SetRegionId(v string) *QueryAuditLogsRequest {
	s.RegionId = &v
	return s
}

func (s *QueryAuditLogsRequest) SetStartTime(v string) *QueryAuditLogsRequest {
	s.StartTime = &v
	return s
}

func (s *QueryAuditLogsRequest) Validate() error {
	if s.Filter != nil {
		if err := s.Filter.Validate(); err != nil {
			return err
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
	return nil
}

type QueryAuditLogsRequestFilter struct {
	// The name of the filter field. This field is not used for logical operators.
	//
	// example:
	//
	// account
	Field *string `json:"Field,omitempty" xml:"Field,omitempty"`
	// The list of sub-filter conditions used for AND, OR, and NOT operators. Sub-conditions support scalar operators and do not nest Values or Filters.
	//
	// example:
	//
	// [{"Operator":"EQ","Field":"account","Value":"example_user"}]
	Filters []*QueryAuditLogsRequestFilterFilters `json:"Filters,omitempty" xml:"Filters,omitempty" type:"Repeated"`
	// The operator. Supported values include EQ, NE, GT, GTE, LT, LTE, IN, NOT_IN, LIKE, PREFIX, IS_NULL, IS_NOT_NULL, BETWEEN, AND, OR, and NOT.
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

func (s QueryAuditLogsRequestFilter) String() string {
	return dara.Prettify(s)
}

func (s QueryAuditLogsRequestFilter) GoString() string {
	return s.String()
}

func (s *QueryAuditLogsRequestFilter) GetField() *string {
	return s.Field
}

func (s *QueryAuditLogsRequestFilter) GetFilters() []*QueryAuditLogsRequestFilterFilters {
	return s.Filters
}

func (s *QueryAuditLogsRequestFilter) GetOperator() *string {
	return s.Operator
}

func (s *QueryAuditLogsRequestFilter) GetValue() *string {
	return s.Value
}

func (s *QueryAuditLogsRequestFilter) GetValues() []*string {
	return s.Values
}

func (s *QueryAuditLogsRequestFilter) SetField(v string) *QueryAuditLogsRequestFilter {
	s.Field = &v
	return s
}

func (s *QueryAuditLogsRequestFilter) SetFilters(v []*QueryAuditLogsRequestFilterFilters) *QueryAuditLogsRequestFilter {
	s.Filters = v
	return s
}

func (s *QueryAuditLogsRequestFilter) SetOperator(v string) *QueryAuditLogsRequestFilter {
	s.Operator = &v
	return s
}

func (s *QueryAuditLogsRequestFilter) SetValue(v string) *QueryAuditLogsRequestFilter {
	s.Value = &v
	return s
}

func (s *QueryAuditLogsRequestFilter) SetValues(v []*string) *QueryAuditLogsRequestFilter {
	s.Values = v
	return s
}

func (s *QueryAuditLogsRequestFilter) Validate() error {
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

type QueryAuditLogsRequestFilterFilters struct {
	// The field name allowed by the current schema. This field is not used for logical filter operators.
	//
	// example:
	//
	// account
	Field *string `json:"Field,omitempty" xml:"Field,omitempty"`
	// The filter operator. Use the SupportedOperators of the field in the current schema. Logical conditions only support one-level scalar sub-conditions.
	//
	// example:
	//
	// EQ
	Operator *string `json:"Operator,omitempty" xml:"Operator,omitempty"`
	// The value used for single-value filtering, encoded as a string according to the field type. This is not used for IN, NOT_IN, or BETWEEN.
	//
	// example:
	//
	// example_user
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s QueryAuditLogsRequestFilterFilters) String() string {
	return dara.Prettify(s)
}

func (s QueryAuditLogsRequestFilterFilters) GoString() string {
	return s.String()
}

func (s *QueryAuditLogsRequestFilterFilters) GetField() *string {
	return s.Field
}

func (s *QueryAuditLogsRequestFilterFilters) GetOperator() *string {
	return s.Operator
}

func (s *QueryAuditLogsRequestFilterFilters) GetValue() *string {
	return s.Value
}

func (s *QueryAuditLogsRequestFilterFilters) SetField(v string) *QueryAuditLogsRequestFilterFilters {
	s.Field = &v
	return s
}

func (s *QueryAuditLogsRequestFilterFilters) SetOperator(v string) *QueryAuditLogsRequestFilterFilters {
	s.Operator = &v
	return s
}

func (s *QueryAuditLogsRequestFilterFilters) SetValue(v string) *QueryAuditLogsRequestFilterFilters {
	s.Value = &v
	return s
}

func (s *QueryAuditLogsRequestFilterFilters) Validate() error {
	return dara.Validate(s)
}

type QueryAuditLogsRequestOrderBy struct {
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

func (s QueryAuditLogsRequestOrderBy) String() string {
	return dara.Prettify(s)
}

func (s QueryAuditLogsRequestOrderBy) GoString() string {
	return s.String()
}

func (s *QueryAuditLogsRequestOrderBy) GetDirection() *string {
	return s.Direction
}

func (s *QueryAuditLogsRequestOrderBy) GetField() *string {
	return s.Field
}

func (s *QueryAuditLogsRequestOrderBy) SetDirection(v string) *QueryAuditLogsRequestOrderBy {
	s.Direction = &v
	return s
}

func (s *QueryAuditLogsRequestOrderBy) SetField(v string) *QueryAuditLogsRequestOrderBy {
	s.Field = &v
	return s
}

func (s *QueryAuditLogsRequestOrderBy) Validate() error {
	return dara.Validate(s)
}
