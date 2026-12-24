// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSiteMonitorResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *GetSiteMonitorResponseBody
	GetRequestId() *string
	SetSiteMonitor(v *GetSiteMonitorResponseBodySiteMonitor) *GetSiteMonitorResponseBody
	GetSiteMonitor() *GetSiteMonitorResponseBodySiteMonitor
}

type GetSiteMonitorResponseBody struct {
	// The unique identifier of the API request, which can be used to locate the call.
	//
	// example:
	//
	// 69AA0000-0012-4ED1-8100-0123456789AB
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The details of the site monitoring task, including the probing configuration, scheduling settings, and task status.
	SiteMonitor *GetSiteMonitorResponseBodySiteMonitor `json:"siteMonitor,omitempty" xml:"siteMonitor,omitempty" type:"Struct"`
}

func (s GetSiteMonitorResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetSiteMonitorResponseBody) GoString() string {
	return s.String()
}

func (s *GetSiteMonitorResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetSiteMonitorResponseBody) GetSiteMonitor() *GetSiteMonitorResponseBodySiteMonitor {
	return s.SiteMonitor
}

func (s *GetSiteMonitorResponseBody) SetRequestId(v string) *GetSiteMonitorResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetSiteMonitorResponseBody) SetSiteMonitor(v *GetSiteMonitorResponseBodySiteMonitor) *GetSiteMonitorResponseBody {
	s.SiteMonitor = v
	return s
}

func (s *GetSiteMonitorResponseBody) Validate() error {
	if s.SiteMonitor != nil {
		if err := s.SiteMonitor.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetSiteMonitorResponseBodySiteMonitor struct {
	// The target address for task probing. HTTP(S) probing uses a URL, and PING probing uses a domain name or an IP address.
	//
	// example:
	//
	// www.aliyun.com
	Address *string `json:"address,omitempty" xml:"address,omitempty"`
	// The type of detection points used by the task. For example, `PC` indicates PC-based detection.
	//
	// example:
	//
	// PC
	AgentGroup *string `json:"agentGroup,omitempty" xml:"agentGroup,omitempty"`
	// The scheduling configuration for executing probing on specified days of the week and daily time periods.
	CustomSchedule *GetSiteMonitorResponseBodySiteMonitorCustomSchedule `json:"customSchedule,omitempty" xml:"customSchedule,omitempty" type:"Struct"`
	// The probing interval value configured for the task. The `intervalUnit` parameter returns the unit marker.
	//
	// example:
	//
	// 5
	Interval *int32 `json:"interval,omitempty" xml:"interval,omitempty"`
	// The unit marker of the probing interval returned by the API operation. `min` indicates minutes, and `ms` indicates milliseconds.
	//
	// example:
	//
	// min
	IntervalUnit *string `json:"intervalUnit,omitempty" xml:"intervalUnit,omitempty"`
	// The list of detection points used by the task, including the city, carrier, and node type of each detection point.
	IspCities []*GetSiteMonitorResponseBodySiteMonitorIspCities `json:"ispCities,omitempty" xml:"ispCities,omitempty" type:"Repeated"`
	// The extended probing configuration of the task, returned as a JSON string. The configuration items vary depending on the task type.
	//
	// example:
	//
	// {"diagnosis_ping":false,"failure_rate":0.5,"ping_num":13,"diagnosis_mtr":false,"hops":30,"traceroute":0}
	Option *string `json:"option,omitempty" xml:"option,omitempty"`
	// The region of the resource.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The resource group ID.
	//
	// example:
	//
	// rg-acf000000000001
	ResourceGroupId *string `json:"resourceGroupId,omitempty" xml:"resourceGroupId,omitempty"`
	// The resource tags.
	Tags []*GetSiteMonitorResponseBodySiteMonitorTags `json:"tags,omitempty" xml:"tags,omitempty" type:"Repeated"`
	// The returned ID of the site monitoring task, which corresponds to the `taskId` in the request path.
	//
	// example:
	//
	// 3a64aa01-02bc-4e6d-8f00-0123456789ab
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
	// The name of the site monitoring task.
	//
	// example:
	//
	// test_customScheduleTask
	TaskName *string `json:"taskName,omitempty" xml:"taskName,omitempty"`
	// The status code of the site monitoring task. For example, `1` indicates that the task is enabled.
	//
	// example:
	//
	// 1
	TaskState *int32 `json:"taskState,omitempty" xml:"taskState,omitempty"`
	// The probing type of the site monitoring task. For example, `PING` indicates Ping probing.
	//
	// example:
	//
	// PING
	TaskType *string `json:"taskType,omitempty" xml:"taskType,omitempty"`
	// The internal network probing configuration in a VPC, including the VPC, vSwitch, security group, and region.
	VpcConfig *GetSiteMonitorResponseBodySiteMonitorVpcConfig `json:"vpcConfig,omitempty" xml:"vpcConfig,omitempty" type:"Struct"`
}

func (s GetSiteMonitorResponseBodySiteMonitor) String() string {
	return dara.Prettify(s)
}

func (s GetSiteMonitorResponseBodySiteMonitor) GoString() string {
	return s.String()
}

func (s *GetSiteMonitorResponseBodySiteMonitor) GetAddress() *string {
	return s.Address
}

func (s *GetSiteMonitorResponseBodySiteMonitor) GetAgentGroup() *string {
	return s.AgentGroup
}

func (s *GetSiteMonitorResponseBodySiteMonitor) GetCustomSchedule() *GetSiteMonitorResponseBodySiteMonitorCustomSchedule {
	return s.CustomSchedule
}

func (s *GetSiteMonitorResponseBodySiteMonitor) GetInterval() *int32 {
	return s.Interval
}

func (s *GetSiteMonitorResponseBodySiteMonitor) GetIntervalUnit() *string {
	return s.IntervalUnit
}

func (s *GetSiteMonitorResponseBodySiteMonitor) GetIspCities() []*GetSiteMonitorResponseBodySiteMonitorIspCities {
	return s.IspCities
}

func (s *GetSiteMonitorResponseBodySiteMonitor) GetOption() *string {
	return s.Option
}

func (s *GetSiteMonitorResponseBodySiteMonitor) GetRegionId() *string {
	return s.RegionId
}

func (s *GetSiteMonitorResponseBodySiteMonitor) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *GetSiteMonitorResponseBodySiteMonitor) GetTags() []*GetSiteMonitorResponseBodySiteMonitorTags {
	return s.Tags
}

func (s *GetSiteMonitorResponseBodySiteMonitor) GetTaskId() *string {
	return s.TaskId
}

func (s *GetSiteMonitorResponseBodySiteMonitor) GetTaskName() *string {
	return s.TaskName
}

func (s *GetSiteMonitorResponseBodySiteMonitor) GetTaskState() *int32 {
	return s.TaskState
}

func (s *GetSiteMonitorResponseBodySiteMonitor) GetTaskType() *string {
	return s.TaskType
}

func (s *GetSiteMonitorResponseBodySiteMonitor) GetVpcConfig() *GetSiteMonitorResponseBodySiteMonitorVpcConfig {
	return s.VpcConfig
}

func (s *GetSiteMonitorResponseBodySiteMonitor) SetAddress(v string) *GetSiteMonitorResponseBodySiteMonitor {
	s.Address = &v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitor) SetAgentGroup(v string) *GetSiteMonitorResponseBodySiteMonitor {
	s.AgentGroup = &v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitor) SetCustomSchedule(v *GetSiteMonitorResponseBodySiteMonitorCustomSchedule) *GetSiteMonitorResponseBodySiteMonitor {
	s.CustomSchedule = v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitor) SetInterval(v int32) *GetSiteMonitorResponseBodySiteMonitor {
	s.Interval = &v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitor) SetIntervalUnit(v string) *GetSiteMonitorResponseBodySiteMonitor {
	s.IntervalUnit = &v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitor) SetIspCities(v []*GetSiteMonitorResponseBodySiteMonitorIspCities) *GetSiteMonitorResponseBodySiteMonitor {
	s.IspCities = v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitor) SetOption(v string) *GetSiteMonitorResponseBodySiteMonitor {
	s.Option = &v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitor) SetRegionId(v string) *GetSiteMonitorResponseBodySiteMonitor {
	s.RegionId = &v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitor) SetResourceGroupId(v string) *GetSiteMonitorResponseBodySiteMonitor {
	s.ResourceGroupId = &v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitor) SetTags(v []*GetSiteMonitorResponseBodySiteMonitorTags) *GetSiteMonitorResponseBodySiteMonitor {
	s.Tags = v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitor) SetTaskId(v string) *GetSiteMonitorResponseBodySiteMonitor {
	s.TaskId = &v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitor) SetTaskName(v string) *GetSiteMonitorResponseBodySiteMonitor {
	s.TaskName = &v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitor) SetTaskState(v int32) *GetSiteMonitorResponseBodySiteMonitor {
	s.TaskState = &v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitor) SetTaskType(v string) *GetSiteMonitorResponseBodySiteMonitor {
	s.TaskType = &v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitor) SetVpcConfig(v *GetSiteMonitorResponseBodySiteMonitorVpcConfig) *GetSiteMonitorResponseBodySiteMonitor {
	s.VpcConfig = v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitor) Validate() error {
	if s.CustomSchedule != nil {
		if err := s.CustomSchedule.Validate(); err != nil {
			return err
		}
	}
	if s.IspCities != nil {
		for _, item := range s.IspCities {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Tags != nil {
		for _, item := range s.Tags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.VpcConfig != nil {
		if err := s.VpcConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetSiteMonitorResponseBodySiteMonitorCustomSchedule struct {
	// The list of day numbers of the week when probing is executed.
	Days []*int32 `json:"days,omitempty" xml:"days,omitempty" type:"Repeated"`
	// The end hour of the daily probing period, interpreted in the time zone specified by `timeZone`.
	//
	// example:
	//
	// 9
	EndHour *int32 `json:"endHour,omitempty" xml:"endHour,omitempty"`
	// The start hour of the daily probing period, interpreted in the time zone specified by `timeZone`.
	//
	// example:
	//
	// 8
	StartHour *int32 `json:"startHour,omitempty" xml:"startHour,omitempty"`
	// The time zone used for the daily probing period.
	//
	// example:
	//
	// Asia/Shanghai
	TimeZone *string `json:"timeZone,omitempty" xml:"timeZone,omitempty"`
}

func (s GetSiteMonitorResponseBodySiteMonitorCustomSchedule) String() string {
	return dara.Prettify(s)
}

func (s GetSiteMonitorResponseBodySiteMonitorCustomSchedule) GoString() string {
	return s.String()
}

func (s *GetSiteMonitorResponseBodySiteMonitorCustomSchedule) GetDays() []*int32 {
	return s.Days
}

func (s *GetSiteMonitorResponseBodySiteMonitorCustomSchedule) GetEndHour() *int32 {
	return s.EndHour
}

func (s *GetSiteMonitorResponseBodySiteMonitorCustomSchedule) GetStartHour() *int32 {
	return s.StartHour
}

func (s *GetSiteMonitorResponseBodySiteMonitorCustomSchedule) GetTimeZone() *string {
	return s.TimeZone
}

func (s *GetSiteMonitorResponseBodySiteMonitorCustomSchedule) SetDays(v []*int32) *GetSiteMonitorResponseBodySiteMonitorCustomSchedule {
	s.Days = v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitorCustomSchedule) SetEndHour(v int32) *GetSiteMonitorResponseBodySiteMonitorCustomSchedule {
	s.EndHour = &v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitorCustomSchedule) SetStartHour(v int32) *GetSiteMonitorResponseBodySiteMonitorCustomSchedule {
	s.StartHour = &v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitorCustomSchedule) SetTimeZone(v string) *GetSiteMonitorResponseBodySiteMonitorCustomSchedule {
	s.TimeZone = &v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitorCustomSchedule) Validate() error {
	return dara.Validate(s)
}

type GetSiteMonitorResponseBodySiteMonitorIspCities struct {
	// The code of the city where the detection point is located.
	//
	// example:
	//
	// 546
	City *string `json:"city,omitempty" xml:"city,omitempty"`
	// The name of the city where the detection point is located.
	//
	// example:
	//
	// Hangzhou
	CityName *string `json:"cityName,omitempty" xml:"cityName,omitempty"`
	// The code of the carrier to which the detection point belongs.
	//
	// example:
	//
	// 465
	Isp *string `json:"isp,omitempty" xml:"isp,omitempty"`
	// The name of the carrier to which the detection point belongs.
	//
	// example:
	//
	// Alibaba
	IspName *string `json:"ispName,omitempty" xml:"ispName,omitempty"`
	// The node type of the detection point. For example, `IDC` indicates a data center detection node.
	//
	// example:
	//
	// IDC
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s GetSiteMonitorResponseBodySiteMonitorIspCities) String() string {
	return dara.Prettify(s)
}

func (s GetSiteMonitorResponseBodySiteMonitorIspCities) GoString() string {
	return s.String()
}

func (s *GetSiteMonitorResponseBodySiteMonitorIspCities) GetCity() *string {
	return s.City
}

func (s *GetSiteMonitorResponseBodySiteMonitorIspCities) GetCityName() *string {
	return s.CityName
}

func (s *GetSiteMonitorResponseBodySiteMonitorIspCities) GetIsp() *string {
	return s.Isp
}

func (s *GetSiteMonitorResponseBodySiteMonitorIspCities) GetIspName() *string {
	return s.IspName
}

func (s *GetSiteMonitorResponseBodySiteMonitorIspCities) GetType() *string {
	return s.Type
}

func (s *GetSiteMonitorResponseBodySiteMonitorIspCities) SetCity(v string) *GetSiteMonitorResponseBodySiteMonitorIspCities {
	s.City = &v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitorIspCities) SetCityName(v string) *GetSiteMonitorResponseBodySiteMonitorIspCities {
	s.CityName = &v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitorIspCities) SetIsp(v string) *GetSiteMonitorResponseBodySiteMonitorIspCities {
	s.Isp = &v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitorIspCities) SetIspName(v string) *GetSiteMonitorResponseBodySiteMonitorIspCities {
	s.IspName = &v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitorIspCities) SetType(v string) *GetSiteMonitorResponseBodySiteMonitorIspCities {
	s.Type = &v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitorIspCities) Validate() error {
	return dara.Validate(s)
}

type GetSiteMonitorResponseBodySiteMonitorTags struct {
	// The key of the resource tag.
	//
	// example:
	//
	// team
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// The value of the resource tag.
	//
	// example:
	//
	// a
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s GetSiteMonitorResponseBodySiteMonitorTags) String() string {
	return dara.Prettify(s)
}

func (s GetSiteMonitorResponseBodySiteMonitorTags) GoString() string {
	return s.String()
}

func (s *GetSiteMonitorResponseBodySiteMonitorTags) GetKey() *string {
	return s.Key
}

func (s *GetSiteMonitorResponseBodySiteMonitorTags) GetValue() *string {
	return s.Value
}

func (s *GetSiteMonitorResponseBodySiteMonitorTags) SetKey(v string) *GetSiteMonitorResponseBodySiteMonitorTags {
	s.Key = &v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitorTags) SetValue(v string) *GetSiteMonitorResponseBodySiteMonitorTags {
	s.Value = &v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitorTags) Validate() error {
	return dara.Validate(s)
}

type GetSiteMonitorResponseBodySiteMonitorVpcConfig struct {
	// The region ID of the VPC used for internal network probing.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The ID of the security group used in the internal network probing configuration.
	//
	// example:
	//
	// sg-bp1000000000000000001
	SecurityGroupId *string `json:"securityGroupId,omitempty" xml:"securityGroupId,omitempty"`
	// The ID of the VPC used for internal network probing.
	//
	// example:
	//
	// vpc-bp1000000000000000002
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
	// The ID of the vSwitch used for internal network probing.
	//
	// example:
	//
	// vsw-bp1000000000000000003
	VswitchId *string `json:"vswitchId,omitempty" xml:"vswitchId,omitempty"`
}

func (s GetSiteMonitorResponseBodySiteMonitorVpcConfig) String() string {
	return dara.Prettify(s)
}

func (s GetSiteMonitorResponseBodySiteMonitorVpcConfig) GoString() string {
	return s.String()
}

func (s *GetSiteMonitorResponseBodySiteMonitorVpcConfig) GetRegion() *string {
	return s.Region
}

func (s *GetSiteMonitorResponseBodySiteMonitorVpcConfig) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *GetSiteMonitorResponseBodySiteMonitorVpcConfig) GetVpcId() *string {
	return s.VpcId
}

func (s *GetSiteMonitorResponseBodySiteMonitorVpcConfig) GetVswitchId() *string {
	return s.VswitchId
}

func (s *GetSiteMonitorResponseBodySiteMonitorVpcConfig) SetRegion(v string) *GetSiteMonitorResponseBodySiteMonitorVpcConfig {
	s.Region = &v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitorVpcConfig) SetSecurityGroupId(v string) *GetSiteMonitorResponseBodySiteMonitorVpcConfig {
	s.SecurityGroupId = &v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitorVpcConfig) SetVpcId(v string) *GetSiteMonitorResponseBodySiteMonitorVpcConfig {
	s.VpcId = &v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitorVpcConfig) SetVswitchId(v string) *GetSiteMonitorResponseBodySiteMonitorVpcConfig {
	s.VswitchId = &v
	return s
}

func (s *GetSiteMonitorResponseBodySiteMonitorVpcConfig) Validate() error {
	return dara.Validate(s)
}
