// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeMeterImsMpsAiUsageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTs(v int64) *DescribeMeterImsMpsAiUsageRequest
	GetEndTs() *int64
	SetInterval(v int64) *DescribeMeterImsMpsAiUsageRequest
	GetInterval() *int64
	SetRegion(v string) *DescribeMeterImsMpsAiUsageRequest
	GetRegion() *string
	SetStartTs(v int64) *DescribeMeterImsMpsAiUsageRequest
	GetStartTs() *int64
}

type DescribeMeterImsMpsAiUsageRequest struct {
	// The end timestamp, which is a 10-digit UNIX timestamp. The maximum query interval is 31 days, which means the interval between this parameter and StartTs cannot exceed 31 days.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1656995036
	EndTs *int64 `json:"EndTs,omitempty" xml:"EndTs,omitempty"`
	// The time granularity. Valid values:
	//
	// - 3600: hourly granularity.
	//
	// - 86400: daily granularity.
	//
	// This parameter is required.
	//
	// example:
	//
	// 86400
	Interval *int64 `json:"Interval,omitempty" xml:"Interval,omitempty"`
	// The region. This parameter does not take effect. By default, the usage across all regions is returned.
	//
	// example:
	//
	// cn-shanghai
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// The start timestamp, which is a 10-digit UNIX timestamp. Data from up to 90 days ago can be queried.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1654403036
	StartTs *int64 `json:"StartTs,omitempty" xml:"StartTs,omitempty"`
}

func (s DescribeMeterImsMpsAiUsageRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeMeterImsMpsAiUsageRequest) GoString() string {
	return s.String()
}

func (s *DescribeMeterImsMpsAiUsageRequest) GetEndTs() *int64 {
	return s.EndTs
}

func (s *DescribeMeterImsMpsAiUsageRequest) GetInterval() *int64 {
	return s.Interval
}

func (s *DescribeMeterImsMpsAiUsageRequest) GetRegion() *string {
	return s.Region
}

func (s *DescribeMeterImsMpsAiUsageRequest) GetStartTs() *int64 {
	return s.StartTs
}

func (s *DescribeMeterImsMpsAiUsageRequest) SetEndTs(v int64) *DescribeMeterImsMpsAiUsageRequest {
	s.EndTs = &v
	return s
}

func (s *DescribeMeterImsMpsAiUsageRequest) SetInterval(v int64) *DescribeMeterImsMpsAiUsageRequest {
	s.Interval = &v
	return s
}

func (s *DescribeMeterImsMpsAiUsageRequest) SetRegion(v string) *DescribeMeterImsMpsAiUsageRequest {
	s.Region = &v
	return s
}

func (s *DescribeMeterImsMpsAiUsageRequest) SetStartTs(v int64) *DescribeMeterImsMpsAiUsageRequest {
	s.StartTs = &v
	return s
}

func (s *DescribeMeterImsMpsAiUsageRequest) Validate() error {
	return dara.Validate(s)
}
