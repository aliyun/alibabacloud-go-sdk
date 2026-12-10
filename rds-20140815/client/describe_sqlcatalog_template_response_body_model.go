// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSQLCatalogTemplateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetGeneration(v int64) *DescribeSQLCatalogTemplateResponseBody
	GetGeneration() *int64
	SetLatestSourceCompleteThrough(v string) *DescribeSQLCatalogTemplateResponseBody
	GetLatestSourceCompleteThrough() *string
	SetLatestSourceSnapshotId(v string) *DescribeSQLCatalogTemplateResponseBody
	GetLatestSourceSnapshotId() *string
	SetNormalizerVersion(v string) *DescribeSQLCatalogTemplateResponseBody
	GetNormalizerVersion() *string
	SetRequestId(v string) *DescribeSQLCatalogTemplateResponseBody
	GetRequestId() *string
	SetTemplate(v *DescribeSQLCatalogTemplateResponseBodyTemplate) *DescribeSQLCatalogTemplateResponseBody
	GetTemplate() *DescribeSQLCatalogTemplateResponseBodyTemplate
}

type DescribeSQLCatalogTemplateResponseBody struct {
	// The published catalog version read in this request, which is used to interpret the version and pagination consistency of template facts.
	//
	// example:
	//
	// 1
	Generation *int64 `json:"Generation,omitempty" xml:"Generation,omitempty"`
	// The source commit watermark for the template facts in ISO 8601 format. This is not an end-to-end zero-loss proof from the source to the data lake.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	LatestSourceCompleteThrough *string `json:"LatestSourceCompleteThrough,omitempty" xml:"LatestSourceCompleteThrough,omitempty"`
	// The source snapshot identifier corresponding to the currently published template facts. This cannot be parsed by the client.
	//
	// example:
	//
	// example
	LatestSourceSnapshotId *string `json:"LatestSourceSnapshotId,omitempty" xml:"LatestSourceSnapshotId,omitempty"`
	// The version of the SQL template normalization rules. The template identifier or body may change after an upgrade.
	//
	// example:
	//
	// normalizer-version-from-response
	NormalizerVersion *string `json:"NormalizerVersion,omitempty" xml:"NormalizerVersion,omitempty"`
	// The ID of the request, which is used for troubleshooting. This is not an asynchronous task ID.
	//
	// example:
	//
	// 00000000-0000-0000-0000-000000000000
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The details of a single SQL template for the current instance. The fields are subject to the current published version and available facts.
	//
	// example:
	//
	// {"TemplateId":"t2_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","TemplateSQL":"SELECT id FROM example_table WHERE id = ?","TemplateSQLSHA256":"example","TemplateSQLFullBytes":1,"TemplateSQLStoredBytes":1,"TemplateSQLTruncated":false,"SQLType":"SELECT","DatabaseName":"example_db","TableNames":["example_table"],"ParameterVersion":"example","ParameterHash":"example","ExecutionCountTotal":1,"ExecutionCount30Days":1,"UsageWindowStart":"2026-12-01T00:00:00Z","UsageWindowEnd":"2026-12-01T00:00:00Z","ErrorCount30Days":1,"ErrorRate30Days":"example","AverageLatencyMicroseconds30Days":1,"MaximumLatencyMicroseconds30Days":1,"P95LatencyMicroseconds30Days":1,"RowsExamined30Days":1,"AffectedRows30Days":1,"FirstSeenAt":"2026-12-01T00:00:00Z","LastSeenAt":"2026-12-01T00:00:00Z","AnomalyFlags":["example"],"AnomalyEvidence":{},"SourceSnapshotId":"example","SourceCompleteThrough":"2026-12-01T00:00:00Z","UpdatedGeneration":1,"RepresentativeSQL":"SELECT id FROM example_table WHERE id = 1","ExecutionCount7Days":1,"ErrorCount7Days":1,"ErrorRate7Days":"0.0100000000","LatencySampleCount7Days":1,"AverageLatencyMicroseconds7Days":1,"MaximumLatencyMicroseconds7Days":1,"P95LatencyMicroseconds7Days":1,"P99LatencyMicroseconds7Days":1,"RowsExamined7Days":1,"AffectedRows7Days":1,"FactsAsOf":"2026-12-01T00:00:00Z","CoverageStart":"2026-12-01T00:00:00Z","CoverageMode":"coverage-mode-from-response","CurrentTop":true,"ProfileStatus":"READY","ProfileTaskId":"00000000-0000-0000-0000-000000000001","Profile":{},"ManualProfile":{},"Tags":["example"],"ThrottleRuleReferences":[{}],"AlertRuleReferences":[{}],"ProfileVersion":1,"SQLDigest":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","CatalogAvailable":false,"TableList":"example_table"}
	Template *DescribeSQLCatalogTemplateResponseBodyTemplate `json:"Template,omitempty" xml:"Template,omitempty" type:"Struct"`
}

func (s DescribeSQLCatalogTemplateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeSQLCatalogTemplateResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeSQLCatalogTemplateResponseBody) GetGeneration() *int64 {
	return s.Generation
}

func (s *DescribeSQLCatalogTemplateResponseBody) GetLatestSourceCompleteThrough() *string {
	return s.LatestSourceCompleteThrough
}

func (s *DescribeSQLCatalogTemplateResponseBody) GetLatestSourceSnapshotId() *string {
	return s.LatestSourceSnapshotId
}

func (s *DescribeSQLCatalogTemplateResponseBody) GetNormalizerVersion() *string {
	return s.NormalizerVersion
}

func (s *DescribeSQLCatalogTemplateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeSQLCatalogTemplateResponseBody) GetTemplate() *DescribeSQLCatalogTemplateResponseBodyTemplate {
	return s.Template
}

func (s *DescribeSQLCatalogTemplateResponseBody) SetGeneration(v int64) *DescribeSQLCatalogTemplateResponseBody {
	s.Generation = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBody) SetLatestSourceCompleteThrough(v string) *DescribeSQLCatalogTemplateResponseBody {
	s.LatestSourceCompleteThrough = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBody) SetLatestSourceSnapshotId(v string) *DescribeSQLCatalogTemplateResponseBody {
	s.LatestSourceSnapshotId = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBody) SetNormalizerVersion(v string) *DescribeSQLCatalogTemplateResponseBody {
	s.NormalizerVersion = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBody) SetRequestId(v string) *DescribeSQLCatalogTemplateResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBody) SetTemplate(v *DescribeSQLCatalogTemplateResponseBodyTemplate) *DescribeSQLCatalogTemplateResponseBody {
	s.Template = v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBody) Validate() error {
	if s.Template != nil {
		if err := s.Template.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeSQLCatalogTemplateResponseBodyTemplate struct {
	// The reserved 30-day total affected rows field. The current implementation may not return this field.
	//
	// example:
	//
	// 1
	AffectedRows30Days *int64 `json:"AffectedRows30Days,omitempty" xml:"AffectedRows30Days,omitempty"`
	// The total number of affected rows within the current 7-day window.
	//
	// example:
	//
	// 1
	AffectedRows7Days *int64 `json:"AffectedRows7Days,omitempty" xml:"AffectedRows7Days,omitempty"`
	// The references to associated alert rules. A missing value or an empty list only indicates that no associated items are returned in this request.
	//
	// example:
	//
	// [{}]
	AlertRuleReferences []map[string]interface{} `json:"AlertRuleReferences,omitempty" xml:"AlertRuleReferences,omitempty" type:"Repeated"`
	// The anomaly evidence object returned on demand, which may contain sensitive SQL statements. The absence of this object does not prove that no anomalies exist.
	//
	// example:
	//
	// {}
	AnomalyEvidence map[string]interface{} `json:"AnomalyEvidence,omitempty" xml:"AnomalyEvidence,omitempty"`
	// The reserved list of template anomaly flags. The absence of this list does not prove that no anomalies exist.
	//
	// example:
	//
	// ["example"]
	AnomalyFlags []*string `json:"AnomalyFlags,omitempty" xml:"AnomalyFlags,omitempty" type:"Repeated"`
	// The reserved field for the 30-day average time to execute the template, in microseconds. The current implementation may not return this field.
	//
	// example:
	//
	// 1
	AverageLatencyMicroseconds30Days *int64 `json:"AverageLatencyMicroseconds30Days,omitempty" xml:"AverageLatencyMicroseconds30Days,omitempty"`
	// The average time to execute the template within the current 7-day window, in microseconds. This can be empty when no duration samples are available.
	//
	// example:
	//
	// 1
	AverageLatencyMicroseconds7Days *int64 `json:"AverageLatencyMicroseconds7Days,omitempty" xml:"AverageLatencyMicroseconds7Days,omitempty"`
	// Indicates whether catalog metadata is available for the window statistics item. A value of false does not negate the window execution metrics for this item.
	//
	// example:
	//
	// false
	CatalogAvailable *bool `json:"CatalogAvailable,omitempty" xml:"CatalogAvailable,omitempty"`
	// The fact coverage mode identifier, which is used to interpret the current data coverage. This does not equate to end-to-end integrity certification.
	//
	// example:
	//
	// coverage-mode-from-response
	CoverageMode *string `json:"CoverageMode,omitempty" xml:"CoverageMode,omitempty"`
	// The earliest time actually covered by the current facts. Do not pad previously uncovered time with zeros.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	CoverageStart *string `json:"CoverageStart,omitempty" xml:"CoverageStart,omitempty"`
	// Indicates whether the template belongs to the top set maintained by the current service. This is not a ranking of all templates in the entire instance.
	//
	// example:
	//
	// true
	CurrentTop *bool `json:"CurrentTop,omitempty" xml:"CurrentTop,omitempty"`
	// The name of the primary database. The request uses equality filtering. If the returned value is empty, do not substitute it with another database.
	//
	// example:
	//
	// example_db
	DatabaseName *string `json:"DatabaseName,omitempty" xml:"DatabaseName,omitempty"`
	// The reserved 30-day error count field. The current implementation may not return this field.
	//
	// example:
	//
	// 1
	ErrorCount30Days *int64 `json:"ErrorCount30Days,omitempty" xml:"ErrorCount30Days,omitempty"`
	// The number of erroneous SQL executions within the current 7-day fact window.
	//
	// example:
	//
	// 1
	ErrorCount7Days *int64 `json:"ErrorCount7Days,omitempty" xml:"ErrorCount7Days,omitempty"`
	// The reserved 30-day error rate field. The current implementation may not return this field.
	//
	// example:
	//
	// example
	ErrorRate30Days *string `json:"ErrorRate30Days,omitempty" xml:"ErrorRate30Days,omitempty"`
	// The ratio of the error count to the number of times the database will execute the template, represented as a decimal character string, not a percentage. Multiply by 100 to display as a percentage.
	//
	// example:
	//
	// 0.0100000000
	ErrorRate7Days *string `json:"ErrorRate7Days,omitempty" xml:"ErrorRate7Days,omitempty"`
	// The reserved field for the 30-day count of times the database will execute the template. The current standard catalog relies on the 7-day field and does not treat a missing value as 0.
	//
	// example:
	//
	// 1
	ExecutionCount30Days *int64 `json:"ExecutionCount30Days,omitempty" xml:"ExecutionCount30Days,omitempty"`
	// The number of SQL executions within the current 7-day fact window. For actual coverage, refer to UsageWindowStart, UsageWindowEnd, CoverageStart, and FactsAsOf.
	//
	// example:
	//
	// 1
	ExecutionCount7Days *int64 `json:"ExecutionCount7Days,omitempty" xml:"ExecutionCount7Days,omitempty"`
	// The reserved field for the cumulative count of times the database will execute the template. The current standard catalog does not guarantee the return of cumulative values.
	//
	// example:
	//
	// 1
	ExecutionCountTotal *int64 `json:"ExecutionCountTotal,omitempty" xml:"ExecutionCountTotal,omitempty"`
	// The statistical cutoff time for the current template facts, in ISO 8601 format. A missing value indicates that the statistical watermark is unknown.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	FactsAsOf *string `json:"FactsAsOf,omitempty" xml:"FactsAsOf,omitempty"`
	// The time when the catalog first observed this template, in ISO 8601 format. This is not guaranteed to be the historical first execution time.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	FirstSeenAt *string `json:"FirstSeenAt,omitempty" xml:"FirstSeenAt,omitempty"`
	// The time when the catalog last observed this template, in ISO 8601 format.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	LastSeenAt *string `json:"LastSeenAt,omitempty" xml:"LastSeenAt,omitempty"`
	// The number of samples involved in latency statistics within the current 7-day window. This does not necessarily equal the total number of executions.
	//
	// example:
	//
	// 1
	LatencySampleCount7Days *int64 `json:"LatencySampleCount7Days,omitempty" xml:"LatencySampleCount7Days,omitempty"`
	// The user-confirmed or revised profile object. Pass an empty object to clear the manual profile. Dynamic members may be JSON strings, and consumers must process them according to their value types.
	//
	// example:
	//
	// {}
	ManualProfile map[string]interface{} `json:"ManualProfile,omitempty" xml:"ManualProfile,omitempty"`
	// The reserved field for the 30-day maximum time to execute the template, in microseconds. The current implementation may not return this field.
	//
	// example:
	//
	// 1
	MaximumLatencyMicroseconds30Days *int64 `json:"MaximumLatencyMicroseconds30Days,omitempty" xml:"MaximumLatencyMicroseconds30Days,omitempty"`
	// The maximum time to execute the template within the current 7-day window, in microseconds.
	//
	// example:
	//
	// 1
	MaximumLatencyMicroseconds7Days *int64 `json:"MaximumLatencyMicroseconds7Days,omitempty" xml:"MaximumLatencyMicroseconds7Days,omitempty"`
	// The reserved 30-day P95 latency field, in microseconds. The current implementation may not return this field.
	//
	// example:
	//
	// 1
	P95LatencyMicroseconds30Days *int64 `json:"P95LatencyMicroseconds30Days,omitempty" xml:"P95LatencyMicroseconds30Days,omitempty"`
	// The reserved 7-day P95 latency field, in microseconds. This is empty when no valid percentiles are available, and is not replaced by the average or maximum value.
	//
	// example:
	//
	// 1
	P95LatencyMicroseconds7Days *int64 `json:"P95LatencyMicroseconds7Days,omitempty" xml:"P95LatencyMicroseconds7Days,omitempty"`
	// The reserved 7-day P99 latency field, in microseconds. This is empty when no valid percentiles are available.
	//
	// example:
	//
	// 1
	P99LatencyMicroseconds7Days *int64 `json:"P99LatencyMicroseconds7Days,omitempty" xml:"P99LatencyMicroseconds7Days,omitempty"`
	// The reserved parameter profile digest field. The current implementation may not return this field.
	//
	// example:
	//
	// example
	ParameterHash *string `json:"ParameterHash,omitempty" xml:"ParameterHash,omitempty"`
	// The reserved parameter profile version field. The current implementation may not return this field.
	//
	// example:
	//
	// example
	ParameterVersion *string `json:"ParameterVersion,omitempty" xml:"ParameterVersion,omitempty"`
	// The AI-generated profile object. This can be empty when no profile is available. The object members have a dynamic structure and cannot be treated as verified business or execution plan facts.
	//
	// example:
	//
	// {}
	Profile map[string]interface{} `json:"Profile,omitempty" xml:"Profile,omitempty"`
	// The profile status, such as NONE, PENDING, PROCESSING, READY, or FAILED. NONE indicates that no profile is available. READY does not mean that the SQL statement has been optimized.
	//
	// example:
	//
	// READY
	ProfileStatus *string `json:"ProfileStatus,omitempty" xml:"ProfileStatus,omitempty"`
	// The identifier of the currently visible profiling task. This may be empty and is not equivalent to the instance switch task ID.
	//
	// example:
	//
	// 00000000-0000-0000-0000-000000000001
	ProfileTaskId *string `json:"ProfileTaskId,omitempty" xml:"ProfileTaskId,omitempty"`
	// The current version of the profile and user edits. During modifications, use the recently read version as ExpectedProfileVersion.
	//
	// example:
	//
	// 1
	ProfileVersion *int64 `json:"ProfileVersion,omitempty" xml:"ProfileVersion,omitempty"`
	// The representative SQL sample, returned only on demand. A single sample cannot prove that all executions are identical.
	//
	// example:
	//
	// SELECT id FROM example_table WHERE id = 1
	RepresentativeSQL *string `json:"RepresentativeSQL,omitempty" xml:"RepresentativeSQL,omitempty"`
	// The reserved 30-day total rows examined field. The current implementation may not return this field.
	//
	// example:
	//
	// 1
	RowsExamined30Days *int64 `json:"RowsExamined30Days,omitempty" xml:"RowsExamined30Days,omitempty"`
	// The total number of rows examined within the current 7-day window, not the average number of rows examined.
	//
	// example:
	//
	// 1
	RowsExamined7Days *int64 `json:"RowsExamined7Days,omitempty" xml:"RowsExamined7Days,omitempty"`
	// The available native SQL digest, which may be empty. Do not reverse-engineer this value from the TemplateId.
	//
	// example:
	//
	// aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
	SQLDigest *string `json:"SQLDigest,omitempty" xml:"SQLDigest,omitempty"`
	// The SQL type, such as SELECT. In the standard catalog mode, this is used for equality filtering. The window mode does not accept this filter condition.
	//
	// example:
	//
	// SELECT
	SQLType *string `json:"SQLType,omitempty" xml:"SQLType,omitempty"`
	// The source watermark for the current template facts, in ISO 8601 format. A missing value indicates that the watermark is unknown.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	SourceCompleteThrough *string `json:"SourceCompleteThrough,omitempty" xml:"SourceCompleteThrough,omitempty"`
	// The source snapshot identifier corresponding to the template facts.
	//
	// example:
	//
	// example
	SourceSnapshotId *string `json:"SourceSnapshotId,omitempty" xml:"SourceSnapshotId,omitempty"`
	// The native table name text. The original value on the data lake side is retained. Completeness is not guaranteed, and the value is not split by commas.
	//
	// example:
	//
	// example_table
	TableList *string `json:"TableList,omitempty" xml:"TableList,omitempty"`
	// The list of table names referenced by historical SQL statements. This does not prove that the tables currently exist, nor is it a complete list of tables in the instance.
	//
	// example:
	//
	// ["example_table"]
	TableNames []*string `json:"TableNames,omitempty" xml:"TableNames,omitempty" type:"Repeated"`
	// The list of user tags. This must be provided during modifications. A maximum of 20 tags are allowed. Each tag must be 1 to 64 UTF-8 bytes in length after leading and trailing whitespaces are removed. Pass an empty array to clear the tags.
	//
	// example:
	//
	// ["example"]
	Tags []*string `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
	// The SQL template identifier, in the format of t2_ followed by 64 lowercase hexadecimal characters. Obtain this value from the template list of the current instance.
	//
	// example:
	//
	// t2_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
	// The parameterized SQL template body. This is returned only when IncludeSQL is explicitly enabled in the allowed request mode. It may contain business-sensitive information.
	//
	// example:
	//
	// SELECT id FROM example_table WHERE id = ?
	TemplateSQL *string `json:"TemplateSQL,omitempty" xml:"TemplateSQL,omitempty"`
	// The reserved field for the UTF-8 byte count of the full template body. The current implementation may not return this field.
	//
	// example:
	//
	// 1
	TemplateSQLFullBytes *int64 `json:"TemplateSQLFullBytes,omitempty" xml:"TemplateSQLFullBytes,omitempty"`
	// The reserved template body digest field. The current implementation may not return this field. Do not fabricate this value on the client side.
	//
	// example:
	//
	// example
	TemplateSQLSHA256 *string `json:"TemplateSQLSHA256,omitempty" xml:"TemplateSQLSHA256,omitempty"`
	// The reserved field for the UTF-8 byte count of the stored template body. The current implementation may not return this field.
	//
	// example:
	//
	// 1
	TemplateSQLStoredBytes *int64 `json:"TemplateSQLStoredBytes,omitempty" xml:"TemplateSQLStoredBytes,omitempty"`
	// The reserved truncation flag for the template body. The absence of this field does not equate to false.
	//
	// example:
	//
	// false
	TemplateSQLTruncated *bool `json:"TemplateSQLTruncated,omitempty" xml:"TemplateSQLTruncated,omitempty"`
	// The references to associated SQL throttling rules. The dynamic object is not an authorization or parameter for creating throttling rules.
	//
	// example:
	//
	// [{}]
	ThrottleRuleReferences []map[string]interface{} `json:"ThrottleRuleReferences,omitempty" xml:"ThrottleRuleReferences,omitempty" type:"Repeated"`
	// The reserved template update version field. The current implementation may not return this field. Do not infer that the template has not been updated based on its absence.
	//
	// example:
	//
	// 1
	UpdatedGeneration *int64 `json:"UpdatedGeneration,omitempty" xml:"UpdatedGeneration,omitempty"`
	// The end time of the template statistics fact window in ISO 8601 format. This end time is exclusive.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	UsageWindowEnd *string `json:"UsageWindowEnd,omitempty" xml:"UsageWindowEnd,omitempty"`
	// The start time of the template statistics fact window in ISO 8601 format.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	UsageWindowStart *string `json:"UsageWindowStart,omitempty" xml:"UsageWindowStart,omitempty"`
}

func (s DescribeSQLCatalogTemplateResponseBodyTemplate) String() string {
	return dara.Prettify(s)
}

func (s DescribeSQLCatalogTemplateResponseBodyTemplate) GoString() string {
	return s.String()
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetAffectedRows30Days() *int64 {
	return s.AffectedRows30Days
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetAffectedRows7Days() *int64 {
	return s.AffectedRows7Days
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetAlertRuleReferences() []map[string]interface{} {
	return s.AlertRuleReferences
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetAnomalyEvidence() map[string]interface{} {
	return s.AnomalyEvidence
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetAnomalyFlags() []*string {
	return s.AnomalyFlags
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetAverageLatencyMicroseconds30Days() *int64 {
	return s.AverageLatencyMicroseconds30Days
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetAverageLatencyMicroseconds7Days() *int64 {
	return s.AverageLatencyMicroseconds7Days
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetCatalogAvailable() *bool {
	return s.CatalogAvailable
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetCoverageMode() *string {
	return s.CoverageMode
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetCoverageStart() *string {
	return s.CoverageStart
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetCurrentTop() *bool {
	return s.CurrentTop
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetDatabaseName() *string {
	return s.DatabaseName
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetErrorCount30Days() *int64 {
	return s.ErrorCount30Days
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetErrorCount7Days() *int64 {
	return s.ErrorCount7Days
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetErrorRate30Days() *string {
	return s.ErrorRate30Days
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetErrorRate7Days() *string {
	return s.ErrorRate7Days
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetExecutionCount30Days() *int64 {
	return s.ExecutionCount30Days
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetExecutionCount7Days() *int64 {
	return s.ExecutionCount7Days
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetExecutionCountTotal() *int64 {
	return s.ExecutionCountTotal
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetFactsAsOf() *string {
	return s.FactsAsOf
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetFirstSeenAt() *string {
	return s.FirstSeenAt
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetLastSeenAt() *string {
	return s.LastSeenAt
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetLatencySampleCount7Days() *int64 {
	return s.LatencySampleCount7Days
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetManualProfile() map[string]interface{} {
	return s.ManualProfile
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetMaximumLatencyMicroseconds30Days() *int64 {
	return s.MaximumLatencyMicroseconds30Days
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetMaximumLatencyMicroseconds7Days() *int64 {
	return s.MaximumLatencyMicroseconds7Days
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetP95LatencyMicroseconds30Days() *int64 {
	return s.P95LatencyMicroseconds30Days
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetP95LatencyMicroseconds7Days() *int64 {
	return s.P95LatencyMicroseconds7Days
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetP99LatencyMicroseconds7Days() *int64 {
	return s.P99LatencyMicroseconds7Days
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetParameterHash() *string {
	return s.ParameterHash
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetParameterVersion() *string {
	return s.ParameterVersion
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetProfile() map[string]interface{} {
	return s.Profile
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetProfileStatus() *string {
	return s.ProfileStatus
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetProfileTaskId() *string {
	return s.ProfileTaskId
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetProfileVersion() *int64 {
	return s.ProfileVersion
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetRepresentativeSQL() *string {
	return s.RepresentativeSQL
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetRowsExamined30Days() *int64 {
	return s.RowsExamined30Days
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetRowsExamined7Days() *int64 {
	return s.RowsExamined7Days
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetSQLDigest() *string {
	return s.SQLDigest
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetSQLType() *string {
	return s.SQLType
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetSourceCompleteThrough() *string {
	return s.SourceCompleteThrough
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetSourceSnapshotId() *string {
	return s.SourceSnapshotId
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetTableList() *string {
	return s.TableList
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetTableNames() []*string {
	return s.TableNames
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetTags() []*string {
	return s.Tags
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetTemplateId() *string {
	return s.TemplateId
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetTemplateSQL() *string {
	return s.TemplateSQL
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetTemplateSQLFullBytes() *int64 {
	return s.TemplateSQLFullBytes
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetTemplateSQLSHA256() *string {
	return s.TemplateSQLSHA256
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetTemplateSQLStoredBytes() *int64 {
	return s.TemplateSQLStoredBytes
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetTemplateSQLTruncated() *bool {
	return s.TemplateSQLTruncated
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetThrottleRuleReferences() []map[string]interface{} {
	return s.ThrottleRuleReferences
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetUpdatedGeneration() *int64 {
	return s.UpdatedGeneration
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetUsageWindowEnd() *string {
	return s.UsageWindowEnd
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) GetUsageWindowStart() *string {
	return s.UsageWindowStart
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetAffectedRows30Days(v int64) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.AffectedRows30Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetAffectedRows7Days(v int64) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.AffectedRows7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetAlertRuleReferences(v []map[string]interface{}) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.AlertRuleReferences = v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetAnomalyEvidence(v map[string]interface{}) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.AnomalyEvidence = v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetAnomalyFlags(v []*string) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.AnomalyFlags = v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetAverageLatencyMicroseconds30Days(v int64) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.AverageLatencyMicroseconds30Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetAverageLatencyMicroseconds7Days(v int64) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.AverageLatencyMicroseconds7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetCatalogAvailable(v bool) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.CatalogAvailable = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetCoverageMode(v string) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.CoverageMode = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetCoverageStart(v string) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.CoverageStart = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetCurrentTop(v bool) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.CurrentTop = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetDatabaseName(v string) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.DatabaseName = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetErrorCount30Days(v int64) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.ErrorCount30Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetErrorCount7Days(v int64) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.ErrorCount7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetErrorRate30Days(v string) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.ErrorRate30Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetErrorRate7Days(v string) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.ErrorRate7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetExecutionCount30Days(v int64) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.ExecutionCount30Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetExecutionCount7Days(v int64) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.ExecutionCount7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetExecutionCountTotal(v int64) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.ExecutionCountTotal = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetFactsAsOf(v string) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.FactsAsOf = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetFirstSeenAt(v string) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.FirstSeenAt = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetLastSeenAt(v string) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.LastSeenAt = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetLatencySampleCount7Days(v int64) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.LatencySampleCount7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetManualProfile(v map[string]interface{}) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.ManualProfile = v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetMaximumLatencyMicroseconds30Days(v int64) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.MaximumLatencyMicroseconds30Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetMaximumLatencyMicroseconds7Days(v int64) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.MaximumLatencyMicroseconds7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetP95LatencyMicroseconds30Days(v int64) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.P95LatencyMicroseconds30Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetP95LatencyMicroseconds7Days(v int64) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.P95LatencyMicroseconds7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetP99LatencyMicroseconds7Days(v int64) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.P99LatencyMicroseconds7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetParameterHash(v string) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.ParameterHash = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetParameterVersion(v string) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.ParameterVersion = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetProfile(v map[string]interface{}) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.Profile = v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetProfileStatus(v string) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.ProfileStatus = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetProfileTaskId(v string) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.ProfileTaskId = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetProfileVersion(v int64) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.ProfileVersion = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetRepresentativeSQL(v string) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.RepresentativeSQL = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetRowsExamined30Days(v int64) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.RowsExamined30Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetRowsExamined7Days(v int64) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.RowsExamined7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetSQLDigest(v string) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.SQLDigest = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetSQLType(v string) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.SQLType = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetSourceCompleteThrough(v string) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.SourceCompleteThrough = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetSourceSnapshotId(v string) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.SourceSnapshotId = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetTableList(v string) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.TableList = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetTableNames(v []*string) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.TableNames = v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetTags(v []*string) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.Tags = v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetTemplateId(v string) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.TemplateId = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetTemplateSQL(v string) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.TemplateSQL = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetTemplateSQLFullBytes(v int64) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.TemplateSQLFullBytes = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetTemplateSQLSHA256(v string) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.TemplateSQLSHA256 = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetTemplateSQLStoredBytes(v int64) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.TemplateSQLStoredBytes = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetTemplateSQLTruncated(v bool) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.TemplateSQLTruncated = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetThrottleRuleReferences(v []map[string]interface{}) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.ThrottleRuleReferences = v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetUpdatedGeneration(v int64) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.UpdatedGeneration = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetUsageWindowEnd(v string) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.UsageWindowEnd = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) SetUsageWindowStart(v string) *DescribeSQLCatalogTemplateResponseBodyTemplate {
	s.UsageWindowStart = &v
	return s
}

func (s *DescribeSQLCatalogTemplateResponseBodyTemplate) Validate() error {
	return dara.Validate(s)
}
