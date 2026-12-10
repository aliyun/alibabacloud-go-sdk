// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStartNisTrafficRankingShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBeginTime(v int64) *StartNisTrafficRankingShrinkRequest
	GetBeginTime() *int64
	SetDirection(v string) *StartNisTrafficRankingShrinkRequest
	GetDirection() *string
	SetEndTime(v int64) *StartNisTrafficRankingShrinkRequest
	GetEndTime() *int64
	SetFilterShrink(v string) *StartNisTrafficRankingShrinkRequest
	GetFilterShrink() *string
	SetGroupByShrink(v string) *StartNisTrafficRankingShrinkRequest
	GetGroupByShrink() *string
	SetLanguage(v string) *StartNisTrafficRankingShrinkRequest
	GetLanguage() *string
	SetMaxResults(v int32) *StartNisTrafficRankingShrinkRequest
	GetMaxResults() *int32
	SetNextToken(v string) *StartNisTrafficRankingShrinkRequest
	GetNextToken() *string
	SetOrderBy(v string) *StartNisTrafficRankingShrinkRequest
	GetOrderBy() *string
	SetRegionNo(v string) *StartNisTrafficRankingShrinkRequest
	GetRegionNo() *string
	SetSort(v string) *StartNisTrafficRankingShrinkRequest
	GetSort() *string
	SetStorageInterval(v int32) *StartNisTrafficRankingShrinkRequest
	GetStorageInterval() *int32
	SetTopN(v int32) *StartNisTrafficRankingShrinkRequest
	GetTopN() *int32
	SetTrafficAnalyzerId(v string) *StartNisTrafficRankingShrinkRequest
	GetTrafficAnalyzerId() *string
	SetTrafficScenario(v string) *StartNisTrafficRankingShrinkRequest
	GetTrafficScenario() *string
	SetTupleDimension(v string) *StartNisTrafficRankingShrinkRequest
	GetTupleDimension() *string
}

type StartNisTrafficRankingShrinkRequest struct {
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
	FilterShrink *string `json:"Filter,omitempty" xml:"Filter,omitempty"`
	// The dimensions based on which traffic is aggregated and sorted.
	GroupByShrink *string `json:"GroupBy,omitempty" xml:"GroupBy,omitempty"`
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

func (s StartNisTrafficRankingShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s StartNisTrafficRankingShrinkRequest) GoString() string {
	return s.String()
}

func (s *StartNisTrafficRankingShrinkRequest) GetBeginTime() *int64 {
	return s.BeginTime
}

func (s *StartNisTrafficRankingShrinkRequest) GetDirection() *string {
	return s.Direction
}

func (s *StartNisTrafficRankingShrinkRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *StartNisTrafficRankingShrinkRequest) GetFilterShrink() *string {
	return s.FilterShrink
}

func (s *StartNisTrafficRankingShrinkRequest) GetGroupByShrink() *string {
	return s.GroupByShrink
}

func (s *StartNisTrafficRankingShrinkRequest) GetLanguage() *string {
	return s.Language
}

func (s *StartNisTrafficRankingShrinkRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *StartNisTrafficRankingShrinkRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *StartNisTrafficRankingShrinkRequest) GetOrderBy() *string {
	return s.OrderBy
}

func (s *StartNisTrafficRankingShrinkRequest) GetRegionNo() *string {
	return s.RegionNo
}

func (s *StartNisTrafficRankingShrinkRequest) GetSort() *string {
	return s.Sort
}

func (s *StartNisTrafficRankingShrinkRequest) GetStorageInterval() *int32 {
	return s.StorageInterval
}

func (s *StartNisTrafficRankingShrinkRequest) GetTopN() *int32 {
	return s.TopN
}

func (s *StartNisTrafficRankingShrinkRequest) GetTrafficAnalyzerId() *string {
	return s.TrafficAnalyzerId
}

func (s *StartNisTrafficRankingShrinkRequest) GetTrafficScenario() *string {
	return s.TrafficScenario
}

func (s *StartNisTrafficRankingShrinkRequest) GetTupleDimension() *string {
	return s.TupleDimension
}

func (s *StartNisTrafficRankingShrinkRequest) SetBeginTime(v int64) *StartNisTrafficRankingShrinkRequest {
	s.BeginTime = &v
	return s
}

func (s *StartNisTrafficRankingShrinkRequest) SetDirection(v string) *StartNisTrafficRankingShrinkRequest {
	s.Direction = &v
	return s
}

func (s *StartNisTrafficRankingShrinkRequest) SetEndTime(v int64) *StartNisTrafficRankingShrinkRequest {
	s.EndTime = &v
	return s
}

func (s *StartNisTrafficRankingShrinkRequest) SetFilterShrink(v string) *StartNisTrafficRankingShrinkRequest {
	s.FilterShrink = &v
	return s
}

func (s *StartNisTrafficRankingShrinkRequest) SetGroupByShrink(v string) *StartNisTrafficRankingShrinkRequest {
	s.GroupByShrink = &v
	return s
}

func (s *StartNisTrafficRankingShrinkRequest) SetLanguage(v string) *StartNisTrafficRankingShrinkRequest {
	s.Language = &v
	return s
}

func (s *StartNisTrafficRankingShrinkRequest) SetMaxResults(v int32) *StartNisTrafficRankingShrinkRequest {
	s.MaxResults = &v
	return s
}

func (s *StartNisTrafficRankingShrinkRequest) SetNextToken(v string) *StartNisTrafficRankingShrinkRequest {
	s.NextToken = &v
	return s
}

func (s *StartNisTrafficRankingShrinkRequest) SetOrderBy(v string) *StartNisTrafficRankingShrinkRequest {
	s.OrderBy = &v
	return s
}

func (s *StartNisTrafficRankingShrinkRequest) SetRegionNo(v string) *StartNisTrafficRankingShrinkRequest {
	s.RegionNo = &v
	return s
}

func (s *StartNisTrafficRankingShrinkRequest) SetSort(v string) *StartNisTrafficRankingShrinkRequest {
	s.Sort = &v
	return s
}

func (s *StartNisTrafficRankingShrinkRequest) SetStorageInterval(v int32) *StartNisTrafficRankingShrinkRequest {
	s.StorageInterval = &v
	return s
}

func (s *StartNisTrafficRankingShrinkRequest) SetTopN(v int32) *StartNisTrafficRankingShrinkRequest {
	s.TopN = &v
	return s
}

func (s *StartNisTrafficRankingShrinkRequest) SetTrafficAnalyzerId(v string) *StartNisTrafficRankingShrinkRequest {
	s.TrafficAnalyzerId = &v
	return s
}

func (s *StartNisTrafficRankingShrinkRequest) SetTrafficScenario(v string) *StartNisTrafficRankingShrinkRequest {
	s.TrafficScenario = &v
	return s
}

func (s *StartNisTrafficRankingShrinkRequest) SetTupleDimension(v string) *StartNisTrafficRankingShrinkRequest {
	s.TupleDimension = &v
	return s
}

func (s *StartNisTrafficRankingShrinkRequest) Validate() error {
	return dara.Validate(s)
}
