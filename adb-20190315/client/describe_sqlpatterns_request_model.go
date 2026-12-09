// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSQLPatternsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBClusterId(v string) *DescribeSQLPatternsRequest
	GetDBClusterId() *string
	SetEndTime(v string) *DescribeSQLPatternsRequest
	GetEndTime() *string
	SetKeyword(v string) *DescribeSQLPatternsRequest
	GetKeyword() *string
	SetLang(v string) *DescribeSQLPatternsRequest
	GetLang() *string
	SetOrder(v string) *DescribeSQLPatternsRequest
	GetOrder() *string
	SetPageNumber(v int32) *DescribeSQLPatternsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeSQLPatternsRequest
	GetPageSize() *int32
	SetRegionId(v string) *DescribeSQLPatternsRequest
	GetRegionId() *string
	SetSqlPatternHash(v int64) *DescribeSQLPatternsRequest
	GetSqlPatternHash() *int64
	SetStartTime(v string) *DescribeSQLPatternsRequest
	GetStartTime() *string
	SetUserName(v string) *DescribeSQLPatternsRequest
	GetUserName() *string
}

type DescribeSQLPatternsRequest struct {
	// The cluster ID.
	//
	// > You can call the [DescribeDBClusters](https://help.aliyun.com/document_detail/129857.html) operation to query the details of all AnalyticDB for MySQL clusters in a specified region, including the cluster ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// am-bp1r053byu48p****
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The end time of the query. Format: <i>yyyy-MM-ddTHH:mm:ssZ</i> (UTC time).
	//
	// > The end time must be later than the start time.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2021-09-30T00:15:00Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The SQL keyword.
	//
	// example:
	//
	// SELECT
	Keyword *string `json:"Keyword,omitempty" xml:"Keyword,omitempty"`
	// The language of the file title for downloaded files and some error messages. Valid values:
	//
	// - **zh**: Simplified Chinese (default).
	//
	// - **en**: English.
	//
	// - **ja**: Japanese.
	//
	// - **zh-tw**: Traditional Chinese.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// Specifies the sorting of the query results by a specified field. The format is a JSON string. Example: `[{"Field":"AverageQueryTime","Type":"Asc"}]`. The parameters are as follows:
	//
	// - `Field`: the sorting field. Valid values:
	//
	//     - `PatternCreationTime`: the earliest commit time of the pattern within the query time range.
	//
	//     - `AverageQueryTime`: the average total time consumed by the pattern within the query time range.
	//
	//     - `MaxQueryTime`: the maximum total time consumed by the pattern within the query time range.
	//
	//     - `AverageExecutionTime`: the average time taken to execute the pattern within the query time range.
	//
	//     - `MaxExecutionTime`: the maximum time taken to execute the pattern within the query time range.
	//
	//     - `AveragePeakMemory`: the average peak memory of the pattern within the query time range.
	//
	//     - `MaxPeakMemory`: the maximum peak memory of the pattern within the query time range.
	//
	//     - `AverageScanSize`: the average amount of data read by the pattern within the query time range.
	//
	//     - `MaxScanSize`: the maximum amount of data read by the pattern within the query time range.
	//
	//     - `QueryCount`: the number of executions of the pattern within the query time range.
	//
	//     - `FailedCount`: the number of failures of the pattern within the query time range.
	//
	// - `Type`: the sorting order. Valid values (case-insensitive):
	//
	//     - `Asc`: ascending order.
	//
	//     - `Desc`: descending order.
	//
	// This parameter is required.
	//
	// example:
	//
	// [{"Field":"AverageQueryTime","Type":"Asc"}]
	Order *string `json:"Order,omitempty" xml:"Order,omitempty"`
	// The page number. The value must be a positive integer that does not exceed the maximum value of the Integer data type.
	//
	// > If you do not specify this parameter, the default value is **1**.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Valid values:
	//
	// - **30**
	//
	// - **50**
	//
	// - **100**
	//
	// > If you do not specify this parameter, the default value is **30**.
	//
	// example:
	//
	// 30
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The region ID.
	//
	// > You can call the [DescribeRegions](https://help.aliyun.com/document_detail/143074.html) operation to query the regions and zones supported by AnalyticDB for MySQL, including the region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The hash value of the SQL pattern, which is used to filter specific SQL patterns.
	//
	// example:
	//
	// 1234567890123456789
	SqlPatternHash *int64 `json:"SqlPatternHash,omitempty" xml:"SqlPatternHash,omitempty"`
	// The start time of the query. Format: <i>yyyy-MM-ddTHH:mm:ssZ</i> (UTC time).
	//
	// > - You can only query data from the last 14 days. For example, if the current time is 2021-11-22T12:00:00Z, the earliest data you can query is from 2021-11-09T12:00:00Z.
	//
	// > - The interval between the start time and the end time of the query cannot exceed 24 hours.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2021-09-30T00:10:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The username.
	//
	// example:
	//
	// test_user
	UserName *string `json:"UserName,omitempty" xml:"UserName,omitempty"`
}

func (s DescribeSQLPatternsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSQLPatternsRequest) GoString() string {
	return s.String()
}

func (s *DescribeSQLPatternsRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *DescribeSQLPatternsRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *DescribeSQLPatternsRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *DescribeSQLPatternsRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeSQLPatternsRequest) GetOrder() *string {
	return s.Order
}

func (s *DescribeSQLPatternsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeSQLPatternsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeSQLPatternsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeSQLPatternsRequest) GetSqlPatternHash() *int64 {
	return s.SqlPatternHash
}

func (s *DescribeSQLPatternsRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *DescribeSQLPatternsRequest) GetUserName() *string {
	return s.UserName
}

func (s *DescribeSQLPatternsRequest) SetDBClusterId(v string) *DescribeSQLPatternsRequest {
	s.DBClusterId = &v
	return s
}

func (s *DescribeSQLPatternsRequest) SetEndTime(v string) *DescribeSQLPatternsRequest {
	s.EndTime = &v
	return s
}

func (s *DescribeSQLPatternsRequest) SetKeyword(v string) *DescribeSQLPatternsRequest {
	s.Keyword = &v
	return s
}

func (s *DescribeSQLPatternsRequest) SetLang(v string) *DescribeSQLPatternsRequest {
	s.Lang = &v
	return s
}

func (s *DescribeSQLPatternsRequest) SetOrder(v string) *DescribeSQLPatternsRequest {
	s.Order = &v
	return s
}

func (s *DescribeSQLPatternsRequest) SetPageNumber(v int32) *DescribeSQLPatternsRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeSQLPatternsRequest) SetPageSize(v int32) *DescribeSQLPatternsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeSQLPatternsRequest) SetRegionId(v string) *DescribeSQLPatternsRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeSQLPatternsRequest) SetSqlPatternHash(v int64) *DescribeSQLPatternsRequest {
	s.SqlPatternHash = &v
	return s
}

func (s *DescribeSQLPatternsRequest) SetStartTime(v string) *DescribeSQLPatternsRequest {
	s.StartTime = &v
	return s
}

func (s *DescribeSQLPatternsRequest) SetUserName(v string) *DescribeSQLPatternsRequest {
	s.UserName = &v
	return s
}

func (s *DescribeSQLPatternsRequest) Validate() error {
	return dara.Validate(s)
}
