// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSqlPatternRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBClusterId(v string) *DescribeSqlPatternRequest
	GetDBClusterId() *string
	SetOrder(v string) *DescribeSqlPatternRequest
	GetOrder() *string
	SetPageNumber(v int32) *DescribeSqlPatternRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeSqlPatternRequest
	GetPageSize() *int32
	SetRegionId(v string) *DescribeSqlPatternRequest
	GetRegionId() *string
	SetSqlPattern(v string) *DescribeSqlPatternRequest
	GetSqlPattern() *string
	SetStartTime(v string) *DescribeSqlPatternRequest
	GetStartTime() *string
	SetType(v string) *DescribeSqlPatternRequest
	GetType() *string
}

type DescribeSqlPatternRequest struct {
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
	// Specifies the sorting of query results by a specified field. The format is a JSON character string, such as `[{"Field":"Pattern","Type":"Asc"}]`, where:
	//
	// - `Field`: the sorting field. Valid values:
	//
	//     - `Pattern`: SQL pattern.
	//
	//     - `AccessIP`: client IP address.
	//
	//     - `User`: username.
	//
	//     - `QueryCount`: total number of queries.
	//
	//     - `AvgPeakMemory`: average peak memory. Unit: KB.
	//
	//     - `MaxPeakMemory`: Peak Volume memory. Unit: KB.
	//
	//     - `AvgCpuTime`: average computation time. Unit: ms.
	//
	//     - `MaxCpuTime`: maximum computation time. Unit: ms.
	//
	//     - `AvgStageCount`: average number of stages.
	//
	//     - `MaxStageCount`: maximum number of stages.
	//
	//     - `AvgTaskCount`: average number of tasks.
	//
	//     - `MaxTaskCount`: maximum number of tasks.
	//
	//     - `AvgScanSize`: average scan size. Unit: KB.
	//
	//     - `MaxScanSize`: maximum scan size. Unit: KB.
	//
	// - `Type`: the sorting method. Valid values:
	//
	//     - `Asc`: sorting in ascending order.
	//
	//     - `Desc`: sorting in descending order.
	//
	// > - If the Settings for this parameter are not specified, sorting is performed in ascending order by the `Pattern` field by default.
	//
	// > - To perform sorting by the `AccessIP` field, you must set the `Type` parameter to `accessip`. To perform sorting by the `User` field, you must leave the `Type` parameter empty or set it to `user`.
	//
	// example:
	//
	// [{"Field":"Pattern","Type":"Asc"}]
	Order *string `json:"Order,omitempty" xml:"Order,omitempty"`
	// The page number. The value must be a positive integer that does not exceed the maximum value of the Integer data type. Default value: **1**.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. The value must be a positive integer. Default value: **30**.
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
	// The keyword of the SQL pattern to include.
	//
	// > If this parameter is not specified, the details of all SQL patterns in the cluster on the date specified by the `StartTime` parameter are returned by default.
	//
	// example:
	//
	// SELECT
	SqlPattern *string `json:"SqlPattern,omitempty" xml:"SqlPattern,omitempty"`
	// The date to query. The format is <i>yyyy-MM-dd</i> (UTC).
	//
	// > You can query only data within the last 30 days.
	//
	// example:
	//
	// 2021-08-30
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// Aggregates SQL patterns by a specified dimension. Valid values:
	//
	//  - `user`: aggregates by user.
	//
	//  - `accessip`: aggregates by access IP address.
	//
	// > If this parameter is not specified, SQL patterns are aggregated by `user` by default.
	//
	// example:
	//
	// user
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DescribeSqlPatternRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSqlPatternRequest) GoString() string {
	return s.String()
}

func (s *DescribeSqlPatternRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *DescribeSqlPatternRequest) GetOrder() *string {
	return s.Order
}

func (s *DescribeSqlPatternRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeSqlPatternRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeSqlPatternRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeSqlPatternRequest) GetSqlPattern() *string {
	return s.SqlPattern
}

func (s *DescribeSqlPatternRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *DescribeSqlPatternRequest) GetType() *string {
	return s.Type
}

func (s *DescribeSqlPatternRequest) SetDBClusterId(v string) *DescribeSqlPatternRequest {
	s.DBClusterId = &v
	return s
}

func (s *DescribeSqlPatternRequest) SetOrder(v string) *DescribeSqlPatternRequest {
	s.Order = &v
	return s
}

func (s *DescribeSqlPatternRequest) SetPageNumber(v int32) *DescribeSqlPatternRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeSqlPatternRequest) SetPageSize(v int32) *DescribeSqlPatternRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeSqlPatternRequest) SetRegionId(v string) *DescribeSqlPatternRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeSqlPatternRequest) SetSqlPattern(v string) *DescribeSqlPatternRequest {
	s.SqlPattern = &v
	return s
}

func (s *DescribeSqlPatternRequest) SetStartTime(v string) *DescribeSqlPatternRequest {
	s.StartTime = &v
	return s
}

func (s *DescribeSqlPatternRequest) SetType(v string) *DescribeSqlPatternRequest {
	s.Type = &v
	return s
}

func (s *DescribeSqlPatternRequest) Validate() error {
	return dara.Validate(s)
}
