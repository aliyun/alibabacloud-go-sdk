// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDiagnosisMonitorPerformanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBClusterId(v string) *DescribeDiagnosisMonitorPerformanceRequest
	GetDBClusterId() *string
	SetEndTime(v string) *DescribeDiagnosisMonitorPerformanceRequest
	GetEndTime() *string
	SetLang(v string) *DescribeDiagnosisMonitorPerformanceRequest
	GetLang() *string
	SetQueryCondition(v string) *DescribeDiagnosisMonitorPerformanceRequest
	GetQueryCondition() *string
	SetRegionId(v string) *DescribeDiagnosisMonitorPerformanceRequest
	GetRegionId() *string
	SetStartTime(v string) *DescribeDiagnosisMonitorPerformanceRequest
	GetStartTime() *string
}

type DescribeDiagnosisMonitorPerformanceRequest struct {
	// The ID of the Data Warehouse Edition cluster.
	//
	// > You can call the [DescribeDBClusters](https://help.aliyun.com/document_detail/129857.html) operation to query the IDs of all Data Warehouse Edition clusters in the specified region.
	//
	// This parameter is required.
	//
	// example:
	//
	// am-bp108q1py5r78****
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The end time. The time is a UNIX timestamp in milliseconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1671687948000
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The language of the downloaded file title and specific error messages. Valid values:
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
	// The query conditions for SQL statements. The value is a JSON string that contains fields such as Type, Value, Min, and Max. The Type field specifies the query dimension. Valid values: maxCost, status, and cost. The Value, Min, or Max field specifies the query range for the dimension. Valid values:
	//
	// - `{"Type":"maxCost","Value":"100"}`: queries the details of the top 100 SQL statements that have the longest execution duration. The Value field can only be set to 100.
	//
	// - `{"Type":"status","Value":"finished"}`: queries the details of completed SQL statements, **including successful and failed SQL statements**. You can also set Value to running or failed to query the details of running or failed SQL statements.
	//
	// - `{"Type":"cost","Min":"10","Max":"200"}`: queries the details of SQL statements whose execution duration is between 10 milliseconds and 200 milliseconds. You can also customize the minimum and maximum execution duration. Unit: milliseconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// {\"Type\":\"maxCost\",\"Value\":\"100\"}
	QueryCondition *string `json:"QueryCondition,omitempty" xml:"QueryCondition,omitempty"`
	// The region ID.
	//
	// > You can call the [DescribeRegions](https://help.aliyun.com/document_detail/143074.html) operation to query the IDs of regions where Data Warehouse Edition is supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The start time. The time is a UNIX timestamp in milliseconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1671684348000
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s DescribeDiagnosisMonitorPerformanceRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeDiagnosisMonitorPerformanceRequest) GoString() string {
	return s.String()
}

func (s *DescribeDiagnosisMonitorPerformanceRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *DescribeDiagnosisMonitorPerformanceRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *DescribeDiagnosisMonitorPerformanceRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeDiagnosisMonitorPerformanceRequest) GetQueryCondition() *string {
	return s.QueryCondition
}

func (s *DescribeDiagnosisMonitorPerformanceRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeDiagnosisMonitorPerformanceRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *DescribeDiagnosisMonitorPerformanceRequest) SetDBClusterId(v string) *DescribeDiagnosisMonitorPerformanceRequest {
	s.DBClusterId = &v
	return s
}

func (s *DescribeDiagnosisMonitorPerformanceRequest) SetEndTime(v string) *DescribeDiagnosisMonitorPerformanceRequest {
	s.EndTime = &v
	return s
}

func (s *DescribeDiagnosisMonitorPerformanceRequest) SetLang(v string) *DescribeDiagnosisMonitorPerformanceRequest {
	s.Lang = &v
	return s
}

func (s *DescribeDiagnosisMonitorPerformanceRequest) SetQueryCondition(v string) *DescribeDiagnosisMonitorPerformanceRequest {
	s.QueryCondition = &v
	return s
}

func (s *DescribeDiagnosisMonitorPerformanceRequest) SetRegionId(v string) *DescribeDiagnosisMonitorPerformanceRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeDiagnosisMonitorPerformanceRequest) SetStartTime(v string) *DescribeDiagnosisMonitorPerformanceRequest {
	s.StartTime = &v
	return s
}

func (s *DescribeDiagnosisMonitorPerformanceRequest) Validate() error {
	return dara.Validate(s)
}
