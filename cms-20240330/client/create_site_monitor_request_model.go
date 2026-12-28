// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSiteMonitorRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAddress(v string) *CreateSiteMonitorRequest
	GetAddress() *string
	SetAgentGroup(v string) *CreateSiteMonitorRequest
	GetAgentGroup() *string
	SetCustomSchedule(v *CreateSiteMonitorRequestCustomSchedule) *CreateSiteMonitorRequest
	GetCustomSchedule() *CreateSiteMonitorRequestCustomSchedule
	SetInterval(v int32) *CreateSiteMonitorRequest
	GetInterval() *int32
	SetIntervalUnit(v string) *CreateSiteMonitorRequest
	GetIntervalUnit() *string
	SetIspCities(v []*CreateSiteMonitorRequestIspCities) *CreateSiteMonitorRequest
	GetIspCities() []*CreateSiteMonitorRequestIspCities
	SetOption(v string) *CreateSiteMonitorRequest
	GetOption() *string
	SetResourceGroupId(v string) *CreateSiteMonitorRequest
	GetResourceGroupId() *string
	SetTags(v []*CreateSiteMonitorRequestTags) *CreateSiteMonitorRequest
	GetTags() []*CreateSiteMonitorRequestTags
	SetTaskLabels(v string) *CreateSiteMonitorRequest
	GetTaskLabels() *string
	SetTaskName(v string) *CreateSiteMonitorRequest
	GetTaskName() *string
	SetTaskType(v string) *CreateSiteMonitorRequest
	GetTaskType() *string
	SetVpcConfig(v *CreateSiteMonitorRequestVpcConfig) *CreateSiteMonitorRequest
	GetVpcConfig() *CreateSiteMonitorRequestVpcConfig
}

type CreateSiteMonitorRequest struct {
	// The address of the monitored object. For HTTP detection, specify an HTTP or HTTPS URL.
	//
	// This parameter is required.
	//
	// example:
	//
	// http://www.aliyun.com
	Address *string `json:"address,omitempty" xml:"address,omitempty"`
	// The detection point group used by the detection task. For example, `PC` indicates the PC client, and `FC` indicates internal network detection in a VPC.
	//
	// example:
	//
	// PC
	AgentGroup *string `json:"agentGroup,omitempty" xml:"agentGroup,omitempty"`
	// The custom detection period. You can set when to perform detection by day of the week, start and end hours, and time zone.
	CustomSchedule *CreateSiteMonitorRequestCustomSchedule `json:"customSchedule,omitempty" xml:"customSchedule,omitempty" type:"Struct"`
	// The detection interval. For scheduled detection, the unit is determined based on the numeric value. For example, `1` indicates detection once per minute. For one-time detection over the public network, you can set this parameter to `0`. For internal network detection in a VPC, the interval must be a non-zero value.
	//
	// example:
	//
	// 1
	Interval *int32 `json:"interval,omitempty" xml:"interval,omitempty"`
	// The unit of the detection interval. `min` indicates minutes, and `ms` indicates milliseconds. For scheduled detection, the actual unit is determined by the server based on the value of interval.
	//
	// example:
	//
	// min
	IntervalUnit *string `json:"intervalUnit,omitempty" xml:"intervalUnit,omitempty"`
	// The list of detection points used for detection. Each detection point can be specified by city, carrier, and network type.
	IspCities []*CreateSiteMonitorRequestIspCities `json:"ispCities,omitempty" xml:"ispCities,omitempty" type:"Repeated"`
	// The advanced options corresponding to the detection type. Specify a JSON object string. The options vary depending on taskType.
	//
	// example:
	//
	// {"http_method":"get"}
	Option *string `json:"option,omitempty" xml:"option,omitempty"`
	// The resource group ID.
	//
	// example:
	//
	// rg-acfm2y7k4m6n8zq
	ResourceGroupId *string `json:"resourceGroupId,omitempty" xml:"resourceGroupId,omitempty"`
	// The resource tags.
	Tags []*CreateSiteMonitorRequestTags `json:"tags,omitempty" xml:"tags,omitempty" type:"Repeated"`
	// The labels of the site monitoring task. Specify a JSON object string that consists of string keys and values. When you specify a workspace, you must provide both workspace and workspace_region.
	//
	// example:
	//
	// {"service":"website"}
	TaskLabels *string `json:"taskLabels,omitempty" xml:"taskLabels,omitempty"`
	// The name of the site monitoring task to create.
	//
	// This parameter is required.
	//
	// example:
	//
	// homepage_probe
	TaskName *string `json:"taskName,omitempty" xml:"taskName,omitempty"`
	// The type of detection to perform, such as `HTTP`.
	//
	// This parameter is required.
	//
	// example:
	//
	// HTTP
	TaskType *string `json:"taskType,omitempty" xml:"taskType,omitempty"`
	// The network configuration used for internal network detection in a VPC. When you perform internal network detection, you must specify the region, VPC, vSwitch, and security group.
	VpcConfig *CreateSiteMonitorRequestVpcConfig `json:"vpcConfig,omitempty" xml:"vpcConfig,omitempty" type:"Struct"`
}

func (s CreateSiteMonitorRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateSiteMonitorRequest) GoString() string {
	return s.String()
}

func (s *CreateSiteMonitorRequest) GetAddress() *string {
	return s.Address
}

func (s *CreateSiteMonitorRequest) GetAgentGroup() *string {
	return s.AgentGroup
}

func (s *CreateSiteMonitorRequest) GetCustomSchedule() *CreateSiteMonitorRequestCustomSchedule {
	return s.CustomSchedule
}

func (s *CreateSiteMonitorRequest) GetInterval() *int32 {
	return s.Interval
}

func (s *CreateSiteMonitorRequest) GetIntervalUnit() *string {
	return s.IntervalUnit
}

func (s *CreateSiteMonitorRequest) GetIspCities() []*CreateSiteMonitorRequestIspCities {
	return s.IspCities
}

func (s *CreateSiteMonitorRequest) GetOption() *string {
	return s.Option
}

func (s *CreateSiteMonitorRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateSiteMonitorRequest) GetTags() []*CreateSiteMonitorRequestTags {
	return s.Tags
}

func (s *CreateSiteMonitorRequest) GetTaskLabels() *string {
	return s.TaskLabels
}

func (s *CreateSiteMonitorRequest) GetTaskName() *string {
	return s.TaskName
}

func (s *CreateSiteMonitorRequest) GetTaskType() *string {
	return s.TaskType
}

func (s *CreateSiteMonitorRequest) GetVpcConfig() *CreateSiteMonitorRequestVpcConfig {
	return s.VpcConfig
}

func (s *CreateSiteMonitorRequest) SetAddress(v string) *CreateSiteMonitorRequest {
	s.Address = &v
	return s
}

func (s *CreateSiteMonitorRequest) SetAgentGroup(v string) *CreateSiteMonitorRequest {
	s.AgentGroup = &v
	return s
}

func (s *CreateSiteMonitorRequest) SetCustomSchedule(v *CreateSiteMonitorRequestCustomSchedule) *CreateSiteMonitorRequest {
	s.CustomSchedule = v
	return s
}

func (s *CreateSiteMonitorRequest) SetInterval(v int32) *CreateSiteMonitorRequest {
	s.Interval = &v
	return s
}

func (s *CreateSiteMonitorRequest) SetIntervalUnit(v string) *CreateSiteMonitorRequest {
	s.IntervalUnit = &v
	return s
}

func (s *CreateSiteMonitorRequest) SetIspCities(v []*CreateSiteMonitorRequestIspCities) *CreateSiteMonitorRequest {
	s.IspCities = v
	return s
}

func (s *CreateSiteMonitorRequest) SetOption(v string) *CreateSiteMonitorRequest {
	s.Option = &v
	return s
}

func (s *CreateSiteMonitorRequest) SetResourceGroupId(v string) *CreateSiteMonitorRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateSiteMonitorRequest) SetTags(v []*CreateSiteMonitorRequestTags) *CreateSiteMonitorRequest {
	s.Tags = v
	return s
}

func (s *CreateSiteMonitorRequest) SetTaskLabels(v string) *CreateSiteMonitorRequest {
	s.TaskLabels = &v
	return s
}

func (s *CreateSiteMonitorRequest) SetTaskName(v string) *CreateSiteMonitorRequest {
	s.TaskName = &v
	return s
}

func (s *CreateSiteMonitorRequest) SetTaskType(v string) *CreateSiteMonitorRequest {
	s.TaskType = &v
	return s
}

func (s *CreateSiteMonitorRequest) SetVpcConfig(v *CreateSiteMonitorRequestVpcConfig) *CreateSiteMonitorRequest {
	s.VpcConfig = v
	return s
}

func (s *CreateSiteMonitorRequest) Validate() error {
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

type CreateSiteMonitorRequestCustomSchedule struct {
	// The list of days of the week to perform detection, specified by using day-of-week codes.
	Days []*int32 `json:"days,omitempty" xml:"days,omitempty" type:"Repeated"`
	// The end time of the custom detection period, in hours.
	//
	// example:
	//
	// 24
	EndHour *int32 `json:"endHour,omitempty" xml:"endHour,omitempty"`
	// The start time of the custom detection period, in hours.
	//
	// example:
	//
	// 0
	StartHour *int32 `json:"startHour,omitempty" xml:"startHour,omitempty"`
	// The time zone used for the custom detection period.
	//
	// example:
	//
	// Local
	TimeZone *string `json:"timeZone,omitempty" xml:"timeZone,omitempty"`
}

func (s CreateSiteMonitorRequestCustomSchedule) String() string {
	return dara.Prettify(s)
}

func (s CreateSiteMonitorRequestCustomSchedule) GoString() string {
	return s.String()
}

func (s *CreateSiteMonitorRequestCustomSchedule) GetDays() []*int32 {
	return s.Days
}

func (s *CreateSiteMonitorRequestCustomSchedule) GetEndHour() *int32 {
	return s.EndHour
}

func (s *CreateSiteMonitorRequestCustomSchedule) GetStartHour() *int32 {
	return s.StartHour
}

func (s *CreateSiteMonitorRequestCustomSchedule) GetTimeZone() *string {
	return s.TimeZone
}

func (s *CreateSiteMonitorRequestCustomSchedule) SetDays(v []*int32) *CreateSiteMonitorRequestCustomSchedule {
	s.Days = v
	return s
}

func (s *CreateSiteMonitorRequestCustomSchedule) SetEndHour(v int32) *CreateSiteMonitorRequestCustomSchedule {
	s.EndHour = &v
	return s
}

func (s *CreateSiteMonitorRequestCustomSchedule) SetStartHour(v int32) *CreateSiteMonitorRequestCustomSchedule {
	s.StartHour = &v
	return s
}

func (s *CreateSiteMonitorRequestCustomSchedule) SetTimeZone(v string) *CreateSiteMonitorRequestCustomSchedule {
	s.TimeZone = &v
	return s
}

func (s *CreateSiteMonitorRequestCustomSchedule) Validate() error {
	return dara.Validate(s)
}

type CreateSiteMonitorRequestIspCities struct {
	// The code of the city where the detection point is located.
	//
	// example:
	//
	// 379
	City *string `json:"city,omitempty" xml:"city,omitempty"`
	// The code of the carrier to which the detection point belongs.
	//
	// example:
	//
	// 5
	Isp *string `json:"isp,omitempty" xml:"isp,omitempty"`
	// The network type of the detection point.
	//
	// example:
	//
	// LASTMILE
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CreateSiteMonitorRequestIspCities) String() string {
	return dara.Prettify(s)
}

func (s CreateSiteMonitorRequestIspCities) GoString() string {
	return s.String()
}

func (s *CreateSiteMonitorRequestIspCities) GetCity() *string {
	return s.City
}

func (s *CreateSiteMonitorRequestIspCities) GetIsp() *string {
	return s.Isp
}

func (s *CreateSiteMonitorRequestIspCities) GetType() *string {
	return s.Type
}

func (s *CreateSiteMonitorRequestIspCities) SetCity(v string) *CreateSiteMonitorRequestIspCities {
	s.City = &v
	return s
}

func (s *CreateSiteMonitorRequestIspCities) SetIsp(v string) *CreateSiteMonitorRequestIspCities {
	s.Isp = &v
	return s
}

func (s *CreateSiteMonitorRequestIspCities) SetType(v string) *CreateSiteMonitorRequestIspCities {
	s.Type = &v
	return s
}

func (s *CreateSiteMonitorRequestIspCities) Validate() error {
	return dara.Validate(s)
}

type CreateSiteMonitorRequestTags struct {
	// The key of the cloud resource tag.
	//
	// example:
	//
	// team
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// The value corresponding to the cloud resource tag key.
	//
	// example:
	//
	// observability
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s CreateSiteMonitorRequestTags) String() string {
	return dara.Prettify(s)
}

func (s CreateSiteMonitorRequestTags) GoString() string {
	return s.String()
}

func (s *CreateSiteMonitorRequestTags) GetKey() *string {
	return s.Key
}

func (s *CreateSiteMonitorRequestTags) GetValue() *string {
	return s.Value
}

func (s *CreateSiteMonitorRequestTags) SetKey(v string) *CreateSiteMonitorRequestTags {
	s.Key = &v
	return s
}

func (s *CreateSiteMonitorRequestTags) SetValue(v string) *CreateSiteMonitorRequestTags {
	s.Value = &v
	return s
}

func (s *CreateSiteMonitorRequestTags) Validate() error {
	return dara.Validate(s)
}

type CreateSiteMonitorRequestVpcConfig struct {
	// The ID of the Alibaba Cloud region where the VPC resources used for internal network detection are located.
	//
	// example:
	//
	// cn-beijing
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The ID of the security group used when connecting to the VPC for internal network detection.
	//
	// example:
	//
	// sg-2ze9r5p8k3m7x4n6q2da
	SecurityGroupId *string `json:"securityGroupId,omitempty" xml:"securityGroupId,omitempty"`
	// The ID of the virtual private cloud (VPC) used for internal network detection.
	//
	// example:
	//
	// vpc-2ze7m3q9k4n6r8x2p5da
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
	// The ID of the vSwitch used when connecting to the VPC for internal network detection.
	//
	// example:
	//
	// vsw-2ze8q4n7k2m9p5x6r3ca
	VswitchId *string `json:"vswitchId,omitempty" xml:"vswitchId,omitempty"`
}

func (s CreateSiteMonitorRequestVpcConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateSiteMonitorRequestVpcConfig) GoString() string {
	return s.String()
}

func (s *CreateSiteMonitorRequestVpcConfig) GetRegion() *string {
	return s.Region
}

func (s *CreateSiteMonitorRequestVpcConfig) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *CreateSiteMonitorRequestVpcConfig) GetVpcId() *string {
	return s.VpcId
}

func (s *CreateSiteMonitorRequestVpcConfig) GetVswitchId() *string {
	return s.VswitchId
}

func (s *CreateSiteMonitorRequestVpcConfig) SetRegion(v string) *CreateSiteMonitorRequestVpcConfig {
	s.Region = &v
	return s
}

func (s *CreateSiteMonitorRequestVpcConfig) SetSecurityGroupId(v string) *CreateSiteMonitorRequestVpcConfig {
	s.SecurityGroupId = &v
	return s
}

func (s *CreateSiteMonitorRequestVpcConfig) SetVpcId(v string) *CreateSiteMonitorRequestVpcConfig {
	s.VpcId = &v
	return s
}

func (s *CreateSiteMonitorRequestVpcConfig) SetVswitchId(v string) *CreateSiteMonitorRequestVpcConfig {
	s.VswitchId = &v
	return s
}

func (s *CreateSiteMonitorRequestVpcConfig) Validate() error {
	return dara.Validate(s)
}
