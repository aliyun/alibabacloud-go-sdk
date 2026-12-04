// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDedicatedIpPoolListResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v string) *DedicatedIpPoolListResponseBody
	GetCurrentPage() *string
	SetHasMore(v bool) *DedicatedIpPoolListResponseBody
	GetHasMore() *bool
	SetIpPools(v []*DedicatedIpPoolListResponseBodyIpPools) *DedicatedIpPoolListResponseBody
	GetIpPools() []*DedicatedIpPoolListResponseBodyIpPools
	SetPageSize(v string) *DedicatedIpPoolListResponseBody
	GetPageSize() *string
	SetRequestId(v string) *DedicatedIpPoolListResponseBody
	GetRequestId() *string
	SetTotalCounts(v int32) *DedicatedIpPoolListResponseBody
	GetTotalCounts() *int32
}

type DedicatedIpPoolListResponseBody struct {
	// The current page number.
	//
	// example:
	//
	// 1
	CurrentPage *string `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// Indicates whether more pages are available.
	//
	// example:
	//
	// false
	HasMore *bool `json:"HasMore,omitempty" xml:"HasMore,omitempty"`
	// The list of IP pools.
	IpPools []*DedicatedIpPoolListResponseBodyIpPools `json:"IpPools,omitempty" xml:"IpPools,omitempty" type:"Repeated"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *string `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 01A0AD1B-88B4-5A4F-88CE-110A1220F303
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of entries that match the query conditions.
	//
	// example:
	//
	// 5
	TotalCounts *int32 `json:"TotalCounts,omitempty" xml:"TotalCounts,omitempty"`
}

func (s DedicatedIpPoolListResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DedicatedIpPoolListResponseBody) GoString() string {
	return s.String()
}

func (s *DedicatedIpPoolListResponseBody) GetCurrentPage() *string {
	return s.CurrentPage
}

func (s *DedicatedIpPoolListResponseBody) GetHasMore() *bool {
	return s.HasMore
}

func (s *DedicatedIpPoolListResponseBody) GetIpPools() []*DedicatedIpPoolListResponseBodyIpPools {
	return s.IpPools
}

func (s *DedicatedIpPoolListResponseBody) GetPageSize() *string {
	return s.PageSize
}

func (s *DedicatedIpPoolListResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DedicatedIpPoolListResponseBody) GetTotalCounts() *int32 {
	return s.TotalCounts
}

func (s *DedicatedIpPoolListResponseBody) SetCurrentPage(v string) *DedicatedIpPoolListResponseBody {
	s.CurrentPage = &v
	return s
}

func (s *DedicatedIpPoolListResponseBody) SetHasMore(v bool) *DedicatedIpPoolListResponseBody {
	s.HasMore = &v
	return s
}

func (s *DedicatedIpPoolListResponseBody) SetIpPools(v []*DedicatedIpPoolListResponseBodyIpPools) *DedicatedIpPoolListResponseBody {
	s.IpPools = v
	return s
}

func (s *DedicatedIpPoolListResponseBody) SetPageSize(v string) *DedicatedIpPoolListResponseBody {
	s.PageSize = &v
	return s
}

func (s *DedicatedIpPoolListResponseBody) SetRequestId(v string) *DedicatedIpPoolListResponseBody {
	s.RequestId = &v
	return s
}

func (s *DedicatedIpPoolListResponseBody) SetTotalCounts(v int32) *DedicatedIpPoolListResponseBody {
	s.TotalCounts = &v
	return s
}

func (s *DedicatedIpPoolListResponseBody) Validate() error {
	if s.IpPools != nil {
		for _, item := range s.IpPools {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DedicatedIpPoolListResponseBodyIpPools struct {
	// The time when the IP pool was created. The time follows the ISO 8601 standard in UTC and is accurate to seconds.
	//
	// example:
	//
	// 2025-05-23T07:41:43Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The ID of the IP pool.
	//
	// example:
	//
	// 55xxxcff-ff22-4c00-854b-8997xxxxxx3a
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The number of source IP addresses.
	//
	// example:
	//
	// 1
	IpCount *int32 `json:"IpCount,omitempty" xml:"IpCount,omitempty"`
	// The list of IP addresses.
	Ips []*DedicatedIpPoolListResponseBodyIpPoolsIps `json:"Ips,omitempty" xml:"Ips,omitempty" type:"Repeated"`
	// The name of the IP pool.
	//
	// example:
	//
	// demo-ip-pool
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s DedicatedIpPoolListResponseBodyIpPools) String() string {
	return dara.Prettify(s)
}

func (s DedicatedIpPoolListResponseBodyIpPools) GoString() string {
	return s.String()
}

func (s *DedicatedIpPoolListResponseBodyIpPools) GetCreateTime() *string {
	return s.CreateTime
}

func (s *DedicatedIpPoolListResponseBodyIpPools) GetId() *string {
	return s.Id
}

func (s *DedicatedIpPoolListResponseBodyIpPools) GetIpCount() *int32 {
	return s.IpCount
}

func (s *DedicatedIpPoolListResponseBodyIpPools) GetIps() []*DedicatedIpPoolListResponseBodyIpPoolsIps {
	return s.Ips
}

func (s *DedicatedIpPoolListResponseBodyIpPools) GetName() *string {
	return s.Name
}

func (s *DedicatedIpPoolListResponseBodyIpPools) SetCreateTime(v string) *DedicatedIpPoolListResponseBodyIpPools {
	s.CreateTime = &v
	return s
}

func (s *DedicatedIpPoolListResponseBodyIpPools) SetId(v string) *DedicatedIpPoolListResponseBodyIpPools {
	s.Id = &v
	return s
}

func (s *DedicatedIpPoolListResponseBodyIpPools) SetIpCount(v int32) *DedicatedIpPoolListResponseBodyIpPools {
	s.IpCount = &v
	return s
}

func (s *DedicatedIpPoolListResponseBodyIpPools) SetIps(v []*DedicatedIpPoolListResponseBodyIpPoolsIps) *DedicatedIpPoolListResponseBodyIpPools {
	s.Ips = v
	return s
}

func (s *DedicatedIpPoolListResponseBodyIpPools) SetName(v string) *DedicatedIpPoolListResponseBodyIpPools {
	s.Name = &v
	return s
}

func (s *DedicatedIpPoolListResponseBodyIpPools) Validate() error {
	if s.Ips != nil {
		for _, item := range s.Ips {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DedicatedIpPoolListResponseBodyIpPoolsIps struct {
	// The instance ID.
	//
	// example:
	//
	// dmipsg15cdc5517xxxxxx696b25f47xxx8627f
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The IP address.
	//
	// example:
	//
	// 172.20.2.246
	Ip *string `json:"Ip,omitempty" xml:"Ip,omitempty"`
	// The zone ID.
	//
	// example:
	//
	// us-east-1b
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s DedicatedIpPoolListResponseBodyIpPoolsIps) String() string {
	return dara.Prettify(s)
}

func (s DedicatedIpPoolListResponseBodyIpPoolsIps) GoString() string {
	return s.String()
}

func (s *DedicatedIpPoolListResponseBodyIpPoolsIps) GetId() *string {
	return s.Id
}

func (s *DedicatedIpPoolListResponseBodyIpPoolsIps) GetIp() *string {
	return s.Ip
}

func (s *DedicatedIpPoolListResponseBodyIpPoolsIps) GetZoneId() *string {
	return s.ZoneId
}

func (s *DedicatedIpPoolListResponseBodyIpPoolsIps) SetId(v string) *DedicatedIpPoolListResponseBodyIpPoolsIps {
	s.Id = &v
	return s
}

func (s *DedicatedIpPoolListResponseBodyIpPoolsIps) SetIp(v string) *DedicatedIpPoolListResponseBodyIpPoolsIps {
	s.Ip = &v
	return s
}

func (s *DedicatedIpPoolListResponseBodyIpPoolsIps) SetZoneId(v string) *DedicatedIpPoolListResponseBodyIpPoolsIps {
	s.ZoneId = &v
	return s
}

func (s *DedicatedIpPoolListResponseBodyIpPoolsIps) Validate() error {
	return dara.Validate(s)
}
