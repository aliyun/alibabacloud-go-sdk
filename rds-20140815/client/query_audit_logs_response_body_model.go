// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryAuditLogsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetColumns(v []*QueryAuditLogsResponseBodyColumns) *QueryAuditLogsResponseBody
	GetColumns() []*QueryAuditLogsResponseBodyColumns
	SetDataCompleteness(v *QueryAuditLogsResponseBodyDataCompleteness) *QueryAuditLogsResponseBody
	GetDataCompleteness() *QueryAuditLogsResponseBodyDataCompleteness
	SetDryRun(v bool) *QueryAuditLogsResponseBody
	GetDryRun() *bool
	SetEstimatedScannedBytes(v int64) *QueryAuditLogsResponseBody
	GetEstimatedScannedBytes() *int64
	SetMaxResults(v int32) *QueryAuditLogsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *QueryAuditLogsResponseBody
	GetNextToken() *string
	SetQueryId(v string) *QueryAuditLogsResponseBody
	GetQueryId() *string
	SetRecords(v []map[string]interface{}) *QueryAuditLogsResponseBody
	GetRecords() []map[string]interface{}
	SetRequestId(v string) *QueryAuditLogsResponseBody
	GetRequestId() *string
	SetSchemaVersion(v string) *QueryAuditLogsResponseBody
	GetSchemaVersion() *string
	SetSnapshotId(v string) *QueryAuditLogsResponseBody
	GetSnapshotId() *string
	SetStatistics(v *QueryAuditLogsResponseBodyStatistics) *QueryAuditLogsResponseBody
	GetStatistics() *QueryAuditLogsResponseBodyStatistics
	SetTruncated(v bool) *QueryAuditLogsResponseBody
	GetTruncated() *bool
	SetWarnings(v []*string) *QueryAuditLogsResponseBody
	GetWarnings() []*string
}

type QueryAuditLogsResponseBody struct {
	// The returned column definitions.
	//
	// example:
	//
	// [{"Name":"account","Type":"string"}]
	Columns []*QueryAuditLogsResponseBodyColumns `json:"Columns,omitempty" xml:"Columns,omitempty" type:"Repeated"`
	// The data integrity information.
	//
	// example:
	//
	// {"Status":"READY","CompleteThrough":"2026-12-01T00:00:00Z","LatestEventTime":"2026-12-01T00:00:00Z","IngestionLagSeconds":1}
	DataCompleteness *QueryAuditLogsResponseBodyDataCompleteness `json:"DataCompleteness,omitempty" xml:"DataCompleteness,omitempty" type:"Struct"`
	// Indicates whether the result is from a dry run.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The estimated number of bytes to be scanned. This is returned during a dry run.
	//
	// example:
	//
	// 1
	EstimatedScannedBytes *int64 `json:"EstimatedScannedBytes,omitempty" xml:"EstimatedScannedBytes,omitempty"`
	// The maximum number of records to return for this query.
	//
	// example:
	//
	// 1
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The cursor for the next page. An empty value indicates that no more data is available.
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
	// The list of SQL asset detail records. Each record is a dynamic key-value structure, and the field types are defined by the columns with the same names in Columns.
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
	// The snapshot ID used for the detail pagination chain in this request. Subsequent pages maintain the same snapshot ID.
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
	Statistics *QueryAuditLogsResponseBodyStatistics `json:"Statistics,omitempty" xml:"Statistics,omitempty" type:"Struct"`
	// Indicates whether the result is truncated.
	//
	// example:
	//
	// false
	Truncated *bool `json:"Truncated,omitempty" xml:"Truncated,omitempty"`
	// The list of warning messages.
	//
	// example:
	//
	// ["example"]
	Warnings []*string `json:"Warnings,omitempty" xml:"Warnings,omitempty" type:"Repeated"`
}

func (s QueryAuditLogsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QueryAuditLogsResponseBody) GoString() string {
	return s.String()
}

func (s *QueryAuditLogsResponseBody) GetColumns() []*QueryAuditLogsResponseBodyColumns {
	return s.Columns
}

func (s *QueryAuditLogsResponseBody) GetDataCompleteness() *QueryAuditLogsResponseBodyDataCompleteness {
	return s.DataCompleteness
}

func (s *QueryAuditLogsResponseBody) GetDryRun() *bool {
	return s.DryRun
}

func (s *QueryAuditLogsResponseBody) GetEstimatedScannedBytes() *int64 {
	return s.EstimatedScannedBytes
}

func (s *QueryAuditLogsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *QueryAuditLogsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *QueryAuditLogsResponseBody) GetQueryId() *string {
	return s.QueryId
}

func (s *QueryAuditLogsResponseBody) GetRecords() []map[string]interface{} {
	return s.Records
}

func (s *QueryAuditLogsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QueryAuditLogsResponseBody) GetSchemaVersion() *string {
	return s.SchemaVersion
}

func (s *QueryAuditLogsResponseBody) GetSnapshotId() *string {
	return s.SnapshotId
}

func (s *QueryAuditLogsResponseBody) GetStatistics() *QueryAuditLogsResponseBodyStatistics {
	return s.Statistics
}

func (s *QueryAuditLogsResponseBody) GetTruncated() *bool {
	return s.Truncated
}

func (s *QueryAuditLogsResponseBody) GetWarnings() []*string {
	return s.Warnings
}

func (s *QueryAuditLogsResponseBody) SetColumns(v []*QueryAuditLogsResponseBodyColumns) *QueryAuditLogsResponseBody {
	s.Columns = v
	return s
}

func (s *QueryAuditLogsResponseBody) SetDataCompleteness(v *QueryAuditLogsResponseBodyDataCompleteness) *QueryAuditLogsResponseBody {
	s.DataCompleteness = v
	return s
}

func (s *QueryAuditLogsResponseBody) SetDryRun(v bool) *QueryAuditLogsResponseBody {
	s.DryRun = &v
	return s
}

func (s *QueryAuditLogsResponseBody) SetEstimatedScannedBytes(v int64) *QueryAuditLogsResponseBody {
	s.EstimatedScannedBytes = &v
	return s
}

func (s *QueryAuditLogsResponseBody) SetMaxResults(v int32) *QueryAuditLogsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *QueryAuditLogsResponseBody) SetNextToken(v string) *QueryAuditLogsResponseBody {
	s.NextToken = &v
	return s
}

func (s *QueryAuditLogsResponseBody) SetQueryId(v string) *QueryAuditLogsResponseBody {
	s.QueryId = &v
	return s
}

func (s *QueryAuditLogsResponseBody) SetRecords(v []map[string]interface{}) *QueryAuditLogsResponseBody {
	s.Records = v
	return s
}

func (s *QueryAuditLogsResponseBody) SetRequestId(v string) *QueryAuditLogsResponseBody {
	s.RequestId = &v
	return s
}

func (s *QueryAuditLogsResponseBody) SetSchemaVersion(v string) *QueryAuditLogsResponseBody {
	s.SchemaVersion = &v
	return s
}

func (s *QueryAuditLogsResponseBody) SetSnapshotId(v string) *QueryAuditLogsResponseBody {
	s.SnapshotId = &v
	return s
}

func (s *QueryAuditLogsResponseBody) SetStatistics(v *QueryAuditLogsResponseBodyStatistics) *QueryAuditLogsResponseBody {
	s.Statistics = v
	return s
}

func (s *QueryAuditLogsResponseBody) SetTruncated(v bool) *QueryAuditLogsResponseBody {
	s.Truncated = &v
	return s
}

func (s *QueryAuditLogsResponseBody) SetWarnings(v []*string) *QueryAuditLogsResponseBody {
	s.Warnings = v
	return s
}

func (s *QueryAuditLogsResponseBody) Validate() error {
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

type QueryAuditLogsResponseBodyColumns struct {
	// The historical aggregation capability flag. Grouping is subject to Groupable, and aggregate functions are subject to the SupportedAggregateFunctions of the column.
	//
	// example:
	//
	// false
	Aggregatable *bool `json:"Aggregatable,omitempty" xml:"Aggregatable,omitempty"`
	// The description of the field.
	//
	// example:
	//
	// example
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Indicates whether the column can be used as a filter field. This is also subject to the limitations of SupportedOperators.
	//
	// example:
	//
	// false
	Filterable *bool `json:"Filterable,omitempty" xml:"Filterable,omitempty"`
	// The name of the field. The original name returned by the current schema is used during the query.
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
	// Indicates whether the column can be used as an OrderBy field.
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
	// The logical type of the field. Values such as numbers, booleans, timestamps, and nulls are processed based on this type.
	//
	// example:
	//
	// string
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s QueryAuditLogsResponseBodyColumns) String() string {
	return dara.Prettify(s)
}

func (s QueryAuditLogsResponseBodyColumns) GoString() string {
	return s.String()
}

func (s *QueryAuditLogsResponseBodyColumns) GetAggregatable() *bool {
	return s.Aggregatable
}

func (s *QueryAuditLogsResponseBodyColumns) GetDescription() *string {
	return s.Description
}

func (s *QueryAuditLogsResponseBodyColumns) GetFilterable() *bool {
	return s.Filterable
}

func (s *QueryAuditLogsResponseBodyColumns) GetName() *string {
	return s.Name
}

func (s *QueryAuditLogsResponseBodyColumns) GetNullable() *bool {
	return s.Nullable
}

func (s *QueryAuditLogsResponseBodyColumns) GetSortable() *bool {
	return s.Sortable
}

func (s *QueryAuditLogsResponseBodyColumns) GetSupportedOperators() []*string {
	return s.SupportedOperators
}

func (s *QueryAuditLogsResponseBodyColumns) GetType() *string {
	return s.Type
}

func (s *QueryAuditLogsResponseBodyColumns) SetAggregatable(v bool) *QueryAuditLogsResponseBodyColumns {
	s.Aggregatable = &v
	return s
}

func (s *QueryAuditLogsResponseBodyColumns) SetDescription(v string) *QueryAuditLogsResponseBodyColumns {
	s.Description = &v
	return s
}

func (s *QueryAuditLogsResponseBodyColumns) SetFilterable(v bool) *QueryAuditLogsResponseBodyColumns {
	s.Filterable = &v
	return s
}

func (s *QueryAuditLogsResponseBodyColumns) SetName(v string) *QueryAuditLogsResponseBodyColumns {
	s.Name = &v
	return s
}

func (s *QueryAuditLogsResponseBodyColumns) SetNullable(v bool) *QueryAuditLogsResponseBodyColumns {
	s.Nullable = &v
	return s
}

func (s *QueryAuditLogsResponseBodyColumns) SetSortable(v bool) *QueryAuditLogsResponseBodyColumns {
	s.Sortable = &v
	return s
}

func (s *QueryAuditLogsResponseBodyColumns) SetSupportedOperators(v []*string) *QueryAuditLogsResponseBodyColumns {
	s.SupportedOperators = v
	return s
}

func (s *QueryAuditLogsResponseBodyColumns) SetType(v string) *QueryAuditLogsResponseBodyColumns {
	s.Type = &v
	return s
}

func (s *QueryAuditLogsResponseBodyColumns) Validate() error {
	return dara.Validate(s)
}

type QueryAuditLogsResponseBodyDataCompleteness struct {
	// The committed data watermark in ISO 8601 format. If this is earlier than the request end time, the entire window cannot be claimed as complete.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	CompleteThrough *string `json:"CompleteThrough,omitempty" xml:"CompleteThrough,omitempty"`
	// The estimated data ingestion lag in seconds. A missing value indicates that the lag is unknown and is not defaulted to 0.
	//
	// example:
	//
	// 1
	IngestionLagSeconds *int64 `json:"IngestionLagSeconds,omitempty" xml:"IngestionLagSeconds,omitempty"`
	// The time of the most recent event in the currently visible data, in ISO 8601 format. This value may be empty.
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

func (s QueryAuditLogsResponseBodyDataCompleteness) String() string {
	return dara.Prettify(s)
}

func (s QueryAuditLogsResponseBodyDataCompleteness) GoString() string {
	return s.String()
}

func (s *QueryAuditLogsResponseBodyDataCompleteness) GetCompleteThrough() *string {
	return s.CompleteThrough
}

func (s *QueryAuditLogsResponseBodyDataCompleteness) GetIngestionLagSeconds() *int64 {
	return s.IngestionLagSeconds
}

func (s *QueryAuditLogsResponseBodyDataCompleteness) GetLatestEventTime() *string {
	return s.LatestEventTime
}

func (s *QueryAuditLogsResponseBodyDataCompleteness) GetStatus() *string {
	return s.Status
}

func (s *QueryAuditLogsResponseBodyDataCompleteness) SetCompleteThrough(v string) *QueryAuditLogsResponseBodyDataCompleteness {
	s.CompleteThrough = &v
	return s
}

func (s *QueryAuditLogsResponseBodyDataCompleteness) SetIngestionLagSeconds(v int64) *QueryAuditLogsResponseBodyDataCompleteness {
	s.IngestionLagSeconds = &v
	return s
}

func (s *QueryAuditLogsResponseBodyDataCompleteness) SetLatestEventTime(v string) *QueryAuditLogsResponseBodyDataCompleteness {
	s.LatestEventTime = &v
	return s
}

func (s *QueryAuditLogsResponseBodyDataCompleteness) SetStatus(v string) *QueryAuditLogsResponseBodyDataCompleteness {
	s.Status = &v
	return s
}

func (s *QueryAuditLogsResponseBodyDataCompleteness) Validate() error {
	return dara.Validate(s)
}

type QueryAuditLogsResponseBodyStatistics struct {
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
	// The number of bytes scanned by this query. This is not equal to the number of bytes returned or downloaded.
	//
	// example:
	//
	// 1
	ScannedBytes *int64 `json:"ScannedBytes,omitempty" xml:"ScannedBytes,omitempty"`
	// The number of rows scanned by this query. This is not equal to the number of rows returned.
	//
	// example:
	//
	// 1
	ScannedRows *int64 `json:"ScannedRows,omitempty" xml:"ScannedRows,omitempty"`
}

func (s QueryAuditLogsResponseBodyStatistics) String() string {
	return dara.Prettify(s)
}

func (s QueryAuditLogsResponseBodyStatistics) GoString() string {
	return s.String()
}

func (s *QueryAuditLogsResponseBodyStatistics) GetElapsedMillis() *int64 {
	return s.ElapsedMillis
}

func (s *QueryAuditLogsResponseBodyStatistics) GetReturnedRows() *int64 {
	return s.ReturnedRows
}

func (s *QueryAuditLogsResponseBodyStatistics) GetScannedBytes() *int64 {
	return s.ScannedBytes
}

func (s *QueryAuditLogsResponseBodyStatistics) GetScannedRows() *int64 {
	return s.ScannedRows
}

func (s *QueryAuditLogsResponseBodyStatistics) SetElapsedMillis(v int64) *QueryAuditLogsResponseBodyStatistics {
	s.ElapsedMillis = &v
	return s
}

func (s *QueryAuditLogsResponseBodyStatistics) SetReturnedRows(v int64) *QueryAuditLogsResponseBodyStatistics {
	s.ReturnedRows = &v
	return s
}

func (s *QueryAuditLogsResponseBodyStatistics) SetScannedBytes(v int64) *QueryAuditLogsResponseBodyStatistics {
	s.ScannedBytes = &v
	return s
}

func (s *QueryAuditLogsResponseBodyStatistics) SetScannedRows(v int64) *QueryAuditLogsResponseBodyStatistics {
	s.ScannedRows = &v
	return s
}

func (s *QueryAuditLogsResponseBodyStatistics) Validate() error {
	return dara.Validate(s)
}
