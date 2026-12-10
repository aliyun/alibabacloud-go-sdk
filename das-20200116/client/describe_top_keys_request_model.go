// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeTopKeysRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v int64) *DescribeTopKeysRequest
	GetEndTime() *int64
	SetFilters(v []*DescribeTopKeysRequestFilters) *DescribeTopKeysRequest
	GetFilters() []*DescribeTopKeysRequestFilters
	SetInstanceId(v string) *DescribeTopKeysRequest
	GetInstanceId() *string
	SetPageNo(v int32) *DescribeTopKeysRequest
	GetPageNo() *int32
	SetPageSize(v int32) *DescribeTopKeysRequest
	GetPageSize() *int32
	SetStartTime(v int64) *DescribeTopKeysRequest
	GetStartTime() *int64
	SetType(v string) *DescribeTopKeysRequest
	GetType() *string
}

type DescribeTopKeysRequest struct {
	// The end time of the query. It is a UNIX timestamp in milliseconds. It must be at least 1 second later than StartTime, and the interval between it and StartTime cannot exceed 7 days.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1796554800000
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The list of optional filter conditions. The key must be the same as the returned field name, and the value is the filter value. Keys irrelevant to the current type are ignored.
	Filters []*DescribeTopKeysRequestFilters `json:"Filters,omitempty" xml:"Filters,omitempty" type:"Repeated"`
	// The ID of the Lindorm instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// ld-bp********
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNo *int32 `json:"PageNo,omitempty" xml:"PageNo,omitempty"`
	// The number of entries to return on each page. Default value: 10. Maximum value: 100.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The start time of the query. It is a UNIX timestamp in milliseconds. The earliest time can be traced back to 30 days before the current time.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1796551200000
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The detail type. Valid values:
	//
	// 	- hotkey: hotkey details
	//
	// 	- bigcall: big call details
	//
	// This parameter is required.
	//
	// example:
	//
	// hotkey
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DescribeTopKeysRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeTopKeysRequest) GoString() string {
	return s.String()
}

func (s *DescribeTopKeysRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *DescribeTopKeysRequest) GetFilters() []*DescribeTopKeysRequestFilters {
	return s.Filters
}

func (s *DescribeTopKeysRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeTopKeysRequest) GetPageNo() *int32 {
	return s.PageNo
}

func (s *DescribeTopKeysRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeTopKeysRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *DescribeTopKeysRequest) GetType() *string {
	return s.Type
}

func (s *DescribeTopKeysRequest) SetEndTime(v int64) *DescribeTopKeysRequest {
	s.EndTime = &v
	return s
}

func (s *DescribeTopKeysRequest) SetFilters(v []*DescribeTopKeysRequestFilters) *DescribeTopKeysRequest {
	s.Filters = v
	return s
}

func (s *DescribeTopKeysRequest) SetInstanceId(v string) *DescribeTopKeysRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeTopKeysRequest) SetPageNo(v int32) *DescribeTopKeysRequest {
	s.PageNo = &v
	return s
}

func (s *DescribeTopKeysRequest) SetPageSize(v int32) *DescribeTopKeysRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeTopKeysRequest) SetStartTime(v int64) *DescribeTopKeysRequest {
	s.StartTime = &v
	return s
}

func (s *DescribeTopKeysRequest) SetType(v string) *DescribeTopKeysRequest {
	s.Type = &v
	return s
}

func (s *DescribeTopKeysRequest) Validate() error {
	if s.Filters != nil {
		for _, item := range s.Filters {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeTopKeysRequestFilters struct {
	// The filter key, which must be the same as the returned field name.
	//
	// 	- For hotkey, exact match filtering is supported for tableName, rowKey, and operation, and integer range filtering is supported for qpsMin, qpsMax, throughputMin, throughputMax, rtMin, and rtMax.
	//
	// 	- For bigcall, exact match filtering is supported for tableName and method, and integer range filtering is supported for blocksReadMin and blocksReadMax.
	//
	// example:
	//
	// rowKey
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The filter value. Exact match filtering performs exact string matching. Range filtering requires integers, and the lower limit cannot be greater than the upper limit.
	//
	// example:
	//
	// user:1001
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s DescribeTopKeysRequestFilters) String() string {
	return dara.Prettify(s)
}

func (s DescribeTopKeysRequestFilters) GoString() string {
	return s.String()
}

func (s *DescribeTopKeysRequestFilters) GetKey() *string {
	return s.Key
}

func (s *DescribeTopKeysRequestFilters) GetValue() *string {
	return s.Value
}

func (s *DescribeTopKeysRequestFilters) SetKey(v string) *DescribeTopKeysRequestFilters {
	s.Key = &v
	return s
}

func (s *DescribeTopKeysRequestFilters) SetValue(v string) *DescribeTopKeysRequestFilters {
	s.Value = &v
	return s
}

func (s *DescribeTopKeysRequestFilters) Validate() error {
	return dara.Validate(s)
}
