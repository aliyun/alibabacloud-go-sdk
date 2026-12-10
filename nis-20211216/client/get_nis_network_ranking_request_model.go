// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetNisNetworkRankingRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccountIds(v []*string) *GetNisNetworkRankingRequest
	GetAccountIds() []*string
	SetBeginTime(v int64) *GetNisNetworkRankingRequest
	GetBeginTime() *int64
	SetDirection(v string) *GetNisNetworkRankingRequest
	GetDirection() *string
	SetEndTime(v int64) *GetNisNetworkRankingRequest
	GetEndTime() *int64
	SetFilter(v []*GetNisNetworkRankingRequestFilter) *GetNisNetworkRankingRequest
	GetFilter() []*GetNisNetworkRankingRequestFilter
	SetGroupBy(v string) *GetNisNetworkRankingRequest
	GetGroupBy() *string
	SetOrderBy(v string) *GetNisNetworkRankingRequest
	GetOrderBy() *string
	SetRegionNo(v string) *GetNisNetworkRankingRequest
	GetRegionNo() *string
	SetResourceType(v string) *GetNisNetworkRankingRequest
	GetResourceType() *string
	SetSort(v string) *GetNisNetworkRankingRequest
	GetSort() *string
	SetTopN(v int32) *GetNisNetworkRankingRequest
	GetTopN() *int32
	SetUseCrossAccount(v bool) *GetNisNetworkRankingRequest
	GetUseCrossAccount() *bool
}

type GetNisNetworkRankingRequest struct {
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
	Filter []*GetNisNetworkRankingRequestFilter `json:"Filter,omitempty" xml:"Filter,omitempty" type:"Repeated"`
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

func (s GetNisNetworkRankingRequest) String() string {
	return dara.Prettify(s)
}

func (s GetNisNetworkRankingRequest) GoString() string {
	return s.String()
}

func (s *GetNisNetworkRankingRequest) GetAccountIds() []*string {
	return s.AccountIds
}

func (s *GetNisNetworkRankingRequest) GetBeginTime() *int64 {
	return s.BeginTime
}

func (s *GetNisNetworkRankingRequest) GetDirection() *string {
	return s.Direction
}

func (s *GetNisNetworkRankingRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *GetNisNetworkRankingRequest) GetFilter() []*GetNisNetworkRankingRequestFilter {
	return s.Filter
}

func (s *GetNisNetworkRankingRequest) GetGroupBy() *string {
	return s.GroupBy
}

func (s *GetNisNetworkRankingRequest) GetOrderBy() *string {
	return s.OrderBy
}

func (s *GetNisNetworkRankingRequest) GetRegionNo() *string {
	return s.RegionNo
}

func (s *GetNisNetworkRankingRequest) GetResourceType() *string {
	return s.ResourceType
}

func (s *GetNisNetworkRankingRequest) GetSort() *string {
	return s.Sort
}

func (s *GetNisNetworkRankingRequest) GetTopN() *int32 {
	return s.TopN
}

func (s *GetNisNetworkRankingRequest) GetUseCrossAccount() *bool {
	return s.UseCrossAccount
}

func (s *GetNisNetworkRankingRequest) SetAccountIds(v []*string) *GetNisNetworkRankingRequest {
	s.AccountIds = v
	return s
}

func (s *GetNisNetworkRankingRequest) SetBeginTime(v int64) *GetNisNetworkRankingRequest {
	s.BeginTime = &v
	return s
}

func (s *GetNisNetworkRankingRequest) SetDirection(v string) *GetNisNetworkRankingRequest {
	s.Direction = &v
	return s
}

func (s *GetNisNetworkRankingRequest) SetEndTime(v int64) *GetNisNetworkRankingRequest {
	s.EndTime = &v
	return s
}

func (s *GetNisNetworkRankingRequest) SetFilter(v []*GetNisNetworkRankingRequestFilter) *GetNisNetworkRankingRequest {
	s.Filter = v
	return s
}

func (s *GetNisNetworkRankingRequest) SetGroupBy(v string) *GetNisNetworkRankingRequest {
	s.GroupBy = &v
	return s
}

func (s *GetNisNetworkRankingRequest) SetOrderBy(v string) *GetNisNetworkRankingRequest {
	s.OrderBy = &v
	return s
}

func (s *GetNisNetworkRankingRequest) SetRegionNo(v string) *GetNisNetworkRankingRequest {
	s.RegionNo = &v
	return s
}

func (s *GetNisNetworkRankingRequest) SetResourceType(v string) *GetNisNetworkRankingRequest {
	s.ResourceType = &v
	return s
}

func (s *GetNisNetworkRankingRequest) SetSort(v string) *GetNisNetworkRankingRequest {
	s.Sort = &v
	return s
}

func (s *GetNisNetworkRankingRequest) SetTopN(v int32) *GetNisNetworkRankingRequest {
	s.TopN = &v
	return s
}

func (s *GetNisNetworkRankingRequest) SetUseCrossAccount(v bool) *GetNisNetworkRankingRequest {
	s.UseCrossAccount = &v
	return s
}

func (s *GetNisNetworkRankingRequest) Validate() error {
	if s.Filter != nil {
		for _, item := range s.Filter {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetNisNetworkRankingRequestFilter struct {
	// The name of the filter condition.
	//
	// example:
	//
	// instanceId
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The value of the filter condition.
	//
	// example:
	//
	// lb-2zxxxxz1d
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s GetNisNetworkRankingRequestFilter) String() string {
	return dara.Prettify(s)
}

func (s GetNisNetworkRankingRequestFilter) GoString() string {
	return s.String()
}

func (s *GetNisNetworkRankingRequestFilter) GetName() *string {
	return s.Name
}

func (s *GetNisNetworkRankingRequestFilter) GetValue() *string {
	return s.Value
}

func (s *GetNisNetworkRankingRequestFilter) SetName(v string) *GetNisNetworkRankingRequestFilter {
	s.Name = &v
	return s
}

func (s *GetNisNetworkRankingRequestFilter) SetValue(v string) *GetNisNetworkRankingRequestFilter {
	s.Value = &v
	return s
}

func (s *GetNisNetworkRankingRequestFilter) Validate() error {
	return dara.Validate(s)
}
