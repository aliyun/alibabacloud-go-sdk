// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDeadLockDetailListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDbNameList(v string) *GetDeadLockDetailListRequest
	GetDbNameList() *string
	SetEndTime(v string) *GetDeadLockDetailListRequest
	GetEndTime() *string
	SetInstanceId(v string) *GetDeadLockDetailListRequest
	GetInstanceId() *string
	SetPageNo(v string) *GetDeadLockDetailListRequest
	GetPageNo() *string
	SetPageSize(v string) *GetDeadLockDetailListRequest
	GetPageSize() *string
	SetStartTime(v string) *GetDeadLockDetailListRequest
	GetStartTime() *string
}

type GetDeadLockDetailListRequest struct {
	// The names of the databases. Separate multiple database names with commas (,).
	//
	// example:
	//
	// testdb1,testdb2
	DbNameList *string `json:"DbNameList,omitempty" xml:"DbNameList,omitempty"`
	// The end time of the query. The time is a UNIX timestamp in milliseconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1702360530292
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The database instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// rm-2ze2016723b32****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The page number. Valid values: any integer greater than 0 and less than or equal to the maximum value of the Integer data type. Default value: 1.
	//
	// example:
	//
	// 1
	PageNo *string `json:"PageNo,omitempty" xml:"PageNo,omitempty"`
	// The maximum number of entries per page. Default value: 10.
	//
	// example:
	//
	// 5
	PageSize *string `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The start time of the query. The time is a UNIX timestamp in milliseconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1701755730292
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s GetDeadLockDetailListRequest) String() string {
	return dara.Prettify(s)
}

func (s GetDeadLockDetailListRequest) GoString() string {
	return s.String()
}

func (s *GetDeadLockDetailListRequest) GetDbNameList() *string {
	return s.DbNameList
}

func (s *GetDeadLockDetailListRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *GetDeadLockDetailListRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetDeadLockDetailListRequest) GetPageNo() *string {
	return s.PageNo
}

func (s *GetDeadLockDetailListRequest) GetPageSize() *string {
	return s.PageSize
}

func (s *GetDeadLockDetailListRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *GetDeadLockDetailListRequest) SetDbNameList(v string) *GetDeadLockDetailListRequest {
	s.DbNameList = &v
	return s
}

func (s *GetDeadLockDetailListRequest) SetEndTime(v string) *GetDeadLockDetailListRequest {
	s.EndTime = &v
	return s
}

func (s *GetDeadLockDetailListRequest) SetInstanceId(v string) *GetDeadLockDetailListRequest {
	s.InstanceId = &v
	return s
}

func (s *GetDeadLockDetailListRequest) SetPageNo(v string) *GetDeadLockDetailListRequest {
	s.PageNo = &v
	return s
}

func (s *GetDeadLockDetailListRequest) SetPageSize(v string) *GetDeadLockDetailListRequest {
	s.PageSize = &v
	return s
}

func (s *GetDeadLockDetailListRequest) SetStartTime(v string) *GetDeadLockDetailListRequest {
	s.StartTime = &v
	return s
}

func (s *GetDeadLockDetailListRequest) Validate() error {
	return dara.Validate(s)
}
