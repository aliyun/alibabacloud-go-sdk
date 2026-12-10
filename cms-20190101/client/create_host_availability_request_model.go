// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateHostAvailabilityRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlertConfig(v *CreateHostAvailabilityRequestAlertConfig) *CreateHostAvailabilityRequest
	GetAlertConfig() *CreateHostAvailabilityRequestAlertConfig
	SetTaskOption(v *CreateHostAvailabilityRequestTaskOption) *CreateHostAvailabilityRequest
	GetTaskOption() *CreateHostAvailabilityRequestTaskOption
	SetAlertConfigEscalationList(v []*CreateHostAvailabilityRequestAlertConfigEscalationList) *CreateHostAvailabilityRequest
	GetAlertConfigEscalationList() []*CreateHostAvailabilityRequestAlertConfigEscalationList
	SetAlertConfigTargetList(v []*CreateHostAvailabilityRequestAlertConfigTargetList) *CreateHostAvailabilityRequest
	GetAlertConfigTargetList() []*CreateHostAvailabilityRequestAlertConfigTargetList
	SetGroupId(v int64) *CreateHostAvailabilityRequest
	GetGroupId() *int64
	SetInstanceList(v []*string) *CreateHostAvailabilityRequest
	GetInstanceList() []*string
	SetRegionId(v string) *CreateHostAvailabilityRequest
	GetRegionId() *string
	SetTaskName(v string) *CreateHostAvailabilityRequest
	GetTaskName() *string
	SetTaskScope(v string) *CreateHostAvailabilityRequest
	GetTaskScope() *string
	SetTaskType(v string) *CreateHostAvailabilityRequest
	GetTaskType() *string
}

type CreateHostAvailabilityRequest struct {
	AlertConfig *CreateHostAvailabilityRequestAlertConfig `json:"AlertConfig,omitempty" xml:"AlertConfig,omitempty" type:"Struct"`
	TaskOption  *CreateHostAvailabilityRequestTaskOption  `json:"TaskOption,omitempty" xml:"TaskOption,omitempty" type:"Struct"`
	// None.
	//
	// This parameter is required.
	AlertConfigEscalationList []*CreateHostAvailabilityRequestAlertConfigEscalationList `json:"AlertConfigEscalationList,omitempty" xml:"AlertConfigEscalationList,omitempty" type:"Repeated"`
	// The alert targets.
	AlertConfigTargetList []*CreateHostAvailabilityRequestAlertConfigTargetList `json:"AlertConfigTargetList,omitempty" xml:"AlertConfigTargetList,omitempty" type:"Repeated"`
	// The ID of the application group.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123456
	GroupId *int64 `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// The list of ECS instances that initiate the probes. Valid values of N: 1 to 21.
	//
	// > You must set this parameter when `TaskScope` is set to `GROUP_SPEC_INSTANCE`.
	InstanceList []*string `json:"InstanceList,omitempty" xml:"InstanceList,omitempty" type:"Repeated"`
	RegionId     *string   `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The name of the availability monitoring task. The name must be 4 to 100 characters in length and can contain letters, digits, underscores (_), and Chinese characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// task1
	TaskName *string `json:"TaskName,omitempty" xml:"TaskName,omitempty"`
	// The probe scope of the availability monitoring task. Valid values:
	//
	// - GROUP: All Elastic Compute Service (ECS) instances in the current application group are used as probes for the monitoring task.
	//
	// - GROUP_SPEC_INSTANCE: Specified ECS instances in the current application group are used as probes for the monitoring task. If you set this parameter to GROUP_SPEC_INSTANCE, you must also set the InstanceList parameter, which specifies the list of ECS instances that initiate the probes.
	//
	// example:
	//
	// GROUP
	TaskScope *string `json:"TaskScope,omitempty" xml:"TaskScope,omitempty"`
	// The probe type of the availability monitoring task. Valid values:
	//
	// - PING
	//
	// - TELNET
	//
	// - HTTP
	//
	// This parameter is required.
	//
	// example:
	//
	// HTTP
	TaskType *string `json:"TaskType,omitempty" xml:"TaskType,omitempty"`
}

func (s CreateHostAvailabilityRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateHostAvailabilityRequest) GoString() string {
	return s.String()
}

func (s *CreateHostAvailabilityRequest) GetAlertConfig() *CreateHostAvailabilityRequestAlertConfig {
	return s.AlertConfig
}

func (s *CreateHostAvailabilityRequest) GetTaskOption() *CreateHostAvailabilityRequestTaskOption {
	return s.TaskOption
}

func (s *CreateHostAvailabilityRequest) GetAlertConfigEscalationList() []*CreateHostAvailabilityRequestAlertConfigEscalationList {
	return s.AlertConfigEscalationList
}

func (s *CreateHostAvailabilityRequest) GetAlertConfigTargetList() []*CreateHostAvailabilityRequestAlertConfigTargetList {
	return s.AlertConfigTargetList
}

func (s *CreateHostAvailabilityRequest) GetGroupId() *int64 {
	return s.GroupId
}

func (s *CreateHostAvailabilityRequest) GetInstanceList() []*string {
	return s.InstanceList
}

func (s *CreateHostAvailabilityRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateHostAvailabilityRequest) GetTaskName() *string {
	return s.TaskName
}

func (s *CreateHostAvailabilityRequest) GetTaskScope() *string {
	return s.TaskScope
}

func (s *CreateHostAvailabilityRequest) GetTaskType() *string {
	return s.TaskType
}

func (s *CreateHostAvailabilityRequest) SetAlertConfig(v *CreateHostAvailabilityRequestAlertConfig) *CreateHostAvailabilityRequest {
	s.AlertConfig = v
	return s
}

func (s *CreateHostAvailabilityRequest) SetTaskOption(v *CreateHostAvailabilityRequestTaskOption) *CreateHostAvailabilityRequest {
	s.TaskOption = v
	return s
}

func (s *CreateHostAvailabilityRequest) SetAlertConfigEscalationList(v []*CreateHostAvailabilityRequestAlertConfigEscalationList) *CreateHostAvailabilityRequest {
	s.AlertConfigEscalationList = v
	return s
}

func (s *CreateHostAvailabilityRequest) SetAlertConfigTargetList(v []*CreateHostAvailabilityRequestAlertConfigTargetList) *CreateHostAvailabilityRequest {
	s.AlertConfigTargetList = v
	return s
}

func (s *CreateHostAvailabilityRequest) SetGroupId(v int64) *CreateHostAvailabilityRequest {
	s.GroupId = &v
	return s
}

func (s *CreateHostAvailabilityRequest) SetInstanceList(v []*string) *CreateHostAvailabilityRequest {
	s.InstanceList = v
	return s
}

func (s *CreateHostAvailabilityRequest) SetRegionId(v string) *CreateHostAvailabilityRequest {
	s.RegionId = &v
	return s
}

func (s *CreateHostAvailabilityRequest) SetTaskName(v string) *CreateHostAvailabilityRequest {
	s.TaskName = &v
	return s
}

func (s *CreateHostAvailabilityRequest) SetTaskScope(v string) *CreateHostAvailabilityRequest {
	s.TaskScope = &v
	return s
}

func (s *CreateHostAvailabilityRequest) SetTaskType(v string) *CreateHostAvailabilityRequest {
	s.TaskType = &v
	return s
}

func (s *CreateHostAvailabilityRequest) Validate() error {
	if s.AlertConfig != nil {
		if err := s.AlertConfig.Validate(); err != nil {
			return err
		}
	}
	if s.TaskOption != nil {
		if err := s.TaskOption.Validate(); err != nil {
			return err
		}
	}
	if s.AlertConfigEscalationList != nil {
		for _, item := range s.AlertConfigEscalationList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.AlertConfigTargetList != nil {
		for _, item := range s.AlertConfigTargetList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateHostAvailabilityRequestAlertConfig struct {
	// The end time of the effective period for alert notifications.
	//
	// The value is an integer ranging from 0 to 23. Unit: hours. The value indicates the hour when the effective period ends. The actual end time is 00:00:00 of the specified hour. For example, if you set this parameter to 22, the effective period ends at 22:00:00. The time zone is UTC+8 (Beijing time).
	//
	// > Note: If the current time is not within the effective time window, the system does not send alert notifications even if the threshold is exceeded.
	//
	// example:
	//
	// 22
	EndTime *int32 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The alert notification method. Valid values:
	//
	// <props="china">- 2: Phone call + text message + email + DingTalk chatbot.
	//
	// <props="china">- 1: Text message + email + DingTalk chatbot.
	//
	// <props="china">- 0: Email + DingTalk chatbot.
	//
	//
	// <props="intl">0: Email + DingTalk chatbot.
	//
	// <props="partner">0: Email + DingTalk chatbot.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	NotifyType *int32 `json:"NotifyType,omitempty" xml:"NotifyType,omitempty"`
	// The mute period. Unit: seconds. Default value: 86400 (1 day).
	//
	// example:
	//
	// 86400
	SilenceTime *int32 `json:"SilenceTime,omitempty" xml:"SilenceTime,omitempty"`
	// The start time of the effective period for alert notifications.
	//
	// The value is an integer ranging from 0 to 23. Unit: hours. The value indicates the hour when the effective period starts. The actual start time is 00:00:00 of the specified hour. For example, if you set this parameter to 0, the effective period starts at 00:00:00. The time zone is UTC+8 (Beijing time).
	//
	// > Note: If the current time is not within the effective time window, the system does not send alert notifications even if the threshold is exceeded.
	//
	// example:
	//
	// 0
	StartTime *int32 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The webhook address.
	//
	// example:
	//
	// https://www.aliyun.com/webhook.json
	WebHook *string `json:"WebHook,omitempty" xml:"WebHook,omitempty"`
}

func (s CreateHostAvailabilityRequestAlertConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateHostAvailabilityRequestAlertConfig) GoString() string {
	return s.String()
}

func (s *CreateHostAvailabilityRequestAlertConfig) GetEndTime() *int32 {
	return s.EndTime
}

func (s *CreateHostAvailabilityRequestAlertConfig) GetNotifyType() *int32 {
	return s.NotifyType
}

func (s *CreateHostAvailabilityRequestAlertConfig) GetSilenceTime() *int32 {
	return s.SilenceTime
}

func (s *CreateHostAvailabilityRequestAlertConfig) GetStartTime() *int32 {
	return s.StartTime
}

func (s *CreateHostAvailabilityRequestAlertConfig) GetWebHook() *string {
	return s.WebHook
}

func (s *CreateHostAvailabilityRequestAlertConfig) SetEndTime(v int32) *CreateHostAvailabilityRequestAlertConfig {
	s.EndTime = &v
	return s
}

func (s *CreateHostAvailabilityRequestAlertConfig) SetNotifyType(v int32) *CreateHostAvailabilityRequestAlertConfig {
	s.NotifyType = &v
	return s
}

func (s *CreateHostAvailabilityRequestAlertConfig) SetSilenceTime(v int32) *CreateHostAvailabilityRequestAlertConfig {
	s.SilenceTime = &v
	return s
}

func (s *CreateHostAvailabilityRequestAlertConfig) SetStartTime(v int32) *CreateHostAvailabilityRequestAlertConfig {
	s.StartTime = &v
	return s
}

func (s *CreateHostAvailabilityRequestAlertConfig) SetWebHook(v string) *CreateHostAvailabilityRequestAlertConfig {
	s.WebHook = &v
	return s
}

func (s *CreateHostAvailabilityRequestAlertConfig) Validate() error {
	return dara.Validate(s)
}

type CreateHostAvailabilityRequestTaskOption struct {
	// The header of the HTTP request. The format is `Parameter name:Parameter value`. Separate multiple parameters with carriage returns. Example:
	//
	// ```
	//
	// params1:value1
	//
	// params2:value2
	//
	// ```
	//
	// example:
	//
	// token:testTokenValue
	HttpHeader *string `json:"HttpHeader,omitempty" xml:"HttpHeader,omitempty"`
	// The HTTP method for the probe. Valid values:
	//
	// - GET
	//
	// - POST
	//
	// - HEAD
	//
	// > If the probe type is HTTP, you must set this parameter.
	//
	// example:
	//
	// GET
	HttpMethod *string `json:"HttpMethod,omitempty" xml:"HttpMethod,omitempty"`
	// The alert rule for matching the HTTP response content. Valid values:
	//
	// - true: An alert is triggered if the HTTP response content contains the specified alert rule.
	//
	// - false: An alert is triggered if the HTTP response content does not contain the specified alert rule.
	//
	// > This parameter takes effect only when the probe type is HTTP.
	//
	// example:
	//
	// true
	HttpNegative *bool `json:"HttpNegative,omitempty" xml:"HttpNegative,omitempty"`
	// The POST content of the HTTP probe request.
	//
	// example:
	//
	// params1=paramsValue1
	HttpPostContent *string `json:"HttpPostContent,omitempty" xml:"HttpPostContent,omitempty"`
	// The response character set for HTTP probes.
	//
	// > Only UTF-8 is supported.
	//
	// example:
	//
	// UTF-8
	HttpResponseCharset *string `json:"HttpResponseCharset,omitempty" xml:"HttpResponseCharset,omitempty"`
	// The content to match in the response.
	//
	// example:
	//
	// ok
	HttpResponseMatchContent *string `json:"HttpResponseMatchContent,omitempty" xml:"HttpResponseMatchContent,omitempty"`
	// The URI for HTTP or Telnet probes.
	//
	// example:
	//
	// https://www.aliyun.com
	//
	// telnet://127.0.0.1:80
	HttpURI *string `json:"HttpURI,omitempty" xml:"HttpURI,omitempty"`
	// The probe interval. Unit: seconds. Valid values: 15, 30, 60, 120, 300, 900, 1800, and 3600.
	//
	// > This parameter is supported only by CloudMonitor agent V3.5.1 or later.
	//
	// example:
	//
	// 60
	Interval *int32 `json:"Interval,omitempty" xml:"Interval,omitempty"`
	// The domain name or IP address to be probed.
	//
	// > If the probe type is PING, you must set this parameter.
	//
	// example:
	//
	// www.aliyun.com
	TelnetOrPingHost *string `json:"TelnetOrPingHost,omitempty" xml:"TelnetOrPingHost,omitempty"`
}

func (s CreateHostAvailabilityRequestTaskOption) String() string {
	return dara.Prettify(s)
}

func (s CreateHostAvailabilityRequestTaskOption) GoString() string {
	return s.String()
}

func (s *CreateHostAvailabilityRequestTaskOption) GetHttpHeader() *string {
	return s.HttpHeader
}

func (s *CreateHostAvailabilityRequestTaskOption) GetHttpMethod() *string {
	return s.HttpMethod
}

func (s *CreateHostAvailabilityRequestTaskOption) GetHttpNegative() *bool {
	return s.HttpNegative
}

func (s *CreateHostAvailabilityRequestTaskOption) GetHttpPostContent() *string {
	return s.HttpPostContent
}

func (s *CreateHostAvailabilityRequestTaskOption) GetHttpResponseCharset() *string {
	return s.HttpResponseCharset
}

func (s *CreateHostAvailabilityRequestTaskOption) GetHttpResponseMatchContent() *string {
	return s.HttpResponseMatchContent
}

func (s *CreateHostAvailabilityRequestTaskOption) GetHttpURI() *string {
	return s.HttpURI
}

func (s *CreateHostAvailabilityRequestTaskOption) GetInterval() *int32 {
	return s.Interval
}

func (s *CreateHostAvailabilityRequestTaskOption) GetTelnetOrPingHost() *string {
	return s.TelnetOrPingHost
}

func (s *CreateHostAvailabilityRequestTaskOption) SetHttpHeader(v string) *CreateHostAvailabilityRequestTaskOption {
	s.HttpHeader = &v
	return s
}

func (s *CreateHostAvailabilityRequestTaskOption) SetHttpMethod(v string) *CreateHostAvailabilityRequestTaskOption {
	s.HttpMethod = &v
	return s
}

func (s *CreateHostAvailabilityRequestTaskOption) SetHttpNegative(v bool) *CreateHostAvailabilityRequestTaskOption {
	s.HttpNegative = &v
	return s
}

func (s *CreateHostAvailabilityRequestTaskOption) SetHttpPostContent(v string) *CreateHostAvailabilityRequestTaskOption {
	s.HttpPostContent = &v
	return s
}

func (s *CreateHostAvailabilityRequestTaskOption) SetHttpResponseCharset(v string) *CreateHostAvailabilityRequestTaskOption {
	s.HttpResponseCharset = &v
	return s
}

func (s *CreateHostAvailabilityRequestTaskOption) SetHttpResponseMatchContent(v string) *CreateHostAvailabilityRequestTaskOption {
	s.HttpResponseMatchContent = &v
	return s
}

func (s *CreateHostAvailabilityRequestTaskOption) SetHttpURI(v string) *CreateHostAvailabilityRequestTaskOption {
	s.HttpURI = &v
	return s
}

func (s *CreateHostAvailabilityRequestTaskOption) SetInterval(v int32) *CreateHostAvailabilityRequestTaskOption {
	s.Interval = &v
	return s
}

func (s *CreateHostAvailabilityRequestTaskOption) SetTelnetOrPingHost(v string) *CreateHostAvailabilityRequestTaskOption {
	s.TelnetOrPingHost = &v
	return s
}

func (s *CreateHostAvailabilityRequestTaskOption) Validate() error {
	return dara.Validate(s)
}

type CreateHostAvailabilityRequestAlertConfigEscalationList struct {
	// The statistical method for the alert. Valid values of N: 1 to 21. Valid values for different metrics:
	//
	// - HttpStatus: Value.
	//
	// - HttpLatency: Average.
	//
	// - TelnetStatus: Value.
	//
	// - TelnetLatency: Average.
	//
	// - PingLostRate: Average.
	//
	// > The statistical method for status codes is the original value (Value), and the statistical method for response time or packet loss rate is the average value (Average).
	//
	// example:
	//
	// Value
	Aggregate *string `json:"Aggregate,omitempty" xml:"Aggregate,omitempty"`
	// The metric for the alert. Valid values of N: 1 to 21. Valid values:
	//
	// - HttpStatus: HTTP status code.
	//
	// - HttpLatency: HTTP response time.
	//
	// - TelnetStatus: Telnet status code.
	//
	// - TelnetLatency: Telnet response time.
	//
	// - PingLostRate: Ping packet loss rate.
	//
	// This parameter is required.
	//
	// example:
	//
	// HttpStatus
	MetricName *string `json:"MetricName,omitempty" xml:"MetricName,omitempty"`
	// The comparison operator for the alert rule. Valid values of N: 1 to 21. Valid values:
	//
	// - `>`
	//
	// - `>=`
	//
	// - `<`
	//
	// - `<=`
	//
	// - `=`
	//
	// example:
	//
	// >
	Operator *string `json:"Operator,omitempty" xml:"Operator,omitempty"`
	// The number of alert retries. Valid values of N: 1 to 21.
	//
	// example:
	//
	// 3
	Times *int32 `json:"Times,omitempty" xml:"Times,omitempty"`
	// The alert threshold. Valid values of N: 1 to 21.
	//
	// example:
	//
	// 90
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateHostAvailabilityRequestAlertConfigEscalationList) String() string {
	return dara.Prettify(s)
}

func (s CreateHostAvailabilityRequestAlertConfigEscalationList) GoString() string {
	return s.String()
}

func (s *CreateHostAvailabilityRequestAlertConfigEscalationList) GetAggregate() *string {
	return s.Aggregate
}

func (s *CreateHostAvailabilityRequestAlertConfigEscalationList) GetMetricName() *string {
	return s.MetricName
}

func (s *CreateHostAvailabilityRequestAlertConfigEscalationList) GetOperator() *string {
	return s.Operator
}

func (s *CreateHostAvailabilityRequestAlertConfigEscalationList) GetTimes() *int32 {
	return s.Times
}

func (s *CreateHostAvailabilityRequestAlertConfigEscalationList) GetValue() *string {
	return s.Value
}

func (s *CreateHostAvailabilityRequestAlertConfigEscalationList) SetAggregate(v string) *CreateHostAvailabilityRequestAlertConfigEscalationList {
	s.Aggregate = &v
	return s
}

func (s *CreateHostAvailabilityRequestAlertConfigEscalationList) SetMetricName(v string) *CreateHostAvailabilityRequestAlertConfigEscalationList {
	s.MetricName = &v
	return s
}

func (s *CreateHostAvailabilityRequestAlertConfigEscalationList) SetOperator(v string) *CreateHostAvailabilityRequestAlertConfigEscalationList {
	s.Operator = &v
	return s
}

func (s *CreateHostAvailabilityRequestAlertConfigEscalationList) SetTimes(v int32) *CreateHostAvailabilityRequestAlertConfigEscalationList {
	s.Times = &v
	return s
}

func (s *CreateHostAvailabilityRequestAlertConfigEscalationList) SetValue(v string) *CreateHostAvailabilityRequestAlertConfigEscalationList {
	s.Value = &v
	return s
}

func (s *CreateHostAvailabilityRequestAlertConfigEscalationList) Validate() error {
	return dara.Validate(s)
}

type CreateHostAvailabilityRequestAlertConfigTargetList struct {
	// The Alibaba Cloud Resource Name (ARN) of the resource. Format: `acs:{service abbreviation}:{regionId}:{userId}:/{resource type}/{resource name}/message`. Example: `acs:mns:cn-hangzhou:120886317861****:/queues/test123/message`. Parameter description:
	//
	// - {service abbreviation}: The abbreviation of the Alibaba Cloud service. Only Simple Message Queue (formerly MNS) is supported.
	//
	// - {userId}: The Alibaba Cloud account ID.
	//
	// - {regionId}: The region where the Simple Message Queue (formerly MNS) queue or topic resides.
	//
	// - {resource type}: The type of the resource that accepts alerts. Valid values:
	//
	//   - **queues**: queue.
	//
	//   - **topics**: topic.
	//
	// - {resource name}: The name of the resource.
	//
	//   - If the resource type is **queues**, the resource name is the queue name.
	//
	//   - If the resource type is **topics**, the resource name is the topic name.
	//
	// example:
	//
	// acs:mns:cn-hangzhou:120886317861****:/queues/test/message
	Arn *string `json:"Arn,omitempty" xml:"Arn,omitempty"`
	// The ID of the alert target.
	//
	// example:
	//
	// 1
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The JSON-formatted parameters for the alert callback.
	//
	// example:
	//
	// {"customField1":"value1","customField2":"$.name"}
	JsonParams *string `json:"JsonParams,omitempty" xml:"JsonParams,omitempty"`
	// The alert level. Valid values:
	//
	// - INFO: Information.
	//
	// - WARN: Warning.
	//
	// - CRITICAL: Critical.
	//
	// example:
	//
	// ["INFO", "WARN", "CRITICAL"]
	Level *string `json:"Level,omitempty" xml:"Level,omitempty"`
}

func (s CreateHostAvailabilityRequestAlertConfigTargetList) String() string {
	return dara.Prettify(s)
}

func (s CreateHostAvailabilityRequestAlertConfigTargetList) GoString() string {
	return s.String()
}

func (s *CreateHostAvailabilityRequestAlertConfigTargetList) GetArn() *string {
	return s.Arn
}

func (s *CreateHostAvailabilityRequestAlertConfigTargetList) GetId() *string {
	return s.Id
}

func (s *CreateHostAvailabilityRequestAlertConfigTargetList) GetJsonParams() *string {
	return s.JsonParams
}

func (s *CreateHostAvailabilityRequestAlertConfigTargetList) GetLevel() *string {
	return s.Level
}

func (s *CreateHostAvailabilityRequestAlertConfigTargetList) SetArn(v string) *CreateHostAvailabilityRequestAlertConfigTargetList {
	s.Arn = &v
	return s
}

func (s *CreateHostAvailabilityRequestAlertConfigTargetList) SetId(v string) *CreateHostAvailabilityRequestAlertConfigTargetList {
	s.Id = &v
	return s
}

func (s *CreateHostAvailabilityRequestAlertConfigTargetList) SetJsonParams(v string) *CreateHostAvailabilityRequestAlertConfigTargetList {
	s.JsonParams = &v
	return s
}

func (s *CreateHostAvailabilityRequestAlertConfigTargetList) SetLevel(v string) *CreateHostAvailabilityRequestAlertConfigTargetList {
	s.Level = &v
	return s
}

func (s *CreateHostAvailabilityRequestAlertConfigTargetList) Validate() error {
	return dara.Validate(s)
}
