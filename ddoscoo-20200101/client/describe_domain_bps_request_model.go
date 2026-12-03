// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDomainBpsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDomain(v string) *DescribeDomainBpsRequest
	GetDomain() *string
	SetEndTime(v int64) *DescribeDomainBpsRequest
	GetEndTime() *int64
	SetInterval(v int64) *DescribeDomainBpsRequest
	GetInterval() *int64
	SetRegion(v string) *DescribeDomainBpsRequest
	GetRegion() *string
	SetStartTime(v int64) *DescribeDomainBpsRequest
	GetStartTime() *int64
}

type DescribeDomainBpsRequest struct {
	// The domain name of the website.
	//
	// > A traffic forwarding rule for websites must be configured for the domain name. You can call [DescribeDomains](https://help.aliyun.com/document_detail/91724.html) to query all domain names.
	//
	// example:
	//
	// www.example.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// The end time of the request data to query. The time is expressed as a UNIX timestamp in seconds.
	//
	// > The time must be specified in whole minutes.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1722339300
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The time granularity of the queried data. Unit: seconds. Valid values: 300, 3600, and 86400. If the time range is less than 3 days, valid values are 300, 3600, and 86400. If the time range is 3 to 31 days, valid values are 3600 and 86400. If the time range is more than 31 days, the valid value is 86400. If this parameter is not specified or an unsupported value is specified, the default value is used.
	//
	// This parameter is required.
	//
	// example:
	//
	// 600
	Interval *int64 `json:"Interval,omitempty" xml:"Interval,omitempty"`
	// The service region. Valid values:
	//
	// - **cn**: the Chinese mainland.
	//
	// - **cn-hongkong**: outside the Chinese mainland.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// The start time of the request data to query. The time is expressed as a UNIX timestamp in seconds.
	//
	// > The time must be specified in whole minutes.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1719211800
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s DescribeDomainBpsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainBpsRequest) GoString() string {
	return s.String()
}

func (s *DescribeDomainBpsRequest) GetDomain() *string {
	return s.Domain
}

func (s *DescribeDomainBpsRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *DescribeDomainBpsRequest) GetInterval() *int64 {
	return s.Interval
}

func (s *DescribeDomainBpsRequest) GetRegion() *string {
	return s.Region
}

func (s *DescribeDomainBpsRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *DescribeDomainBpsRequest) SetDomain(v string) *DescribeDomainBpsRequest {
	s.Domain = &v
	return s
}

func (s *DescribeDomainBpsRequest) SetEndTime(v int64) *DescribeDomainBpsRequest {
	s.EndTime = &v
	return s
}

func (s *DescribeDomainBpsRequest) SetInterval(v int64) *DescribeDomainBpsRequest {
	s.Interval = &v
	return s
}

func (s *DescribeDomainBpsRequest) SetRegion(v string) *DescribeDomainBpsRequest {
	s.Region = &v
	return s
}

func (s *DescribeDomainBpsRequest) SetStartTime(v int64) *DescribeDomainBpsRequest {
	s.StartTime = &v
	return s
}

func (s *DescribeDomainBpsRequest) Validate() error {
	return dara.Validate(s)
}
