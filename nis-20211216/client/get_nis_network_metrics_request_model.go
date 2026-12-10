// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetNisNetworkMetricsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccountIds(v []*string) *GetNisNetworkMetricsRequest
	GetAccountIds() []*string
	SetBeginTime(v int64) *GetNisNetworkMetricsRequest
	GetBeginTime() *int64
	SetDimensions(v []*GetNisNetworkMetricsRequestDimensions) *GetNisNetworkMetricsRequest
	GetDimensions() []*GetNisNetworkMetricsRequestDimensions
	SetEndTime(v int64) *GetNisNetworkMetricsRequest
	GetEndTime() *int64
	SetMetricName(v string) *GetNisNetworkMetricsRequest
	GetMetricName() *string
	SetRegionNo(v string) *GetNisNetworkMetricsRequest
	GetRegionNo() *string
	SetResourceType(v string) *GetNisNetworkMetricsRequest
	GetResourceType() *string
	SetScanBy(v string) *GetNisNetworkMetricsRequest
	GetScanBy() *string
	SetStepMinutes(v int32) *GetNisNetworkMetricsRequest
	GetStepMinutes() *int32
	SetUseCrossAccount(v bool) *GetNisNetworkMetricsRequest
	GetUseCrossAccount() *bool
}

type GetNisNetworkMetricsRequest struct {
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
	Dimensions []*GetNisNetworkMetricsRequestDimensions `json:"Dimensions,omitempty" xml:"Dimensions,omitempty" type:"Repeated"`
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

func (s GetNisNetworkMetricsRequest) String() string {
	return dara.Prettify(s)
}

func (s GetNisNetworkMetricsRequest) GoString() string {
	return s.String()
}

func (s *GetNisNetworkMetricsRequest) GetAccountIds() []*string {
	return s.AccountIds
}

func (s *GetNisNetworkMetricsRequest) GetBeginTime() *int64 {
	return s.BeginTime
}

func (s *GetNisNetworkMetricsRequest) GetDimensions() []*GetNisNetworkMetricsRequestDimensions {
	return s.Dimensions
}

func (s *GetNisNetworkMetricsRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *GetNisNetworkMetricsRequest) GetMetricName() *string {
	return s.MetricName
}

func (s *GetNisNetworkMetricsRequest) GetRegionNo() *string {
	return s.RegionNo
}

func (s *GetNisNetworkMetricsRequest) GetResourceType() *string {
	return s.ResourceType
}

func (s *GetNisNetworkMetricsRequest) GetScanBy() *string {
	return s.ScanBy
}

func (s *GetNisNetworkMetricsRequest) GetStepMinutes() *int32 {
	return s.StepMinutes
}

func (s *GetNisNetworkMetricsRequest) GetUseCrossAccount() *bool {
	return s.UseCrossAccount
}

func (s *GetNisNetworkMetricsRequest) SetAccountIds(v []*string) *GetNisNetworkMetricsRequest {
	s.AccountIds = v
	return s
}

func (s *GetNisNetworkMetricsRequest) SetBeginTime(v int64) *GetNisNetworkMetricsRequest {
	s.BeginTime = &v
	return s
}

func (s *GetNisNetworkMetricsRequest) SetDimensions(v []*GetNisNetworkMetricsRequestDimensions) *GetNisNetworkMetricsRequest {
	s.Dimensions = v
	return s
}

func (s *GetNisNetworkMetricsRequest) SetEndTime(v int64) *GetNisNetworkMetricsRequest {
	s.EndTime = &v
	return s
}

func (s *GetNisNetworkMetricsRequest) SetMetricName(v string) *GetNisNetworkMetricsRequest {
	s.MetricName = &v
	return s
}

func (s *GetNisNetworkMetricsRequest) SetRegionNo(v string) *GetNisNetworkMetricsRequest {
	s.RegionNo = &v
	return s
}

func (s *GetNisNetworkMetricsRequest) SetResourceType(v string) *GetNisNetworkMetricsRequest {
	s.ResourceType = &v
	return s
}

func (s *GetNisNetworkMetricsRequest) SetScanBy(v string) *GetNisNetworkMetricsRequest {
	s.ScanBy = &v
	return s
}

func (s *GetNisNetworkMetricsRequest) SetStepMinutes(v int32) *GetNisNetworkMetricsRequest {
	s.StepMinutes = &v
	return s
}

func (s *GetNisNetworkMetricsRequest) SetUseCrossAccount(v bool) *GetNisNetworkMetricsRequest {
	s.UseCrossAccount = &v
	return s
}

func (s *GetNisNetworkMetricsRequest) Validate() error {
	if s.Dimensions != nil {
		for _, item := range s.Dimensions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetNisNetworkMetricsRequestDimensions struct {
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
	// eip-sample*
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s GetNisNetworkMetricsRequestDimensions) String() string {
	return dara.Prettify(s)
}

func (s GetNisNetworkMetricsRequestDimensions) GoString() string {
	return s.String()
}

func (s *GetNisNetworkMetricsRequestDimensions) GetName() *string {
	return s.Name
}

func (s *GetNisNetworkMetricsRequestDimensions) GetValue() *string {
	return s.Value
}

func (s *GetNisNetworkMetricsRequestDimensions) SetName(v string) *GetNisNetworkMetricsRequestDimensions {
	s.Name = &v
	return s
}

func (s *GetNisNetworkMetricsRequestDimensions) SetValue(v string) *GetNisNetworkMetricsRequestDimensions {
	s.Value = &v
	return s
}

func (s *GetNisNetworkMetricsRequestDimensions) Validate() error {
	return dara.Validate(s)
}
