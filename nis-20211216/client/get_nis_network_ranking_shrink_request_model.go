// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetNisNetworkRankingShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccountIds(v []*string) *GetNisNetworkRankingShrinkRequest
	GetAccountIds() []*string
	SetBeginTime(v int64) *GetNisNetworkRankingShrinkRequest
	GetBeginTime() *int64
	SetDirection(v string) *GetNisNetworkRankingShrinkRequest
	GetDirection() *string
	SetEndTime(v int64) *GetNisNetworkRankingShrinkRequest
	GetEndTime() *int64
	SetFilterShrink(v string) *GetNisNetworkRankingShrinkRequest
	GetFilterShrink() *string
	SetGroupBy(v string) *GetNisNetworkRankingShrinkRequest
	GetGroupBy() *string
	SetOrderBy(v string) *GetNisNetworkRankingShrinkRequest
	GetOrderBy() *string
	SetRegionNo(v string) *GetNisNetworkRankingShrinkRequest
	GetRegionNo() *string
	SetResourceType(v string) *GetNisNetworkRankingShrinkRequest
	GetResourceType() *string
	SetSort(v string) *GetNisNetworkRankingShrinkRequest
	GetSort() *string
	SetTopN(v int32) *GetNisNetworkRankingShrinkRequest
	GetTopN() *int32
	SetUseCrossAccount(v bool) *GetNisNetworkRankingShrinkRequest
	GetUseCrossAccount() *bool
}

type GetNisNetworkRankingShrinkRequest struct {
	// The explicitly passed RAM user IDs.
	AccountIds []*string `json:"AccountIds,omitempty" xml:"AccountIds,omitempty" type:"Repeated"`
	// The start timestamp. Unit: **ms**. If this parameter is not specified, the data of the last 1 hour is queried by default.
	//
	// example:
	//
	// 1684373600099
	BeginTime *int64 `json:"BeginTime,omitempty" xml:"BeginTime,omitempty"`
	// The traffic direction based on Alibaba Cloud resources. Valid values:
	//
	// - in: inbound traffic to the resource.
	//
	// - out: outbound traffic from the resource.
	//
	// 	Notice: For cross-region network traffic analysis, only outbound traffic is collected. Therefore, if you specify in, it is processed as out.
	//
	// For intra-region and inter-region performance observability, the source or destination must be specified in the Filter parameter. Therefore, specifying Direction has no effect.
	//
	// This parameter is required.
	//
	// example:
	//
	// in
	Direction *string `json:"Direction,omitempty" xml:"Direction,omitempty"`
	// The end timestamp. Unit: **ms**. If this parameter is not specified, the data of the last 1 hour is queried by default. If only BeginTime is specified, the data of 1 hour after BeginTime is queried.
	//
	// example:
	//
	// 1684379093000
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The filter conditions for focused network traffic analysis.
	FilterShrink *string `json:"Filter,omitempty" xml:"Filter,omitempty"`
	// The dimension for metric ranking. Valid values in different scenarios:
	//
	//  <br>Full flow data ranking analysis:
	//
	// - Tuple1: 1-tuple. Provides full flow data ranking analysis at the cloud IP address granularity.
	//
	// - Tuple2: 2-tuple. Provides full flow data ranking analysis at the source and destination IP address granularity.
	//
	// - Tuple5: 5-tuple. Provides full flow data ranking analysis at the source and destination IP address, port, and protocol granularity.
	//
	//  Traffic statistics ranking analysis:
	//
	// - Protocol: aggregates traffic by protocol type.
	//
	// - SourcePort: aggregates traffic by source port.
	//
	// - DestinationPort: aggregates traffic by destination port.
	//
	// - InstanceId: aggregates traffic by cloud resource ID.
	//
	// - IpPair: aggregates traffic by source and destination IP address pair.
	//
	// - Country: aggregates traffic by client country.
	//
	// - Province: aggregates traffic by client province.
	//
	// - City: aggregates traffic by client city.
	//
	// - ISP: aggregates traffic by client ISP.
	//
	// - ASN: aggregates traffic by client ISP ASN.
	//
	// - CityASN: aggregates traffic by client city and ISP ASN.
	//
	// - RegionPair: aggregates traffic by CEN cross-region access.
	//
	// Network access performance ranking analysis:
	//
	// - CountryIsp: ranks the performance of accessing the Internet from a specified region by country and ISP.
	//
	// - Province: ranks the performance of accessing domestic provinces from a specified region.
	//
	// - ProvinceIsp: ranks the performance of accessing domestic provinces and ISPs from a specified region.
	//
	// - RegionPair: ranks the cross-region mutual access performance in Alibaba Cloud.
	//
	// - ZonePair: ranks the mutual access performance between zones in a specified region.
	//
	// This parameter is required.
	//
	// example:
	//
	// Protocol
	GroupBy *string `json:"GroupBy,omitempty" xml:"GroupBy,omitempty"`
	// The metric for ranking Internet traffic. The value is case-sensitive. Valid values:
	//
	//
	//
	// - bps: bits per second.
	//
	// - pps: packets per second.
	//
	// - ByteCount: total number of bytes.
	//
	// - PacketCount: total number of packets.
	//
	// - rtt: the RTT when a TCP connection is established.
	//
	// - RetransmitRate: the retransmission rate.
	//
	// - RatelimitDropPps: the packet drop rate due to throttling.
	//
	// - ActiveSessionCount: the number of concurrent sessions.
	//
	// - NewSessionPerSecond: the number of new sessions per second.
	//
	// This parameter is required.
	//
	// example:
	//
	// bps
	OrderBy *string `json:"OrderBy,omitempty" xml:"OrderBy,omitempty"`
	// The region of the resource.
	//
	// example:
	//
	// cn-beijing
	RegionNo *string `json:"RegionNo,omitempty" xml:"RegionNo,omitempty"`
	// The type of Alibaba Cloud network resource used for traffic forwarding analysis. Valid values:
	//
	// - AccessInternetIpV4: all Alibaba Cloud public IPv4 addresses.
	//
	// - AccessInternetIpV4Limited: all Alibaba Cloud public IPv4 addresses subject to region-based throttling.
	//
	// - ElasticIP: elastic IP addresses (EIPs) (IPv4).
	//
	// - PublicIpEcs: static public IP addresses assigned to ECS instances (IPv4).
	//
	// - PublicIpClb: static public IP addresses assigned to CLB instances (IPv4).
	//
	// - NAT: outbound Internet traffic through SNAT.
	//
	// - TR: traffic flowing through Cloud Enterprise Network (CEN) transit routers.
	//
	// - TRAttachment: traffic flowing through CEN network instances, including intra-region and inter-region connections.
	//
	// - VBR: traffic flowing through virtual border routers (VBRs).
	//
	// - GA: traffic flowing through Global Accelerator (GA).
	//
	// - InternetProbing: Internet probing quality data.
	//
	// - IntranetProbing: internal network probing quality data.
	//
	// This parameter is required.
	//
	// example:
	//
	// AccessInternetIpV4
	ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
	// The sort order. Default value: desc. Valid values:
	//
	// - asc: ascending order.
	//
	// - desc: descending order.
	//
	// example:
	//
	// desc
	Sort *string `json:"Sort,omitempty" xml:"Sort,omitempty"`
	// The number of top-ranked results to display. Default value: **10**, which indicates that the top 10 results are displayed by default. Maximum value: **100**.
	//
	// example:
	//
	// 10
	TopN *int32 `json:"TopN,omitempty" xml:"TopN,omitempty"`
	// Specifies whether to use the multi-account access mode. This parameter is reserved and currently not supported.
	//
	// example:
	//
	// false
	UseCrossAccount *bool `json:"UseCrossAccount,omitempty" xml:"UseCrossAccount,omitempty"`
}

func (s GetNisNetworkRankingShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GetNisNetworkRankingShrinkRequest) GoString() string {
	return s.String()
}

func (s *GetNisNetworkRankingShrinkRequest) GetAccountIds() []*string {
	return s.AccountIds
}

func (s *GetNisNetworkRankingShrinkRequest) GetBeginTime() *int64 {
	return s.BeginTime
}

func (s *GetNisNetworkRankingShrinkRequest) GetDirection() *string {
	return s.Direction
}

func (s *GetNisNetworkRankingShrinkRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *GetNisNetworkRankingShrinkRequest) GetFilterShrink() *string {
	return s.FilterShrink
}

func (s *GetNisNetworkRankingShrinkRequest) GetGroupBy() *string {
	return s.GroupBy
}

func (s *GetNisNetworkRankingShrinkRequest) GetOrderBy() *string {
	return s.OrderBy
}

func (s *GetNisNetworkRankingShrinkRequest) GetRegionNo() *string {
	return s.RegionNo
}

func (s *GetNisNetworkRankingShrinkRequest) GetResourceType() *string {
	return s.ResourceType
}

func (s *GetNisNetworkRankingShrinkRequest) GetSort() *string {
	return s.Sort
}

func (s *GetNisNetworkRankingShrinkRequest) GetTopN() *int32 {
	return s.TopN
}

func (s *GetNisNetworkRankingShrinkRequest) GetUseCrossAccount() *bool {
	return s.UseCrossAccount
}

func (s *GetNisNetworkRankingShrinkRequest) SetAccountIds(v []*string) *GetNisNetworkRankingShrinkRequest {
	s.AccountIds = v
	return s
}

func (s *GetNisNetworkRankingShrinkRequest) SetBeginTime(v int64) *GetNisNetworkRankingShrinkRequest {
	s.BeginTime = &v
	return s
}

func (s *GetNisNetworkRankingShrinkRequest) SetDirection(v string) *GetNisNetworkRankingShrinkRequest {
	s.Direction = &v
	return s
}

func (s *GetNisNetworkRankingShrinkRequest) SetEndTime(v int64) *GetNisNetworkRankingShrinkRequest {
	s.EndTime = &v
	return s
}

func (s *GetNisNetworkRankingShrinkRequest) SetFilterShrink(v string) *GetNisNetworkRankingShrinkRequest {
	s.FilterShrink = &v
	return s
}

func (s *GetNisNetworkRankingShrinkRequest) SetGroupBy(v string) *GetNisNetworkRankingShrinkRequest {
	s.GroupBy = &v
	return s
}

func (s *GetNisNetworkRankingShrinkRequest) SetOrderBy(v string) *GetNisNetworkRankingShrinkRequest {
	s.OrderBy = &v
	return s
}

func (s *GetNisNetworkRankingShrinkRequest) SetRegionNo(v string) *GetNisNetworkRankingShrinkRequest {
	s.RegionNo = &v
	return s
}

func (s *GetNisNetworkRankingShrinkRequest) SetResourceType(v string) *GetNisNetworkRankingShrinkRequest {
	s.ResourceType = &v
	return s
}

func (s *GetNisNetworkRankingShrinkRequest) SetSort(v string) *GetNisNetworkRankingShrinkRequest {
	s.Sort = &v
	return s
}

func (s *GetNisNetworkRankingShrinkRequest) SetTopN(v int32) *GetNisNetworkRankingShrinkRequest {
	s.TopN = &v
	return s
}

func (s *GetNisNetworkRankingShrinkRequest) SetUseCrossAccount(v bool) *GetNisNetworkRankingShrinkRequest {
	s.UseCrossAccount = &v
	return s
}

func (s *GetNisNetworkRankingShrinkRequest) Validate() error {
	return dara.Validate(s)
}
