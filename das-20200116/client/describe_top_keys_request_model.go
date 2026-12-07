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
	// This parameter is required.
	//
	// example:
	//
	// 1796554800000
	EndTime *int64                           `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	Filters []*DescribeTopKeysRequestFilters `json:"Filters,omitempty" xml:"Filters,omitempty" type:"Repeated"`
	// This parameter is required.
	//
	// example:
	//
	// ld-bp********
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// example:
	//
	// 1
	PageNo *int32 `json:"PageNo,omitempty" xml:"PageNo,omitempty"`
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// 1796551200000
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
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
	// example:
	//
	// rowKey
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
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
