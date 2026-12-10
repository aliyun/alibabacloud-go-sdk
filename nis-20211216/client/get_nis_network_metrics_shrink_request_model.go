// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetNisNetworkMetricsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccountIds(v []*string) *GetNisNetworkMetricsShrinkRequest
	GetAccountIds() []*string
	SetBeginTime(v int64) *GetNisNetworkMetricsShrinkRequest
	GetBeginTime() *int64
	SetDimensionsShrink(v string) *GetNisNetworkMetricsShrinkRequest
	GetDimensionsShrink() *string
	SetEndTime(v int64) *GetNisNetworkMetricsShrinkRequest
	GetEndTime() *int64
	SetMetricName(v string) *GetNisNetworkMetricsShrinkRequest
	GetMetricName() *string
	SetRegionNo(v string) *GetNisNetworkMetricsShrinkRequest
	GetRegionNo() *string
	SetResourceType(v string) *GetNisNetworkMetricsShrinkRequest
	GetResourceType() *string
	SetScanBy(v string) *GetNisNetworkMetricsShrinkRequest
	GetScanBy() *string
	SetStepMinutes(v int32) *GetNisNetworkMetricsShrinkRequest
	GetStepMinutes() *int32
	SetUseCrossAccount(v bool) *GetNisNetworkMetricsShrinkRequest
	GetUseCrossAccount() *bool
}

type GetNisNetworkMetricsShrinkRequest struct {
	// Explicitly passes the member account IDs.
	AccountIds []*string `json:"AccountIds,omitempty" xml:"AccountIds,omitempty" type:"Repeated"`
	// The start time in **ms**, in the **UNIX*	- timestamp format. If not specified, the last 1 hour is queried by default. The earliest start time can be 7 days ago.
	//
	// example:
	//
	// 1638239092000
	BeginTime *int64 `json:"BeginTime,omitempty" xml:"BeginTime,omitempty"`
	// The metric query parameter set for specific services. For metric descriptions in each scenario, see [GetNisNetworkMetrics](https://help.aliyun.com/document_detail/2833348.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// [{"name":"ResourceId","value":"vbr-uf6axy35jnyxbzenr6ai0"},{"name":"Direction","value":"out"}]
	DimensionsShrink *string `json:"Dimensions,omitempty" xml:"Dimensions,omitempty"`
	// The end time in **ms**, in the **UNIX*	- timestamp format. If not specified, the last 1 hour is queried by default. If only BeginTime is specified, the 1 hour after BeginTime is queried. The end time can be at most 24 hours after the start time.
	//
	// example:
	//
	// 1684373700099
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The metric name. Valid values:
	//
	// -   bps: bits per second.
	//
	// -   pps: packets per second.
	//
	// -   rtt: the round-trip time (RTT) when a TCP connection is established.
	//
	// -   RetransmitRate: the retransmission rate.
	//
	// -   RatelimitDropPps: the rate of packets dropped due to throttling.
	//
	// -   ActiveSessionCount: the number of concurrent sessions.
	//
	// -   NewSessionPerSecond: the number of new sessions per second.
	//
	// -   BandwidthUtilization: the bandwidth utilization.
	//
	// -   passRate: the inspection pass rate.
	//
	// > If no RTT data is available within the selected time range, it is because the connection is a persistent connection and the initial connection establishment was not triggered during this period.
	//
	// This parameter is required.
	//
	// example:
	//
	// bps
	MetricName *string `json:"MetricName,omitempty" xml:"MetricName,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-shenzhen
	RegionNo *string `json:"RegionNo,omitempty" xml:"RegionNo,omitempty"`
	// The type of Alibaba Cloud network resource used for traffic forwarding. Valid values:
	//
	// - AccessInternetIpV4: all Alibaba Cloud public IPv4 addresses.
	//
	// - AccessInternetIpV4Limited: all Alibaba Cloud public IPv4 addresses subject to region-based throttling.
	//
	// - ElasticIP: Elastic IP addresses (EIPs) (IPv4).
	//
	// - PublicIpEcs: static public IP addresses assigned to ECS instances (IPv4).
	//
	// - PublicIpClb: static public IP addresses assigned to CLB instances (IPv4).
	//
	// - NAT: Internet access traffic through SNAT.
	//
	// - TR: traffic flowing through Cloud Enterprise Network (CEN) transit routers.
	//
	// - TRAttachment: traffic flowing through CEN network instances, including intra-region and inter-region connections. Intra-region connections have both inbound and outbound directions, while inter-region connections have only the outbound direction.
	//
	// - VBR: traffic flowing through virtual border routers (VBRs).
	//
	// - GA: traffic flowing through Global Accelerator (GA).
	//
	// - IntranetProbing: internal network quality probing data.
	//
	// - NisInspectionHistoryReportScore: inspection history scores.
	//
	// This parameter is required.
	//
	// example:
	//
	// IntranetProbing
	ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
	// The sorting method. Default value: TimestampAscending. Valid values:
	//
	// - TimestampAscending: sorts in ascending order of time.
	//
	// - TimestampDescending: sorts in descending order of time.
	//
	// example:
	//
	// TimestampAscending
	ScanBy *string `json:"ScanBy,omitempty" xml:"ScanBy,omitempty"`
	// The data aggregation granularity in minutes. If not specified, it is automatically selected based on the query time span: 5 minutes for a query time span of less than 1 hour, 1 hour for a query time span of 1 hour to 5 days, and 1 day for a query time span of more than 5 days.
	//
	// example:
	//
	// 5
	StepMinutes *int32 `json:"StepMinutes,omitempty" xml:"StepMinutes,omitempty"`
	// Specifies whether to use the multi-account access mode. This parameter is reserved and not supported.
	//
	// example:
	//
	// false
	UseCrossAccount *bool `json:"UseCrossAccount,omitempty" xml:"UseCrossAccount,omitempty"`
}

func (s GetNisNetworkMetricsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GetNisNetworkMetricsShrinkRequest) GoString() string {
	return s.String()
}

func (s *GetNisNetworkMetricsShrinkRequest) GetAccountIds() []*string {
	return s.AccountIds
}

func (s *GetNisNetworkMetricsShrinkRequest) GetBeginTime() *int64 {
	return s.BeginTime
}

func (s *GetNisNetworkMetricsShrinkRequest) GetDimensionsShrink() *string {
	return s.DimensionsShrink
}

func (s *GetNisNetworkMetricsShrinkRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *GetNisNetworkMetricsShrinkRequest) GetMetricName() *string {
	return s.MetricName
}

func (s *GetNisNetworkMetricsShrinkRequest) GetRegionNo() *string {
	return s.RegionNo
}

func (s *GetNisNetworkMetricsShrinkRequest) GetResourceType() *string {
	return s.ResourceType
}

func (s *GetNisNetworkMetricsShrinkRequest) GetScanBy() *string {
	return s.ScanBy
}

func (s *GetNisNetworkMetricsShrinkRequest) GetStepMinutes() *int32 {
	return s.StepMinutes
}

func (s *GetNisNetworkMetricsShrinkRequest) GetUseCrossAccount() *bool {
	return s.UseCrossAccount
}

func (s *GetNisNetworkMetricsShrinkRequest) SetAccountIds(v []*string) *GetNisNetworkMetricsShrinkRequest {
	s.AccountIds = v
	return s
}

func (s *GetNisNetworkMetricsShrinkRequest) SetBeginTime(v int64) *GetNisNetworkMetricsShrinkRequest {
	s.BeginTime = &v
	return s
}

func (s *GetNisNetworkMetricsShrinkRequest) SetDimensionsShrink(v string) *GetNisNetworkMetricsShrinkRequest {
	s.DimensionsShrink = &v
	return s
}

func (s *GetNisNetworkMetricsShrinkRequest) SetEndTime(v int64) *GetNisNetworkMetricsShrinkRequest {
	s.EndTime = &v
	return s
}

func (s *GetNisNetworkMetricsShrinkRequest) SetMetricName(v string) *GetNisNetworkMetricsShrinkRequest {
	s.MetricName = &v
	return s
}

func (s *GetNisNetworkMetricsShrinkRequest) SetRegionNo(v string) *GetNisNetworkMetricsShrinkRequest {
	s.RegionNo = &v
	return s
}

func (s *GetNisNetworkMetricsShrinkRequest) SetResourceType(v string) *GetNisNetworkMetricsShrinkRequest {
	s.ResourceType = &v
	return s
}

func (s *GetNisNetworkMetricsShrinkRequest) SetScanBy(v string) *GetNisNetworkMetricsShrinkRequest {
	s.ScanBy = &v
	return s
}

func (s *GetNisNetworkMetricsShrinkRequest) SetStepMinutes(v int32) *GetNisNetworkMetricsShrinkRequest {
	s.StepMinutes = &v
	return s
}

func (s *GetNisNetworkMetricsShrinkRequest) SetUseCrossAccount(v bool) *GetNisNetworkMetricsShrinkRequest {
	s.UseCrossAccount = &v
	return s
}

func (s *GetNisNetworkMetricsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
