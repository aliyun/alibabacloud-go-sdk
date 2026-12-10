// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStartNisTrafficRankingRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBeginTime(v int64) *StartNisTrafficRankingRequest
	GetBeginTime() *int64
	SetDirection(v string) *StartNisTrafficRankingRequest
	GetDirection() *string
	SetEndTime(v int64) *StartNisTrafficRankingRequest
	GetEndTime() *int64
	SetFilter(v []*StartNisTrafficRankingRequestFilter) *StartNisTrafficRankingRequest
	GetFilter() []*StartNisTrafficRankingRequestFilter
	SetGroupBy(v []*string) *StartNisTrafficRankingRequest
	GetGroupBy() []*string
	SetLanguage(v string) *StartNisTrafficRankingRequest
	GetLanguage() *string
	SetMaxResults(v int32) *StartNisTrafficRankingRequest
	GetMaxResults() *int32
	SetNextToken(v string) *StartNisTrafficRankingRequest
	GetNextToken() *string
	SetOrderBy(v string) *StartNisTrafficRankingRequest
	GetOrderBy() *string
	SetRegionNo(v string) *StartNisTrafficRankingRequest
	GetRegionNo() *string
	SetSort(v string) *StartNisTrafficRankingRequest
	GetSort() *string
	SetStorageInterval(v int32) *StartNisTrafficRankingRequest
	GetStorageInterval() *int32
	SetTopN(v int32) *StartNisTrafficRankingRequest
	GetTopN() *int32
	SetTrafficAnalyzerId(v string) *StartNisTrafficRankingRequest
	GetTrafficAnalyzerId() *string
	SetTrafficScenario(v string) *StartNisTrafficRankingRequest
	GetTrafficScenario() *string
	SetTupleDimension(v string) *StartNisTrafficRankingRequest
	GetTupleDimension() *string
}

type StartNisTrafficRankingRequest struct {
	// The start timestamp of the query, in milliseconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1638239092000
	BeginTime *int64 `json:"BeginTime,omitempty" xml:"BeginTime,omitempty"`
	// The network traffic direction based on Alibaba Cloud resources.
	//
	// In: inbound traffic to the destination resource.
	//
	// Out: outbound traffic from the destination resource.
	//
	// - VPC flow log scenario (TrafficScenario = VpcFlowLogAll or VpcFlowLogInternet):
	//
	//   - In: inbound traffic to the ENI.
	//
	//   - Out: outbound traffic from the ENI.
	//
	// - TR flow log scenario (TrafficScenario = TRFlowLog):
	//
	//   - In: inbound traffic to the transit router.
	//
	//   - Out: outbound traffic from the transit router.
	//
	// - Internet Shared Bandwidth metric analysis scenario (TrafficScenario = CbwpMetric):
	//
	//   - In: inbound traffic to the EIP.
	//
	//   - Out: outbound traffic from the EIP.
	//
	// This parameter is required.
	//
	// example:
	//
	// Out
	Direction *string `json:"Direction,omitempty" xml:"Direction,omitempty"`
	// The end timestamp of the query, in milliseconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1684373700099
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The filter conditions used to perform focused network traffic analysis.
	Filter []*StartNisTrafficRankingRequestFilter `json:"Filter,omitempty" xml:"Filter,omitempty" type:"Repeated"`
	// The dimensions based on which traffic is aggregated and sorted.
	GroupBy []*string `json:"GroupBy,omitempty" xml:"GroupBy,omitempty" type:"Repeated"`
	// The language. Valid values: zh-CN and en-US.
	//
	// example:
	//
	// zh-CN
	Language *string `json:"Language,omitempty" xml:"Language,omitempty"`
	// The number of entries per page. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token for the next query. If this is the first query or no subsequent query is required, you do not need to specify this parameter. If a subsequent query is required, set this parameter to the NextToken value returned by the previous API call.
	//
	// example:
	//
	// 2A07PfBPlzmmNi/75Qca9SK73UfY48/+WBiREjfVfXqMQxtV8XckOg5lk7F2bhC+
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// You can rank traffic by the following metrics based on the TrafficScenario parameter:
	//
	// - TrafficScenario = VpcFlowLogAll or VpcFlowLogInternet (VPC flow log scenario):
	//
	//   - Bytes: bandwidth.
	//
	//   - Packets: number of packets.
	//
	//   - RoundTripTime: TCP RTT.
	//
	// - TrafficScenario = TRFlowLog (TR flow log scenario):
	//
	//   - Bytes: bandwidth.
	//
	//   - Packets: number of packets.
	//
	//   - PacketsLostNoRoute: packet loss due to missing routing.
	//
	//   - PacketsLostBlackhole: packet loss due to blackhole routing.
	//
	//   - PacketsLostTTLExpired: packet loss due to TTL timeout.
	//
	//   - BytesIncrease: bandwidth increase.
	//
	//   - BytesIncreaseRatio: bandwidth increase ratio.
	//
	// - TrafficScenario = CbwpMetric (Internet Shared Bandwidth metric analysis scenario):
	//
	//   - Bytes: bandwidth.
	//
	//   - Packets: number of packets.
	//
	// This parameter is required.
	//
	// example:
	//
	// Bytes
	OrderBy *string `json:"OrderBy,omitempty" xml:"OrderBy,omitempty"`
	// The region where the resource is deployed.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-shanghai
	RegionNo *string `json:"RegionNo,omitempty" xml:"RegionNo,omitempty"`
	// The sorting order for network traffic analysis. Valid values:
	//
	// - ASC: Ascending order.
	//
	// - DESC: Descending order.
	//
	// example:
	//
	// Desc
	Sort *string `json:"Sort,omitempty" xml:"Sort,omitempty"`
	// The storage bucket precision property.
	//
	// The storage bucket precision is used to query the specified storage aggregation epoch. It supports high precision (such as 1 minute) or long epoch (such as 1 day). The specific precision is determined by the network traffic analysis sampling interval of high-precision traffic statistics or long-epoch traffic statistics when creating or editing a network traffic analysis analyzer.
	//
	// - The storage precisions supported by the tuples corresponding to the network traffic analysis analyzer are:
	//
	//   - `1`: Minutes (1 minute).
	//
	//   - `10`: Minutes (10 minutes).
	//
	//   - `60`: Minutes (60 minutes, or 1 hour).
	//
	//   - `1440`: Minutes (1440 minutes, or 1 day).
	//
	// - The storage bucket precision is active for two typical purposes:
	//
	//   - High-precision traffic statistics: such as 1-minute, 10-minute, or 60-minute aggregation.
	//
	//   - Long-epoch traffic statistics: such as 1440-minute (1-day) aggregation.
	//
	// - When querying, pass a value to this field to specify the storage aggregation epoch to query. Examples:
	//
	//   - Pass `10`: Query short-epoch data with a 10-minute aggregation granularity.
	//
	//   - Pass `1440`: Query long-epoch data with a 1-day aggregation granularity.
	//
	// example:
	//
	// 10
	StorageInterval *int32 `json:"StorageInterval,omitempty" xml:"StorageInterval,omitempty"`
	// The number of entries to return for the traffic sorting query. You can specify a custom number. If this parameter is not specified, all traffic data that meets the specified conditions is sorted and analyzed within the performance support range of network traffic analysis data.
	//
	// example:
	//
	// 10
	TopN *int32 `json:"TopN,omitempty" xml:"TopN,omitempty"`
	// The ID of the network traffic analysis analyzer.
	//
	// This parameter is required.
	//
	// example:
	//
	// nta-262****ca07f
	TrafficAnalyzerId *string `json:"TrafficAnalyzerId,omitempty" xml:"TrafficAnalyzerId,omitempty"`
	// The supported analysis scenarios:
	//
	// - All VPC flow log analysis
	//
	// - Public network VPC flow log analysis
	//
	// - All transit router (TR) flow log analysis
	//
	// - Internet Shared Bandwidth metric analysis
	//
	// This parameter is required.
	//
	// example:
	//
	// VpcFlowLogAll
	TrafficScenario *string `json:"TrafficScenario,omitempty" xml:"TrafficScenario,omitempty"`
	// The traffic storage aggregation dimension.
	//
	// Based on the TrafficScenario parameter:
	//
	// - VpcFlowLogAll or VpcFlowLog: required. This parameter is used to specify a specific storage aggregation view, which corresponds to the storage aggregation property configured in the network traffic analysis analyzer.
	//
	// - TRFlowLog or CbwpMetric: optional. The dimension is automatically adapted based on the storage aggregation property of the network traffic analysis analyzer.
	//
	// example:
	//
	// Tuple1
	TupleDimension *string `json:"TupleDimension,omitempty" xml:"TupleDimension,omitempty"`
}

func (s StartNisTrafficRankingRequest) String() string {
	return dara.Prettify(s)
}

func (s StartNisTrafficRankingRequest) GoString() string {
	return s.String()
}

func (s *StartNisTrafficRankingRequest) GetBeginTime() *int64 {
	return s.BeginTime
}

func (s *StartNisTrafficRankingRequest) GetDirection() *string {
	return s.Direction
}

func (s *StartNisTrafficRankingRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *StartNisTrafficRankingRequest) GetFilter() []*StartNisTrafficRankingRequestFilter {
	return s.Filter
}

func (s *StartNisTrafficRankingRequest) GetGroupBy() []*string {
	return s.GroupBy
}

func (s *StartNisTrafficRankingRequest) GetLanguage() *string {
	return s.Language
}

func (s *StartNisTrafficRankingRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *StartNisTrafficRankingRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *StartNisTrafficRankingRequest) GetOrderBy() *string {
	return s.OrderBy
}

func (s *StartNisTrafficRankingRequest) GetRegionNo() *string {
	return s.RegionNo
}

func (s *StartNisTrafficRankingRequest) GetSort() *string {
	return s.Sort
}

func (s *StartNisTrafficRankingRequest) GetStorageInterval() *int32 {
	return s.StorageInterval
}

func (s *StartNisTrafficRankingRequest) GetTopN() *int32 {
	return s.TopN
}

func (s *StartNisTrafficRankingRequest) GetTrafficAnalyzerId() *string {
	return s.TrafficAnalyzerId
}

func (s *StartNisTrafficRankingRequest) GetTrafficScenario() *string {
	return s.TrafficScenario
}

func (s *StartNisTrafficRankingRequest) GetTupleDimension() *string {
	return s.TupleDimension
}

func (s *StartNisTrafficRankingRequest) SetBeginTime(v int64) *StartNisTrafficRankingRequest {
	s.BeginTime = &v
	return s
}

func (s *StartNisTrafficRankingRequest) SetDirection(v string) *StartNisTrafficRankingRequest {
	s.Direction = &v
	return s
}

func (s *StartNisTrafficRankingRequest) SetEndTime(v int64) *StartNisTrafficRankingRequest {
	s.EndTime = &v
	return s
}

func (s *StartNisTrafficRankingRequest) SetFilter(v []*StartNisTrafficRankingRequestFilter) *StartNisTrafficRankingRequest {
	s.Filter = v
	return s
}

func (s *StartNisTrafficRankingRequest) SetGroupBy(v []*string) *StartNisTrafficRankingRequest {
	s.GroupBy = v
	return s
}

func (s *StartNisTrafficRankingRequest) SetLanguage(v string) *StartNisTrafficRankingRequest {
	s.Language = &v
	return s
}

func (s *StartNisTrafficRankingRequest) SetMaxResults(v int32) *StartNisTrafficRankingRequest {
	s.MaxResults = &v
	return s
}

func (s *StartNisTrafficRankingRequest) SetNextToken(v string) *StartNisTrafficRankingRequest {
	s.NextToken = &v
	return s
}

func (s *StartNisTrafficRankingRequest) SetOrderBy(v string) *StartNisTrafficRankingRequest {
	s.OrderBy = &v
	return s
}

func (s *StartNisTrafficRankingRequest) SetRegionNo(v string) *StartNisTrafficRankingRequest {
	s.RegionNo = &v
	return s
}

func (s *StartNisTrafficRankingRequest) SetSort(v string) *StartNisTrafficRankingRequest {
	s.Sort = &v
	return s
}

func (s *StartNisTrafficRankingRequest) SetStorageInterval(v int32) *StartNisTrafficRankingRequest {
	s.StorageInterval = &v
	return s
}

func (s *StartNisTrafficRankingRequest) SetTopN(v int32) *StartNisTrafficRankingRequest {
	s.TopN = &v
	return s
}

func (s *StartNisTrafficRankingRequest) SetTrafficAnalyzerId(v string) *StartNisTrafficRankingRequest {
	s.TrafficAnalyzerId = &v
	return s
}

func (s *StartNisTrafficRankingRequest) SetTrafficScenario(v string) *StartNisTrafficRankingRequest {
	s.TrafficScenario = &v
	return s
}

func (s *StartNisTrafficRankingRequest) SetTupleDimension(v string) *StartNisTrafficRankingRequest {
	s.TupleDimension = &v
	return s
}

func (s *StartNisTrafficRankingRequest) Validate() error {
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

type StartNisTrafficRankingRequestFilter struct {
	// The supported filter condition label keys based on the TupleDimension and TrafficScenario fields:
	//
	// - `TrafficScenario = VpcFlowLogAll` / `VpcFlowLogInternet` (VPC flow log scenario):
	//
	//   - When `TupleDimension` is 1-tuple, the following keys are supported:
	//
	//     - `FlowAction`: The action type executed on the traffic after it matches the corresponding rule or policy. This parameter is required and does not support multiple values.
	//
	//     - `VpcId`: The VPC ID. Supports multiple values.
	//
	//     - `VSwitchId`: The vSwitch ID. Supports multiple values.
	//
	//     - `NetworkInterfaceId`: The elastic network interfaces (ENIs) and network interface controller (NIC) ID. Supports multiple values.
	//
	//     - `EcsId`: The cloud server ECS ID. Supports multiple values.
	//
	//     - `CloudIp`: The cloud IP address. Supports multiple values.
	//
	//   - When `TupleDimension` is 2-tuple, the following keys are supported:
	//
	//     - `FlowAction`: The action type executed on the traffic after it matches the corresponding rule or policy. This parameter is required and does not support multiple values.
	//
	//     - `VpcId`: The VPC ID. Supports multiple values.
	//
	//     - `VSwitchId`: The vSwitch ID. Supports multiple values.
	//
	//     - `NetworkInterfaceId`: The elastic network interfaces (ENIs) and network interface controller (NIC) ID. Supports multiple values.
	//
	//     - `EcsId`: The cloud server ECS ID. Supports multiple values.
	//
	//     - `SourceIp`: The source IP address. Supports multiple values.
	//
	//     - `DestinationIp`: The destination IP address. Supports multiple values.
	//
	//     - `TrafficPath`: The traffic path. Supports multiple values.
	//
	//   - When `TupleDimension` is 5-tuple, the following keys are supported:
	//
	//     - `FlowAction`: The action type executed on the traffic after it matches the corresponding rule or policy. This parameter is required and does not support multiple values.
	//
	//     - `VpcId`: The VPC ID. Supports multiple values.
	//
	//     - `VSwitchId`: The vSwitch ID. Supports multiple values.
	//
	//     - `NetworkInterfaceId`: The elastic network interfaces (ENIs) and network interface controller (NIC) ID. Supports multiple values.
	//
	//     - `EcsId`: The cloud server ECS ID. Supports multiple values.
	//
	//     - `SourceIp`: The source IP address.
	//
	//     - `DestinationIp`: The destination IP address.
	//
	//     - `TrafficPath`: The traffic path. Supports multiple values.
	//
	//     - `SourcePort`: The source port. Supports multiple values.
	//
	//     - `DestinationPort`: The destination port. Supports multiple values.
	//
	//     - `Protocol`: The network protocol. Supports multiple values.
	//
	//   - In the VPC public network scenario (`TrafficScenario = VpcFlowLogInternet`), when filtering by the Internet location, the following keys are additionally supported:
	//
	//     - `ClientCountry`: Filters network traffic analysis scope by country. Supports multiple values.
	//
	//     - `ClientCity`: Filters network traffic analysis scope by city. Supports multiple values.
	//
	//     - `ClientAsn`: Filters network traffic analysis scope by ASN. Supports multiple values.
	//
	//     - `ClientIsp`: Filters network traffic analysis scope by client ISP. Supports multiple values.
	//
	//   - In VPC scenarios, filtering by traffic metrics is supported for all:
	//
	//     - `MinBytes`: The minimum traffic volume for sorting, in bytes. Does not support multiple values.
	//
	//     - `MaxBytes`: The maximum traffic volume for sorting, in bytes. Does not support multiple values.
	//
	//     - `MinRoundTripTime`: The minimum RTT for sorting, in milliseconds. Does not support multiple values.
	//
	//     - `MaxRoundTripTime`: The maximum RTT for sorting, in milliseconds. Does not support multiple values.
	//
	//     - `MinPackages`: The minimum number of packets for sorting. Does not support multiple values.
	//
	//     - `MaxPackages`: The maximum number of packets for sorting. Does not support multiple values.
	//
	// ---
	//
	// - `TrafficScenario = TRFlowlog` (TR flow log scenario):
	//
	//   - When querying 2-tuple or adaptively using 2-tuple, the following keys are supported:
	//
	//     - `TransitRouterAttachmentId`: The forward routing router attachment ID. This parameter is required and does not support multiple values.
	//
	//     - `TransitRouterPairAttachmentId`: The peer forward routing router attachment ID. Supports multiple values.
	//
	//     - `TransitRouterId`: The forward routing router instance ID. Supports multiple values.
	//
	//     - `SourceIp`: The source IP address. Does not support multiple values when Operator is set to like, and supports multiple values when Operator is not set to like.
	//
	//     - `DestinationIp`: The destination IP address. Does not support multiple values when Operator is set to like, and supports multiple values when Operator is not set to like.
	//
	//     - `Dscp`: The differentiated services code point (DSCP). Supports multiple values.
	//
	//   - When querying 5-tuple or adaptively using 5-tuple, the following keys are additionally supported based on 2-tuple:
	//
	//     - `Protocol`: The network protocol. Supports multiple values.
	//
	//     - `SourcePort`: The source port. Supports multiple values.
	//
	//     - `DestinationPort`: The destination port. Supports multiple values.
	//
	//   - In `non-cross-region TR scenarios`, the following keys are additionally supported:
	//
	//     - `TransitRouterSourceResourceId`: The source network instance ID. Supports multiple values.
	//
	//     - `TransitRouterDestinationResourceId`: The destination network instance ID. Supports multiple values.
	//
	//   - In `VPC connection traffic scenarios`, the following keys are additionally supported:
	//
	//     - `TransitRouterSourceNetworkInterface`: The source forward routing router elastic network interfaces (ENIs) and network interface controller (NIC). Supports multiple values.
	//
	//     - `TransitRouterDestinationNetworkInterface`: The destination forward routing router elastic network interfaces (ENIs) and network interface controller (NIC). Supports multiple values.
	//
	//   - In TR scenarios, filtering by traffic metrics is supported for all:
	//
	//     - `MinBytes`: The minimum traffic volume for sorting, in bytes. Does not support multiple values.
	//
	//     - `MaxBytes`: The maximum traffic volume for sorting, in bytes. Does not support multiple values.
	//
	//     - `MinPackages`: The minimum number of packets for sorting. Does not support multiple values.
	//
	//     - `MaxPackages`: The maximum number of packets for sorting. Does not support multiple values.
	//
	//     - `MinPacketsLostNoRoute`: The minimum number of packets dropped due to no route. Does not support multiple values.
	//
	//     - `MinPacketsLostBlackhole`: The minimum number of packets dropped due to blackhole routing. Does not support multiple values.
	//
	//     - `MinPacketsLostTTLExpired`: The minimum number of packets dropped due to TTL timeout. Does not support multiple values.
	//
	//     - `MaxPacketsLostNoRoute`: The maximum number of packets dropped due to no route. Does not support multiple values.
	//
	//     - `MaxPacketsLostBlackhole`: The maximum number of packets dropped due to blackhole routing. Does not support multiple values.
	//
	//     - `MaxPacketsLostTTLExpired`: The maximum number of packets dropped due to TTL timeout. Does not support multiple values.
	//
	// ---
	//
	// - `TrafficScenario = CbwpMetric` (Internet Shared Bandwidth metric analysis scenario):
	//
	//   - Filter by conditions, the following keys are supported:
	//
	//     - `PublicIpAddress`: The public IP address of the associated EIP. Does not support multiple values when Operator is set to like, and supports multiple values when Operator is not set to like.
	//
	//     - `BindingResourceType`: The resource type of the instance associated with the EIP. Supports multiple values.
	//
	//     - `BindingResourceId`: The resource ID of the instance associated with the EIP. Supports multiple values.
	//
	//     - `CbwpId`: The Internet Shared Bandwidth plan ID. This parameter is required and does not support multiple values.
	//
	//     - `InstanceId`: The EIP ID associated with the Internet Shared Bandwidth plan. Supports multiple values.
	//
	//   - In CBWP scenarios, filtering by traffic metrics is supported for all:
	//
	//     - `MinBytes`: The minimum traffic volume for sorting, in bytes. Does not support multiple values.
	//
	//     - `MaxBytes`: The maximum traffic volume for sorting, in bytes. Does not support multiple values.
	//
	//     - `MinPackages`: The minimum number of packets for sorting. Does not support multiple values.
	//
	//     - `MaxPackages`: The maximum number of packets for sorting. Does not support multiple values.
	//
	// example:
	//
	// FlowAction
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The operator used for character string matching on the specified value based on the key type. Some keys support operators for each branch. Valid values (default value: `in`):
	//
	// - `in`: Equal to.
	//
	// - `not in`: Not equal to.
	//
	// - `like`: Contains.
	//
	// Based on the TupleDimension and TrafficScenario fields, the support for `like` is as follows:
	//
	// - `TrafficScenario = VpcFlowLogAll` / `VpcFlowLogInternet` (VPC flow log scenario):
	//
	//   - When the key is one of the following fields, `like` is supported:
	//
	//     - `CloudIp`
	//
	//     - `SourceIp`
	//
	//     - `DestinationIp`
	//
	// - `TrafficScenario = TRFlowlog` (TR flow log scenario):
	//
	//   - When the key is one of the following fields, `like` is supported:
	//
	//     - `SourceIp`
	//
	//     - `DestinationIp`
	//
	// - `TrafficScenario = CbwpMetric` (Internet Shared Bandwidth metric analysis scenario):
	//
	//   - When the key is one of the following fields, `like` is supported:
	//
	//     - `PublicIpAddress`
	//
	// Except for the preceding fields, other fields only support the `in` and `not in` operators.
	//
	// example:
	//
	// in
	Operator *string `json:"Operator,omitempty" xml:"Operator,omitempty"`
	// The value of the filter condition.
	Value []*string `json:"Value,omitempty" xml:"Value,omitempty" type:"Repeated"`
}

func (s StartNisTrafficRankingRequestFilter) String() string {
	return dara.Prettify(s)
}

func (s StartNisTrafficRankingRequestFilter) GoString() string {
	return s.String()
}

func (s *StartNisTrafficRankingRequestFilter) GetKey() *string {
	return s.Key
}

func (s *StartNisTrafficRankingRequestFilter) GetOperator() *string {
	return s.Operator
}

func (s *StartNisTrafficRankingRequestFilter) GetValue() []*string {
	return s.Value
}

func (s *StartNisTrafficRankingRequestFilter) SetKey(v string) *StartNisTrafficRankingRequestFilter {
	s.Key = &v
	return s
}

func (s *StartNisTrafficRankingRequestFilter) SetOperator(v string) *StartNisTrafficRankingRequestFilter {
	s.Operator = &v
	return s
}

func (s *StartNisTrafficRankingRequestFilter) SetValue(v []*string) *StartNisTrafficRankingRequestFilter {
	s.Value = v
	return s
}

func (s *StartNisTrafficRankingRequestFilter) Validate() error {
	return dara.Validate(s)
}
