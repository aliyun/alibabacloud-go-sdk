// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSQLCatalogTemplatesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDataCompleteness(v *DescribeSQLCatalogTemplatesResponseBodyDataCompleteness) *DescribeSQLCatalogTemplatesResponseBody
	GetDataCompleteness() *DescribeSQLCatalogTemplatesResponseBodyDataCompleteness
	SetGeneration(v int64) *DescribeSQLCatalogTemplatesResponseBody
	GetGeneration() *int64
	SetLatestSourceCompleteThrough(v string) *DescribeSQLCatalogTemplatesResponseBody
	GetLatestSourceCompleteThrough() *string
	SetLatestSourceSnapshotId(v string) *DescribeSQLCatalogTemplatesResponseBody
	GetLatestSourceSnapshotId() *string
	SetNextToken(v string) *DescribeSQLCatalogTemplatesResponseBody
	GetNextToken() *string
	SetNormalizerVersion(v string) *DescribeSQLCatalogTemplatesResponseBody
	GetNormalizerVersion() *string
	SetRequestId(v string) *DescribeSQLCatalogTemplatesResponseBody
	GetRequestId() *string
	SetStatisticsWindow(v string) *DescribeSQLCatalogTemplatesResponseBody
	GetStatisticsWindow() *string
	SetTemplates(v []*DescribeSQLCatalogTemplatesResponseBodyTemplates) *DescribeSQLCatalogTemplatesResponseBody
	GetTemplates() []*DescribeSQLCatalogTemplatesResponseBodyTemplates
	SetTimeBucketInterval(v string) *DescribeSQLCatalogTemplatesResponseBody
	GetTimeBucketInterval() *string
	SetTrendPoints(v []*DescribeSQLCatalogTemplatesResponseBodyTrendPoints) *DescribeSQLCatalogTemplatesResponseBody
	GetTrendPoints() []*DescribeSQLCatalogTemplatesResponseBodyTrendPoints
	SetTrendTemplates(v []*DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) *DescribeSQLCatalogTemplatesResponseBody
	GetTrendTemplates() []*DescribeSQLCatalogTemplatesResponseBodyTrendTemplates
	SetWindowEndTime(v string) *DescribeSQLCatalogTemplatesResponseBody
	GetWindowEndTime() *string
	SetWindowStartTime(v string) *DescribeSQLCatalogTemplatesResponseBody
	GetWindowStartTime() *string
}

type DescribeSQLCatalogTemplatesResponseBody struct {
	// The data watermark and completeness status for this read operation. This only describes the visible commit range and does not prove zero data loss at the source.
	//
	// example:
	//
	// {"Status":"READY","CompleteThrough":"2026-12-01T00:00:00Z"}
	DataCompleteness *DescribeSQLCatalogTemplatesResponseBodyDataCompleteness `json:"DataCompleteness,omitempty" xml:"DataCompleteness,omitempty" type:"Struct"`
	// The catalog release version for this read operation, which is used to interpret the version and pagination consistency of template facts.
	//
	// example:
	//
	// 1
	Generation *int64 `json:"Generation,omitempty" xml:"Generation,omitempty"`
	// The source commit watermark for the template facts in ISO 8601 format. This is not a proof of end-to-end zero data loss from the source to the data lake.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	LatestSourceCompleteThrough *string `json:"LatestSourceCompleteThrough,omitempty" xml:"LatestSourceCompleteThrough,omitempty"`
	// The source snapshot identifier corresponding to the currently published template facts. This identifier cannot be parsed by the client.
	//
	// example:
	//
	// example
	LatestSourceSnapshotId *string `json:"LatestSourceSnapshotId,omitempty" xml:"LatestSourceSnapshotId,omitempty"`
	// The opaque cursor for the next page. To retrieve the next page, keep all other parameters identical and replace only this value. An empty value indicates that the read view is fully consumed. If the cursor expires, restart the query from the first page.
	//
	// example:
	//
	// opaque-token-from-previous-response
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The SQL template normalization rule version. Template identifiers or text may change after an upgrade.
	//
	// example:
	//
	// normalizer-version-from-response
	NormalizerVersion *string `json:"NormalizerVersion,omitempty" xml:"NormalizerVersion,omitempty"`
	// The request ID used for troubleshooting. This is not an asynchronous task ID.
	//
	// example:
	//
	// 00000000-0000-0000-0000-000000000000
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The statistics mode. ROLLING_7_DAYS represents the catalog fact window, and QUERY_RANGE represents the user-specified time window. Do not mix metrics between modes.
	//
	// example:
	//
	// ROLLING_7_DAYS
	StatisticsWindow *string `json:"StatisticsWindow,omitempty" xml:"StatisticsWindow,omitempty"`
	// The list of SQL template profiles. The list does not return the template text or anomaly evidence.
	//
	// example:
	//
	// [{"TemplateId":"t2_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","TemplateSQLSHA256":"example","TemplateSQLFullBytes":1,"TemplateSQLStoredBytes":1,"TemplateSQLTruncated":false,"SQLType":"SELECT","DatabaseName":"example_db","TableNames":["example_table"],"ParameterVersion":"example","ParameterHash":"example","ExecutionCountTotal":1,"ExecutionCount30Days":1,"UsageWindowStart":"2026-12-01T00:00:00Z","UsageWindowEnd":"2026-12-01T00:00:00Z","ErrorCount30Days":1,"ErrorRate30Days":"example","AverageLatencyMicroseconds30Days":1,"MaximumLatencyMicroseconds30Days":1,"P95LatencyMicroseconds30Days":1,"RowsExamined30Days":1,"AffectedRows30Days":1,"FirstSeenAt":"2026-12-01T00:00:00Z","LastSeenAt":"2026-12-01T00:00:00Z","AnomalyFlags":["example"],"SourceSnapshotId":"example","SourceCompleteThrough":"2026-12-01T00:00:00Z","UpdatedGeneration":1,"ExecutionCount7Days":1,"ErrorCount7Days":1,"ErrorRate7Days":"0.0100000000","LatencySampleCount7Days":1,"AverageLatencyMicroseconds7Days":1,"MaximumLatencyMicroseconds7Days":1,"P95LatencyMicroseconds7Days":1,"P99LatencyMicroseconds7Days":1,"RowsExamined7Days":1,"AffectedRows7Days":1,"FactsAsOf":"2026-12-01T00:00:00Z","CoverageStart":"2026-12-01T00:00:00Z","CoverageMode":"coverage-mode-from-response","CurrentTop":true,"ProfileStatus":"READY","ProfileTaskId":"00000000-0000-0000-0000-000000000001","Profile":{},"ManualProfile":{},"Tags":["example"],"ThrottleRuleReferences":[{}],"AlertRuleReferences":[{}],"ProfileVersion":1,"SQLDigest":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","TemplateSQL":"SELECT id FROM example_table WHERE id = ?","CatalogAvailable":false,"WindowMetrics":{"ExecutionCount":1,"ErrorCount":1,"AverageLatencyMicroseconds":1,"MaximumLatencyMicroseconds":1,"RowsExamined":1},"TableList":"example_table"}]
	Templates []*DescribeSQLCatalogTemplatesResponseBodyTemplates `json:"Templates,omitempty" xml:"Templates,omitempty" type:"Repeated"`
	// The window trend granularity. Valid values: 1m, 5m, 15m, 1h, 6h, and 1d. If this parameter is omitted, the service selects a granularity that meets the data point budget.
	//
	// example:
	//
	// 1h
	TimeBucketInterval *string `json:"TimeBucketInterval,omitempty" xml:"TimeBucketInterval,omitempty"`
	// The trend time buckets for the template. The standard mode uses existing calendar-day facts, and the window mode uses the specified time window. Missing coverage cannot be filled with zeros.
	//
	// example:
	//
	// [{"TemplateId":"t2_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","BucketStart":"2026-12-01T00:00:00Z","ExecutionCount":1}]
	TrendPoints []*DescribeSQLCatalogTemplatesResponseBodyTrendPoints `json:"TrendPoints,omitempty" xml:"TrendPoints,omitempty" type:"Repeated"`
	// The fixed top 5 members selected by total execution count across the full window, independent of ranking metrics.
	//
	// example:
	//
	// [{"TemplateId":"t2_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","TemplateSQLSHA256":"example","TemplateSQLFullBytes":1,"TemplateSQLStoredBytes":1,"TemplateSQLTruncated":false,"SQLType":"SELECT","DatabaseName":"example_db","TableNames":["example_table"],"ParameterVersion":"example","ParameterHash":"example","ExecutionCountTotal":1,"ExecutionCount30Days":1,"UsageWindowStart":"2026-12-01T00:00:00Z","UsageWindowEnd":"2026-12-01T00:00:00Z","ErrorCount30Days":1,"ErrorRate30Days":"example","AverageLatencyMicroseconds30Days":1,"MaximumLatencyMicroseconds30Days":1,"P95LatencyMicroseconds30Days":1,"RowsExamined30Days":1,"AffectedRows30Days":1,"FirstSeenAt":"2026-12-01T00:00:00Z","LastSeenAt":"2026-12-01T00:00:00Z","AnomalyFlags":["example"],"SourceSnapshotId":"example","SourceCompleteThrough":"2026-12-01T00:00:00Z","UpdatedGeneration":1,"ExecutionCount7Days":1,"ErrorCount7Days":1,"ErrorRate7Days":"0.0100000000","LatencySampleCount7Days":1,"AverageLatencyMicroseconds7Days":1,"MaximumLatencyMicroseconds7Days":1,"P95LatencyMicroseconds7Days":1,"P99LatencyMicroseconds7Days":1,"RowsExamined7Days":1,"AffectedRows7Days":1,"FactsAsOf":"2026-12-01T00:00:00Z","CoverageStart":"2026-12-01T00:00:00Z","CoverageMode":"coverage-mode-from-response","CurrentTop":true,"ProfileStatus":"READY","ProfileTaskId":"00000000-0000-0000-0000-000000000001","Profile":{},"ManualProfile":{},"Tags":["example"],"ThrottleRuleReferences":[{}],"AlertRuleReferences":[{}],"ProfileVersion":1,"SQLDigest":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","CatalogAvailable":false,"TemplateSQL":"SELECT id FROM example_table WHERE id = ?","WindowMetrics":{"ExecutionCount":1,"ErrorCount":1,"AverageLatencyMicroseconds":1,"MaximumLatencyMicroseconds":1,"RowsExamined":1}}]
	TrendTemplates []*DescribeSQLCatalogTemplatesResponseBodyTrendTemplates `json:"TrendTemplates,omitempty" xml:"TrendTemplates,omitempty" type:"Repeated"`
	// The end time of the current analysis window in ISO 8601 format. This end time is exclusive.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	WindowEndTime *string `json:"WindowEndTime,omitempty" xml:"WindowEndTime,omitempty"`
	// The start time of the current analysis window in ISO 8601 format. This field can be empty.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	WindowStartTime *string `json:"WindowStartTime,omitempty" xml:"WindowStartTime,omitempty"`
}

func (s DescribeSQLCatalogTemplatesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeSQLCatalogTemplatesResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeSQLCatalogTemplatesResponseBody) GetDataCompleteness() *DescribeSQLCatalogTemplatesResponseBodyDataCompleteness {
	return s.DataCompleteness
}

func (s *DescribeSQLCatalogTemplatesResponseBody) GetGeneration() *int64 {
	return s.Generation
}

func (s *DescribeSQLCatalogTemplatesResponseBody) GetLatestSourceCompleteThrough() *string {
	return s.LatestSourceCompleteThrough
}

func (s *DescribeSQLCatalogTemplatesResponseBody) GetLatestSourceSnapshotId() *string {
	return s.LatestSourceSnapshotId
}

func (s *DescribeSQLCatalogTemplatesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeSQLCatalogTemplatesResponseBody) GetNormalizerVersion() *string {
	return s.NormalizerVersion
}

func (s *DescribeSQLCatalogTemplatesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeSQLCatalogTemplatesResponseBody) GetStatisticsWindow() *string {
	return s.StatisticsWindow
}

func (s *DescribeSQLCatalogTemplatesResponseBody) GetTemplates() []*DescribeSQLCatalogTemplatesResponseBodyTemplates {
	return s.Templates
}

func (s *DescribeSQLCatalogTemplatesResponseBody) GetTimeBucketInterval() *string {
	return s.TimeBucketInterval
}

func (s *DescribeSQLCatalogTemplatesResponseBody) GetTrendPoints() []*DescribeSQLCatalogTemplatesResponseBodyTrendPoints {
	return s.TrendPoints
}

func (s *DescribeSQLCatalogTemplatesResponseBody) GetTrendTemplates() []*DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	return s.TrendTemplates
}

func (s *DescribeSQLCatalogTemplatesResponseBody) GetWindowEndTime() *string {
	return s.WindowEndTime
}

func (s *DescribeSQLCatalogTemplatesResponseBody) GetWindowStartTime() *string {
	return s.WindowStartTime
}

func (s *DescribeSQLCatalogTemplatesResponseBody) SetDataCompleteness(v *DescribeSQLCatalogTemplatesResponseBodyDataCompleteness) *DescribeSQLCatalogTemplatesResponseBody {
	s.DataCompleteness = v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBody) SetGeneration(v int64) *DescribeSQLCatalogTemplatesResponseBody {
	s.Generation = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBody) SetLatestSourceCompleteThrough(v string) *DescribeSQLCatalogTemplatesResponseBody {
	s.LatestSourceCompleteThrough = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBody) SetLatestSourceSnapshotId(v string) *DescribeSQLCatalogTemplatesResponseBody {
	s.LatestSourceSnapshotId = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBody) SetNextToken(v string) *DescribeSQLCatalogTemplatesResponseBody {
	s.NextToken = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBody) SetNormalizerVersion(v string) *DescribeSQLCatalogTemplatesResponseBody {
	s.NormalizerVersion = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBody) SetRequestId(v string) *DescribeSQLCatalogTemplatesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBody) SetStatisticsWindow(v string) *DescribeSQLCatalogTemplatesResponseBody {
	s.StatisticsWindow = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBody) SetTemplates(v []*DescribeSQLCatalogTemplatesResponseBodyTemplates) *DescribeSQLCatalogTemplatesResponseBody {
	s.Templates = v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBody) SetTimeBucketInterval(v string) *DescribeSQLCatalogTemplatesResponseBody {
	s.TimeBucketInterval = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBody) SetTrendPoints(v []*DescribeSQLCatalogTemplatesResponseBodyTrendPoints) *DescribeSQLCatalogTemplatesResponseBody {
	s.TrendPoints = v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBody) SetTrendTemplates(v []*DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) *DescribeSQLCatalogTemplatesResponseBody {
	s.TrendTemplates = v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBody) SetWindowEndTime(v string) *DescribeSQLCatalogTemplatesResponseBody {
	s.WindowEndTime = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBody) SetWindowStartTime(v string) *DescribeSQLCatalogTemplatesResponseBody {
	s.WindowStartTime = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBody) Validate() error {
	if s.DataCompleteness != nil {
		if err := s.DataCompleteness.Validate(); err != nil {
			return err
		}
	}
	if s.Templates != nil {
		for _, item := range s.Templates {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.TrendPoints != nil {
		for _, item := range s.TrendPoints {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.TrendTemplates != nil {
		for _, item := range s.TrendTemplates {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSQLCatalogTemplatesResponseBodyDataCompleteness struct {
	// The data watermark in ISO 8601 format. The entire window cannot be considered complete if this timestamp is earlier than the request end time.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	CompleteThrough *string `json:"CompleteThrough,omitempty" xml:"CompleteThrough,omitempty"`
	// The current data completeness status. Combine this with CompleteThrough to determine the window coverage. The status itself does not prove end-to-end zero data loss.
	//
	// example:
	//
	// READY
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s DescribeSQLCatalogTemplatesResponseBodyDataCompleteness) String() string {
	return dara.Prettify(s)
}

func (s DescribeSQLCatalogTemplatesResponseBodyDataCompleteness) GoString() string {
	return s.String()
}

func (s *DescribeSQLCatalogTemplatesResponseBodyDataCompleteness) GetCompleteThrough() *string {
	return s.CompleteThrough
}

func (s *DescribeSQLCatalogTemplatesResponseBodyDataCompleteness) GetStatus() *string {
	return s.Status
}

func (s *DescribeSQLCatalogTemplatesResponseBodyDataCompleteness) SetCompleteThrough(v string) *DescribeSQLCatalogTemplatesResponseBodyDataCompleteness {
	s.CompleteThrough = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyDataCompleteness) SetStatus(v string) *DescribeSQLCatalogTemplatesResponseBodyDataCompleteness {
	s.Status = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyDataCompleteness) Validate() error {
	return dara.Validate(s)
}

type DescribeSQLCatalogTemplatesResponseBodyTemplates struct {
	// The reserved 30-day total affected rows field. The current implementation may not return this field.
	//
	// example:
	//
	// 1
	AffectedRows30Days *int64 `json:"AffectedRows30Days,omitempty" xml:"AffectedRows30Days,omitempty"`
	// The total number of affected rows in the current 7-day window.
	//
	// example:
	//
	// 1
	AffectedRows7Days *int64 `json:"AffectedRows7Days,omitempty" xml:"AffectedRows7Days,omitempty"`
	// The references to associated alert rules. The absence of this field or an empty list only indicates that no associated items are returned in this request.
	//
	// example:
	//
	// [{}]
	AlertRuleReferences []map[string]interface{} `json:"AlertRuleReferences,omitempty" xml:"AlertRuleReferences,omitempty" type:"Repeated"`
	// The reserved list of template anomaly flags. The absence of this list does not prove that there are no anomalies.
	//
	// example:
	//
	// ["example"]
	AnomalyFlags []*string `json:"AnomalyFlags,omitempty" xml:"AnomalyFlags,omitempty" type:"Repeated"`
	// The reserved 30-day average execution duration field in microseconds. The current implementation may not return this field.
	//
	// example:
	//
	// 1
	AverageLatencyMicroseconds30Days *int64 `json:"AverageLatencyMicroseconds30Days,omitempty" xml:"AverageLatencyMicroseconds30Days,omitempty"`
	// The average execution duration in the current 7-day window in microseconds. This field can be empty when there are no duration samples.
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
	// The earliest time actually covered by the current facts. You cannot fill the previously uncovered time with zeros.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	CoverageStart *string `json:"CoverageStart,omitempty" xml:"CoverageStart,omitempty"`
	// Indicates whether the template belongs to the top set maintained by the current service. This is not a ranking of all templates in the instance.
	//
	// example:
	//
	// true
	CurrentTop *bool `json:"CurrentTop,omitempty" xml:"CurrentTop,omitempty"`
	// The primary database name. The request uses equality filtering. If the returned value is empty, you cannot substitute it with another database.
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
	// The number of failed SQL executions within the current 7-day fact window.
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
	// The decimal string ratio of the error count to the execution count. This is not a percentage. Multiply by 100 to display it as a percentage.
	//
	// example:
	//
	// 0.0100000000
	ErrorRate7Days *string `json:"ErrorRate7Days,omitempty" xml:"ErrorRate7Days,omitempty"`
	// The reserved 30-day execution count field. The current standard catalog relies on the 7-day field and does not treat the absence of this field as 0.
	//
	// example:
	//
	// 1
	ExecutionCount30Days *int64 `json:"ExecutionCount30Days,omitempty" xml:"ExecutionCount30Days,omitempty"`
	// The number of SQL executions within the current 7-day fact window. For actual coverage, see UsageWindowStart, UsageWindowEnd, CoverageStart, and FactsAsOf.
	//
	// example:
	//
	// 1
	ExecutionCount7Days *int64 `json:"ExecutionCount7Days,omitempty" xml:"ExecutionCount7Days,omitempty"`
	// The reserved cumulative execution count field. The current standard catalog does not guarantee the return of cumulative values.
	//
	// example:
	//
	// 1
	ExecutionCountTotal *int64 `json:"ExecutionCountTotal,omitempty" xml:"ExecutionCountTotal,omitempty"`
	// The statistical cutoff time for the current template facts in ISO 8601 format. The absence of this field indicates that the statistical watermark is unknown.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	FactsAsOf *string `json:"FactsAsOf,omitempty" xml:"FactsAsOf,omitempty"`
	// The time when the catalog first observed this template in ISO 8601 format. This is not guaranteed to be the historical first execution time.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	FirstSeenAt *string `json:"FirstSeenAt,omitempty" xml:"FirstSeenAt,omitempty"`
	// The time when the catalog last observed this template in ISO 8601 format.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	LastSeenAt *string `json:"LastSeenAt,omitempty" xml:"LastSeenAt,omitempty"`
	// The number of samples used for latency statistics in the current 7-day window. This does not necessarily equal the total number of executions.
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
	// The reserved 30-day maximum execution duration field in microseconds. The current implementation may not return this field.
	//
	// example:
	//
	// 1
	MaximumLatencyMicroseconds30Days *int64 `json:"MaximumLatencyMicroseconds30Days,omitempty" xml:"MaximumLatencyMicroseconds30Days,omitempty"`
	// The maximum execution duration in the current 7-day window in microseconds.
	//
	// example:
	//
	// 1
	MaximumLatencyMicroseconds7Days *int64 `json:"MaximumLatencyMicroseconds7Days,omitempty" xml:"MaximumLatencyMicroseconds7Days,omitempty"`
	// The reserved 30-day P95 latency field in microseconds. The current implementation may not return this field.
	//
	// example:
	//
	// 1
	P95LatencyMicroseconds30Days *int64 `json:"P95LatencyMicroseconds30Days,omitempty" xml:"P95LatencyMicroseconds30Days,omitempty"`
	// The reserved 7-day P95 latency field in microseconds. This field is empty when there is no valid percentile and is not replaced by the average or maximum value.
	//
	// example:
	//
	// 1
	P95LatencyMicroseconds7Days *int64 `json:"P95LatencyMicroseconds7Days,omitempty" xml:"P95LatencyMicroseconds7Days,omitempty"`
	// The reserved 7-day P99 latency field in microseconds. This field is empty when there is no valid percentile.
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
	// The AI-generated profile object. This field can be empty when no profile is available. The object members have a dynamic structure and must not be treated as verified business or execution plan facts.
	//
	// example:
	//
	// {}
	Profile map[string]interface{} `json:"Profile,omitempty" xml:"Profile,omitempty"`
	// The profile status, such as NONE, PENDING, PROCESSING, READY, or FAILED. NONE indicates that no profile is available. READY does not mean that the SQL statement is optimized.
	//
	// example:
	//
	// READY
	ProfileStatus *string `json:"ProfileStatus,omitempty" xml:"ProfileStatus,omitempty"`
	// The identifier of the currently visible profile task. This field may be empty and does not equate to the instance switch task ID.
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
	// The reserved 30-day total rows examined field. The current implementation may not return this field.
	//
	// example:
	//
	// 1
	RowsExamined30Days *int64 `json:"RowsExamined30Days,omitempty" xml:"RowsExamined30Days,omitempty"`
	// The total number of rows examined in the current 7-day window. This is not the average number of rows examined.
	//
	// example:
	//
	// 1
	RowsExamined7Days *int64 `json:"RowsExamined7Days,omitempty" xml:"RowsExamined7Days,omitempty"`
	// The available native SQL digest. This field may be empty. You must not reverse-engineer this value from the TemplateId.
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
	// The source watermark for the current template facts in ISO 8601 format. The absence of this field indicates that the watermark is unknown.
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
	// The native table name text. The original value from the data lake is retained. Completeness is not guaranteed, and the value is not split by commas.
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
	// The list of user tags. This field must be provided during modifications. A maximum of 20 tags are allowed. Each tag must be 1 to 64 UTF-8 bytes after leading and trailing whitespaces are removed. Pass an empty array to clear the tags.
	//
	// example:
	//
	// ["example"]
	Tags []*string `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
	// The SQL template identifier, in the format of t2_ followed by 64 lowercase hexadecimal characters. It is obtained from the template list of the current instance.
	//
	// example:
	//
	// t2_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
	// The parameterized SQL template text. This is returned only when IncludeSQL is explicitly enabled in an allowed request mode. This field may contain business-sensitive information.
	//
	// example:
	//
	// SELECT id FROM example_table WHERE id = ?
	TemplateSQL *string `json:"TemplateSQL,omitempty" xml:"TemplateSQL,omitempty"`
	// The reserved full template text UTF-8 byte array field. The current implementation may not return this field.
	//
	// example:
	//
	// 1
	TemplateSQLFullBytes *int64 `json:"TemplateSQLFullBytes,omitempty" xml:"TemplateSQLFullBytes,omitempty"`
	// The reserved template text digest field. The current implementation may not return this field. The client must not fabricate this value.
	//
	// example:
	//
	// example
	TemplateSQLSHA256 *string `json:"TemplateSQLSHA256,omitempty" xml:"TemplateSQLSHA256,omitempty"`
	// The reserved stored template text UTF-8 byte array field. The current implementation may not return this field.
	//
	// example:
	//
	// 1
	TemplateSQLStoredBytes *int64 `json:"TemplateSQLStoredBytes,omitempty" xml:"TemplateSQLStoredBytes,omitempty"`
	// The reserved template text truncation flag. The absence of this field does not equate to false.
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
	// The reserved template update version field. The current implementation may not return this field. You cannot infer that the template is not updated based on the absence of this field.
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
	// The metrics for the user-specified query time window. Interpret these metrics separately from the 7-day catalog fact fields.
	//
	// example:
	//
	// {"ExecutionCount":1,"ErrorCount":1,"AverageLatencyMicroseconds":1,"MaximumLatencyMicroseconds":1,"RowsExamined":1}
	WindowMetrics *DescribeSQLCatalogTemplatesResponseBodyTemplatesWindowMetrics `json:"WindowMetrics,omitempty" xml:"WindowMetrics,omitempty" type:"Struct"`
}

func (s DescribeSQLCatalogTemplatesResponseBodyTemplates) String() string {
	return dara.Prettify(s)
}

func (s DescribeSQLCatalogTemplatesResponseBodyTemplates) GoString() string {
	return s.String()
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetAffectedRows30Days() *int64 {
	return s.AffectedRows30Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetAffectedRows7Days() *int64 {
	return s.AffectedRows7Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetAlertRuleReferences() []map[string]interface{} {
	return s.AlertRuleReferences
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetAnomalyFlags() []*string {
	return s.AnomalyFlags
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetAverageLatencyMicroseconds30Days() *int64 {
	return s.AverageLatencyMicroseconds30Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetAverageLatencyMicroseconds7Days() *int64 {
	return s.AverageLatencyMicroseconds7Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetCatalogAvailable() *bool {
	return s.CatalogAvailable
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetCoverageMode() *string {
	return s.CoverageMode
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetCoverageStart() *string {
	return s.CoverageStart
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetCurrentTop() *bool {
	return s.CurrentTop
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetDatabaseName() *string {
	return s.DatabaseName
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetErrorCount30Days() *int64 {
	return s.ErrorCount30Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetErrorCount7Days() *int64 {
	return s.ErrorCount7Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetErrorRate30Days() *string {
	return s.ErrorRate30Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetErrorRate7Days() *string {
	return s.ErrorRate7Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetExecutionCount30Days() *int64 {
	return s.ExecutionCount30Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetExecutionCount7Days() *int64 {
	return s.ExecutionCount7Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetExecutionCountTotal() *int64 {
	return s.ExecutionCountTotal
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetFactsAsOf() *string {
	return s.FactsAsOf
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetFirstSeenAt() *string {
	return s.FirstSeenAt
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetLastSeenAt() *string {
	return s.LastSeenAt
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetLatencySampleCount7Days() *int64 {
	return s.LatencySampleCount7Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetManualProfile() map[string]interface{} {
	return s.ManualProfile
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetMaximumLatencyMicroseconds30Days() *int64 {
	return s.MaximumLatencyMicroseconds30Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetMaximumLatencyMicroseconds7Days() *int64 {
	return s.MaximumLatencyMicroseconds7Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetP95LatencyMicroseconds30Days() *int64 {
	return s.P95LatencyMicroseconds30Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetP95LatencyMicroseconds7Days() *int64 {
	return s.P95LatencyMicroseconds7Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetP99LatencyMicroseconds7Days() *int64 {
	return s.P99LatencyMicroseconds7Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetParameterHash() *string {
	return s.ParameterHash
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetParameterVersion() *string {
	return s.ParameterVersion
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetProfile() map[string]interface{} {
	return s.Profile
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetProfileStatus() *string {
	return s.ProfileStatus
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetProfileTaskId() *string {
	return s.ProfileTaskId
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetProfileVersion() *int64 {
	return s.ProfileVersion
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetRowsExamined30Days() *int64 {
	return s.RowsExamined30Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetRowsExamined7Days() *int64 {
	return s.RowsExamined7Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetSQLDigest() *string {
	return s.SQLDigest
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetSQLType() *string {
	return s.SQLType
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetSourceCompleteThrough() *string {
	return s.SourceCompleteThrough
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetSourceSnapshotId() *string {
	return s.SourceSnapshotId
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetTableList() *string {
	return s.TableList
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetTableNames() []*string {
	return s.TableNames
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetTags() []*string {
	return s.Tags
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetTemplateId() *string {
	return s.TemplateId
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetTemplateSQL() *string {
	return s.TemplateSQL
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetTemplateSQLFullBytes() *int64 {
	return s.TemplateSQLFullBytes
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetTemplateSQLSHA256() *string {
	return s.TemplateSQLSHA256
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetTemplateSQLStoredBytes() *int64 {
	return s.TemplateSQLStoredBytes
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetTemplateSQLTruncated() *bool {
	return s.TemplateSQLTruncated
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetThrottleRuleReferences() []map[string]interface{} {
	return s.ThrottleRuleReferences
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetUpdatedGeneration() *int64 {
	return s.UpdatedGeneration
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetUsageWindowEnd() *string {
	return s.UsageWindowEnd
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetUsageWindowStart() *string {
	return s.UsageWindowStart
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) GetWindowMetrics() *DescribeSQLCatalogTemplatesResponseBodyTemplatesWindowMetrics {
	return s.WindowMetrics
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetAffectedRows30Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.AffectedRows30Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetAffectedRows7Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.AffectedRows7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetAlertRuleReferences(v []map[string]interface{}) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.AlertRuleReferences = v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetAnomalyFlags(v []*string) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.AnomalyFlags = v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetAverageLatencyMicroseconds30Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.AverageLatencyMicroseconds30Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetAverageLatencyMicroseconds7Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.AverageLatencyMicroseconds7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetCatalogAvailable(v bool) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.CatalogAvailable = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetCoverageMode(v string) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.CoverageMode = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetCoverageStart(v string) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.CoverageStart = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetCurrentTop(v bool) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.CurrentTop = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetDatabaseName(v string) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.DatabaseName = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetErrorCount30Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.ErrorCount30Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetErrorCount7Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.ErrorCount7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetErrorRate30Days(v string) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.ErrorRate30Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetErrorRate7Days(v string) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.ErrorRate7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetExecutionCount30Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.ExecutionCount30Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetExecutionCount7Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.ExecutionCount7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetExecutionCountTotal(v int64) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.ExecutionCountTotal = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetFactsAsOf(v string) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.FactsAsOf = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetFirstSeenAt(v string) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.FirstSeenAt = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetLastSeenAt(v string) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.LastSeenAt = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetLatencySampleCount7Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.LatencySampleCount7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetManualProfile(v map[string]interface{}) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.ManualProfile = v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetMaximumLatencyMicroseconds30Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.MaximumLatencyMicroseconds30Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetMaximumLatencyMicroseconds7Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.MaximumLatencyMicroseconds7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetP95LatencyMicroseconds30Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.P95LatencyMicroseconds30Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetP95LatencyMicroseconds7Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.P95LatencyMicroseconds7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetP99LatencyMicroseconds7Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.P99LatencyMicroseconds7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetParameterHash(v string) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.ParameterHash = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetParameterVersion(v string) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.ParameterVersion = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetProfile(v map[string]interface{}) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.Profile = v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetProfileStatus(v string) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.ProfileStatus = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetProfileTaskId(v string) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.ProfileTaskId = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetProfileVersion(v int64) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.ProfileVersion = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetRowsExamined30Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.RowsExamined30Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetRowsExamined7Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.RowsExamined7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetSQLDigest(v string) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.SQLDigest = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetSQLType(v string) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.SQLType = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetSourceCompleteThrough(v string) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.SourceCompleteThrough = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetSourceSnapshotId(v string) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.SourceSnapshotId = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetTableList(v string) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.TableList = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetTableNames(v []*string) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.TableNames = v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetTags(v []*string) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.Tags = v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetTemplateId(v string) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.TemplateId = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetTemplateSQL(v string) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.TemplateSQL = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetTemplateSQLFullBytes(v int64) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.TemplateSQLFullBytes = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetTemplateSQLSHA256(v string) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.TemplateSQLSHA256 = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetTemplateSQLStoredBytes(v int64) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.TemplateSQLStoredBytes = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetTemplateSQLTruncated(v bool) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.TemplateSQLTruncated = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetThrottleRuleReferences(v []map[string]interface{}) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.ThrottleRuleReferences = v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetUpdatedGeneration(v int64) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.UpdatedGeneration = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetUsageWindowEnd(v string) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.UsageWindowEnd = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetUsageWindowStart(v string) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.UsageWindowStart = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) SetWindowMetrics(v *DescribeSQLCatalogTemplatesResponseBodyTemplatesWindowMetrics) *DescribeSQLCatalogTemplatesResponseBodyTemplates {
	s.WindowMetrics = v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplates) Validate() error {
	if s.WindowMetrics != nil {
		if err := s.WindowMetrics.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeSQLCatalogTemplatesResponseBodyTemplatesWindowMetrics struct {
	// The average execution duration in the specified window in microseconds. This value can be a decimal.
	//
	// example:
	//
	// 1
	AverageLatencyMicroseconds *float64 `json:"AverageLatencyMicroseconds,omitempty" xml:"AverageLatencyMicroseconds,omitempty"`
	// The number of failed executions in the specified window.
	//
	// example:
	//
	// 1
	ErrorCount *int64 `json:"ErrorCount,omitempty" xml:"ErrorCount,omitempty"`
	// The number of executions in the current time bucket or specified window.
	//
	// example:
	//
	// 1
	ExecutionCount *int64 `json:"ExecutionCount,omitempty" xml:"ExecutionCount,omitempty"`
	// The maximum execution duration in the specified window in microseconds.
	//
	// example:
	//
	// 1
	MaximumLatencyMicroseconds *int64 `json:"MaximumLatencyMicroseconds,omitempty" xml:"MaximumLatencyMicroseconds,omitempty"`
	// The total number of rows examined in the specified window. This is not an average value.
	//
	// example:
	//
	// 1
	RowsExamined *int64 `json:"RowsExamined,omitempty" xml:"RowsExamined,omitempty"`
}

func (s DescribeSQLCatalogTemplatesResponseBodyTemplatesWindowMetrics) String() string {
	return dara.Prettify(s)
}

func (s DescribeSQLCatalogTemplatesResponseBodyTemplatesWindowMetrics) GoString() string {
	return s.String()
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplatesWindowMetrics) GetAverageLatencyMicroseconds() *float64 {
	return s.AverageLatencyMicroseconds
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplatesWindowMetrics) GetErrorCount() *int64 {
	return s.ErrorCount
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplatesWindowMetrics) GetExecutionCount() *int64 {
	return s.ExecutionCount
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplatesWindowMetrics) GetMaximumLatencyMicroseconds() *int64 {
	return s.MaximumLatencyMicroseconds
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplatesWindowMetrics) GetRowsExamined() *int64 {
	return s.RowsExamined
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplatesWindowMetrics) SetAverageLatencyMicroseconds(v float64) *DescribeSQLCatalogTemplatesResponseBodyTemplatesWindowMetrics {
	s.AverageLatencyMicroseconds = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplatesWindowMetrics) SetErrorCount(v int64) *DescribeSQLCatalogTemplatesResponseBodyTemplatesWindowMetrics {
	s.ErrorCount = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplatesWindowMetrics) SetExecutionCount(v int64) *DescribeSQLCatalogTemplatesResponseBodyTemplatesWindowMetrics {
	s.ExecutionCount = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplatesWindowMetrics) SetMaximumLatencyMicroseconds(v int64) *DescribeSQLCatalogTemplatesResponseBodyTemplatesWindowMetrics {
	s.MaximumLatencyMicroseconds = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplatesWindowMetrics) SetRowsExamined(v int64) *DescribeSQLCatalogTemplatesResponseBodyTemplatesWindowMetrics {
	s.RowsExamined = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTemplatesWindowMetrics) Validate() error {
	return dara.Validate(s)
}

type DescribeSQLCatalogTemplatesResponseBodyTrendPoints struct {
	// The start time of the current time bucket in ISO 8601 format.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	BucketStart *string `json:"BucketStart,omitempty" xml:"BucketStart,omitempty"`
	// The number of executions in the current time bucket or specified window.
	//
	// example:
	//
	// 1
	ExecutionCount *int64 `json:"ExecutionCount,omitempty" xml:"ExecutionCount,omitempty"`
	// The SQL template identifier, in the format of t2_ followed by 64 lowercase hexadecimal characters. It is obtained from the template list of the current instance.
	//
	// example:
	//
	// t2_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
}

func (s DescribeSQLCatalogTemplatesResponseBodyTrendPoints) String() string {
	return dara.Prettify(s)
}

func (s DescribeSQLCatalogTemplatesResponseBodyTrendPoints) GoString() string {
	return s.String()
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendPoints) GetBucketStart() *string {
	return s.BucketStart
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendPoints) GetExecutionCount() *int64 {
	return s.ExecutionCount
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendPoints) GetTemplateId() *string {
	return s.TemplateId
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendPoints) SetBucketStart(v string) *DescribeSQLCatalogTemplatesResponseBodyTrendPoints {
	s.BucketStart = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendPoints) SetExecutionCount(v int64) *DescribeSQLCatalogTemplatesResponseBodyTrendPoints {
	s.ExecutionCount = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendPoints) SetTemplateId(v string) *DescribeSQLCatalogTemplatesResponseBodyTrendPoints {
	s.TemplateId = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendPoints) Validate() error {
	return dara.Validate(s)
}

type DescribeSQLCatalogTemplatesResponseBodyTrendTemplates struct {
	// The reserved 30-day total affected rows field. The current implementation may not return this field.
	//
	// example:
	//
	// 1
	AffectedRows30Days *int64 `json:"AffectedRows30Days,omitempty" xml:"AffectedRows30Days,omitempty"`
	// The total number of affected rows in the current 7-day window.
	//
	// example:
	//
	// 1
	AffectedRows7Days *int64 `json:"AffectedRows7Days,omitempty" xml:"AffectedRows7Days,omitempty"`
	// The references to associated alert rules. The absence of this field or an empty list only indicates that no associated items are returned in this request.
	//
	// example:
	//
	// [{}]
	AlertRuleReferences []map[string]interface{} `json:"AlertRuleReferences,omitempty" xml:"AlertRuleReferences,omitempty" type:"Repeated"`
	// The reserved list of template anomaly flags. The absence of this list does not prove that there are no anomalies.
	//
	// example:
	//
	// ["example"]
	AnomalyFlags []*string `json:"AnomalyFlags,omitempty" xml:"AnomalyFlags,omitempty" type:"Repeated"`
	// The reserved 30-day average latency of executed SQL statements in microseconds. The current implementation may not return this field.
	//
	// example:
	//
	// 1
	AverageLatencyMicroseconds30Days *int64 `json:"AverageLatencyMicroseconds30Days,omitempty" xml:"AverageLatencyMicroseconds30Days,omitempty"`
	// The average latency of executed SQL statements in microseconds for the current 7-calendar-day window. This field can be null if no latency samples are available.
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
	// The earliest time actually covered by the current facts. You cannot fill the previously uncovered time with zeros.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	CoverageStart *string `json:"CoverageStart,omitempty" xml:"CoverageStart,omitempty"`
	// Indicates whether the template belongs to the top set maintained by the current service. This is not a ranking of all templates in the instance.
	//
	// example:
	//
	// true
	CurrentTop *bool `json:"CurrentTop,omitempty" xml:"CurrentTop,omitempty"`
	// The primary database name. The request uses equality filtering. If the returned value is empty, you cannot substitute it with another database.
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
	// The number of failed SQL executions within the current 7-day fact window.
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
	// The decimal string ratio of the error count to the count of executed SQL statements, not a percentage. Multiply by 100 to display as a percentage.
	//
	// example:
	//
	// 0.0100000000
	ErrorRate7Days *string `json:"ErrorRate7Days,omitempty" xml:"ErrorRate7Days,omitempty"`
	// The reserved 30-day count of executed SQL statements. The current standard catalog relies on the 7-day field and does not treat missing values as zero.
	//
	// example:
	//
	// 1
	ExecutionCount30Days *int64 `json:"ExecutionCount30Days,omitempty" xml:"ExecutionCount30Days,omitempty"`
	// The number of SQL executions within the current 7-day fact window. For actual coverage, see UsageWindowStart, UsageWindowEnd, CoverageStart, and FactsAsOf.
	//
	// example:
	//
	// 1
	ExecutionCount7Days *int64 `json:"ExecutionCount7Days,omitempty" xml:"ExecutionCount7Days,omitempty"`
	// The reserved cumulative count of executed SQL statements. The current standard catalog does not guarantee the return of cumulative values.
	//
	// example:
	//
	// 1
	ExecutionCountTotal *int64 `json:"ExecutionCountTotal,omitempty" xml:"ExecutionCountTotal,omitempty"`
	// The statistical cutoff time for the current template facts in ISO 8601 format. The absence of this field indicates that the statistical watermark is unknown.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	FactsAsOf *string `json:"FactsAsOf,omitempty" xml:"FactsAsOf,omitempty"`
	// The time when the catalog first observed this template in ISO 8601 format. This is not guaranteed to be the historical first execution time.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	FirstSeenAt *string `json:"FirstSeenAt,omitempty" xml:"FirstSeenAt,omitempty"`
	// The time when the catalog last observed this template in ISO 8601 format.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	LastSeenAt *string `json:"LastSeenAt,omitempty" xml:"LastSeenAt,omitempty"`
	// The number of samples used for latency statistics in the current 7-day window. This does not necessarily equal the total number of executions.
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
	// The reserved 30-day maximum latency of executed SQL statements in microseconds. The current implementation may not return this field.
	//
	// example:
	//
	// 1
	MaximumLatencyMicroseconds30Days *int64 `json:"MaximumLatencyMicroseconds30Days,omitempty" xml:"MaximumLatencyMicroseconds30Days,omitempty"`
	// The maximum latency of executed SQL statements in microseconds for the current 7-calendar-day window.
	//
	// example:
	//
	// 1
	MaximumLatencyMicroseconds7Days *int64 `json:"MaximumLatencyMicroseconds7Days,omitempty" xml:"MaximumLatencyMicroseconds7Days,omitempty"`
	// The reserved 30-day P95 latency field in microseconds. The current implementation may not return this field.
	//
	// example:
	//
	// 1
	P95LatencyMicroseconds30Days *int64 `json:"P95LatencyMicroseconds30Days,omitempty" xml:"P95LatencyMicroseconds30Days,omitempty"`
	// The reserved 7-day P95 latency field in microseconds. This field is empty when there is no valid percentile and is not replaced by the average or maximum value.
	//
	// example:
	//
	// 1
	P95LatencyMicroseconds7Days *int64 `json:"P95LatencyMicroseconds7Days,omitempty" xml:"P95LatencyMicroseconds7Days,omitempty"`
	// The reserved 7-day P99 latency field in microseconds. This field is empty when there is no valid percentile.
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
	// The AI-generated profile object. This field can be empty when no profile is available. The object members have a dynamic structure and must not be treated as verified business or execution plan facts.
	//
	// example:
	//
	// {}
	Profile map[string]interface{} `json:"Profile,omitempty" xml:"Profile,omitempty"`
	// The profile status, such as NONE, PENDING, PROCESSING, READY, or FAILED. NONE indicates that no profile is available. READY does not mean that the SQL statement is optimized.
	//
	// example:
	//
	// READY
	ProfileStatus *string `json:"ProfileStatus,omitempty" xml:"ProfileStatus,omitempty"`
	// The identifier of the currently visible profile task. This field may be empty and does not equate to the instance switch task ID.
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
	// The reserved 30-day total rows examined field. The current implementation may not return this field.
	//
	// example:
	//
	// 1
	RowsExamined30Days *int64 `json:"RowsExamined30Days,omitempty" xml:"RowsExamined30Days,omitempty"`
	// The total number of rows examined in the current 7-day window. This is not the average number of rows examined.
	//
	// example:
	//
	// 1
	RowsExamined7Days *int64 `json:"RowsExamined7Days,omitempty" xml:"RowsExamined7Days,omitempty"`
	// The available native SQL digest. This field may be empty. You must not reverse-engineer this value from the TemplateId.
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
	// The source watermark for the current template facts in ISO 8601 format. The absence of this field indicates that the watermark is unknown.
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
	// The list of table names referenced by historical SQL statements. This does not prove that the tables currently exist, nor is it a complete list of tables in the instance.
	//
	// example:
	//
	// ["example_table"]
	TableNames []*string `json:"TableNames,omitempty" xml:"TableNames,omitempty" type:"Repeated"`
	// The list of user tags. This field must be provided during modifications. A maximum of 20 tags are allowed. Each tag must be 1 to 64 UTF-8 bytes after leading and trailing whitespaces are removed. Pass an empty array to clear the tags.
	//
	// example:
	//
	// ["example"]
	Tags []*string `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
	// The SQL template identifier, in the format of t2_ followed by 64 lowercase hexadecimal characters. It is obtained from the template list of the current instance.
	//
	// example:
	//
	// t2_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
	// The parameterized SQL template text. This is returned only when IncludeSQL is explicitly enabled in an allowed request mode. This field may contain business-sensitive information.
	//
	// example:
	//
	// SELECT id FROM example_table WHERE id = ?
	TemplateSQL *string `json:"TemplateSQL,omitempty" xml:"TemplateSQL,omitempty"`
	// The reserved full template text UTF-8 byte array field. The current implementation may not return this field.
	//
	// example:
	//
	// 1
	TemplateSQLFullBytes *int64 `json:"TemplateSQLFullBytes,omitempty" xml:"TemplateSQLFullBytes,omitempty"`
	// The reserved template text digest field. The current implementation may not return this field. The client must not fabricate this value.
	//
	// example:
	//
	// example
	TemplateSQLSHA256 *string `json:"TemplateSQLSHA256,omitempty" xml:"TemplateSQLSHA256,omitempty"`
	// The reserved stored template text UTF-8 byte array field. The current implementation may not return this field.
	//
	// example:
	//
	// 1
	TemplateSQLStoredBytes *int64 `json:"TemplateSQLStoredBytes,omitempty" xml:"TemplateSQLStoredBytes,omitempty"`
	// The reserved template text truncation flag. The absence of this field does not equate to false.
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
	// The reserved template update version field. The current implementation may not return this field. You cannot infer that the template is not updated based on the absence of this field.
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
	// The metrics for the user-specified query time window. Interpret these metrics separately from the 7-day catalog fact fields.
	//
	// example:
	//
	// {"ExecutionCount":1,"ErrorCount":1,"AverageLatencyMicroseconds":1,"MaximumLatencyMicroseconds":1,"RowsExamined":1}
	WindowMetrics *DescribeSQLCatalogTemplatesResponseBodyTrendTemplatesWindowMetrics `json:"WindowMetrics,omitempty" xml:"WindowMetrics,omitempty" type:"Struct"`
}

func (s DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) String() string {
	return dara.Prettify(s)
}

func (s DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GoString() string {
	return s.String()
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetAffectedRows30Days() *int64 {
	return s.AffectedRows30Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetAffectedRows7Days() *int64 {
	return s.AffectedRows7Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetAlertRuleReferences() []map[string]interface{} {
	return s.AlertRuleReferences
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetAnomalyFlags() []*string {
	return s.AnomalyFlags
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetAverageLatencyMicroseconds30Days() *int64 {
	return s.AverageLatencyMicroseconds30Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetAverageLatencyMicroseconds7Days() *int64 {
	return s.AverageLatencyMicroseconds7Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetCatalogAvailable() *bool {
	return s.CatalogAvailable
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetCoverageMode() *string {
	return s.CoverageMode
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetCoverageStart() *string {
	return s.CoverageStart
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetCurrentTop() *bool {
	return s.CurrentTop
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetDatabaseName() *string {
	return s.DatabaseName
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetErrorCount30Days() *int64 {
	return s.ErrorCount30Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetErrorCount7Days() *int64 {
	return s.ErrorCount7Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetErrorRate30Days() *string {
	return s.ErrorRate30Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetErrorRate7Days() *string {
	return s.ErrorRate7Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetExecutionCount30Days() *int64 {
	return s.ExecutionCount30Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetExecutionCount7Days() *int64 {
	return s.ExecutionCount7Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetExecutionCountTotal() *int64 {
	return s.ExecutionCountTotal
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetFactsAsOf() *string {
	return s.FactsAsOf
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetFirstSeenAt() *string {
	return s.FirstSeenAt
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetLastSeenAt() *string {
	return s.LastSeenAt
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetLatencySampleCount7Days() *int64 {
	return s.LatencySampleCount7Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetManualProfile() map[string]interface{} {
	return s.ManualProfile
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetMaximumLatencyMicroseconds30Days() *int64 {
	return s.MaximumLatencyMicroseconds30Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetMaximumLatencyMicroseconds7Days() *int64 {
	return s.MaximumLatencyMicroseconds7Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetP95LatencyMicroseconds30Days() *int64 {
	return s.P95LatencyMicroseconds30Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetP95LatencyMicroseconds7Days() *int64 {
	return s.P95LatencyMicroseconds7Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetP99LatencyMicroseconds7Days() *int64 {
	return s.P99LatencyMicroseconds7Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetParameterHash() *string {
	return s.ParameterHash
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetParameterVersion() *string {
	return s.ParameterVersion
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetProfile() map[string]interface{} {
	return s.Profile
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetProfileStatus() *string {
	return s.ProfileStatus
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetProfileTaskId() *string {
	return s.ProfileTaskId
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetProfileVersion() *int64 {
	return s.ProfileVersion
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetRowsExamined30Days() *int64 {
	return s.RowsExamined30Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetRowsExamined7Days() *int64 {
	return s.RowsExamined7Days
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetSQLDigest() *string {
	return s.SQLDigest
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetSQLType() *string {
	return s.SQLType
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetSourceCompleteThrough() *string {
	return s.SourceCompleteThrough
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetSourceSnapshotId() *string {
	return s.SourceSnapshotId
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetTableNames() []*string {
	return s.TableNames
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetTags() []*string {
	return s.Tags
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetTemplateId() *string {
	return s.TemplateId
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetTemplateSQL() *string {
	return s.TemplateSQL
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetTemplateSQLFullBytes() *int64 {
	return s.TemplateSQLFullBytes
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetTemplateSQLSHA256() *string {
	return s.TemplateSQLSHA256
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetTemplateSQLStoredBytes() *int64 {
	return s.TemplateSQLStoredBytes
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetTemplateSQLTruncated() *bool {
	return s.TemplateSQLTruncated
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetThrottleRuleReferences() []map[string]interface{} {
	return s.ThrottleRuleReferences
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetUpdatedGeneration() *int64 {
	return s.UpdatedGeneration
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetUsageWindowEnd() *string {
	return s.UsageWindowEnd
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetUsageWindowStart() *string {
	return s.UsageWindowStart
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) GetWindowMetrics() *DescribeSQLCatalogTemplatesResponseBodyTrendTemplatesWindowMetrics {
	return s.WindowMetrics
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetAffectedRows30Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.AffectedRows30Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetAffectedRows7Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.AffectedRows7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetAlertRuleReferences(v []map[string]interface{}) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.AlertRuleReferences = v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetAnomalyFlags(v []*string) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.AnomalyFlags = v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetAverageLatencyMicroseconds30Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.AverageLatencyMicroseconds30Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetAverageLatencyMicroseconds7Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.AverageLatencyMicroseconds7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetCatalogAvailable(v bool) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.CatalogAvailable = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetCoverageMode(v string) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.CoverageMode = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetCoverageStart(v string) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.CoverageStart = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetCurrentTop(v bool) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.CurrentTop = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetDatabaseName(v string) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.DatabaseName = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetErrorCount30Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.ErrorCount30Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetErrorCount7Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.ErrorCount7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetErrorRate30Days(v string) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.ErrorRate30Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetErrorRate7Days(v string) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.ErrorRate7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetExecutionCount30Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.ExecutionCount30Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetExecutionCount7Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.ExecutionCount7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetExecutionCountTotal(v int64) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.ExecutionCountTotal = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetFactsAsOf(v string) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.FactsAsOf = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetFirstSeenAt(v string) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.FirstSeenAt = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetLastSeenAt(v string) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.LastSeenAt = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetLatencySampleCount7Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.LatencySampleCount7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetManualProfile(v map[string]interface{}) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.ManualProfile = v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetMaximumLatencyMicroseconds30Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.MaximumLatencyMicroseconds30Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetMaximumLatencyMicroseconds7Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.MaximumLatencyMicroseconds7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetP95LatencyMicroseconds30Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.P95LatencyMicroseconds30Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetP95LatencyMicroseconds7Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.P95LatencyMicroseconds7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetP99LatencyMicroseconds7Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.P99LatencyMicroseconds7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetParameterHash(v string) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.ParameterHash = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetParameterVersion(v string) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.ParameterVersion = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetProfile(v map[string]interface{}) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.Profile = v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetProfileStatus(v string) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.ProfileStatus = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetProfileTaskId(v string) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.ProfileTaskId = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetProfileVersion(v int64) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.ProfileVersion = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetRowsExamined30Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.RowsExamined30Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetRowsExamined7Days(v int64) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.RowsExamined7Days = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetSQLDigest(v string) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.SQLDigest = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetSQLType(v string) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.SQLType = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetSourceCompleteThrough(v string) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.SourceCompleteThrough = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetSourceSnapshotId(v string) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.SourceSnapshotId = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetTableNames(v []*string) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.TableNames = v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetTags(v []*string) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.Tags = v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetTemplateId(v string) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.TemplateId = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetTemplateSQL(v string) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.TemplateSQL = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetTemplateSQLFullBytes(v int64) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.TemplateSQLFullBytes = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetTemplateSQLSHA256(v string) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.TemplateSQLSHA256 = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetTemplateSQLStoredBytes(v int64) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.TemplateSQLStoredBytes = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetTemplateSQLTruncated(v bool) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.TemplateSQLTruncated = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetThrottleRuleReferences(v []map[string]interface{}) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.ThrottleRuleReferences = v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetUpdatedGeneration(v int64) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.UpdatedGeneration = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetUsageWindowEnd(v string) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.UsageWindowEnd = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetUsageWindowStart(v string) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.UsageWindowStart = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) SetWindowMetrics(v *DescribeSQLCatalogTemplatesResponseBodyTrendTemplatesWindowMetrics) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates {
	s.WindowMetrics = v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplates) Validate() error {
	if s.WindowMetrics != nil {
		if err := s.WindowMetrics.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeSQLCatalogTemplatesResponseBodyTrendTemplatesWindowMetrics struct {
	// The average latency of executed SQL statements in microseconds for the specified window. The value can be a decimal.
	//
	// example:
	//
	// 1
	AverageLatencyMicroseconds *float64 `json:"AverageLatencyMicroseconds,omitempty" xml:"AverageLatencyMicroseconds,omitempty"`
	// The number of failed executions in the specified window.
	//
	// example:
	//
	// 1
	ErrorCount *int64 `json:"ErrorCount,omitempty" xml:"ErrorCount,omitempty"`
	// The number of executions in the current time bucket or specified window.
	//
	// example:
	//
	// 1
	ExecutionCount *int64 `json:"ExecutionCount,omitempty" xml:"ExecutionCount,omitempty"`
	// The maximum latency of executed SQL statements in microseconds for the specified window.
	//
	// example:
	//
	// 1
	MaximumLatencyMicroseconds *int64 `json:"MaximumLatencyMicroseconds,omitempty" xml:"MaximumLatencyMicroseconds,omitempty"`
	// The total number of rows examined in the specified window. This is not an average value.
	//
	// example:
	//
	// 1
	RowsExamined *int64 `json:"RowsExamined,omitempty" xml:"RowsExamined,omitempty"`
}

func (s DescribeSQLCatalogTemplatesResponseBodyTrendTemplatesWindowMetrics) String() string {
	return dara.Prettify(s)
}

func (s DescribeSQLCatalogTemplatesResponseBodyTrendTemplatesWindowMetrics) GoString() string {
	return s.String()
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplatesWindowMetrics) GetAverageLatencyMicroseconds() *float64 {
	return s.AverageLatencyMicroseconds
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplatesWindowMetrics) GetErrorCount() *int64 {
	return s.ErrorCount
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplatesWindowMetrics) GetExecutionCount() *int64 {
	return s.ExecutionCount
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplatesWindowMetrics) GetMaximumLatencyMicroseconds() *int64 {
	return s.MaximumLatencyMicroseconds
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplatesWindowMetrics) GetRowsExamined() *int64 {
	return s.RowsExamined
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplatesWindowMetrics) SetAverageLatencyMicroseconds(v float64) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplatesWindowMetrics {
	s.AverageLatencyMicroseconds = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplatesWindowMetrics) SetErrorCount(v int64) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplatesWindowMetrics {
	s.ErrorCount = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplatesWindowMetrics) SetExecutionCount(v int64) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplatesWindowMetrics {
	s.ExecutionCount = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplatesWindowMetrics) SetMaximumLatencyMicroseconds(v int64) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplatesWindowMetrics {
	s.MaximumLatencyMicroseconds = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplatesWindowMetrics) SetRowsExamined(v int64) *DescribeSQLCatalogTemplatesResponseBodyTrendTemplatesWindowMetrics {
	s.RowsExamined = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesResponseBodyTrendTemplatesWindowMetrics) Validate() error {
	return dara.Validate(s)
}
