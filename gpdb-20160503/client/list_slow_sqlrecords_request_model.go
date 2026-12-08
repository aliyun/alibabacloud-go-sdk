// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSlowSQLRecordsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceId(v string) *ListSlowSQLRecordsRequest
	GetDBInstanceId() *string
	SetDBName(v string) *ListSlowSQLRecordsRequest
	GetDBName() *string
	SetEndTime(v string) *ListSlowSQLRecordsRequest
	GetEndTime() *string
	SetKeyword(v string) *ListSlowSQLRecordsRequest
	GetKeyword() *string
	SetMaxDuration(v string) *ListSlowSQLRecordsRequest
	GetMaxDuration() *string
	SetMinDuration(v string) *ListSlowSQLRecordsRequest
	GetMinDuration() *string
	SetOrderBy(v string) *ListSlowSQLRecordsRequest
	GetOrderBy() *string
	SetPageNumber(v int32) *ListSlowSQLRecordsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListSlowSQLRecordsRequest
	GetPageSize() *int32
	SetRegionId(v string) *ListSlowSQLRecordsRequest
	GetRegionId() *string
	SetStartTime(v string) *ListSlowSQLRecordsRequest
	GetStartTime() *string
	SetUserName(v string) *ListSlowSQLRecordsRequest
	GetUserName() *string
}

type ListSlowSQLRecordsRequest struct {
	// The instance ID.
	//
	// > You can call the [DescribeDBInstances](https://help.aliyun.com/document_detail/86911.html) operation to query the details of all AnalyticDB for PostgreSQL instances in a specific region, including the instance IDs.
	//
	// This parameter is required.
	//
	// example:
	//
	// gp-xxxxxxxxx
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// The database name.
	//
	// example:
	//
	// testdb01
	DBName *string `json:"DBName,omitempty" xml:"DBName,omitempty"`
	// The end time of the query. The end time must be later than the start time. Specify the time in the <i>yyyy-MM-dd</i>T<i>HH:mm</i>Z format. The time must be in UTC.
	//
	// Default value: The current time.
	//
	// example:
	//
	// 2024-12-04T17:00:00Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The query keyword.
	//
	// example:
	//
	// SELECT
	Keyword *string `json:"Keyword,omitempty" xml:"Keyword,omitempty"`
	// The maximum execution duration. Unit: seconds.
	//
	// example:
	//
	// 600
	MaxDuration *string `json:"MaxDuration,omitempty" xml:"MaxDuration,omitempty"`
	// The minimum execution duration. Unit: seconds.
	//
	// example:
	//
	// 10
	MinDuration *string `json:"MinDuration,omitempty" xml:"MinDuration,omitempty"`
	// The sorting conditions in JSON format. Example: {"Field":"QueryStartTime","Type":"Desc"}.
	//
	// Field: the field to sort by. Valid values:
	//
	// - QueryID: the query ID.
	//
	// - UserName: the username.
	//
	// - DBName: the database name.
	//
	// - QueryStartTime: the start time.
	//
	// - QueryEndTime: the end time.
	//
	// - DurationTime: the execution duration.
	//
	// - Optimizer: the optimizer.
	//
	// - LockWaitTime: the lock wait time.
	//
	// - QueueWaitTime: the queue wait time.
	//
	// - CpuTimeMs: the CPU time.
	//
	// - MemBytes: the memory usage.
	//
	// - SpillBytes: the size of spilled files.
	//
	// Type: the sorting order. Valid values:
	//
	// - Desc: descending order.
	//
	// - Asc: ascending order.
	//
	// example:
	//
	// {"Field":"QueryStartTime","Type":"Desc"}
	OrderBy *string `json:"OrderBy,omitempty" xml:"OrderBy,omitempty"`
	// The page number. The value must be greater than 0 and less than or equal to 100.
	//
	// Default value: 1.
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
	// Default value: **30**.
	//
	// example:
	//
	// 30
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The region ID of the instance.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The start time of the query. Specify the time in the yyyy-MM-ddTHH:mmZ format. The time must be in UTC.
	//
	// Default value: 5 minutes before the current time.
	//
	// example:
	//
	// 2024-12-04T16:00:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The database username.
	//
	// example:
	//
	// test_user
	UserName *string `json:"UserName,omitempty" xml:"UserName,omitempty"`
}

func (s ListSlowSQLRecordsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSlowSQLRecordsRequest) GoString() string {
	return s.String()
}

func (s *ListSlowSQLRecordsRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *ListSlowSQLRecordsRequest) GetDBName() *string {
	return s.DBName
}

func (s *ListSlowSQLRecordsRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *ListSlowSQLRecordsRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListSlowSQLRecordsRequest) GetMaxDuration() *string {
	return s.MaxDuration
}

func (s *ListSlowSQLRecordsRequest) GetMinDuration() *string {
	return s.MinDuration
}

func (s *ListSlowSQLRecordsRequest) GetOrderBy() *string {
	return s.OrderBy
}

func (s *ListSlowSQLRecordsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListSlowSQLRecordsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListSlowSQLRecordsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ListSlowSQLRecordsRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *ListSlowSQLRecordsRequest) GetUserName() *string {
	return s.UserName
}

func (s *ListSlowSQLRecordsRequest) SetDBInstanceId(v string) *ListSlowSQLRecordsRequest {
	s.DBInstanceId = &v
	return s
}

func (s *ListSlowSQLRecordsRequest) SetDBName(v string) *ListSlowSQLRecordsRequest {
	s.DBName = &v
	return s
}

func (s *ListSlowSQLRecordsRequest) SetEndTime(v string) *ListSlowSQLRecordsRequest {
	s.EndTime = &v
	return s
}

func (s *ListSlowSQLRecordsRequest) SetKeyword(v string) *ListSlowSQLRecordsRequest {
	s.Keyword = &v
	return s
}

func (s *ListSlowSQLRecordsRequest) SetMaxDuration(v string) *ListSlowSQLRecordsRequest {
	s.MaxDuration = &v
	return s
}

func (s *ListSlowSQLRecordsRequest) SetMinDuration(v string) *ListSlowSQLRecordsRequest {
	s.MinDuration = &v
	return s
}

func (s *ListSlowSQLRecordsRequest) SetOrderBy(v string) *ListSlowSQLRecordsRequest {
	s.OrderBy = &v
	return s
}

func (s *ListSlowSQLRecordsRequest) SetPageNumber(v int32) *ListSlowSQLRecordsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListSlowSQLRecordsRequest) SetPageSize(v int32) *ListSlowSQLRecordsRequest {
	s.PageSize = &v
	return s
}

func (s *ListSlowSQLRecordsRequest) SetRegionId(v string) *ListSlowSQLRecordsRequest {
	s.RegionId = &v
	return s
}

func (s *ListSlowSQLRecordsRequest) SetStartTime(v string) *ListSlowSQLRecordsRequest {
	s.StartTime = &v
	return s
}

func (s *ListSlowSQLRecordsRequest) SetUserName(v string) *ListSlowSQLRecordsRequest {
	s.UserName = &v
	return s
}

func (s *ListSlowSQLRecordsRequest) Validate() error {
	return dara.Validate(s)
}
