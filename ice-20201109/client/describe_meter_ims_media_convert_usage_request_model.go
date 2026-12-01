// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeMeterImsMediaConvertUsageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTs(v int64) *DescribeMeterImsMediaConvertUsageRequest
	GetEndTs() *int64
	SetInterval(v int64) *DescribeMeterImsMediaConvertUsageRequest
	GetInterval() *int64
	SetRegion(v string) *DescribeMeterImsMediaConvertUsageRequest
	GetRegion() *string
	SetStartTs(v int64) *DescribeMeterImsMediaConvertUsageRequest
	GetStartTs() *int64
}

type DescribeMeterImsMediaConvertUsageRequest struct {
	// The end timestamp, which is a 10-digit UNIX timestamp. The maximum query interval is 31 days, which means the interval between this parameter and StartTs cannot exceed 31 days.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1656995036
	EndTs *int64 `json:"EndTs,omitempty" xml:"EndTs,omitempty"`
	// The time granularity for the query. Valid values: 3600 (hourly) and 86400 (daily).
	//
	// This parameter is required.
	//
	// example:
	//
	// 86400
	Interval *int64 `json:"Interval,omitempty" xml:"Interval,omitempty"`
	// This parameter does not take effect. By default, the usage data for all regions is returned.
	//
	// example:
	//
	// cn-shanghai
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// The start timestamp, which is a 10-digit UNIX timestamp. You can query data from up to 90 days ago.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1654403036
	StartTs *int64 `json:"StartTs,omitempty" xml:"StartTs,omitempty"`
}

func (s DescribeMeterImsMediaConvertUsageRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeMeterImsMediaConvertUsageRequest) GoString() string {
	return s.String()
}

func (s *DescribeMeterImsMediaConvertUsageRequest) GetEndTs() *int64 {
	return s.EndTs
}

func (s *DescribeMeterImsMediaConvertUsageRequest) GetInterval() *int64 {
	return s.Interval
}

func (s *DescribeMeterImsMediaConvertUsageRequest) GetRegion() *string {
	return s.Region
}

func (s *DescribeMeterImsMediaConvertUsageRequest) GetStartTs() *int64 {
	return s.StartTs
}

func (s *DescribeMeterImsMediaConvertUsageRequest) SetEndTs(v int64) *DescribeMeterImsMediaConvertUsageRequest {
	s.EndTs = &v
	return s
}

func (s *DescribeMeterImsMediaConvertUsageRequest) SetInterval(v int64) *DescribeMeterImsMediaConvertUsageRequest {
	s.Interval = &v
	return s
}

func (s *DescribeMeterImsMediaConvertUsageRequest) SetRegion(v string) *DescribeMeterImsMediaConvertUsageRequest {
	s.Region = &v
	return s
}

func (s *DescribeMeterImsMediaConvertUsageRequest) SetStartTs(v int64) *DescribeMeterImsMediaConvertUsageRequest {
	s.StartTs = &v
	return s
}

func (s *DescribeMeterImsMediaConvertUsageRequest) Validate() error {
	return dara.Validate(s)
}
