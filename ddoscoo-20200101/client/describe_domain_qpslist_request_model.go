// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDomainQPSListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDomain(v string) *DescribeDomainQPSListRequest
	GetDomain() *string
	SetEndTime(v int64) *DescribeDomainQPSListRequest
	GetEndTime() *int64
	SetInterval(v int64) *DescribeDomainQPSListRequest
	GetInterval() *int64
	SetResourceGroupId(v string) *DescribeDomainQPSListRequest
	GetResourceGroupId() *string
	SetStartTime(v int64) *DescribeDomainQPSListRequest
	GetStartTime() *int64
}

type DescribeDomainQPSListRequest struct {
	// The domain name of the website service to query. If you do not specify this parameter, the data of all domain names is queried.
	//
	// > The domain name must be added to Anti-DDoS Pro and Anti-DDoS Premium. You can call the [DescribeDomains](https://help.aliyun.com/document_detail/91724.html) operation to query all domain names that are added to Anti-DDoS Pro and Anti-DDoS Premium.
	//
	// example:
	//
	// www.aliyun.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// The end time of the query. Specify a UNIX timestamp. Unit: seconds.
	//
	// > The time must be accurate to the minute.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1583683200
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The time interval of the returned data. Unit: seconds. This parameter specifies the interval at which data points are returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1000
	Interval *int64 `json:"Interval,omitempty" xml:"Interval,omitempty"`
	// The ID of the resource group to which the Anti-DDoS Pro or Anti-DDoS Premium instance belongs in Resource Management. Default value: empty, which indicates the default resource group.
	//
	// For more information about resource groups, see [Create a resource group](https://help.aliyun.com/document_detail/94485.html).
	//
	// example:
	//
	// rg-acfm2pz25js****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The start time of the query. Specify a UNIX timestamp. Unit: seconds.
	//
	// > The time must be accurate to the minute.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1582992000
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s DescribeDomainQPSListRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainQPSListRequest) GoString() string {
	return s.String()
}

func (s *DescribeDomainQPSListRequest) GetDomain() *string {
	return s.Domain
}

func (s *DescribeDomainQPSListRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *DescribeDomainQPSListRequest) GetInterval() *int64 {
	return s.Interval
}

func (s *DescribeDomainQPSListRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeDomainQPSListRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *DescribeDomainQPSListRequest) SetDomain(v string) *DescribeDomainQPSListRequest {
	s.Domain = &v
	return s
}

func (s *DescribeDomainQPSListRequest) SetEndTime(v int64) *DescribeDomainQPSListRequest {
	s.EndTime = &v
	return s
}

func (s *DescribeDomainQPSListRequest) SetInterval(v int64) *DescribeDomainQPSListRequest {
	s.Interval = &v
	return s
}

func (s *DescribeDomainQPSListRequest) SetResourceGroupId(v string) *DescribeDomainQPSListRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeDomainQPSListRequest) SetStartTime(v int64) *DescribeDomainQPSListRequest {
	s.StartTime = &v
	return s
}

func (s *DescribeDomainQPSListRequest) Validate() error {
	return dara.Validate(s)
}
