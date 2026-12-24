// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateMissionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBlueprint(v *UpdateMissionRequestBlueprint) *UpdateMissionRequest
	GetBlueprint() *UpdateMissionRequestBlueprint
	SetConfiguration(v *UpdateMissionRequestConfiguration) *UpdateMissionRequest
	GetConfiguration() *UpdateMissionRequestConfiguration
	SetDescription(v string) *UpdateMissionRequest
	GetDescription() *string
	SetDigitalEmployeeName(v string) *UpdateMissionRequest
	GetDigitalEmployeeName() *string
	SetDisplayName(v string) *UpdateMissionRequest
	GetDisplayName() *string
	SetEnabled(v bool) *UpdateMissionRequest
	GetEnabled() *bool
	SetNotification(v *UpdateMissionRequestNotification) *UpdateMissionRequest
	GetNotification() *UpdateMissionRequestNotification
	SetNotificationPolicy(v *UpdateMissionRequestNotificationPolicy) *UpdateMissionRequest
	GetNotificationPolicy() *UpdateMissionRequestNotificationPolicy
	SetVariables(v map[string]interface{}) *UpdateMissionRequest
	GetVariables() map[string]interface{}
}

type UpdateMissionRequest struct {
	Blueprint     *UpdateMissionRequestBlueprint     `json:"blueprint,omitempty" xml:"blueprint,omitempty" type:"Struct"`
	Configuration *UpdateMissionRequestConfiguration `json:"configuration,omitempty" xml:"configuration,omitempty" type:"Struct"`
	// example:
	//
	// 每小时检查核心服务的错误率和响应延迟，并汇总异常。
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// test-employee
	DigitalEmployeeName *string `json:"digitalEmployeeName,omitempty" xml:"digitalEmployeeName,omitempty"`
	// example:
	//
	// 每小时服务巡检
	DisplayName        *string                                 `json:"displayName,omitempty" xml:"displayName,omitempty"`
	Enabled            *bool                                   `json:"enabled,omitempty" xml:"enabled,omitempty"`
	Notification       *UpdateMissionRequestNotification       `json:"notification,omitempty" xml:"notification,omitempty" type:"Struct"`
	NotificationPolicy *UpdateMissionRequestNotificationPolicy `json:"notificationPolicy,omitempty" xml:"notificationPolicy,omitempty" type:"Struct"`
	// example:
	//
	// {"workspace":"ws"}
	Variables map[string]interface{} `json:"variables,omitempty" xml:"variables,omitempty"`
}

func (s UpdateMissionRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateMissionRequest) GoString() string {
	return s.String()
}

func (s *UpdateMissionRequest) GetBlueprint() *UpdateMissionRequestBlueprint {
	return s.Blueprint
}

func (s *UpdateMissionRequest) GetConfiguration() *UpdateMissionRequestConfiguration {
	return s.Configuration
}

func (s *UpdateMissionRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateMissionRequest) GetDigitalEmployeeName() *string {
	return s.DigitalEmployeeName
}

func (s *UpdateMissionRequest) GetDisplayName() *string {
	return s.DisplayName
}

func (s *UpdateMissionRequest) GetEnabled() *bool {
	return s.Enabled
}

func (s *UpdateMissionRequest) GetNotification() *UpdateMissionRequestNotification {
	return s.Notification
}

func (s *UpdateMissionRequest) GetNotificationPolicy() *UpdateMissionRequestNotificationPolicy {
	return s.NotificationPolicy
}

func (s *UpdateMissionRequest) GetVariables() map[string]interface{} {
	return s.Variables
}

func (s *UpdateMissionRequest) SetBlueprint(v *UpdateMissionRequestBlueprint) *UpdateMissionRequest {
	s.Blueprint = v
	return s
}

func (s *UpdateMissionRequest) SetConfiguration(v *UpdateMissionRequestConfiguration) *UpdateMissionRequest {
	s.Configuration = v
	return s
}

func (s *UpdateMissionRequest) SetDescription(v string) *UpdateMissionRequest {
	s.Description = &v
	return s
}

func (s *UpdateMissionRequest) SetDigitalEmployeeName(v string) *UpdateMissionRequest {
	s.DigitalEmployeeName = &v
	return s
}

func (s *UpdateMissionRequest) SetDisplayName(v string) *UpdateMissionRequest {
	s.DisplayName = &v
	return s
}

func (s *UpdateMissionRequest) SetEnabled(v bool) *UpdateMissionRequest {
	s.Enabled = &v
	return s
}

func (s *UpdateMissionRequest) SetNotification(v *UpdateMissionRequestNotification) *UpdateMissionRequest {
	s.Notification = v
	return s
}

func (s *UpdateMissionRequest) SetNotificationPolicy(v *UpdateMissionRequestNotificationPolicy) *UpdateMissionRequest {
	s.NotificationPolicy = v
	return s
}

func (s *UpdateMissionRequest) SetVariables(v map[string]interface{}) *UpdateMissionRequest {
	s.Variables = v
	return s
}

func (s *UpdateMissionRequest) Validate() error {
	if s.Blueprint != nil {
		if err := s.Blueprint.Validate(); err != nil {
			return err
		}
	}
	if s.Configuration != nil {
		if err := s.Configuration.Validate(); err != nil {
			return err
		}
	}
	if s.Notification != nil {
		if err := s.Notification.Validate(); err != nil {
			return err
		}
	}
	if s.NotificationPolicy != nil {
		if err := s.NotificationPolicy.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateMissionRequestBlueprint struct {
	Calendar []*UpdateMissionRequestBlueprintCalendar `json:"calendar,omitempty" xml:"calendar,omitempty" type:"Repeated"`
	Cron     []*UpdateMissionRequestBlueprintCron     `json:"cron,omitempty" xml:"cron,omitempty" type:"Repeated"`
	Event    []*UpdateMissionRequestBlueprintEvent    `json:"event,omitempty" xml:"event,omitempty" type:"Repeated"`
}

func (s UpdateMissionRequestBlueprint) String() string {
	return dara.Prettify(s)
}

func (s UpdateMissionRequestBlueprint) GoString() string {
	return s.String()
}

func (s *UpdateMissionRequestBlueprint) GetCalendar() []*UpdateMissionRequestBlueprintCalendar {
	return s.Calendar
}

func (s *UpdateMissionRequestBlueprint) GetCron() []*UpdateMissionRequestBlueprintCron {
	return s.Cron
}

func (s *UpdateMissionRequestBlueprint) GetEvent() []*UpdateMissionRequestBlueprintEvent {
	return s.Event
}

func (s *UpdateMissionRequestBlueprint) SetCalendar(v []*UpdateMissionRequestBlueprintCalendar) *UpdateMissionRequestBlueprint {
	s.Calendar = v
	return s
}

func (s *UpdateMissionRequestBlueprint) SetCron(v []*UpdateMissionRequestBlueprintCron) *UpdateMissionRequestBlueprint {
	s.Cron = v
	return s
}

func (s *UpdateMissionRequestBlueprint) SetEvent(v []*UpdateMissionRequestBlueprintEvent) *UpdateMissionRequestBlueprint {
	s.Event = v
	return s
}

func (s *UpdateMissionRequestBlueprint) Validate() error {
	if s.Calendar != nil {
		for _, item := range s.Calendar {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Cron != nil {
		for _, item := range s.Cron {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Event != nil {
		for _, item := range s.Event {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateMissionRequestBlueprintCalendar struct {
	ConcurrencyPolicy *string                `json:"concurrencyPolicy,omitempty" xml:"concurrencyPolicy,omitempty"`
	Delay             *int32                 `json:"delay,omitempty" xml:"delay,omitempty"`
	Description       *string                `json:"description,omitempty" xml:"description,omitempty"`
	DisplayName       *string                `json:"displayName,omitempty" xml:"displayName,omitempty"`
	Id                *string                `json:"id,omitempty" xml:"id,omitempty"`
	Priority          *int32                 `json:"priority,omitempty" xml:"priority,omitempty"`
	Prompt            *string                `json:"prompt,omitempty" xml:"prompt,omitempty"`
	Rrule             *string                `json:"rrule,omitempty" xml:"rrule,omitempty"`
	RunImmediately    *bool                  `json:"runImmediately,omitempty" xml:"runImmediately,omitempty"`
	TimeZone          *string                `json:"timeZone,omitempty" xml:"timeZone,omitempty"`
	TimeoutSeconds    *int32                 `json:"timeoutSeconds,omitempty" xml:"timeoutSeconds,omitempty"`
	Variables         map[string]interface{} `json:"variables,omitempty" xml:"variables,omitempty"`
}

func (s UpdateMissionRequestBlueprintCalendar) String() string {
	return dara.Prettify(s)
}

func (s UpdateMissionRequestBlueprintCalendar) GoString() string {
	return s.String()
}

func (s *UpdateMissionRequestBlueprintCalendar) GetConcurrencyPolicy() *string {
	return s.ConcurrencyPolicy
}

func (s *UpdateMissionRequestBlueprintCalendar) GetDelay() *int32 {
	return s.Delay
}

func (s *UpdateMissionRequestBlueprintCalendar) GetDescription() *string {
	return s.Description
}

func (s *UpdateMissionRequestBlueprintCalendar) GetDisplayName() *string {
	return s.DisplayName
}

func (s *UpdateMissionRequestBlueprintCalendar) GetId() *string {
	return s.Id
}

func (s *UpdateMissionRequestBlueprintCalendar) GetPriority() *int32 {
	return s.Priority
}

func (s *UpdateMissionRequestBlueprintCalendar) GetPrompt() *string {
	return s.Prompt
}

func (s *UpdateMissionRequestBlueprintCalendar) GetRrule() *string {
	return s.Rrule
}

func (s *UpdateMissionRequestBlueprintCalendar) GetRunImmediately() *bool {
	return s.RunImmediately
}

func (s *UpdateMissionRequestBlueprintCalendar) GetTimeZone() *string {
	return s.TimeZone
}

func (s *UpdateMissionRequestBlueprintCalendar) GetTimeoutSeconds() *int32 {
	return s.TimeoutSeconds
}

func (s *UpdateMissionRequestBlueprintCalendar) GetVariables() map[string]interface{} {
	return s.Variables
}

func (s *UpdateMissionRequestBlueprintCalendar) SetConcurrencyPolicy(v string) *UpdateMissionRequestBlueprintCalendar {
	s.ConcurrencyPolicy = &v
	return s
}

func (s *UpdateMissionRequestBlueprintCalendar) SetDelay(v int32) *UpdateMissionRequestBlueprintCalendar {
	s.Delay = &v
	return s
}

func (s *UpdateMissionRequestBlueprintCalendar) SetDescription(v string) *UpdateMissionRequestBlueprintCalendar {
	s.Description = &v
	return s
}

func (s *UpdateMissionRequestBlueprintCalendar) SetDisplayName(v string) *UpdateMissionRequestBlueprintCalendar {
	s.DisplayName = &v
	return s
}

func (s *UpdateMissionRequestBlueprintCalendar) SetId(v string) *UpdateMissionRequestBlueprintCalendar {
	s.Id = &v
	return s
}

func (s *UpdateMissionRequestBlueprintCalendar) SetPriority(v int32) *UpdateMissionRequestBlueprintCalendar {
	s.Priority = &v
	return s
}

func (s *UpdateMissionRequestBlueprintCalendar) SetPrompt(v string) *UpdateMissionRequestBlueprintCalendar {
	s.Prompt = &v
	return s
}

func (s *UpdateMissionRequestBlueprintCalendar) SetRrule(v string) *UpdateMissionRequestBlueprintCalendar {
	s.Rrule = &v
	return s
}

func (s *UpdateMissionRequestBlueprintCalendar) SetRunImmediately(v bool) *UpdateMissionRequestBlueprintCalendar {
	s.RunImmediately = &v
	return s
}

func (s *UpdateMissionRequestBlueprintCalendar) SetTimeZone(v string) *UpdateMissionRequestBlueprintCalendar {
	s.TimeZone = &v
	return s
}

func (s *UpdateMissionRequestBlueprintCalendar) SetTimeoutSeconds(v int32) *UpdateMissionRequestBlueprintCalendar {
	s.TimeoutSeconds = &v
	return s
}

func (s *UpdateMissionRequestBlueprintCalendar) SetVariables(v map[string]interface{}) *UpdateMissionRequestBlueprintCalendar {
	s.Variables = v
	return s
}

func (s *UpdateMissionRequestBlueprintCalendar) Validate() error {
	return dara.Validate(s)
}

type UpdateMissionRequestBlueprintCron struct {
	// example:
	//
	// queue
	ConcurrencyPolicy *string `json:"concurrencyPolicy,omitempty" xml:"concurrencyPolicy,omitempty"`
	// example:
	//
	// 0 	- 	- 	- *
	CronExpression *string `json:"cronExpression,omitempty" xml:"cronExpression,omitempty"`
	// example:
	//
	// 1
	Delay *int32 `json:"delay,omitempty" xml:"delay,omitempty"`
	// example:
	//
	// 每小时汇总核心服务的错误日志。
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// example:
	//
	// 每小时服务巡检
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// example:
	//
	// cron-hourly-check
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// example:
	//
	// 2
	Priority *int32 `json:"priority,omitempty" xml:"priority,omitempty"`
	// example:
	//
	// 汇总最近一小时的服务错误日志，输出异常摘要。
	Prompt         *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
	RunImmediately *bool   `json:"runImmediately,omitempty" xml:"runImmediately,omitempty"`
	// example:
	//
	// +0800
	TimeZone *string `json:"timeZone,omitempty" xml:"timeZone,omitempty"`
	// example:
	//
	// 60
	TimeoutSeconds *int32 `json:"timeoutSeconds,omitempty" xml:"timeoutSeconds,omitempty"`
	// example:
	//
	// {"region":"cn-hangzhou"}
	Variables map[string]interface{} `json:"variables,omitempty" xml:"variables,omitempty"`
}

func (s UpdateMissionRequestBlueprintCron) String() string {
	return dara.Prettify(s)
}

func (s UpdateMissionRequestBlueprintCron) GoString() string {
	return s.String()
}

func (s *UpdateMissionRequestBlueprintCron) GetConcurrencyPolicy() *string {
	return s.ConcurrencyPolicy
}

func (s *UpdateMissionRequestBlueprintCron) GetCronExpression() *string {
	return s.CronExpression
}

func (s *UpdateMissionRequestBlueprintCron) GetDelay() *int32 {
	return s.Delay
}

func (s *UpdateMissionRequestBlueprintCron) GetDescription() *string {
	return s.Description
}

func (s *UpdateMissionRequestBlueprintCron) GetDisplayName() *string {
	return s.DisplayName
}

func (s *UpdateMissionRequestBlueprintCron) GetId() *string {
	return s.Id
}

func (s *UpdateMissionRequestBlueprintCron) GetPriority() *int32 {
	return s.Priority
}

func (s *UpdateMissionRequestBlueprintCron) GetPrompt() *string {
	return s.Prompt
}

func (s *UpdateMissionRequestBlueprintCron) GetRunImmediately() *bool {
	return s.RunImmediately
}

func (s *UpdateMissionRequestBlueprintCron) GetTimeZone() *string {
	return s.TimeZone
}

func (s *UpdateMissionRequestBlueprintCron) GetTimeoutSeconds() *int32 {
	return s.TimeoutSeconds
}

func (s *UpdateMissionRequestBlueprintCron) GetVariables() map[string]interface{} {
	return s.Variables
}

func (s *UpdateMissionRequestBlueprintCron) SetConcurrencyPolicy(v string) *UpdateMissionRequestBlueprintCron {
	s.ConcurrencyPolicy = &v
	return s
}

func (s *UpdateMissionRequestBlueprintCron) SetCronExpression(v string) *UpdateMissionRequestBlueprintCron {
	s.CronExpression = &v
	return s
}

func (s *UpdateMissionRequestBlueprintCron) SetDelay(v int32) *UpdateMissionRequestBlueprintCron {
	s.Delay = &v
	return s
}

func (s *UpdateMissionRequestBlueprintCron) SetDescription(v string) *UpdateMissionRequestBlueprintCron {
	s.Description = &v
	return s
}

func (s *UpdateMissionRequestBlueprintCron) SetDisplayName(v string) *UpdateMissionRequestBlueprintCron {
	s.DisplayName = &v
	return s
}

func (s *UpdateMissionRequestBlueprintCron) SetId(v string) *UpdateMissionRequestBlueprintCron {
	s.Id = &v
	return s
}

func (s *UpdateMissionRequestBlueprintCron) SetPriority(v int32) *UpdateMissionRequestBlueprintCron {
	s.Priority = &v
	return s
}

func (s *UpdateMissionRequestBlueprintCron) SetPrompt(v string) *UpdateMissionRequestBlueprintCron {
	s.Prompt = &v
	return s
}

func (s *UpdateMissionRequestBlueprintCron) SetRunImmediately(v bool) *UpdateMissionRequestBlueprintCron {
	s.RunImmediately = &v
	return s
}

func (s *UpdateMissionRequestBlueprintCron) SetTimeZone(v string) *UpdateMissionRequestBlueprintCron {
	s.TimeZone = &v
	return s
}

func (s *UpdateMissionRequestBlueprintCron) SetTimeoutSeconds(v int32) *UpdateMissionRequestBlueprintCron {
	s.TimeoutSeconds = &v
	return s
}

func (s *UpdateMissionRequestBlueprintCron) SetVariables(v map[string]interface{}) *UpdateMissionRequestBlueprintCron {
	s.Variables = v
	return s
}

func (s *UpdateMissionRequestBlueprintCron) Validate() error {
	return dara.Validate(s)
}

type UpdateMissionRequestBlueprintEvent struct {
	// example:
	//
	// skip
	ConcurrencyPolicy *string `json:"concurrencyPolicy,omitempty" xml:"concurrencyPolicy,omitempty"`
	// example:
	//
	// 60
	DebounceSeconds *int32 `json:"debounceSeconds,omitempty" xml:"debounceSeconds,omitempty"`
	// example:
	//
	// 核心服务出现错误事件时生成分析摘要。
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// example:
	//
	// 服务错误事件分析
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// example:
	//
	// event-error-check
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// example:
	//
	// test-logstore
	Logstore *string `json:"logstore,omitempty" xml:"logstore,omitempty"`
	// example:
	//
	// 10
	MaxConcurrency *int32 `json:"maxConcurrency,omitempty" xml:"maxConcurrency,omitempty"`
	// example:
	//
	// 3
	Priority *int32 `json:"priority,omitempty" xml:"priority,omitempty"`
	// example:
	//
	// test-project
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// example:
	//
	// 分析匹配到的错误事件，汇总影响范围和建议处理步骤。
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
	// example:
	//
	// 	- | where stage = \"ResponseStarted\"
	Spl *string `json:"spl,omitempty" xml:"spl,omitempty"`
	// example:
	//
	// 600
	TimeoutSeconds *int32 `json:"timeoutSeconds,omitempty" xml:"timeoutSeconds,omitempty"`
	// example:
	//
	// {"region":"cn-hangzhou"}
	Variables map[string]interface{} `json:"variables,omitempty" xml:"variables,omitempty"`
	// example:
	//
	// test-workspace
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s UpdateMissionRequestBlueprintEvent) String() string {
	return dara.Prettify(s)
}

func (s UpdateMissionRequestBlueprintEvent) GoString() string {
	return s.String()
}

func (s *UpdateMissionRequestBlueprintEvent) GetConcurrencyPolicy() *string {
	return s.ConcurrencyPolicy
}

func (s *UpdateMissionRequestBlueprintEvent) GetDebounceSeconds() *int32 {
	return s.DebounceSeconds
}

func (s *UpdateMissionRequestBlueprintEvent) GetDescription() *string {
	return s.Description
}

func (s *UpdateMissionRequestBlueprintEvent) GetDisplayName() *string {
	return s.DisplayName
}

func (s *UpdateMissionRequestBlueprintEvent) GetId() *string {
	return s.Id
}

func (s *UpdateMissionRequestBlueprintEvent) GetLogstore() *string {
	return s.Logstore
}

func (s *UpdateMissionRequestBlueprintEvent) GetMaxConcurrency() *int32 {
	return s.MaxConcurrency
}

func (s *UpdateMissionRequestBlueprintEvent) GetPriority() *int32 {
	return s.Priority
}

func (s *UpdateMissionRequestBlueprintEvent) GetProject() *string {
	return s.Project
}

func (s *UpdateMissionRequestBlueprintEvent) GetPrompt() *string {
	return s.Prompt
}

func (s *UpdateMissionRequestBlueprintEvent) GetSpl() *string {
	return s.Spl
}

func (s *UpdateMissionRequestBlueprintEvent) GetTimeoutSeconds() *int32 {
	return s.TimeoutSeconds
}

func (s *UpdateMissionRequestBlueprintEvent) GetVariables() map[string]interface{} {
	return s.Variables
}

func (s *UpdateMissionRequestBlueprintEvent) GetWorkspace() *string {
	return s.Workspace
}

func (s *UpdateMissionRequestBlueprintEvent) SetConcurrencyPolicy(v string) *UpdateMissionRequestBlueprintEvent {
	s.ConcurrencyPolicy = &v
	return s
}

func (s *UpdateMissionRequestBlueprintEvent) SetDebounceSeconds(v int32) *UpdateMissionRequestBlueprintEvent {
	s.DebounceSeconds = &v
	return s
}

func (s *UpdateMissionRequestBlueprintEvent) SetDescription(v string) *UpdateMissionRequestBlueprintEvent {
	s.Description = &v
	return s
}

func (s *UpdateMissionRequestBlueprintEvent) SetDisplayName(v string) *UpdateMissionRequestBlueprintEvent {
	s.DisplayName = &v
	return s
}

func (s *UpdateMissionRequestBlueprintEvent) SetId(v string) *UpdateMissionRequestBlueprintEvent {
	s.Id = &v
	return s
}

func (s *UpdateMissionRequestBlueprintEvent) SetLogstore(v string) *UpdateMissionRequestBlueprintEvent {
	s.Logstore = &v
	return s
}

func (s *UpdateMissionRequestBlueprintEvent) SetMaxConcurrency(v int32) *UpdateMissionRequestBlueprintEvent {
	s.MaxConcurrency = &v
	return s
}

func (s *UpdateMissionRequestBlueprintEvent) SetPriority(v int32) *UpdateMissionRequestBlueprintEvent {
	s.Priority = &v
	return s
}

func (s *UpdateMissionRequestBlueprintEvent) SetProject(v string) *UpdateMissionRequestBlueprintEvent {
	s.Project = &v
	return s
}

func (s *UpdateMissionRequestBlueprintEvent) SetPrompt(v string) *UpdateMissionRequestBlueprintEvent {
	s.Prompt = &v
	return s
}

func (s *UpdateMissionRequestBlueprintEvent) SetSpl(v string) *UpdateMissionRequestBlueprintEvent {
	s.Spl = &v
	return s
}

func (s *UpdateMissionRequestBlueprintEvent) SetTimeoutSeconds(v int32) *UpdateMissionRequestBlueprintEvent {
	s.TimeoutSeconds = &v
	return s
}

func (s *UpdateMissionRequestBlueprintEvent) SetVariables(v map[string]interface{}) *UpdateMissionRequestBlueprintEvent {
	s.Variables = v
	return s
}

func (s *UpdateMissionRequestBlueprintEvent) SetWorkspace(v string) *UpdateMissionRequestBlueprintEvent {
	s.Workspace = &v
	return s
}

func (s *UpdateMissionRequestBlueprintEvent) Validate() error {
	return dara.Validate(s)
}

type UpdateMissionRequestConfiguration struct {
	// example:
	//
	// 99
	Credits *int32 `json:"credits,omitempty" xml:"credits,omitempty"`
	// example:
	//
	// {"reportLanguage":"zh-CN"}
	CustomConfig     map[string]interface{} `json:"customConfig,omitempty" xml:"customConfig,omitempty"`
	EnableShareToken *bool                  `json:"enableShareToken,omitempty" xml:"enableShareToken,omitempty"`
	// example:
	//
	// {"temperature":0.3}
	ModelConfig *string `json:"modelConfig,omitempty" xml:"modelConfig,omitempty"`
	// example:
	//
	// # 每小时服务巡检
	//
	// 1. 每小时检查当前工作空间内核心服务的错误率、请求量和响应耗时。将结果与上一小时对比，并记录明显变化的服务名称和发生时间。
	//
	// 2. 查看异常时段的错误日志，按服务汇总错误类型和数量。对照同一时段的告警，说明哪些告警与日志中的异常对应，并标出需要进一步核对的现象。
	//
	// 3. 输出本次巡检报告，写明观测时间范围、主要发现和待跟进事项。将报告发送给任务绑定的通知对象。若核心指标保持稳定，报告中记录巡检范围和检查时间。
	//
	// 4. 在报告中注明数据来源和观测时间窗口，附上便于复查的日志检索条件。按影响范围排序，优先列出需要当班人员确认的异常。
	Plan *string `json:"plan,omitempty" xml:"plan,omitempty"`
}

func (s UpdateMissionRequestConfiguration) String() string {
	return dara.Prettify(s)
}

func (s UpdateMissionRequestConfiguration) GoString() string {
	return s.String()
}

func (s *UpdateMissionRequestConfiguration) GetCredits() *int32 {
	return s.Credits
}

func (s *UpdateMissionRequestConfiguration) GetCustomConfig() map[string]interface{} {
	return s.CustomConfig
}

func (s *UpdateMissionRequestConfiguration) GetEnableShareToken() *bool {
	return s.EnableShareToken
}

func (s *UpdateMissionRequestConfiguration) GetModelConfig() *string {
	return s.ModelConfig
}

func (s *UpdateMissionRequestConfiguration) GetPlan() *string {
	return s.Plan
}

func (s *UpdateMissionRequestConfiguration) SetCredits(v int32) *UpdateMissionRequestConfiguration {
	s.Credits = &v
	return s
}

func (s *UpdateMissionRequestConfiguration) SetCustomConfig(v map[string]interface{}) *UpdateMissionRequestConfiguration {
	s.CustomConfig = v
	return s
}

func (s *UpdateMissionRequestConfiguration) SetEnableShareToken(v bool) *UpdateMissionRequestConfiguration {
	s.EnableShareToken = &v
	return s
}

func (s *UpdateMissionRequestConfiguration) SetModelConfig(v string) *UpdateMissionRequestConfiguration {
	s.ModelConfig = &v
	return s
}

func (s *UpdateMissionRequestConfiguration) SetPlan(v string) *UpdateMissionRequestConfiguration {
	s.Plan = &v
	return s
}

func (s *UpdateMissionRequestConfiguration) Validate() error {
	return dara.Validate(s)
}

type UpdateMissionRequestNotification struct {
	Call []*string `json:"call,omitempty" xml:"call,omitempty" type:"Repeated"`
	// 按小写 provider 分组的 IM 接收目标；键为 provider（如 dingtalk、slack、wecom、msteams），不是 Connector 名称。配置目标本身不触发任务结束自动群发。
	Connector    map[string][]*MissionConnectorTarget `json:"connector,omitempty" xml:"connector,omitempty"`
	ContactGroup []*string                            `json:"contactGroup,omitempty" xml:"contactGroup,omitempty" type:"Repeated"`
	Dingtalk     []*string                            `json:"dingtalk,omitempty" xml:"dingtalk,omitempty" type:"Repeated"`
	Email        []*string                            `json:"email,omitempty" xml:"email,omitempty" type:"Repeated"`
	Feishu       []*string                            `json:"feishu,omitempty" xml:"feishu,omitempty" type:"Repeated"`
	Slack        []*string                            `json:"slack,omitempty" xml:"slack,omitempty" type:"Repeated"`
	Sms          []*string                            `json:"sms,omitempty" xml:"sms,omitempty" type:"Repeated"`
	Webhook      []*string                            `json:"webhook,omitempty" xml:"webhook,omitempty" type:"Repeated"`
	Wechat       []*string                            `json:"wechat,omitempty" xml:"wechat,omitempty" type:"Repeated"`
}

func (s UpdateMissionRequestNotification) String() string {
	return dara.Prettify(s)
}

func (s UpdateMissionRequestNotification) GoString() string {
	return s.String()
}

func (s *UpdateMissionRequestNotification) GetCall() []*string {
	return s.Call
}

func (s *UpdateMissionRequestNotification) GetConnector() map[string][]*MissionConnectorTarget {
	return s.Connector
}

func (s *UpdateMissionRequestNotification) GetContactGroup() []*string {
	return s.ContactGroup
}

func (s *UpdateMissionRequestNotification) GetDingtalk() []*string {
	return s.Dingtalk
}

func (s *UpdateMissionRequestNotification) GetEmail() []*string {
	return s.Email
}

func (s *UpdateMissionRequestNotification) GetFeishu() []*string {
	return s.Feishu
}

func (s *UpdateMissionRequestNotification) GetSlack() []*string {
	return s.Slack
}

func (s *UpdateMissionRequestNotification) GetSms() []*string {
	return s.Sms
}

func (s *UpdateMissionRequestNotification) GetWebhook() []*string {
	return s.Webhook
}

func (s *UpdateMissionRequestNotification) GetWechat() []*string {
	return s.Wechat
}

func (s *UpdateMissionRequestNotification) SetCall(v []*string) *UpdateMissionRequestNotification {
	s.Call = v
	return s
}

func (s *UpdateMissionRequestNotification) SetConnector(v map[string][]*MissionConnectorTarget) *UpdateMissionRequestNotification {
	s.Connector = v
	return s
}

func (s *UpdateMissionRequestNotification) SetContactGroup(v []*string) *UpdateMissionRequestNotification {
	s.ContactGroup = v
	return s
}

func (s *UpdateMissionRequestNotification) SetDingtalk(v []*string) *UpdateMissionRequestNotification {
	s.Dingtalk = v
	return s
}

func (s *UpdateMissionRequestNotification) SetEmail(v []*string) *UpdateMissionRequestNotification {
	s.Email = v
	return s
}

func (s *UpdateMissionRequestNotification) SetFeishu(v []*string) *UpdateMissionRequestNotification {
	s.Feishu = v
	return s
}

func (s *UpdateMissionRequestNotification) SetSlack(v []*string) *UpdateMissionRequestNotification {
	s.Slack = v
	return s
}

func (s *UpdateMissionRequestNotification) SetSms(v []*string) *UpdateMissionRequestNotification {
	s.Sms = v
	return s
}

func (s *UpdateMissionRequestNotification) SetWebhook(v []*string) *UpdateMissionRequestNotification {
	s.Webhook = v
	return s
}

func (s *UpdateMissionRequestNotification) SetWechat(v []*string) *UpdateMissionRequestNotification {
	s.Wechat = v
	return s
}

func (s *UpdateMissionRequestNotification) Validate() error {
	return dara.Validate(s)
}

type UpdateMissionRequestNotificationPolicy struct {
	// 按小写 provider 分组的 HIL 卡片接收目标；键为 provider（如 dingtalk、slack、wecom、msteams），不是 Connector 名称。未配置时不转发 HIL 卡片。
	HilChannels map[string][]*MissionConnectorTarget `json:"hilChannels,omitempty" xml:"hilChannels,omitempty"`
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// example:
	//
	// test_workspace
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s UpdateMissionRequestNotificationPolicy) String() string {
	return dara.Prettify(s)
}

func (s UpdateMissionRequestNotificationPolicy) GoString() string {
	return s.String()
}

func (s *UpdateMissionRequestNotificationPolicy) GetHilChannels() map[string][]*MissionConnectorTarget {
	return s.HilChannels
}

func (s *UpdateMissionRequestNotificationPolicy) GetRegion() *string {
	return s.Region
}

func (s *UpdateMissionRequestNotificationPolicy) GetWorkspace() *string {
	return s.Workspace
}

func (s *UpdateMissionRequestNotificationPolicy) SetHilChannels(v map[string][]*MissionConnectorTarget) *UpdateMissionRequestNotificationPolicy {
	s.HilChannels = v
	return s
}

func (s *UpdateMissionRequestNotificationPolicy) SetRegion(v string) *UpdateMissionRequestNotificationPolicy {
	s.Region = &v
	return s
}

func (s *UpdateMissionRequestNotificationPolicy) SetWorkspace(v string) *UpdateMissionRequestNotificationPolicy {
	s.Workspace = &v
	return s
}

func (s *UpdateMissionRequestNotificationPolicy) Validate() error {
	return dara.Validate(s)
}
