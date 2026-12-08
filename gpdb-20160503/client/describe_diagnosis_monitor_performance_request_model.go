// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDiagnosisMonitorPerformanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceId(v string) *DescribeDiagnosisMonitorPerformanceRequest
	GetDBInstanceId() *string
	SetDatabase(v string) *DescribeDiagnosisMonitorPerformanceRequest
	GetDatabase() *string
	SetEndTime(v string) *DescribeDiagnosisMonitorPerformanceRequest
	GetEndTime() *string
	SetQueryCondition(v string) *DescribeDiagnosisMonitorPerformanceRequest
	GetQueryCondition() *string
	SetStartTime(v string) *DescribeDiagnosisMonitorPerformanceRequest
	GetStartTime() *string
	SetUser(v string) *DescribeDiagnosisMonitorPerformanceRequest
	GetUser() *string
}

type DescribeDiagnosisMonitorPerformanceRequest struct {
	// The ID of the instance.
	//
	// > You can call the [DescribeDBInstances](https://help.aliyun.com/document_detail/86911.html) operation to query the details of all AnalyticDB for PostgreSQL instances in the specified region, including instance IDs.
	//
	// This parameter is required.
	//
	// example:
	//
	// gp-bp12ga6v69h86****
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// The name of the database.
	//
	// This parameter is required.
	//
	// example:
	//
	// adbtest
	Database *string `json:"Database,omitempty" xml:"Database,omitempty"`
	// The end time of the query. The end time must be later than the start time. Specify the time in the <i>yyyy-MM-dd</i>T<i>HH:mm</i>Z format. The time must be in UTC.
	//
	// example:
	//
	// 2022-05-07T07:59Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The filter conditions for the query. The value must be in JSON format. Valid values:
	//
	// - `{"Type":"maxCost", "Value":"100"}`: The 100 queries that take the longest time to execute.
	//
	// - `{"Type":"status","Value":"finished"}`: Completed queries.
	//
	// - `{"Type":"status","Value":"running"}`: Running queries.
	//
	// - `{"Type":"cost","Min":"30","Max":"50"}`: Queries with custom execution durations. You can specify the minimum and maximum execution durations. **Min*	- specifies the minimum execution duration. **Max*	- specifies the maximum execution duration. Unit: milliseconds.
	//
	//     - If you specify only **Min**, the system returns queries whose execution duration is greater than the specified value.
	//
	//     - If you specify only **Max**, the system returns queries whose execution duration is less than the specified value.
	//
	//     - If you specify both **Min*	- and **Max**, the system returns queries whose execution duration is greater than or equal to the value of **Min*	- and less than or equal to the value of **Max**.
	//
	// example:
	//
	// {"Type":"maxCost", "Value":"100"}
	QueryCondition *string `json:"QueryCondition,omitempty" xml:"QueryCondition,omitempty"`
	// The start time of the query. Specify the time in the <i>yyyy-MM-dd</i>T<i>HH:mm</i>Z format. The time must be in UTC.
	//
	// example:
	//
	// 2022-05-07T06:59Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The username.
	//
	// example:
	//
	// adbpguser
	User *string `json:"User,omitempty" xml:"User,omitempty"`
}

func (s DescribeDiagnosisMonitorPerformanceRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeDiagnosisMonitorPerformanceRequest) GoString() string {
	return s.String()
}

func (s *DescribeDiagnosisMonitorPerformanceRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *DescribeDiagnosisMonitorPerformanceRequest) GetDatabase() *string {
	return s.Database
}

func (s *DescribeDiagnosisMonitorPerformanceRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *DescribeDiagnosisMonitorPerformanceRequest) GetQueryCondition() *string {
	return s.QueryCondition
}

func (s *DescribeDiagnosisMonitorPerformanceRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *DescribeDiagnosisMonitorPerformanceRequest) GetUser() *string {
	return s.User
}

func (s *DescribeDiagnosisMonitorPerformanceRequest) SetDBInstanceId(v string) *DescribeDiagnosisMonitorPerformanceRequest {
	s.DBInstanceId = &v
	return s
}

func (s *DescribeDiagnosisMonitorPerformanceRequest) SetDatabase(v string) *DescribeDiagnosisMonitorPerformanceRequest {
	s.Database = &v
	return s
}

func (s *DescribeDiagnosisMonitorPerformanceRequest) SetEndTime(v string) *DescribeDiagnosisMonitorPerformanceRequest {
	s.EndTime = &v
	return s
}

func (s *DescribeDiagnosisMonitorPerformanceRequest) SetQueryCondition(v string) *DescribeDiagnosisMonitorPerformanceRequest {
	s.QueryCondition = &v
	return s
}

func (s *DescribeDiagnosisMonitorPerformanceRequest) SetStartTime(v string) *DescribeDiagnosisMonitorPerformanceRequest {
	s.StartTime = &v
	return s
}

func (s *DescribeDiagnosisMonitorPerformanceRequest) SetUser(v string) *DescribeDiagnosisMonitorPerformanceRequest {
	s.User = &v
	return s
}

func (s *DescribeDiagnosisMonitorPerformanceRequest) Validate() error {
	return dara.Validate(s)
}
