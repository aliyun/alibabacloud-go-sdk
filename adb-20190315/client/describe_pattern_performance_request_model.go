// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribePatternPerformanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBClusterId(v string) *DescribePatternPerformanceRequest
	GetDBClusterId() *string
	SetEndTime(v string) *DescribePatternPerformanceRequest
	GetEndTime() *string
	SetPatternId(v string) *DescribePatternPerformanceRequest
	GetPatternId() *string
	SetRegionId(v string) *DescribePatternPerformanceRequest
	GetRegionId() *string
	SetStartTime(v string) *DescribePatternPerformanceRequest
	GetStartTime() *string
}

type DescribePatternPerformanceRequest struct {
	// The cluster ID.
	//
	// > You can call the [DescribeDBClusters](https://help.aliyun.com/document_detail/129857.html) operation to query the details of all AnalyticDB for MySQL clusters in a specified region, including the cluster ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// am-****************
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The end time of the query. Format: <i>yyyy-MM-ddTHH:mm:ssZ</i> (UTC time).
	//
	// > The end time of the query must be later than the start time.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2021-11-18T18:05:00Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The ID of the SQL pattern.
	//
	// > You can call the [DescribeSQLPatterns](https://help.aliyun.com/document_detail/321868.html) operation to query the list of all SQL patterns in a specified AnalyticDB for MySQL cluster within a specified time period, including the SQL pattern ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 3847585356974******
	PatternId *string `json:"PatternId,omitempty" xml:"PatternId,omitempty"`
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
	// The start time of the query. Format: <i>yyyy-MM-ddTHH:mm:ssZ</i> (UTC time).
	//
	// > - You can only query data from the last 14 days. For example, if the current date is November 22 in UTC+8, the earliest data you can query is from November 9 in UTC+8 (UTC time: 2021-11-08T16:00:00Z). If the query time is earlier than November 9 (UTC time: 2021-11-08T16:00:00Z), an empty result is returned.
	//
	// > - The interval between the start time and the end time of the query cannot exceed 24 hours.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2021-11-18T00:00:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s DescribePatternPerformanceRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribePatternPerformanceRequest) GoString() string {
	return s.String()
}

func (s *DescribePatternPerformanceRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *DescribePatternPerformanceRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *DescribePatternPerformanceRequest) GetPatternId() *string {
	return s.PatternId
}

func (s *DescribePatternPerformanceRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribePatternPerformanceRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *DescribePatternPerformanceRequest) SetDBClusterId(v string) *DescribePatternPerformanceRequest {
	s.DBClusterId = &v
	return s
}

func (s *DescribePatternPerformanceRequest) SetEndTime(v string) *DescribePatternPerformanceRequest {
	s.EndTime = &v
	return s
}

func (s *DescribePatternPerformanceRequest) SetPatternId(v string) *DescribePatternPerformanceRequest {
	s.PatternId = &v
	return s
}

func (s *DescribePatternPerformanceRequest) SetRegionId(v string) *DescribePatternPerformanceRequest {
	s.RegionId = &v
	return s
}

func (s *DescribePatternPerformanceRequest) SetStartTime(v string) *DescribePatternPerformanceRequest {
	s.StartTime = &v
	return s
}

func (s *DescribePatternPerformanceRequest) Validate() error {
	return dara.Validate(s)
}
