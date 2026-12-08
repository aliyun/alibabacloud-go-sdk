// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeActiveSQLRecordsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceId(v string) *DescribeActiveSQLRecordsRequest
	GetDBInstanceId() *string
	SetDatabase(v string) *DescribeActiveSQLRecordsRequest
	GetDatabase() *string
	SetEndTime(v string) *DescribeActiveSQLRecordsRequest
	GetEndTime() *string
	SetKeyword(v string) *DescribeActiveSQLRecordsRequest
	GetKeyword() *string
	SetMaxDuration(v string) *DescribeActiveSQLRecordsRequest
	GetMaxDuration() *string
	SetMinDuration(v string) *DescribeActiveSQLRecordsRequest
	GetMinDuration() *string
	SetOrder(v string) *DescribeActiveSQLRecordsRequest
	GetOrder() *string
	SetStartTime(v string) *DescribeActiveSQLRecordsRequest
	GetStartTime() *string
	SetUser(v string) *DescribeActiveSQLRecordsRequest
	GetUser() *string
}

type DescribeActiveSQLRecordsRequest struct {
	// The instance ID.
	//
	// > You can call the [DescribeDBInstances](https://help.aliyun.com/document_detail/86911.html) operation to view the details of all AnalyticDB for PostgreSQL instances in the target region, including the instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// gp-bp12ga6v69h86****
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// The database name. Default value: all databases.
	//
	// example:
	//
	// testdb
	Database *string `json:"Database,omitempty" xml:"Database,omitempty"`
	// The end time of the query. Format: `yyyy-MM-ddTHH:mm:ssZ`. The end time must be later than the start time.
	//
	// example:
	//
	// 2022-05-07T07:59Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The query keyword.
	//
	// example:
	//
	// SELECT
	Keyword *string `json:"Keyword,omitempty" xml:"Keyword,omitempty"`
	// The maximum execution duration, in seconds.
	//
	// example:
	//
	// 600
	MaxDuration *string `json:"MaxDuration,omitempty" xml:"MaxDuration,omitempty"`
	// The minimum execution duration, in seconds. For example, a value of 100 specifies queries that run for more than 100 seconds.
	//
	// example:
	//
	// 300
	MinDuration *string `json:"MinDuration,omitempty" xml:"MinDuration,omitempty"`
	// The sort field and sort order.
	//
	// Default value: `{"Field":"StartTime","Type":"Desc"}`, which indicates sorting by start time in descending order. Other sort fields and sort orders are not supported.
	//
	// example:
	//
	// {"Field":"StartTime","Type":"Desc"}
	Order *string `json:"Order,omitempty" xml:"Order,omitempty"`
	// The start time of the query. Format: `yyyy-MM-ddTHH:mm:ssZ`.
	//
	// example:
	//
	// 2021-08-03T09:30Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The username.
	//
	// example:
	//
	// testuser
	User *string `json:"User,omitempty" xml:"User,omitempty"`
}

func (s DescribeActiveSQLRecordsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeActiveSQLRecordsRequest) GoString() string {
	return s.String()
}

func (s *DescribeActiveSQLRecordsRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *DescribeActiveSQLRecordsRequest) GetDatabase() *string {
	return s.Database
}

func (s *DescribeActiveSQLRecordsRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *DescribeActiveSQLRecordsRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *DescribeActiveSQLRecordsRequest) GetMaxDuration() *string {
	return s.MaxDuration
}

func (s *DescribeActiveSQLRecordsRequest) GetMinDuration() *string {
	return s.MinDuration
}

func (s *DescribeActiveSQLRecordsRequest) GetOrder() *string {
	return s.Order
}

func (s *DescribeActiveSQLRecordsRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *DescribeActiveSQLRecordsRequest) GetUser() *string {
	return s.User
}

func (s *DescribeActiveSQLRecordsRequest) SetDBInstanceId(v string) *DescribeActiveSQLRecordsRequest {
	s.DBInstanceId = &v
	return s
}

func (s *DescribeActiveSQLRecordsRequest) SetDatabase(v string) *DescribeActiveSQLRecordsRequest {
	s.Database = &v
	return s
}

func (s *DescribeActiveSQLRecordsRequest) SetEndTime(v string) *DescribeActiveSQLRecordsRequest {
	s.EndTime = &v
	return s
}

func (s *DescribeActiveSQLRecordsRequest) SetKeyword(v string) *DescribeActiveSQLRecordsRequest {
	s.Keyword = &v
	return s
}

func (s *DescribeActiveSQLRecordsRequest) SetMaxDuration(v string) *DescribeActiveSQLRecordsRequest {
	s.MaxDuration = &v
	return s
}

func (s *DescribeActiveSQLRecordsRequest) SetMinDuration(v string) *DescribeActiveSQLRecordsRequest {
	s.MinDuration = &v
	return s
}

func (s *DescribeActiveSQLRecordsRequest) SetOrder(v string) *DescribeActiveSQLRecordsRequest {
	s.Order = &v
	return s
}

func (s *DescribeActiveSQLRecordsRequest) SetStartTime(v string) *DescribeActiveSQLRecordsRequest {
	s.StartTime = &v
	return s
}

func (s *DescribeActiveSQLRecordsRequest) SetUser(v string) *DescribeActiveSQLRecordsRequest {
	s.User = &v
	return s
}

func (s *DescribeActiveSQLRecordsRequest) Validate() error {
	return dara.Validate(s)
}
