// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAuditLogSchemaResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCapabilityVersion(v string) *DescribeAuditLogSchemaResponseBody
	GetCapabilityVersion() *string
	SetColumns(v []*DescribeAuditLogSchemaResponseBodyColumns) *DescribeAuditLogSchemaResponseBody
	GetColumns() []*DescribeAuditLogSchemaResponseBodyColumns
	SetLogicalTable(v string) *DescribeAuditLogSchemaResponseBody
	GetLogicalTable() *string
	SetMaxAggregateMeasures(v int32) *DescribeAuditLogSchemaResponseBody
	GetMaxAggregateMeasures() *int32
	SetMaxAggregateRows(v int32) *DescribeAuditLogSchemaResponseBody
	GetMaxAggregateRows() *int32
	SetMaxFilterDepth(v int32) *DescribeAuditLogSchemaResponseBody
	GetMaxFilterDepth() *int32
	SetMaxFilterNodes(v int32) *DescribeAuditLogSchemaResponseBody
	GetMaxFilterNodes() *int32
	SetMaxInValues(v int32) *DescribeAuditLogSchemaResponseBody
	GetMaxInValues() *int32
	SetMaxPageSize(v int32) *DescribeAuditLogSchemaResponseBody
	GetMaxPageSize() *int32
	SetMaxQueryRangeDays(v int32) *DescribeAuditLogSchemaResponseBody
	GetMaxQueryRangeDays() *int32
	SetMaxQueryRangeSeconds(v int64) *DescribeAuditLogSchemaResponseBody
	GetMaxQueryRangeSeconds() *int64
	SetNodeQuerySemantics(v string) *DescribeAuditLogSchemaResponseBody
	GetNodeQuerySemantics() *string
	SetRequestId(v string) *DescribeAuditLogSchemaResponseBody
	GetRequestId() *string
	SetSchemaVersion(v string) *DescribeAuditLogSchemaResponseBody
	GetSchemaVersion() *string
	SetSupportedAggregateFunctions(v []*string) *DescribeAuditLogSchemaResponseBody
	GetSupportedAggregateFunctions() []*string
	SetSupportedFilteredAggregateFunctions(v []*string) *DescribeAuditLogSchemaResponseBody
	GetSupportedFilteredAggregateFunctions() []*string
	SetSupportedTimeBuckets(v []*string) *DescribeAuditLogSchemaResponseBody
	GetSupportedTimeBuckets() []*string
	SetSupportsDryRun(v bool) *DescribeAuditLogSchemaResponseBody
	GetSupportsDryRun() *bool
	SetSupportsNodeId(v bool) *DescribeAuditLogSchemaResponseBody
	GetSupportsNodeId() *bool
}

type DescribeAuditLogSchemaResponseBody struct {
	// The summary of the service field policy and the current data lake capability version. Re-obtain this value after it changes.
	//
	// example:
	//
	// example
	CapabilityVersion *string `json:"CapabilityVersion,omitempty" xml:"CapabilityVersion,omitempty"`
	// The list of audit fields.
	//
	// example:
	//
	// [{"Name":"account","Type":"string"}]
	Columns []*DescribeAuditLogSchemaResponseBodyColumns `json:"Columns,omitempty" xml:"Columns,omitempty" type:"Repeated"`
	// The logical table name for SQL analysis details.
	//
	// example:
	//
	// example
	LogicalTable *string `json:"LogicalTable,omitempty" xml:"LogicalTable,omitempty"`
	// The maximum number of aggregate measures.
	//
	// example:
	//
	// 1
	MaxAggregateMeasures *int32 `json:"MaxAggregateMeasures,omitempty" xml:"MaxAggregateMeasures,omitempty"`
	// The maximum number of aggregate result rows.
	//
	// example:
	//
	// 1
	MaxAggregateRows *int32 `json:"MaxAggregateRows,omitempty" xml:"MaxAggregateRows,omitempty"`
	// The maximum depth of the filter tree.
	//
	// example:
	//
	// 1
	MaxFilterDepth *int32 `json:"MaxFilterDepth,omitempty" xml:"MaxFilterDepth,omitempty"`
	// The maximum number of nodes in the filter tree.
	//
	// example:
	//
	// 1
	MaxFilterNodes *int32 `json:"MaxFilterNodes,omitempty" xml:"MaxFilterNodes,omitempty"`
	// The maximum total number of filter values in the IN list for the entire request.
	//
	// example:
	//
	// 1
	MaxInValues *int32 `json:"MaxInValues,omitempty" xml:"MaxInValues,omitempty"`
	// The maximum page size.
	//
	// example:
	//
	// 1
	MaxPageSize *int32 `json:"MaxPageSize,omitempty" xml:"MaxPageSize,omitempty"`
	// The maximum query time span in days.
	//
	// example:
	//
	// 1
	MaxQueryRangeDays *int32 `json:"MaxQueryRangeDays,omitempty" xml:"MaxQueryRangeDays,omitempty"`
	// The maximum query time span in seconds.
	//
	// example:
	//
	// 1
	MaxQueryRangeSeconds *int64 `json:"MaxQueryRangeSeconds,omitempty" xml:"MaxQueryRangeSeconds,omitempty"`
	// The node attribution time and historical unknown semantics.
	//
	// example:
	//
	// example
	NodeQuerySemantics *string `json:"NodeQuerySemantics,omitempty" xml:"NodeQuerySemantics,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 00000000-0000-0000-0000-000000000000
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The schema version.
	//
	// example:
	//
	// schema-version-from-response
	SchemaVersion *string `json:"SchemaVersion,omitempty" xml:"SchemaVersion,omitempty"`
	// The list of supported aggregate functions.
	//
	// example:
	//
	// ["example"]
	SupportedAggregateFunctions []*string `json:"SupportedAggregateFunctions,omitempty" xml:"SupportedAggregateFunctions,omitempty" type:"Repeated"`
	// The aggregate functions that allow an attached filter.
	//
	// example:
	//
	// ["example"]
	SupportedFilteredAggregateFunctions []*string `json:"SupportedFilteredAggregateFunctions,omitempty" xml:"SupportedFilteredAggregateFunctions,omitempty" type:"Repeated"`
	// The list of supported time bucket granularities.
	//
	// example:
	//
	// ["example"]
	SupportedTimeBuckets []*string `json:"SupportedTimeBuckets,omitempty" xml:"SupportedTimeBuckets,omitempty" type:"Repeated"`
	// Indicates whether dry-run query estimation is supported.
	//
	// example:
	//
	// false
	SupportsDryRun *bool `json:"SupportsDryRun,omitempty" xml:"SupportsDryRun,omitempty"`
	// Indicates whether the source fields required for MySQL cluster NodeId queries are available. This applies only to QueryAuditLogs and AggregateAuditLogs.
	//
	// example:
	//
	// false
	SupportsNodeId *bool `json:"SupportsNodeId,omitempty" xml:"SupportsNodeId,omitempty"`
}

func (s DescribeAuditLogSchemaResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeAuditLogSchemaResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeAuditLogSchemaResponseBody) GetCapabilityVersion() *string {
	return s.CapabilityVersion
}

func (s *DescribeAuditLogSchemaResponseBody) GetColumns() []*DescribeAuditLogSchemaResponseBodyColumns {
	return s.Columns
}

func (s *DescribeAuditLogSchemaResponseBody) GetLogicalTable() *string {
	return s.LogicalTable
}

func (s *DescribeAuditLogSchemaResponseBody) GetMaxAggregateMeasures() *int32 {
	return s.MaxAggregateMeasures
}

func (s *DescribeAuditLogSchemaResponseBody) GetMaxAggregateRows() *int32 {
	return s.MaxAggregateRows
}

func (s *DescribeAuditLogSchemaResponseBody) GetMaxFilterDepth() *int32 {
	return s.MaxFilterDepth
}

func (s *DescribeAuditLogSchemaResponseBody) GetMaxFilterNodes() *int32 {
	return s.MaxFilterNodes
}

func (s *DescribeAuditLogSchemaResponseBody) GetMaxInValues() *int32 {
	return s.MaxInValues
}

func (s *DescribeAuditLogSchemaResponseBody) GetMaxPageSize() *int32 {
	return s.MaxPageSize
}

func (s *DescribeAuditLogSchemaResponseBody) GetMaxQueryRangeDays() *int32 {
	return s.MaxQueryRangeDays
}

func (s *DescribeAuditLogSchemaResponseBody) GetMaxQueryRangeSeconds() *int64 {
	return s.MaxQueryRangeSeconds
}

func (s *DescribeAuditLogSchemaResponseBody) GetNodeQuerySemantics() *string {
	return s.NodeQuerySemantics
}

func (s *DescribeAuditLogSchemaResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeAuditLogSchemaResponseBody) GetSchemaVersion() *string {
	return s.SchemaVersion
}

func (s *DescribeAuditLogSchemaResponseBody) GetSupportedAggregateFunctions() []*string {
	return s.SupportedAggregateFunctions
}

func (s *DescribeAuditLogSchemaResponseBody) GetSupportedFilteredAggregateFunctions() []*string {
	return s.SupportedFilteredAggregateFunctions
}

func (s *DescribeAuditLogSchemaResponseBody) GetSupportedTimeBuckets() []*string {
	return s.SupportedTimeBuckets
}

func (s *DescribeAuditLogSchemaResponseBody) GetSupportsDryRun() *bool {
	return s.SupportsDryRun
}

func (s *DescribeAuditLogSchemaResponseBody) GetSupportsNodeId() *bool {
	return s.SupportsNodeId
}

func (s *DescribeAuditLogSchemaResponseBody) SetCapabilityVersion(v string) *DescribeAuditLogSchemaResponseBody {
	s.CapabilityVersion = &v
	return s
}

func (s *DescribeAuditLogSchemaResponseBody) SetColumns(v []*DescribeAuditLogSchemaResponseBodyColumns) *DescribeAuditLogSchemaResponseBody {
	s.Columns = v
	return s
}

func (s *DescribeAuditLogSchemaResponseBody) SetLogicalTable(v string) *DescribeAuditLogSchemaResponseBody {
	s.LogicalTable = &v
	return s
}

func (s *DescribeAuditLogSchemaResponseBody) SetMaxAggregateMeasures(v int32) *DescribeAuditLogSchemaResponseBody {
	s.MaxAggregateMeasures = &v
	return s
}

func (s *DescribeAuditLogSchemaResponseBody) SetMaxAggregateRows(v int32) *DescribeAuditLogSchemaResponseBody {
	s.MaxAggregateRows = &v
	return s
}

func (s *DescribeAuditLogSchemaResponseBody) SetMaxFilterDepth(v int32) *DescribeAuditLogSchemaResponseBody {
	s.MaxFilterDepth = &v
	return s
}

func (s *DescribeAuditLogSchemaResponseBody) SetMaxFilterNodes(v int32) *DescribeAuditLogSchemaResponseBody {
	s.MaxFilterNodes = &v
	return s
}

func (s *DescribeAuditLogSchemaResponseBody) SetMaxInValues(v int32) *DescribeAuditLogSchemaResponseBody {
	s.MaxInValues = &v
	return s
}

func (s *DescribeAuditLogSchemaResponseBody) SetMaxPageSize(v int32) *DescribeAuditLogSchemaResponseBody {
	s.MaxPageSize = &v
	return s
}

func (s *DescribeAuditLogSchemaResponseBody) SetMaxQueryRangeDays(v int32) *DescribeAuditLogSchemaResponseBody {
	s.MaxQueryRangeDays = &v
	return s
}

func (s *DescribeAuditLogSchemaResponseBody) SetMaxQueryRangeSeconds(v int64) *DescribeAuditLogSchemaResponseBody {
	s.MaxQueryRangeSeconds = &v
	return s
}

func (s *DescribeAuditLogSchemaResponseBody) SetNodeQuerySemantics(v string) *DescribeAuditLogSchemaResponseBody {
	s.NodeQuerySemantics = &v
	return s
}

func (s *DescribeAuditLogSchemaResponseBody) SetRequestId(v string) *DescribeAuditLogSchemaResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeAuditLogSchemaResponseBody) SetSchemaVersion(v string) *DescribeAuditLogSchemaResponseBody {
	s.SchemaVersion = &v
	return s
}

func (s *DescribeAuditLogSchemaResponseBody) SetSupportedAggregateFunctions(v []*string) *DescribeAuditLogSchemaResponseBody {
	s.SupportedAggregateFunctions = v
	return s
}

func (s *DescribeAuditLogSchemaResponseBody) SetSupportedFilteredAggregateFunctions(v []*string) *DescribeAuditLogSchemaResponseBody {
	s.SupportedFilteredAggregateFunctions = v
	return s
}

func (s *DescribeAuditLogSchemaResponseBody) SetSupportedTimeBuckets(v []*string) *DescribeAuditLogSchemaResponseBody {
	s.SupportedTimeBuckets = v
	return s
}

func (s *DescribeAuditLogSchemaResponseBody) SetSupportsDryRun(v bool) *DescribeAuditLogSchemaResponseBody {
	s.SupportsDryRun = &v
	return s
}

func (s *DescribeAuditLogSchemaResponseBody) SetSupportsNodeId(v bool) *DescribeAuditLogSchemaResponseBody {
	s.SupportsNodeId = &v
	return s
}

func (s *DescribeAuditLogSchemaResponseBody) Validate() error {
	if s.Columns != nil {
		for _, item := range s.Columns {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeAuditLogSchemaResponseBodyColumns struct {
	// The historical aggregation capability marker. For grouping, refer to Groupable. For aggregate functions, refer to the SupportedAggregateFunctions of the column.
	//
	// example:
	//
	// false
	Aggregatable *bool `json:"Aggregatable,omitempty" xml:"Aggregatable,omitempty"`
	// The description of the field meaning.
	//
	// example:
	//
	// example
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Indicates whether the column can be used as a filter field. This is also subject to the limits of SupportedOperators.
	//
	// example:
	//
	// false
	Filterable *bool `json:"Filterable,omitempty" xml:"Filterable,omitempty"`
	// Indicates whether the column can be used as a grouping dimension. You cannot infer this from Aggregatable.
	//
	// example:
	//
	// false
	Groupable *bool `json:"Groupable,omitempty" xml:"Groupable,omitempty"`
	// The maximum number of UTF-8 bytes for a single text keyword.
	//
	// example:
	//
	// 1
	MaxKeywordBytes *int32 `json:"MaxKeywordBytes,omitempty" xml:"MaxKeywordBytes,omitempty"`
	// The field name. Use the original name returned by the current schema when querying.
	//
	// example:
	//
	// account
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Indicates whether the column allows null values. Missing values cannot be forcibly converted to zero or empty strings.
	//
	// example:
	//
	// false
	Nullable *bool `json:"Nullable,omitempty" xml:"Nullable,omitempty"`
	// Indicates whether detail selection and export are allowed.
	//
	// example:
	//
	// false
	Selectable *bool `json:"Selectable,omitempty" xml:"Selectable,omitempty"`
	// Indicates whether the field contains sensitive content.
	//
	// example:
	//
	// false
	Sensitive *bool `json:"Sensitive,omitempty" xml:"Sensitive,omitempty"`
	// Indicates whether the column can be used as an OrderBy field.
	//
	// example:
	//
	// false
	Sortable *bool `json:"Sortable,omitempty" xml:"Sortable,omitempty"`
	// The aggregate functions allowed for the field. You cannot infer this from the global function list.
	//
	// example:
	//
	// ["example"]
	SupportedAggregateFunctions []*string `json:"SupportedAggregateFunctions,omitempty" xml:"SupportedAggregateFunctions,omitempty" type:"Repeated"`
	// The filter operators supported by the field. You cannot use arbitrary operators just because the field is readable.
	//
	// example:
	//
	// ["EQ"]
	SupportedOperators []*string `json:"SupportedOperators,omitempty" xml:"SupportedOperators,omitempty" type:"Repeated"`
	// The text match semantics.
	//
	// example:
	//
	// example
	TextMatchMode *string `json:"TextMatchMode,omitempty" xml:"TextMatchMode,omitempty"`
	// The logical type of the field. Process numeric, Boolean, time, and null values based on the type.
	//
	// example:
	//
	// string
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DescribeAuditLogSchemaResponseBodyColumns) String() string {
	return dara.Prettify(s)
}

func (s DescribeAuditLogSchemaResponseBodyColumns) GoString() string {
	return s.String()
}

func (s *DescribeAuditLogSchemaResponseBodyColumns) GetAggregatable() *bool {
	return s.Aggregatable
}

func (s *DescribeAuditLogSchemaResponseBodyColumns) GetDescription() *string {
	return s.Description
}

func (s *DescribeAuditLogSchemaResponseBodyColumns) GetFilterable() *bool {
	return s.Filterable
}

func (s *DescribeAuditLogSchemaResponseBodyColumns) GetGroupable() *bool {
	return s.Groupable
}

func (s *DescribeAuditLogSchemaResponseBodyColumns) GetMaxKeywordBytes() *int32 {
	return s.MaxKeywordBytes
}

func (s *DescribeAuditLogSchemaResponseBodyColumns) GetName() *string {
	return s.Name
}

func (s *DescribeAuditLogSchemaResponseBodyColumns) GetNullable() *bool {
	return s.Nullable
}

func (s *DescribeAuditLogSchemaResponseBodyColumns) GetSelectable() *bool {
	return s.Selectable
}

func (s *DescribeAuditLogSchemaResponseBodyColumns) GetSensitive() *bool {
	return s.Sensitive
}

func (s *DescribeAuditLogSchemaResponseBodyColumns) GetSortable() *bool {
	return s.Sortable
}

func (s *DescribeAuditLogSchemaResponseBodyColumns) GetSupportedAggregateFunctions() []*string {
	return s.SupportedAggregateFunctions
}

func (s *DescribeAuditLogSchemaResponseBodyColumns) GetSupportedOperators() []*string {
	return s.SupportedOperators
}

func (s *DescribeAuditLogSchemaResponseBodyColumns) GetTextMatchMode() *string {
	return s.TextMatchMode
}

func (s *DescribeAuditLogSchemaResponseBodyColumns) GetType() *string {
	return s.Type
}

func (s *DescribeAuditLogSchemaResponseBodyColumns) SetAggregatable(v bool) *DescribeAuditLogSchemaResponseBodyColumns {
	s.Aggregatable = &v
	return s
}

func (s *DescribeAuditLogSchemaResponseBodyColumns) SetDescription(v string) *DescribeAuditLogSchemaResponseBodyColumns {
	s.Description = &v
	return s
}

func (s *DescribeAuditLogSchemaResponseBodyColumns) SetFilterable(v bool) *DescribeAuditLogSchemaResponseBodyColumns {
	s.Filterable = &v
	return s
}

func (s *DescribeAuditLogSchemaResponseBodyColumns) SetGroupable(v bool) *DescribeAuditLogSchemaResponseBodyColumns {
	s.Groupable = &v
	return s
}

func (s *DescribeAuditLogSchemaResponseBodyColumns) SetMaxKeywordBytes(v int32) *DescribeAuditLogSchemaResponseBodyColumns {
	s.MaxKeywordBytes = &v
	return s
}

func (s *DescribeAuditLogSchemaResponseBodyColumns) SetName(v string) *DescribeAuditLogSchemaResponseBodyColumns {
	s.Name = &v
	return s
}

func (s *DescribeAuditLogSchemaResponseBodyColumns) SetNullable(v bool) *DescribeAuditLogSchemaResponseBodyColumns {
	s.Nullable = &v
	return s
}

func (s *DescribeAuditLogSchemaResponseBodyColumns) SetSelectable(v bool) *DescribeAuditLogSchemaResponseBodyColumns {
	s.Selectable = &v
	return s
}

func (s *DescribeAuditLogSchemaResponseBodyColumns) SetSensitive(v bool) *DescribeAuditLogSchemaResponseBodyColumns {
	s.Sensitive = &v
	return s
}

func (s *DescribeAuditLogSchemaResponseBodyColumns) SetSortable(v bool) *DescribeAuditLogSchemaResponseBodyColumns {
	s.Sortable = &v
	return s
}

func (s *DescribeAuditLogSchemaResponseBodyColumns) SetSupportedAggregateFunctions(v []*string) *DescribeAuditLogSchemaResponseBodyColumns {
	s.SupportedAggregateFunctions = v
	return s
}

func (s *DescribeAuditLogSchemaResponseBodyColumns) SetSupportedOperators(v []*string) *DescribeAuditLogSchemaResponseBodyColumns {
	s.SupportedOperators = v
	return s
}

func (s *DescribeAuditLogSchemaResponseBodyColumns) SetTextMatchMode(v string) *DescribeAuditLogSchemaResponseBodyColumns {
	s.TextMatchMode = &v
	return s
}

func (s *DescribeAuditLogSchemaResponseBodyColumns) SetType(v string) *DescribeAuditLogSchemaResponseBodyColumns {
	s.Type = &v
	return s
}

func (s *DescribeAuditLogSchemaResponseBodyColumns) Validate() error {
	return dara.Validate(s)
}
