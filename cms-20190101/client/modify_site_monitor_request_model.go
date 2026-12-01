// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifySiteMonitorRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAddress(v string) *ModifySiteMonitorRequest
	GetAddress() *string
	SetAlertIds(v string) *ModifySiteMonitorRequest
	GetAlertIds() *string
	SetCustomSchedule(v string) *ModifySiteMonitorRequest
	GetCustomSchedule() *string
	SetDryRun(v bool) *ModifySiteMonitorRequest
	GetDryRun() *bool
	SetInterval(v string) *ModifySiteMonitorRequest
	GetInterval() *string
	SetIntervalUnit(v string) *ModifySiteMonitorRequest
	GetIntervalUnit() *string
	SetIspCities(v string) *ModifySiteMonitorRequest
	GetIspCities() *string
	SetOptionsJson(v string) *ModifySiteMonitorRequest
	GetOptionsJson() *string
	SetRegionId(v string) *ModifySiteMonitorRequest
	GetRegionId() *string
	SetTaskId(v string) *ModifySiteMonitorRequest
	GetTaskId() *string
	SetTaskName(v string) *ModifySiteMonitorRequest
	GetTaskName() *string
}

type ModifySiteMonitorRequest struct {
	// The URL or IP address of the monitoring task.
	//
	// example:
	//
	// http://www.aliyun.com
	Address *string `json:"Address,omitempty" xml:"Address,omitempty"`
	// The ID of the alert rule. The alert rule must already exist in CloudMonitor. You can call the DescribeMetricRuleList operation to query the alert rule ID. For more information, see [DescribeMetricRuleList](https://help.aliyun.com/document_detail/114941.html).
	//
	// example:
	//
	// 49f7c317-7645-4cc9-94fd-ea42e122****
	AlertIds *string `json:"AlertIds,omitempty" xml:"AlertIds,omitempty"`
	// The custom detection period. You can only select a specific time period from Monday to Sunday for detection.
	//
	// example:
	//
	// {"start_hour":0,"end_hour":24, "days":[0], "time_zone":"Local"}
	CustomSchedule *string `json:"CustomSchedule,omitempty" xml:"CustomSchedule,omitempty"`
	// Specifies whether to perform only a dry run. Valid values:
	//
	// - true: Performs a dry run. The system checks parameters, permissions, resources, quotas, and dependencies without creating or modifying resources, and does not trigger probing, billing, or notifications. If the check passes, an HTTP 400 error and DryRunOperation are returned. If the check fails, the actual business error is returned.
	//
	// - false: Performs the actual operation.
	//
	// Default value: false.
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The monitoring frequency. Valid values: 1, 5, and 15. Unit: minutes. Default value: 1.
	//
	// example:
	//
	// 1
	Interval *string `json:"Interval,omitempty" xml:"Interval,omitempty"`
	// The unit of the monitoring metrics.
	//
	// Unit: milliseconds (ms).
	//
	// example:
	//
	// ms
	IntervalUnit *string `json:"IntervalUnit,omitempty" xml:"IntervalUnit,omitempty"`
	// The probe information. The value is a JSON array. Example: `[{"city":"546","isp":"465"},{"city":"572","isp":"465"},{"city":"738","isp":"465"}]`. The `city` values correspond to Beijing, Hangzhou, and Qingdao, respectively.
	//
	// > You can call the DescribeSiteMonitorISPCityList operation to obtain the detection point information. For more information, see [DescribeSiteMonitorISPCityList](https://help.aliyun.com/document_detail/115045.html). If this parameter is left empty, the system randomly selects three detection points.
	//
	// example:
	//
	// [{"city":"546","isp":"465"},{"city":"572","isp":"465"},{"city":"738","isp":"465"}]
	IspCities *string `json:"IspCities,omitempty" xml:"IspCities,omitempty"`
	// The advanced extension options for the protocol type of the monitoring task. Different protocol types correspond to different extension options.
	//
	// example:
	//
	// {"time_out":5000}
	OptionsJson *string `json:"OptionsJson,omitempty" xml:"OptionsJson,omitempty"`
	RegionId    *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the monitoring task.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2c8dbdf9-a3ab-46a1-85a4-f094965e****
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The name of the monitoring task. The name must be 4 to 100 characters in length and can contain letters, digits, underscores (_), and Chinese characters.
	//
	// example:
	//
	// HanZhou_ECS2
	TaskName *string `json:"TaskName,omitempty" xml:"TaskName,omitempty"`
}

func (s ModifySiteMonitorRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifySiteMonitorRequest) GoString() string {
	return s.String()
}

func (s *ModifySiteMonitorRequest) GetAddress() *string {
	return s.Address
}

func (s *ModifySiteMonitorRequest) GetAlertIds() *string {
	return s.AlertIds
}

func (s *ModifySiteMonitorRequest) GetCustomSchedule() *string {
	return s.CustomSchedule
}

func (s *ModifySiteMonitorRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *ModifySiteMonitorRequest) GetInterval() *string {
	return s.Interval
}

func (s *ModifySiteMonitorRequest) GetIntervalUnit() *string {
	return s.IntervalUnit
}

func (s *ModifySiteMonitorRequest) GetIspCities() *string {
	return s.IspCities
}

func (s *ModifySiteMonitorRequest) GetOptionsJson() *string {
	return s.OptionsJson
}

func (s *ModifySiteMonitorRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifySiteMonitorRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *ModifySiteMonitorRequest) GetTaskName() *string {
	return s.TaskName
}

func (s *ModifySiteMonitorRequest) SetAddress(v string) *ModifySiteMonitorRequest {
	s.Address = &v
	return s
}

func (s *ModifySiteMonitorRequest) SetAlertIds(v string) *ModifySiteMonitorRequest {
	s.AlertIds = &v
	return s
}

func (s *ModifySiteMonitorRequest) SetCustomSchedule(v string) *ModifySiteMonitorRequest {
	s.CustomSchedule = &v
	return s
}

func (s *ModifySiteMonitorRequest) SetDryRun(v bool) *ModifySiteMonitorRequest {
	s.DryRun = &v
	return s
}

func (s *ModifySiteMonitorRequest) SetInterval(v string) *ModifySiteMonitorRequest {
	s.Interval = &v
	return s
}

func (s *ModifySiteMonitorRequest) SetIntervalUnit(v string) *ModifySiteMonitorRequest {
	s.IntervalUnit = &v
	return s
}

func (s *ModifySiteMonitorRequest) SetIspCities(v string) *ModifySiteMonitorRequest {
	s.IspCities = &v
	return s
}

func (s *ModifySiteMonitorRequest) SetOptionsJson(v string) *ModifySiteMonitorRequest {
	s.OptionsJson = &v
	return s
}

func (s *ModifySiteMonitorRequest) SetRegionId(v string) *ModifySiteMonitorRequest {
	s.RegionId = &v
	return s
}

func (s *ModifySiteMonitorRequest) SetTaskId(v string) *ModifySiteMonitorRequest {
	s.TaskId = &v
	return s
}

func (s *ModifySiteMonitorRequest) SetTaskName(v string) *ModifySiteMonitorRequest {
	s.TaskName = &v
	return s
}

func (s *ModifySiteMonitorRequest) Validate() error {
	return dara.Validate(s)
}
