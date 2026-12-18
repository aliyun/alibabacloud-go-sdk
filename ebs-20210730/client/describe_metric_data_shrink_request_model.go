// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeMetricDataShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAggreOps(v string) *DescribeMetricDataShrinkRequest
	GetAggreOps() *string
	SetAggreOverLineOps(v string) *DescribeMetricDataShrinkRequest
	GetAggreOverLineOps() *string
	SetDimensions(v string) *DescribeMetricDataShrinkRequest
	GetDimensions() *string
	SetEndTime(v string) *DescribeMetricDataShrinkRequest
	GetEndTime() *string
	SetGroupByLabelsShrink(v string) *DescribeMetricDataShrinkRequest
	GetGroupByLabelsShrink() *string
	SetMetricName(v string) *DescribeMetricDataShrinkRequest
	GetMetricName() *string
	SetPeriod(v int32) *DescribeMetricDataShrinkRequest
	GetPeriod() *int32
	SetRegionId(v string) *DescribeMetricDataShrinkRequest
	GetRegionId() *string
	SetStartTime(v string) *DescribeMetricDataShrinkRequest
	GetStartTime() *string
}

type DescribeMetricDataShrinkRequest struct {
	// The aggregation method for the time dimension. Valid values:
	//
	// - SUM_OVER_TIME
	//
	// - COUNT_OVER_TIME
	//
	// - AVG_OVER_TIME
	//
	// - MAX_OVER_TIME
	//
	// - MIN_OVER_TIME
	//
	// - SUM_OVER_TIME_LCRO: calculates the sum over a left-closed and right-open interval.
	//
	// - AVG_OVER_TIME_LCRO: calculates the average over a left-closed and right-open interval.
	//
	// - SUM_OVER_TIME_LORC: calculates the sum over a left-open and right-closed interval.
	//
	// - AVG_OVER_TIME_LORC: calculates the average over a left-open and right-closed interval.
	//
	// example:
	//
	// AVG_OVER_TIME
	AggreOps *string `json:"AggreOps,omitempty" xml:"AggreOps,omitempty"`
	// The aggregation method across time series. Valid values:
	//
	// - NON: Does not perform aggregation.
	//
	// - SUM: Calculates the sum.
	//
	// - AVG: Calculates the average.
	//
	// - COUNT: Calculates the count.
	//
	// - MAX: Calculates the maximum value.
	//
	// - MIN: Calculates the minimum value.
	//
	// example:
	//
	// NON
	AggreOverLineOps *string `json:"AggreOverLineOps,omitempty" xml:"AggreOverLineOps,omitempty"`
	// The dimension map in JSON format, which specifies the dimensions to query. Valid keys:
	//
	// - DiskId: the cloud disk ID, such as d-xxx.
	//
	// - DeviceType: the cloud disk category. Valid values: system (system cloud disk) and data (data cloud disk).
	//
	// - DeviceCategory: the cloud disk type, such as cloud_essd.
	//
	// - EcsInstanceId: the ID of the ECS instance to which the cloud disk is attached, such as i-xxx.
	//
	// - Azone: the zone, such as cn-hangzhou-a.
	//
	// The returned results are the intersection of all dimension filter conditions.
	//
	// example:
	//
	// {"DiskId":["d-bp14xxxx","d-bp11xxxx"], "DeviceCategory": ["cloud_essd"]}
	Dimensions *string `json:"Dimensions,omitempty" xml:"Dimensions,omitempty"`
	// The end time to retrieve metric data. The end time cannot be later than the current time. Specify the time in the ISO 8601 standard in the yyyy-MM-ddTHH:mm:ssZ format. The time must be in UTC.
	//
	// example:
	//
	// 2023-11-21T02:00:00Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The list of fields used for grouping and aggregation.
	GroupByLabelsShrink *string `json:"GroupByLabels,omitempty" xml:"GroupByLabels,omitempty"`
	// The metric name. Valid values:
	//
	//
	//
	// - disk_bps_percent
	//
	// - disk_burst_io_count
	//
	// - disk_iops_percent
	//
	// - disk_read_block_size
	//
	// - disk_read_bps
	//
	// - disk_read_iops
	//
	// - disk_write_block_size
	//
	// - disk_write_bps
	//
	// - disk_write_iops
	//
	// This parameter is required.
	//
	// example:
	//
	// disk_bps_percent
	MetricName *string `json:"MetricName,omitempty" xml:"MetricName,omitempty"`
	// The interval to retrieve metric data. Unit: seconds. Default value: 5. Valid values:
	//
	// - 5: 5-second precision. The maximum query time range is 12 hours.
	//
	// - 10: 10-second precision. The maximum query time range is 24 hours.
	//
	// - 60: 60-second precision. The maximum query time range is 7 days.
	//
	// - 300: 300-second precision. The maximum query time range is 30 days.
	//
	// - 600: 600-second precision. The maximum query time range is 30 days.
	//
	// - 3600: 3600-second precision. The maximum query time range is 30 days.
	//
	// example:
	//
	// 60
	Period *int32 `json:"Period,omitempty" xml:"Period,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-shanghai
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The start time to retrieve metric data. The earliest start time can be 30 days before the current time. If both the StartTime and EndTime parameters are left empty, the monitoring metrics of the most recent period are queried by default. Specify the time in the ISO 8601 standard in the yyyy-MM-ddTHH:mm:ssZ format. The time must be in UTC.
	//
	// example:
	//
	// 2023-11-21T01:50:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s DescribeMetricDataShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeMetricDataShrinkRequest) GoString() string {
	return s.String()
}

func (s *DescribeMetricDataShrinkRequest) GetAggreOps() *string {
	return s.AggreOps
}

func (s *DescribeMetricDataShrinkRequest) GetAggreOverLineOps() *string {
	return s.AggreOverLineOps
}

func (s *DescribeMetricDataShrinkRequest) GetDimensions() *string {
	return s.Dimensions
}

func (s *DescribeMetricDataShrinkRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *DescribeMetricDataShrinkRequest) GetGroupByLabelsShrink() *string {
	return s.GroupByLabelsShrink
}

func (s *DescribeMetricDataShrinkRequest) GetMetricName() *string {
	return s.MetricName
}

func (s *DescribeMetricDataShrinkRequest) GetPeriod() *int32 {
	return s.Period
}

func (s *DescribeMetricDataShrinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeMetricDataShrinkRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *DescribeMetricDataShrinkRequest) SetAggreOps(v string) *DescribeMetricDataShrinkRequest {
	s.AggreOps = &v
	return s
}

func (s *DescribeMetricDataShrinkRequest) SetAggreOverLineOps(v string) *DescribeMetricDataShrinkRequest {
	s.AggreOverLineOps = &v
	return s
}

func (s *DescribeMetricDataShrinkRequest) SetDimensions(v string) *DescribeMetricDataShrinkRequest {
	s.Dimensions = &v
	return s
}

func (s *DescribeMetricDataShrinkRequest) SetEndTime(v string) *DescribeMetricDataShrinkRequest {
	s.EndTime = &v
	return s
}

func (s *DescribeMetricDataShrinkRequest) SetGroupByLabelsShrink(v string) *DescribeMetricDataShrinkRequest {
	s.GroupByLabelsShrink = &v
	return s
}

func (s *DescribeMetricDataShrinkRequest) SetMetricName(v string) *DescribeMetricDataShrinkRequest {
	s.MetricName = &v
	return s
}

func (s *DescribeMetricDataShrinkRequest) SetPeriod(v int32) *DescribeMetricDataShrinkRequest {
	s.Period = &v
	return s
}

func (s *DescribeMetricDataShrinkRequest) SetRegionId(v string) *DescribeMetricDataShrinkRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeMetricDataShrinkRequest) SetStartTime(v string) *DescribeMetricDataShrinkRequest {
	s.StartTime = &v
	return s
}

func (s *DescribeMetricDataShrinkRequest) Validate() error {
	return dara.Validate(s)
}
