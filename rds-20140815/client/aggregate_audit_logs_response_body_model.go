// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAggregateAuditLogsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetColumns(v []*AggregateAuditLogsResponseBodyColumns) *AggregateAuditLogsResponseBody
	GetColumns() []*AggregateAuditLogsResponseBodyColumns
	SetDataCompleteness(v *AggregateAuditLogsResponseBodyDataCompleteness) *AggregateAuditLogsResponseBody
	GetDataCompleteness() *AggregateAuditLogsResponseBodyDataCompleteness
	SetDryRun(v bool) *AggregateAuditLogsResponseBody
	GetDryRun() *bool
	SetEstimatedScannedBytes(v int64) *AggregateAuditLogsResponseBody
	GetEstimatedScannedBytes() *int64
	SetNextToken(v string) *AggregateAuditLogsResponseBody
	GetNextToken() *string
	SetQueryId(v string) *AggregateAuditLogsResponseBody
	GetQueryId() *string
	SetRecords(v []map[string]interface{}) *AggregateAuditLogsResponseBody
	GetRecords() []map[string]interface{}
	SetRequestId(v string) *AggregateAuditLogsResponseBody
	GetRequestId() *string
	SetSchemaVersion(v string) *AggregateAuditLogsResponseBody
	GetSchemaVersion() *string
	SetSnapshotId(v string) *AggregateAuditLogsResponseBody
	GetSnapshotId() *string
	SetStatistics(v *AggregateAuditLogsResponseBodyStatistics) *AggregateAuditLogsResponseBody
	GetStatistics() *AggregateAuditLogsResponseBodyStatistics
	SetTruncated(v bool) *AggregateAuditLogsResponseBody
	GetTruncated() *bool
	SetWarnings(v []*string) *AggregateAuditLogsResponseBody
	GetWarnings() []*string
}

type AggregateAuditLogsResponseBody struct {
	// The returned column definitions.
	//
	// example:
	//
	// [{"Name":"account","Type":"string"}]
	Columns []*AggregateAuditLogsResponseBodyColumns `json:"Columns,omitempty" xml:"Columns,omitempty" type:"Repeated"`
	// The data integrity information.
	//
	// example:
	//
	// {"Status":"READY","CompleteThrough":"2026-12-01T00:00:00Z","LatestEventTime":"2026-12-01T00:00:00Z","IngestionLagSeconds":1}
	DataCompleteness *AggregateAuditLogsResponseBodyDataCompleteness `json:"DataCompleteness,omitempty" xml:"DataCompleteness,omitempty" type:"Struct"`
	// Indicates whether the result is from a dry run.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The estimated number of scanned bytes. This is returned during a dry run.
	//
	// example:
	//
	// 1
	EstimatedScannedBytes *int64 `json:"EstimatedScannedBytes,omitempty" xml:"EstimatedScannedBytes,omitempty"`
	// The cursor for the next page. This token is bound to the fixed snapshot and query conditions of the current aggregation. An empty value indicates that the snapshot has been fully read.
	//
	// example:
	//
	// opaque-token-from-previous-response
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The query ID.
	//
	// example:
	//
	// example
	QueryId *string `json:"QueryId,omitempty" xml:"QueryId,omitempty"`
	// The list of aggregation result records. Field types are defined by Columns. When grouped by sql_digest, each row also returns the stable representative_sql, representative_event_time, representative_account, representative_sql_type, and representative_db_name within the snapshot.
	//
	// example:
	//
	// [{}]
	Records []map[string]interface{} `json:"Records,omitempty" xml:"Records,omitempty" type:"Repeated"`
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
	// The fixed snapshot ID. The snapshot is created or selected during the first request and remains unchanged when NextToken is used in subsequent requests.
	//
	// example:
	//
	// example
	SnapshotId *string `json:"SnapshotId,omitempty" xml:"SnapshotId,omitempty"`
	// The query statistics information.
	//
	// example:
	//
	// {"ScannedBytes":1,"ScannedRows":1,"ReturnedRows":1,"ElapsedMillis":1}
	Statistics *AggregateAuditLogsResponseBodyStatistics `json:"Statistics,omitempty" xml:"Statistics,omitempty" type:"Struct"`
	// Indicates whether the result is truncated.
	//
	// example:
	//
	// false
	Truncated *bool `json:"Truncated,omitempty" xml:"Truncated,omitempty"`
	// The list of warnings.
	//
	// example:
	//
	// ["example"]
	Warnings []*string `json:"Warnings,omitempty" xml:"Warnings,omitempty" type:"Repeated"`
}

func (s AggregateAuditLogsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s AggregateAuditLogsResponseBody) GoString() string {
	return s.String()
}

func (s *AggregateAuditLogsResponseBody) GetColumns() []*AggregateAuditLogsResponseBodyColumns {
	return s.Columns
}

func (s *AggregateAuditLogsResponseBody) GetDataCompleteness() *AggregateAuditLogsResponseBodyDataCompleteness {
	return s.DataCompleteness
}

func (s *AggregateAuditLogsResponseBody) GetDryRun() *bool {
	return s.DryRun
}

func (s *AggregateAuditLogsResponseBody) GetEstimatedScannedBytes() *int64 {
	return s.EstimatedScannedBytes
}

func (s *AggregateAuditLogsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *AggregateAuditLogsResponseBody) GetQueryId() *string {
	return s.QueryId
}

func (s *AggregateAuditLogsResponseBody) GetRecords() []map[string]interface{} {
	return s.Records
}

func (s *AggregateAuditLogsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *AggregateAuditLogsResponseBody) GetSchemaVersion() *string {
	return s.SchemaVersion
}

func (s *AggregateAuditLogsResponseBody) GetSnapshotId() *string {
	return s.SnapshotId
}

func (s *AggregateAuditLogsResponseBody) GetStatistics() *AggregateAuditLogsResponseBodyStatistics {
	return s.Statistics
}

func (s *AggregateAuditLogsResponseBody) GetTruncated() *bool {
	return s.Truncated
}

func (s *AggregateAuditLogsResponseBody) GetWarnings() []*string {
	return s.Warnings
}

func (s *AggregateAuditLogsResponseBody) SetColumns(v []*AggregateAuditLogsResponseBodyColumns) *AggregateAuditLogsResponseBody {
	s.Columns = v
	return s
}

func (s *AggregateAuditLogsResponseBody) SetDataCompleteness(v *AggregateAuditLogsResponseBodyDataCompleteness) *AggregateAuditLogsResponseBody {
	s.DataCompleteness = v
	return s
}

func (s *AggregateAuditLogsResponseBody) SetDryRun(v bool) *AggregateAuditLogsResponseBody {
	s.DryRun = &v
	return s
}

func (s *AggregateAuditLogsResponseBody) SetEstimatedScannedBytes(v int64) *AggregateAuditLogsResponseBody {
	s.EstimatedScannedBytes = &v
	return s
}

func (s *AggregateAuditLogsResponseBody) SetNextToken(v string) *AggregateAuditLogsResponseBody {
	s.NextToken = &v
	return s
}

func (s *AggregateAuditLogsResponseBody) SetQueryId(v string) *AggregateAuditLogsResponseBody {
	s.QueryId = &v
	return s
}

func (s *AggregateAuditLogsResponseBody) SetRecords(v []map[string]interface{}) *AggregateAuditLogsResponseBody {
	s.Records = v
	return s
}

func (s *AggregateAuditLogsResponseBody) SetRequestId(v string) *AggregateAuditLogsResponseBody {
	s.RequestId = &v
	return s
}

func (s *AggregateAuditLogsResponseBody) SetSchemaVersion(v string) *AggregateAuditLogsResponseBody {
	s.SchemaVersion = &v
	return s
}

func (s *AggregateAuditLogsResponseBody) SetSnapshotId(v string) *AggregateAuditLogsResponseBody {
	s.SnapshotId = &v
	return s
}

func (s *AggregateAuditLogsResponseBody) SetStatistics(v *AggregateAuditLogsResponseBodyStatistics) *AggregateAuditLogsResponseBody {
	s.Statistics = v
	return s
}

func (s *AggregateAuditLogsResponseBody) SetTruncated(v bool) *AggregateAuditLogsResponseBody {
	s.Truncated = &v
	return s
}

func (s *AggregateAuditLogsResponseBody) SetWarnings(v []*string) *AggregateAuditLogsResponseBody {
	s.Warnings = v
	return s
}

func (s *AggregateAuditLogsResponseBody) Validate() error {
	if s.Columns != nil {
		for _, item := range s.Columns {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.DataCompleteness != nil {
		if err := s.DataCompleteness.Validate(); err != nil {
			return err
		}
	}
	if s.Statistics != nil {
		if err := s.Statistics.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type AggregateAuditLogsResponseBodyColumns struct {
	// The historical aggregation capability marker. Grouping is subject to Groupable, and aggregate functions are subject to the SupportedAggregateFunctions of the column.
	//
	// example:
	//
	// false
	Aggregatable *bool `json:"Aggregatable,omitempty" xml:"Aggregatable,omitempty"`
	// The field description.
	//
	// example:
	//
	// example
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Specifies whether the column can be used as a filter field. This is also subject to the limits of SupportedOperators.
	//
	// example:
	//
	// false
	Filterable *bool `json:"Filterable,omitempty" xml:"Filterable,omitempty"`
	// The field name. The original name returned by the current schema is used during the query.
	//
	// example:
	//
	// account
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Specifies whether the column allows null values. Missing values cannot be forcibly converted to zero or empty strings.
	//
	// example:
	//
	// false
	Nullable *bool `json:"Nullable,omitempty" xml:"Nullable,omitempty"`
	// Specifies whether the column can be used as an OrderBy field.
	//
	// example:
	//
	// false
	Sortable *bool `json:"Sortable,omitempty" xml:"Sortable,omitempty"`
	// The filter operators supported by the field. Arbitrary operators cannot be used simply because the field is readable.
	//
	// example:
	//
	// ["EQ"]
	SupportedOperators []*string `json:"SupportedOperators,omitempty" xml:"SupportedOperators,omitempty" type:"Repeated"`
	// The logical type of the field. Numerical, Boolean, time, and null values are processed based on the type.
	//
	// example:
	//
	// string
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s AggregateAuditLogsResponseBodyColumns) String() string {
	return dara.Prettify(s)
}

func (s AggregateAuditLogsResponseBodyColumns) GoString() string {
	return s.String()
}

func (s *AggregateAuditLogsResponseBodyColumns) GetAggregatable() *bool {
	return s.Aggregatable
}

func (s *AggregateAuditLogsResponseBodyColumns) GetDescription() *string {
	return s.Description
}

func (s *AggregateAuditLogsResponseBodyColumns) GetFilterable() *bool {
	return s.Filterable
}

func (s *AggregateAuditLogsResponseBodyColumns) GetName() *string {
	return s.Name
}

func (s *AggregateAuditLogsResponseBodyColumns) GetNullable() *bool {
	return s.Nullable
}

func (s *AggregateAuditLogsResponseBodyColumns) GetSortable() *bool {
	return s.Sortable
}

func (s *AggregateAuditLogsResponseBodyColumns) GetSupportedOperators() []*string {
	return s.SupportedOperators
}

func (s *AggregateAuditLogsResponseBodyColumns) GetType() *string {
	return s.Type
}

func (s *AggregateAuditLogsResponseBodyColumns) SetAggregatable(v bool) *AggregateAuditLogsResponseBodyColumns {
	s.Aggregatable = &v
	return s
}

func (s *AggregateAuditLogsResponseBodyColumns) SetDescription(v string) *AggregateAuditLogsResponseBodyColumns {
	s.Description = &v
	return s
}

func (s *AggregateAuditLogsResponseBodyColumns) SetFilterable(v bool) *AggregateAuditLogsResponseBodyColumns {
	s.Filterable = &v
	return s
}

func (s *AggregateAuditLogsResponseBodyColumns) SetName(v string) *AggregateAuditLogsResponseBodyColumns {
	s.Name = &v
	return s
}

func (s *AggregateAuditLogsResponseBodyColumns) SetNullable(v bool) *AggregateAuditLogsResponseBodyColumns {
	s.Nullable = &v
	return s
}

func (s *AggregateAuditLogsResponseBodyColumns) SetSortable(v bool) *AggregateAuditLogsResponseBodyColumns {
	s.Sortable = &v
	return s
}

func (s *AggregateAuditLogsResponseBodyColumns) SetSupportedOperators(v []*string) *AggregateAuditLogsResponseBodyColumns {
	s.SupportedOperators = v
	return s
}

func (s *AggregateAuditLogsResponseBodyColumns) SetType(v string) *AggregateAuditLogsResponseBodyColumns {
	s.Type = &v
	return s
}

func (s *AggregateAuditLogsResponseBodyColumns) Validate() error {
	return dara.Validate(s)
}

type AggregateAuditLogsResponseBodyDataCompleteness struct {
	// The watermark of committed data in ISO 8601 format. If it is earlier than the request end time, the entire window cannot be claimed as complete.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	CompleteThrough *string `json:"CompleteThrough,omitempty" xml:"CompleteThrough,omitempty"`
	// The estimated data lake ingestion lag in seconds. A missing value indicates that the lag is unknown and is not defaulted to 0.
	//
	// example:
	//
	// 1
	IngestionLagSeconds *int64 `json:"IngestionLagSeconds,omitempty" xml:"IngestionLagSeconds,omitempty"`
	// The latest event time in the currently visible data, in ISO 8601 format. This value may be empty.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	LatestEventTime *string `json:"LatestEventTime,omitempty" xml:"LatestEventTime,omitempty"`
	// The current data completeness status. Combine this with CompleteThrough to determine window coverage. The status itself does not prove end-to-end zero loss.
	//
	// example:
	//
	// READY
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s AggregateAuditLogsResponseBodyDataCompleteness) String() string {
	return dara.Prettify(s)
}

func (s AggregateAuditLogsResponseBodyDataCompleteness) GoString() string {
	return s.String()
}

func (s *AggregateAuditLogsResponseBodyDataCompleteness) GetCompleteThrough() *string {
	return s.CompleteThrough
}

func (s *AggregateAuditLogsResponseBodyDataCompleteness) GetIngestionLagSeconds() *int64 {
	return s.IngestionLagSeconds
}

func (s *AggregateAuditLogsResponseBodyDataCompleteness) GetLatestEventTime() *string {
	return s.LatestEventTime
}

func (s *AggregateAuditLogsResponseBodyDataCompleteness) GetStatus() *string {
	return s.Status
}

func (s *AggregateAuditLogsResponseBodyDataCompleteness) SetCompleteThrough(v string) *AggregateAuditLogsResponseBodyDataCompleteness {
	s.CompleteThrough = &v
	return s
}

func (s *AggregateAuditLogsResponseBodyDataCompleteness) SetIngestionLagSeconds(v int64) *AggregateAuditLogsResponseBodyDataCompleteness {
	s.IngestionLagSeconds = &v
	return s
}

func (s *AggregateAuditLogsResponseBodyDataCompleteness) SetLatestEventTime(v string) *AggregateAuditLogsResponseBodyDataCompleteness {
	s.LatestEventTime = &v
	return s
}

func (s *AggregateAuditLogsResponseBodyDataCompleteness) SetStatus(v string) *AggregateAuditLogsResponseBodyDataCompleteness {
	s.Status = &v
	return s
}

func (s *AggregateAuditLogsResponseBodyDataCompleteness) Validate() error {
	return dara.Validate(s)
}

type AggregateAuditLogsResponseBodyStatistics struct {
	// The query duration reported by the service for this request, in milliseconds.
	//
	// example:
	//
	// 1
	ElapsedMillis *int64 `json:"ElapsedMillis,omitempty" xml:"ElapsedMillis,omitempty"`
	// The number of rows returned in this response. This is not the total number of rows for the entire query or instance.
	//
	// example:
	//
	// 1
	ReturnedRows *int64 `json:"ReturnedRows,omitempty" xml:"ReturnedRows,omitempty"`
	// The number of bytes scanned in this query. This is not equal to the number of returned or downloaded bytes.
	//
	// example:
	//
	// 1
	ScannedBytes *int64 `json:"ScannedBytes,omitempty" xml:"ScannedBytes,omitempty"`
	// The number of rows scanned in this query. This is not equal to the number of returned rows.
	//
	// example:
	//
	// 1
	ScannedRows *int64 `json:"ScannedRows,omitempty" xml:"ScannedRows,omitempty"`
}

func (s AggregateAuditLogsResponseBodyStatistics) String() string {
	return dara.Prettify(s)
}

func (s AggregateAuditLogsResponseBodyStatistics) GoString() string {
	return s.String()
}

func (s *AggregateAuditLogsResponseBodyStatistics) GetElapsedMillis() *int64 {
	return s.ElapsedMillis
}

func (s *AggregateAuditLogsResponseBodyStatistics) GetReturnedRows() *int64 {
	return s.ReturnedRows
}

func (s *AggregateAuditLogsResponseBodyStatistics) GetScannedBytes() *int64 {
	return s.ScannedBytes
}

func (s *AggregateAuditLogsResponseBodyStatistics) GetScannedRows() *int64 {
	return s.ScannedRows
}

func (s *AggregateAuditLogsResponseBodyStatistics) SetElapsedMillis(v int64) *AggregateAuditLogsResponseBodyStatistics {
	s.ElapsedMillis = &v
	return s
}

func (s *AggregateAuditLogsResponseBodyStatistics) SetReturnedRows(v int64) *AggregateAuditLogsResponseBodyStatistics {
	s.ReturnedRows = &v
	return s
}

func (s *AggregateAuditLogsResponseBodyStatistics) SetScannedBytes(v int64) *AggregateAuditLogsResponseBodyStatistics {
	s.ScannedBytes = &v
	return s
}

func (s *AggregateAuditLogsResponseBodyStatistics) SetScannedRows(v int64) *AggregateAuditLogsResponseBodyStatistics {
	s.ScannedRows = &v
	return s
}

func (s *AggregateAuditLogsResponseBodyStatistics) Validate() error {
	return dara.Validate(s)
}
