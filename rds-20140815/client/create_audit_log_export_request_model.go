// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAuditLogExportRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateAuditLogExportRequest
	GetClientToken() *string
	SetDBInstanceId(v string) *CreateAuditLogExportRequest
	GetDBInstanceId() *string
	SetEndTime(v string) *CreateAuditLogExportRequest
	GetEndTime() *string
	SetExportFormat(v string) *CreateAuditLogExportRequest
	GetExportFormat() *string
	SetFields(v []*string) *CreateAuditLogExportRequest
	GetFields() []*string
	SetFilter(v *CreateAuditLogExportRequestFilter) *CreateAuditLogExportRequest
	GetFilter() *CreateAuditLogExportRequestFilter
	SetOrderBy(v []*CreateAuditLogExportRequestOrderBy) *CreateAuditLogExportRequest
	GetOrderBy() []*CreateAuditLogExportRequestOrderBy
	SetRegionId(v string) *CreateAuditLogExportRequest
	GetRegionId() *string
	SetStartTime(v string) *CreateAuditLogExportRequest
	GetStartTime() *string
}

type CreateAuditLogExportRequest struct {
	// The idempotency token. The same token for the same instance returns the same export task.
	//
	// This parameter is required.
	//
	// example:
	//
	// example-export-request-1
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// rm-example
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// The end time of the export task. The time must be in RFC 3339 format.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The export format. Valid values: CSV, JSONL, and PARQUET. Default value: CSV.
	//
	// example:
	//
	// CSV
	ExportFormat *string `json:"ExportFormat,omitempty" xml:"ExportFormat,omitempty"`
	// The list of fields to export.
	//
	// example:
	//
	// ["account","db_name","sql_command_type"]
	Fields []*string `json:"Fields,omitempty" xml:"Fields,omitempty" type:"Repeated"`
	// The filter conditions. The conditions must be consistent with those in QueryAuditLogs.
	//
	// example:
	//
	// {"Operator":"EQ","Field":"account","Value":"example_user","Values":["example_user"],"Filters":[{"Operator":"EQ","Field":"account","Value":"example_user"}]}
	Filter *CreateAuditLogExportRequestFilter `json:"Filter,omitempty" xml:"Filter,omitempty" type:"Struct"`
	// The list of sorting rules.
	//
	// example:
	//
	// [{"Field":"account","Direction":"DESC"}]
	OrderBy []*CreateAuditLogExportRequestOrderBy `json:"OrderBy,omitempty" xml:"OrderBy,omitempty" type:"Repeated"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The start time of the export task. The time must be in RFC 3339 format.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s CreateAuditLogExportRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAuditLogExportRequest) GoString() string {
	return s.String()
}

func (s *CreateAuditLogExportRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateAuditLogExportRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *CreateAuditLogExportRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *CreateAuditLogExportRequest) GetExportFormat() *string {
	return s.ExportFormat
}

func (s *CreateAuditLogExportRequest) GetFields() []*string {
	return s.Fields
}

func (s *CreateAuditLogExportRequest) GetFilter() *CreateAuditLogExportRequestFilter {
	return s.Filter
}

func (s *CreateAuditLogExportRequest) GetOrderBy() []*CreateAuditLogExportRequestOrderBy {
	return s.OrderBy
}

func (s *CreateAuditLogExportRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateAuditLogExportRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *CreateAuditLogExportRequest) SetClientToken(v string) *CreateAuditLogExportRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateAuditLogExportRequest) SetDBInstanceId(v string) *CreateAuditLogExportRequest {
	s.DBInstanceId = &v
	return s
}

func (s *CreateAuditLogExportRequest) SetEndTime(v string) *CreateAuditLogExportRequest {
	s.EndTime = &v
	return s
}

func (s *CreateAuditLogExportRequest) SetExportFormat(v string) *CreateAuditLogExportRequest {
	s.ExportFormat = &v
	return s
}

func (s *CreateAuditLogExportRequest) SetFields(v []*string) *CreateAuditLogExportRequest {
	s.Fields = v
	return s
}

func (s *CreateAuditLogExportRequest) SetFilter(v *CreateAuditLogExportRequestFilter) *CreateAuditLogExportRequest {
	s.Filter = v
	return s
}

func (s *CreateAuditLogExportRequest) SetOrderBy(v []*CreateAuditLogExportRequestOrderBy) *CreateAuditLogExportRequest {
	s.OrderBy = v
	return s
}

func (s *CreateAuditLogExportRequest) SetRegionId(v string) *CreateAuditLogExportRequest {
	s.RegionId = &v
	return s
}

func (s *CreateAuditLogExportRequest) SetStartTime(v string) *CreateAuditLogExportRequest {
	s.StartTime = &v
	return s
}

func (s *CreateAuditLogExportRequest) Validate() error {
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

type CreateAuditLogExportRequestFilter struct {
	// The field name allowed by the current schema. This field is not used for logical filter operators.
	//
	// example:
	//
	// account
	Field *string `json:"Field,omitempty" xml:"Field,omitempty"`
	// The one-level scalar subconditions for AND, OR, and NOT.
	//
	// example:
	//
	// [{"Operator":"EQ","Field":"account","Value":"example_user"}]
	Filters []*CreateAuditLogExportRequestFilterFilters `json:"Filters,omitempty" xml:"Filters,omitempty" type:"Repeated"`
	// The filter operator. Use the SupportedOperators for the field in the current schema. Logical conditions support only one level of scalar subconditions.
	//
	// example:
	//
	// EQ
	Operator *string `json:"Operator,omitempty" xml:"Operator,omitempty"`
	// The value used for single-value filtering, encoded as a string based on the field type. This parameter is not used for IN, NOT_IN, or BETWEEN.
	//
	// example:
	//
	// example_user
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
	// The list of values for IN, NOT_IN, or BETWEEN. For BETWEEN, two boundary values are used.
	//
	// example:
	//
	// ["example_user"]
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s CreateAuditLogExportRequestFilter) String() string {
	return dara.Prettify(s)
}

func (s CreateAuditLogExportRequestFilter) GoString() string {
	return s.String()
}

func (s *CreateAuditLogExportRequestFilter) GetField() *string {
	return s.Field
}

func (s *CreateAuditLogExportRequestFilter) GetFilters() []*CreateAuditLogExportRequestFilterFilters {
	return s.Filters
}

func (s *CreateAuditLogExportRequestFilter) GetOperator() *string {
	return s.Operator
}

func (s *CreateAuditLogExportRequestFilter) GetValue() *string {
	return s.Value
}

func (s *CreateAuditLogExportRequestFilter) GetValues() []*string {
	return s.Values
}

func (s *CreateAuditLogExportRequestFilter) SetField(v string) *CreateAuditLogExportRequestFilter {
	s.Field = &v
	return s
}

func (s *CreateAuditLogExportRequestFilter) SetFilters(v []*CreateAuditLogExportRequestFilterFilters) *CreateAuditLogExportRequestFilter {
	s.Filters = v
	return s
}

func (s *CreateAuditLogExportRequestFilter) SetOperator(v string) *CreateAuditLogExportRequestFilter {
	s.Operator = &v
	return s
}

func (s *CreateAuditLogExportRequestFilter) SetValue(v string) *CreateAuditLogExportRequestFilter {
	s.Value = &v
	return s
}

func (s *CreateAuditLogExportRequestFilter) SetValues(v []*string) *CreateAuditLogExportRequestFilter {
	s.Values = v
	return s
}

func (s *CreateAuditLogExportRequestFilter) Validate() error {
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

type CreateAuditLogExportRequestFilterFilters struct {
	// The field name allowed by the current schema. This field is not used for logical filter operators.
	//
	// example:
	//
	// account
	Field *string `json:"Field,omitempty" xml:"Field,omitempty"`
	// The filter operator. Use the SupportedOperators for the field in the current schema. Logical conditions support only one level of scalar subconditions.
	//
	// example:
	//
	// EQ
	Operator *string `json:"Operator,omitempty" xml:"Operator,omitempty"`
	// The value used for single-value filtering, encoded as a string based on the field type. This parameter is not used for IN, NOT_IN, or BETWEEN.
	//
	// example:
	//
	// example_user
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateAuditLogExportRequestFilterFilters) String() string {
	return dara.Prettify(s)
}

func (s CreateAuditLogExportRequestFilterFilters) GoString() string {
	return s.String()
}

func (s *CreateAuditLogExportRequestFilterFilters) GetField() *string {
	return s.Field
}

func (s *CreateAuditLogExportRequestFilterFilters) GetOperator() *string {
	return s.Operator
}

func (s *CreateAuditLogExportRequestFilterFilters) GetValue() *string {
	return s.Value
}

func (s *CreateAuditLogExportRequestFilterFilters) SetField(v string) *CreateAuditLogExportRequestFilterFilters {
	s.Field = &v
	return s
}

func (s *CreateAuditLogExportRequestFilterFilters) SetOperator(v string) *CreateAuditLogExportRequestFilterFilters {
	s.Operator = &v
	return s
}

func (s *CreateAuditLogExportRequestFilterFilters) SetValue(v string) *CreateAuditLogExportRequestFilterFilters {
	s.Value = &v
	return s
}

func (s *CreateAuditLogExportRequestFilterFilters) Validate() error {
	return dara.Validate(s)
}

type CreateAuditLogExportRequestOrderBy struct {
	// The sort direction. Valid values: ASC and DESC. The value must be consistent with the sort fields allowed by the current operation.
	//
	// example:
	//
	// DESC
	Direction *string `json:"Direction,omitempty" xml:"Direction,omitempty"`
	// The field name allowed by the current schema. This field is not used for logical filter operators.
	//
	// example:
	//
	// account
	Field *string `json:"Field,omitempty" xml:"Field,omitempty"`
}

func (s CreateAuditLogExportRequestOrderBy) String() string {
	return dara.Prettify(s)
}

func (s CreateAuditLogExportRequestOrderBy) GoString() string {
	return s.String()
}

func (s *CreateAuditLogExportRequestOrderBy) GetDirection() *string {
	return s.Direction
}

func (s *CreateAuditLogExportRequestOrderBy) GetField() *string {
	return s.Field
}

func (s *CreateAuditLogExportRequestOrderBy) SetDirection(v string) *CreateAuditLogExportRequestOrderBy {
	s.Direction = &v
	return s
}

func (s *CreateAuditLogExportRequestOrderBy) SetField(v string) *CreateAuditLogExportRequestOrderBy {
	s.Field = &v
	return s
}

func (s *CreateAuditLogExportRequestOrderBy) Validate() error {
	return dara.Validate(s)
}
