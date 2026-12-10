// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSQLCatalogTemplatesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceId(v string) *DescribeSQLCatalogTemplatesRequest
	GetDBInstanceId() *string
	SetDatabaseName(v string) *DescribeSQLCatalogTemplatesRequest
	GetDatabaseName() *string
	SetEndTime(v string) *DescribeSQLCatalogTemplatesRequest
	GetEndTime() *string
	SetIncludeSQL(v bool) *DescribeSQLCatalogTemplatesRequest
	GetIncludeSQL() *bool
	SetIncludeTrend(v bool) *DescribeSQLCatalogTemplatesRequest
	GetIncludeTrend() *bool
	SetMaxResults(v int32) *DescribeSQLCatalogTemplatesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *DescribeSQLCatalogTemplatesRequest
	GetNextToken() *string
	SetRegionId(v string) *DescribeSQLCatalogTemplatesRequest
	GetRegionId() *string
	SetSQLType(v string) *DescribeSQLCatalogTemplatesRequest
	GetSQLType() *string
	SetSortBy(v string) *DescribeSQLCatalogTemplatesRequest
	GetSortBy() *string
	SetSortOrder(v string) *DescribeSQLCatalogTemplatesRequest
	GetSortOrder() *string
	SetStartTime(v string) *DescribeSQLCatalogTemplatesRequest
	GetStartTime() *string
	SetTableKeyword(v string) *DescribeSQLCatalogTemplatesRequest
	GetTableKeyword() *string
	SetTimeBucketInterval(v string) *DescribeSQLCatalogTemplatesRequest
	GetTimeBucketInterval() *string
	SetWindowAnalysis(v bool) *DescribeSQLCatalogTemplatesRequest
	GetWindowAnalysis() *bool
}

type DescribeSQLCatalogTemplatesRequest struct {
	// The ID of the ApsaraDB RDS instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// rm-example
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// The name of the primary database. This parameter supports single-value exact match filtering.
	//
	// example:
	//
	// example_db
	DatabaseName *string `json:"DatabaseName,omitempty" xml:"DatabaseName,omitempty"`
	// The end time of the window. The time must be in RFC 3339 format and include the time zone. The window is left-closed and right-open, with a maximum duration of 7 days.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// Specifies whether to return the parameterized SQL text in window mode. Default value: false.
	//
	// example:
	//
	// false
	IncludeSQL *bool `json:"IncludeSQL,omitempty" xml:"IncludeSQL,omitempty"`
	// Specifies whether to return the bucketed trend for the fixed top 5 members by total execution count in window mode.
	//
	// example:
	//
	// false
	IncludeTrend *bool `json:"IncludeTrend,omitempty" xml:"IncludeTrend,omitempty"`
	// The maximum number of entries to return per page. Default value: 100. Maximum value: 500.
	//
	// example:
	//
	// 1
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The opaque cursor for the next page. If the cursor becomes invalid due to catalog changes, retry the query from the first page.
	//
	// example:
	//
	// opaque-token-from-previous-response
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The ID of the region where the instance resides. The request uses the ApsaraDB RDS endpoint of this region.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The SQL type. This parameter supports single-value exact match filtering, such as SELECT.
	//
	// example:
	//
	// SELECT
	SQLType *string `json:"SQLType,omitempty" xml:"SQLType,omitempty"`
	// The field by which to sort the normal list. Valid values: EXECUTION_COUNT_7D, ERROR_RATE_7D, AVG_LATENCY_US_7D, MAX_LATENCY_US_7D, ROWS_EXAMINED_7D, FIRST_SEEN_AT, and LAST_SEEN_AT. For window analysis, the original interval enumerations are used.
	//
	// example:
	//
	// example
	SortBy *string `json:"SortBy,omitempty" xml:"SortBy,omitempty"`
	// The sort order for the normal template list. Valid values: ASC and DESC. Default value: DESC. This parameter is not supported for window analysis.
	//
	// example:
	//
	// example
	SortOrder *string `json:"SortOrder,omitempty" xml:"SortOrder,omitempty"`
	// The start time of the window. The time must be in RFC 3339 format and include the time zone. This parameter is required when WindowAnalysis is set to true.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The text keyword of the tables involved in the normal template list. The match is case-sensitive and literal. This parameter does not indicate table member matching and is not supported for window analysis.
	//
	// example:
	//
	// example
	TableKeyword *string `json:"TableKeyword,omitempty" xml:"TableKeyword,omitempty"`
	// The bucket width for the window trend. Valid values: 1m, 5m, 15m, 1h, 6h, and 1d. By default, the bucket width is adaptive, and the total number of data points is up to 1,000.
	//
	// example:
	//
	// 1h
	TimeBucketInterval *string `json:"TimeBucketInterval,omitempty" xml:"TimeBucketInterval,omitempty"`
	// Specifies whether to explicitly enable the selected window analysis. By default, the 7-day profile list is retained.
	//
	// example:
	//
	// false
	WindowAnalysis *bool `json:"WindowAnalysis,omitempty" xml:"WindowAnalysis,omitempty"`
}

func (s DescribeSQLCatalogTemplatesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSQLCatalogTemplatesRequest) GoString() string {
	return s.String()
}

func (s *DescribeSQLCatalogTemplatesRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *DescribeSQLCatalogTemplatesRequest) GetDatabaseName() *string {
	return s.DatabaseName
}

func (s *DescribeSQLCatalogTemplatesRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *DescribeSQLCatalogTemplatesRequest) GetIncludeSQL() *bool {
	return s.IncludeSQL
}

func (s *DescribeSQLCatalogTemplatesRequest) GetIncludeTrend() *bool {
	return s.IncludeTrend
}

func (s *DescribeSQLCatalogTemplatesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *DescribeSQLCatalogTemplatesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeSQLCatalogTemplatesRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeSQLCatalogTemplatesRequest) GetSQLType() *string {
	return s.SQLType
}

func (s *DescribeSQLCatalogTemplatesRequest) GetSortBy() *string {
	return s.SortBy
}

func (s *DescribeSQLCatalogTemplatesRequest) GetSortOrder() *string {
	return s.SortOrder
}

func (s *DescribeSQLCatalogTemplatesRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *DescribeSQLCatalogTemplatesRequest) GetTableKeyword() *string {
	return s.TableKeyword
}

func (s *DescribeSQLCatalogTemplatesRequest) GetTimeBucketInterval() *string {
	return s.TimeBucketInterval
}

func (s *DescribeSQLCatalogTemplatesRequest) GetWindowAnalysis() *bool {
	return s.WindowAnalysis
}

func (s *DescribeSQLCatalogTemplatesRequest) SetDBInstanceId(v string) *DescribeSQLCatalogTemplatesRequest {
	s.DBInstanceId = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesRequest) SetDatabaseName(v string) *DescribeSQLCatalogTemplatesRequest {
	s.DatabaseName = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesRequest) SetEndTime(v string) *DescribeSQLCatalogTemplatesRequest {
	s.EndTime = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesRequest) SetIncludeSQL(v bool) *DescribeSQLCatalogTemplatesRequest {
	s.IncludeSQL = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesRequest) SetIncludeTrend(v bool) *DescribeSQLCatalogTemplatesRequest {
	s.IncludeTrend = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesRequest) SetMaxResults(v int32) *DescribeSQLCatalogTemplatesRequest {
	s.MaxResults = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesRequest) SetNextToken(v string) *DescribeSQLCatalogTemplatesRequest {
	s.NextToken = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesRequest) SetRegionId(v string) *DescribeSQLCatalogTemplatesRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesRequest) SetSQLType(v string) *DescribeSQLCatalogTemplatesRequest {
	s.SQLType = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesRequest) SetSortBy(v string) *DescribeSQLCatalogTemplatesRequest {
	s.SortBy = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesRequest) SetSortOrder(v string) *DescribeSQLCatalogTemplatesRequest {
	s.SortOrder = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesRequest) SetStartTime(v string) *DescribeSQLCatalogTemplatesRequest {
	s.StartTime = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesRequest) SetTableKeyword(v string) *DescribeSQLCatalogTemplatesRequest {
	s.TableKeyword = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesRequest) SetTimeBucketInterval(v string) *DescribeSQLCatalogTemplatesRequest {
	s.TimeBucketInterval = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesRequest) SetWindowAnalysis(v bool) *DescribeSQLCatalogTemplatesRequest {
	s.WindowAnalysis = &v
	return s
}

func (s *DescribeSQLCatalogTemplatesRequest) Validate() error {
	return dara.Validate(s)
}
