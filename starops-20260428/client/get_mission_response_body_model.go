// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMissionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetBlueprint(v *GetMissionResponseBodyBlueprint) *GetMissionResponseBody
	GetBlueprint() *GetMissionResponseBodyBlueprint
	SetConfiguration(v *GetMissionResponseBodyConfiguration) *GetMissionResponseBody
	GetConfiguration() *GetMissionResponseBodyConfiguration
	SetCreateTime(v string) *GetMissionResponseBody
	GetCreateTime() *string
	SetDescription(v string) *GetMissionResponseBody
	GetDescription() *string
	SetDigitalEmployeeName(v string) *GetMissionResponseBody
	GetDigitalEmployeeName() *string
	SetDisplayName(v string) *GetMissionResponseBody
	GetDisplayName() *string
	SetEnabled(v bool) *GetMissionResponseBody
	GetEnabled() *bool
	SetName(v string) *GetMissionResponseBody
	GetName() *string
	SetNotification(v *GetMissionResponseBodyNotification) *GetMissionResponseBody
	GetNotification() *GetMissionResponseBodyNotification
	SetNotificationPolicy(v *GetMissionResponseBodyNotificationPolicy) *GetMissionResponseBody
	GetNotificationPolicy() *GetMissionResponseBodyNotificationPolicy
	SetRequestId(v string) *GetMissionResponseBody
	GetRequestId() *string
	SetUpdateTime(v string) *GetMissionResponseBody
	GetUpdateTime() *string
	SetVariables(v map[string]interface{}) *GetMissionResponseBody
	GetVariables() map[string]interface{}
}

type GetMissionResponseBody struct {
	// The blueprint scheduling configuration of the mission. Currently, cron (scheduled) and event (event-triggered) types are supported. The calendar type is not supported. The total number of blueprints under a single mission cannot exceed 10.
	Blueprint *GetMissionResponseBodyBlueprint `json:"blueprint,omitempty" xml:"blueprint,omitempty" type:"Struct"`
	// The runtime configuration of the mission.
	Configuration *GetMissionResponseBodyConfiguration `json:"configuration,omitempty" xml:"configuration,omitempty" type:"Struct"`
	// The creation time of the mission in ISO 8601 UTC format (YYYY-MM-DDTHH:mm:ssZ).
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mmZ
	//
	// example:
	//
	// 2026-06-01T08:00:00Z
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The description of the mission.
	//
	// example:
	//
	// Automatically checks the health status of core services daily and summarizes alerts
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The name of the associated digital employee.
	//
	// example:
	//
	// ops-bot
	DigitalEmployeeName *string `json:"digitalEmployeeName,omitempty" xml:"digitalEmployeeName,omitempty"`
	// The display name of the mission.
	//
	// example:
	//
	// Daily inspection task
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// Indicates whether the mission is enabled.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The name of the mission. The name can contain lowercase letters, digits, hyphens (-), and underscores (_). It must start with a lowercase letter or a digit and cannot exceed 64 characters in length.
	//
	// example:
	//
	// daily-ops-mission
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The task notification configuration of the mission, including the list of CloudMonitor notification recipient IDs (the total number of recipients excluding connectors cannot exceed 10) and the IM connector receiving targets.
	Notification *GetMissionResponseBodyNotification `json:"notification,omitempty" xml:"notification,omitempty" type:"Struct"`
	// The notification policy configuration for the mission, including the event routing region, workspace, and human-in-the-loop (HIL) notification channels.
	NotificationPolicy *GetMissionResponseBodyNotificationPolicy `json:"notificationPolicy,omitempty" xml:"notificationPolicy,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 0E5B3C2A-1D4F-4A6B-8C9D-7E1F2A3B4C5D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The last update time of the mission in ISO 8601 UTC format (YYYY-MM-DDTHH:mm:ssZ).
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mmZ
	//
	// example:
	//
	// 2026-06-01T08:00:00Z
	UpdateTime *string `json:"updateTime,omitempty" xml:"updateTime,omitempty"`
	// The custom variable key-value pairs at the mission level. This is a JSON object where the values are strings.
	//
	// example:
	//
	// {"workspace":"default-workspace","region":"cn-hangzhou"}
	Variables map[string]interface{} `json:"variables,omitempty" xml:"variables,omitempty"`
}

func (s GetMissionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetMissionResponseBody) GoString() string {
	return s.String()
}

func (s *GetMissionResponseBody) GetBlueprint() *GetMissionResponseBodyBlueprint {
	return s.Blueprint
}

func (s *GetMissionResponseBody) GetConfiguration() *GetMissionResponseBodyConfiguration {
	return s.Configuration
}

func (s *GetMissionResponseBody) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetMissionResponseBody) GetDescription() *string {
	return s.Description
}

func (s *GetMissionResponseBody) GetDigitalEmployeeName() *string {
	return s.DigitalEmployeeName
}

func (s *GetMissionResponseBody) GetDisplayName() *string {
	return s.DisplayName
}

func (s *GetMissionResponseBody) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetMissionResponseBody) GetName() *string {
	return s.Name
}

func (s *GetMissionResponseBody) GetNotification() *GetMissionResponseBodyNotification {
	return s.Notification
}

func (s *GetMissionResponseBody) GetNotificationPolicy() *GetMissionResponseBodyNotificationPolicy {
	return s.NotificationPolicy
}

func (s *GetMissionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetMissionResponseBody) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *GetMissionResponseBody) GetVariables() map[string]interface{} {
	return s.Variables
}

func (s *GetMissionResponseBody) SetBlueprint(v *GetMissionResponseBodyBlueprint) *GetMissionResponseBody {
	s.Blueprint = v
	return s
}

func (s *GetMissionResponseBody) SetConfiguration(v *GetMissionResponseBodyConfiguration) *GetMissionResponseBody {
	s.Configuration = v
	return s
}

func (s *GetMissionResponseBody) SetCreateTime(v string) *GetMissionResponseBody {
	s.CreateTime = &v
	return s
}

func (s *GetMissionResponseBody) SetDescription(v string) *GetMissionResponseBody {
	s.Description = &v
	return s
}

func (s *GetMissionResponseBody) SetDigitalEmployeeName(v string) *GetMissionResponseBody {
	s.DigitalEmployeeName = &v
	return s
}

func (s *GetMissionResponseBody) SetDisplayName(v string) *GetMissionResponseBody {
	s.DisplayName = &v
	return s
}

func (s *GetMissionResponseBody) SetEnabled(v bool) *GetMissionResponseBody {
	s.Enabled = &v
	return s
}

func (s *GetMissionResponseBody) SetName(v string) *GetMissionResponseBody {
	s.Name = &v
	return s
}

func (s *GetMissionResponseBody) SetNotification(v *GetMissionResponseBodyNotification) *GetMissionResponseBody {
	s.Notification = v
	return s
}

func (s *GetMissionResponseBody) SetNotificationPolicy(v *GetMissionResponseBodyNotificationPolicy) *GetMissionResponseBody {
	s.NotificationPolicy = v
	return s
}

func (s *GetMissionResponseBody) SetRequestId(v string) *GetMissionResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetMissionResponseBody) SetUpdateTime(v string) *GetMissionResponseBody {
	s.UpdateTime = &v
	return s
}

func (s *GetMissionResponseBody) SetVariables(v map[string]interface{}) *GetMissionResponseBody {
	s.Variables = v
	return s
}

func (s *GetMissionResponseBody) Validate() error {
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

type GetMissionResponseBodyBlueprint struct {
	// Reserved field. Not currently supported. The list of calendar-based scheduled blueprints. Do not use this field.
	Calendar []*GetMissionResponseBodyBlueprintCalendar `json:"calendar,omitempty" xml:"calendar,omitempty" type:"Repeated"`
	// The list of cron timed scheduling blueprints.
	Cron []*GetMissionResponseBodyBlueprintCron `json:"cron,omitempty" xml:"cron,omitempty" type:"Repeated"`
	// The list of event-triggered blueprints based on log or workspace events.
	Event []*GetMissionResponseBodyBlueprintEvent `json:"event,omitempty" xml:"event,omitempty" type:"Repeated"`
}

func (s GetMissionResponseBodyBlueprint) String() string {
	return dara.Prettify(s)
}

func (s GetMissionResponseBodyBlueprint) GoString() string {
	return s.String()
}

func (s *GetMissionResponseBodyBlueprint) GetCalendar() []*GetMissionResponseBodyBlueprintCalendar {
	return s.Calendar
}

func (s *GetMissionResponseBodyBlueprint) GetCron() []*GetMissionResponseBodyBlueprintCron {
	return s.Cron
}

func (s *GetMissionResponseBodyBlueprint) GetEvent() []*GetMissionResponseBodyBlueprintEvent {
	return s.Event
}

func (s *GetMissionResponseBodyBlueprint) SetCalendar(v []*GetMissionResponseBodyBlueprintCalendar) *GetMissionResponseBodyBlueprint {
	s.Calendar = v
	return s
}

func (s *GetMissionResponseBodyBlueprint) SetCron(v []*GetMissionResponseBodyBlueprintCron) *GetMissionResponseBodyBlueprint {
	s.Cron = v
	return s
}

func (s *GetMissionResponseBodyBlueprint) SetEvent(v []*GetMissionResponseBodyBlueprintEvent) *GetMissionResponseBodyBlueprint {
	s.Event = v
	return s
}

func (s *GetMissionResponseBodyBlueprint) Validate() error {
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

type GetMissionResponseBodyBlueprintCalendar struct {
	// (Reserved field. Not currently supported.) The concurrent execution policy. Valid values:
	//
	// - skip: Skips the current trigger if the previous task is not completed.
	//
	// - queue: Queues the task for execution.
	//
	// Default value: skip.
	//
	// example:
	//
	// skip
	ConcurrencyPolicy *string `json:"concurrencyPolicy,omitempty" xml:"concurrencyPolicy,omitempty"`
	// (Reserved field. Not currently supported.) The trigger delay time in seconds. Valid values: 0 to 86400. Default value: 0.
	//
	// example:
	//
	// 0
	Delay *int32 `json:"delay,omitempty" xml:"delay,omitempty"`
	// (Reserved field. Not currently supported.) The description of the blueprint. The length cannot exceed 512 characters.
	//
	// example:
	//
	// Periodically checks the health status of core services daily and outputs an inspection report
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// (Reserved field. Not currently supported.) The display name of the blueprint. The length cannot exceed 255 characters.
	//
	// example:
	//
	// Daily health inspection
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// (Reserved field. Not currently supported.) Specifies whether the blueprint is enabled.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// (Reserved field. Not currently supported.) The unique identifier of the blueprint. It must be unique within the current mission and be 1 to 64 characters in length.
	//
	// example:
	//
	// calendar-daily-check
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// (Reserved field. Not currently supported.) The task scheduling priority. Valid values: 1 to 10. A larger value indicates a higher priority. Default value: 1.
	//
	// example:
	//
	// 1
	Priority *int32 `json:"priority,omitempty" xml:"priority,omitempty"`
	// (Reserved field. Not currently supported.) The execution instruction (prompt) passed to the digital employee when the task is triggered. The length cannot exceed 65,536 characters.
	//
	// example:
	//
	// Check the error logs and latency metrics of core services over the past 24 hours, and output an inspection summary
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
	// (Reserved field. Not currently supported.) The iCalendar RRULE recurrence rule expression that complies with RFC 5545. The length cannot exceed 1,024 characters.
	//
	// example:
	//
	// FREQ=WEEKLY;BYDAY=MO,WE,FR;BYHOUR=9;BYMINUTE=0
	Rrule *string `json:"rrule,omitempty" xml:"rrule,omitempty"`
	// (Reserved field. Not currently supported.) Specifies whether to trigger execution immediately after creation or enabling. Do not use this field.
	RunImmediately *bool `json:"runImmediately,omitempty" xml:"runImmediately,omitempty"`
	// (Reserved field. Not currently supported.) The scheduling time zone in the ±HHMM format. Default value: +0800.
	//
	// example:
	//
	// +0800
	TimeZone *string `json:"timeZone,omitempty" xml:"timeZone,omitempty"`
	// (Reserved field. Not currently supported.) The timeout period for a single task execution in seconds. Valid values: 60 to 7200. Default value: 3600.
	//
	// example:
	//
	// 3600
	TimeoutSeconds *int32 `json:"timeoutSeconds,omitempty" xml:"timeoutSeconds,omitempty"`
	// (Reserved field. Not currently supported.) The custom variable key-value pairs passed to the blueprint task. The value is a JSON object where values are strings.
	//
	// example:
	//
	// {"workspace":"default-workspace","env":"prod"}
	Variables map[string]interface{} `json:"variables,omitempty" xml:"variables,omitempty"`
}

func (s GetMissionResponseBodyBlueprintCalendar) String() string {
	return dara.Prettify(s)
}

func (s GetMissionResponseBodyBlueprintCalendar) GoString() string {
	return s.String()
}

func (s *GetMissionResponseBodyBlueprintCalendar) GetConcurrencyPolicy() *string {
	return s.ConcurrencyPolicy
}

func (s *GetMissionResponseBodyBlueprintCalendar) GetDelay() *int32 {
	return s.Delay
}

func (s *GetMissionResponseBodyBlueprintCalendar) GetDescription() *string {
	return s.Description
}

func (s *GetMissionResponseBodyBlueprintCalendar) GetDisplayName() *string {
	return s.DisplayName
}

func (s *GetMissionResponseBodyBlueprintCalendar) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetMissionResponseBodyBlueprintCalendar) GetId() *string {
	return s.Id
}

func (s *GetMissionResponseBodyBlueprintCalendar) GetPriority() *int32 {
	return s.Priority
}

func (s *GetMissionResponseBodyBlueprintCalendar) GetPrompt() *string {
	return s.Prompt
}

func (s *GetMissionResponseBodyBlueprintCalendar) GetRrule() *string {
	return s.Rrule
}

func (s *GetMissionResponseBodyBlueprintCalendar) GetRunImmediately() *bool {
	return s.RunImmediately
}

func (s *GetMissionResponseBodyBlueprintCalendar) GetTimeZone() *string {
	return s.TimeZone
}

func (s *GetMissionResponseBodyBlueprintCalendar) GetTimeoutSeconds() *int32 {
	return s.TimeoutSeconds
}

func (s *GetMissionResponseBodyBlueprintCalendar) GetVariables() map[string]interface{} {
	return s.Variables
}

func (s *GetMissionResponseBodyBlueprintCalendar) SetConcurrencyPolicy(v string) *GetMissionResponseBodyBlueprintCalendar {
	s.ConcurrencyPolicy = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintCalendar) SetDelay(v int32) *GetMissionResponseBodyBlueprintCalendar {
	s.Delay = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintCalendar) SetDescription(v string) *GetMissionResponseBodyBlueprintCalendar {
	s.Description = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintCalendar) SetDisplayName(v string) *GetMissionResponseBodyBlueprintCalendar {
	s.DisplayName = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintCalendar) SetEnabled(v bool) *GetMissionResponseBodyBlueprintCalendar {
	s.Enabled = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintCalendar) SetId(v string) *GetMissionResponseBodyBlueprintCalendar {
	s.Id = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintCalendar) SetPriority(v int32) *GetMissionResponseBodyBlueprintCalendar {
	s.Priority = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintCalendar) SetPrompt(v string) *GetMissionResponseBodyBlueprintCalendar {
	s.Prompt = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintCalendar) SetRrule(v string) *GetMissionResponseBodyBlueprintCalendar {
	s.Rrule = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintCalendar) SetRunImmediately(v bool) *GetMissionResponseBodyBlueprintCalendar {
	s.RunImmediately = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintCalendar) SetTimeZone(v string) *GetMissionResponseBodyBlueprintCalendar {
	s.TimeZone = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintCalendar) SetTimeoutSeconds(v int32) *GetMissionResponseBodyBlueprintCalendar {
	s.TimeoutSeconds = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintCalendar) SetVariables(v map[string]interface{}) *GetMissionResponseBodyBlueprintCalendar {
	s.Variables = v
	return s
}

func (s *GetMissionResponseBodyBlueprintCalendar) Validate() error {
	return dara.Validate(s)
}

type GetMissionResponseBodyBlueprintCron struct {
	// The concurrent execution policy. Valid values:
	//
	// - skip: Skips the current trigger if the previous task is not completed.
	//
	// - queue: Queues the task for execution.
	//
	// Default value: skip.
	//
	// example:
	//
	// skip
	ConcurrencyPolicy *string `json:"concurrencyPolicy,omitempty" xml:"concurrencyPolicy,omitempty"`
	// The standard cron expression. The minimum trigger interval is 5 minutes, and the length cannot exceed 256 characters.
	//
	// example:
	//
	// 0 9 	- 	- *
	CronExpression *string `json:"cronExpression,omitempty" xml:"cronExpression,omitempty"`
	// The trigger delay time in seconds. Valid values: 0 to 86400. Default value: 0.
	//
	// example:
	//
	// 0
	Delay *int32 `json:"delay,omitempty" xml:"delay,omitempty"`
	// The description of the blueprint. The length cannot exceed 512 characters.
	//
	// example:
	//
	// Periodically checks the health status of core services daily and outputs an inspection report
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The display name of the blueprint. The length cannot exceed 255 characters.
	//
	// example:
	//
	// Daily health inspection
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// Specifies whether the blueprint is enabled.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The unique identifier of the blueprint. It must be unique within the current mission and be 1 to 64 characters in length.
	//
	// example:
	//
	// cron-daily-check
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The task scheduling priority. Valid values: 1 to 10. A larger value indicates a higher priority. Default value: 1.
	//
	// example:
	//
	// 1
	Priority *int32 `json:"priority,omitempty" xml:"priority,omitempty"`
	// The execution instruction (prompt) passed to the digital employee when the task is triggered. The length cannot exceed 65,536 characters.
	//
	// example:
	//
	// Check the error logs and latency metrics of core services over the past 24 hours, and output an inspection summary
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
	// Reserved field. Not currently supported. Specifies whether to trigger execution immediately after creation or enabling. Do not use this field.
	RunImmediately *bool `json:"runImmediately,omitempty" xml:"runImmediately,omitempty"`
	// The scheduling time zone in the ±HHMM format. Default value: +0800.
	//
	// example:
	//
	// +0800
	TimeZone *string `json:"timeZone,omitempty" xml:"timeZone,omitempty"`
	// The timeout period for a single task execution in seconds. Valid values: 60 to 7200. Default value: 3600.
	//
	// example:
	//
	// 3600
	TimeoutSeconds *int32 `json:"timeoutSeconds,omitempty" xml:"timeoutSeconds,omitempty"`
	// The custom variable key-value pairs passed to the blueprint task. The value is a JSON object where values are strings.
	//
	// example:
	//
	// {"workspace":"default-workspace","env":"prod"}
	Variables map[string]interface{} `json:"variables,omitempty" xml:"variables,omitempty"`
}

func (s GetMissionResponseBodyBlueprintCron) String() string {
	return dara.Prettify(s)
}

func (s GetMissionResponseBodyBlueprintCron) GoString() string {
	return s.String()
}

func (s *GetMissionResponseBodyBlueprintCron) GetConcurrencyPolicy() *string {
	return s.ConcurrencyPolicy
}

func (s *GetMissionResponseBodyBlueprintCron) GetCronExpression() *string {
	return s.CronExpression
}

func (s *GetMissionResponseBodyBlueprintCron) GetDelay() *int32 {
	return s.Delay
}

func (s *GetMissionResponseBodyBlueprintCron) GetDescription() *string {
	return s.Description
}

func (s *GetMissionResponseBodyBlueprintCron) GetDisplayName() *string {
	return s.DisplayName
}

func (s *GetMissionResponseBodyBlueprintCron) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetMissionResponseBodyBlueprintCron) GetId() *string {
	return s.Id
}

func (s *GetMissionResponseBodyBlueprintCron) GetPriority() *int32 {
	return s.Priority
}

func (s *GetMissionResponseBodyBlueprintCron) GetPrompt() *string {
	return s.Prompt
}

func (s *GetMissionResponseBodyBlueprintCron) GetRunImmediately() *bool {
	return s.RunImmediately
}

func (s *GetMissionResponseBodyBlueprintCron) GetTimeZone() *string {
	return s.TimeZone
}

func (s *GetMissionResponseBodyBlueprintCron) GetTimeoutSeconds() *int32 {
	return s.TimeoutSeconds
}

func (s *GetMissionResponseBodyBlueprintCron) GetVariables() map[string]interface{} {
	return s.Variables
}

func (s *GetMissionResponseBodyBlueprintCron) SetConcurrencyPolicy(v string) *GetMissionResponseBodyBlueprintCron {
	s.ConcurrencyPolicy = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintCron) SetCronExpression(v string) *GetMissionResponseBodyBlueprintCron {
	s.CronExpression = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintCron) SetDelay(v int32) *GetMissionResponseBodyBlueprintCron {
	s.Delay = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintCron) SetDescription(v string) *GetMissionResponseBodyBlueprintCron {
	s.Description = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintCron) SetDisplayName(v string) *GetMissionResponseBodyBlueprintCron {
	s.DisplayName = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintCron) SetEnabled(v bool) *GetMissionResponseBodyBlueprintCron {
	s.Enabled = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintCron) SetId(v string) *GetMissionResponseBodyBlueprintCron {
	s.Id = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintCron) SetPriority(v int32) *GetMissionResponseBodyBlueprintCron {
	s.Priority = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintCron) SetPrompt(v string) *GetMissionResponseBodyBlueprintCron {
	s.Prompt = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintCron) SetRunImmediately(v bool) *GetMissionResponseBodyBlueprintCron {
	s.RunImmediately = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintCron) SetTimeZone(v string) *GetMissionResponseBodyBlueprintCron {
	s.TimeZone = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintCron) SetTimeoutSeconds(v int32) *GetMissionResponseBodyBlueprintCron {
	s.TimeoutSeconds = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintCron) SetVariables(v map[string]interface{}) *GetMissionResponseBodyBlueprintCron {
	s.Variables = v
	return s
}

func (s *GetMissionResponseBodyBlueprintCron) Validate() error {
	return dara.Validate(s)
}

type GetMissionResponseBodyBlueprintEvent struct {
	// The concurrent execution control policy for event triggers. Settings:
	//
	// - skip: skips the current trigger if the number of nodes in concurrent execution reaches maxConcurrency.
	//
	// - queue: does not queue the node currently and will execute as a direct trigger.
	//
	// Default value: skip.
	//
	// example:
	//
	// skip
	ConcurrencyPolicy *string `json:"concurrencyPolicy,omitempty" xml:"concurrencyPolicy,omitempty"`
	// The event aggregation debounce time window in seconds. Valid values: 60 to 3600. Default value: 300.
	//
	// example:
	//
	// 300
	DebounceSeconds *int32 `json:"debounceSeconds,omitempty" xml:"debounceSeconds,omitempty"`
	// The description of the blueprint. The length cannot exceed 512 characters.
	//
	// example:
	//
	// Periodically checks the health status of core services daily and outputs an inspection report
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The display name of the blueprint. The length cannot exceed 255 characters.
	//
	// example:
	//
	// Daily health inspection
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// Specifies whether the blueprint is enabled.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The unique identifier of the blueprint. It must be unique within the current mission and be 1 to 64 characters in length.
	//
	// example:
	//
	// event-daily-check
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The name of the Simple Log Service (SLS) Logstore to which the event source belongs. This parameter must be specified together with project.
	//
	// example:
	//
	// service-error-logstore
	Logstore *string `json:"logstore,omitempty" xml:"logstore,omitempty"`
	// The maximum number of concurrent event-triggered tasks. Valid values: 1 to 100. Default value: 1.
	//
	// example:
	//
	// 1
	MaxConcurrency *int32 `json:"maxConcurrency,omitempty" xml:"maxConcurrency,omitempty"`
	// The task scheduling priority. Valid values: 1 to 10. A larger value indicates a higher priority. Default value: 1.
	//
	// example:
	//
	// 1
	Priority *int32 `json:"priority,omitempty" xml:"priority,omitempty"`
	// The name of the Simple Log Service (SLS) project to which the event source belongs. This parameter must be specified together with logstore.
	//
	// example:
	//
	// ops-log-project
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// The execution instruction (prompt) passed to the digital employee when the task is triggered. The length cannot exceed 65,536 characters.
	//
	// example:
	//
	// Check the error logs and latency metrics of core services over the past 24 hours, and output an inspection summary
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
	// The SPL statement for event filtering. It must start with an asterisk (*) and use pipe filtering (for example, 	- | where level = \"ERROR\"). If this parameter is left empty, all events are forwarded.
	//
	// example:
	//
	// 	- | where level = \"ERROR\"
	Spl *string `json:"spl,omitempty" xml:"spl,omitempty"`
	// The task timeout period in seconds. Valid values: 60 to 7200. Default value: 3600. Automatic event triggers do not currently enforce timeout cancellation based on this value. It is only used to check the time window for incomplete tasks when manually triggered through RunMissionTask.
	//
	// example:
	//
	// 3600
	TimeoutSeconds *int32 `json:"timeoutSeconds,omitempty" xml:"timeoutSeconds,omitempty"`
	// The custom variable key-value pairs passed to the blueprint task. The value is a JSON object where values are strings.
	//
	// example:
	//
	// {"workspace":"default-workspace","env":"prod"}
	Variables map[string]interface{} `json:"variables,omitempty" xml:"variables,omitempty"`
	// The name of the observable workspace to which the listened events belong. You can specify this parameter alone or in combination with project or logstore.
	//
	// example:
	//
	// default-workspace
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s GetMissionResponseBodyBlueprintEvent) String() string {
	return dara.Prettify(s)
}

func (s GetMissionResponseBodyBlueprintEvent) GoString() string {
	return s.String()
}

func (s *GetMissionResponseBodyBlueprintEvent) GetConcurrencyPolicy() *string {
	return s.ConcurrencyPolicy
}

func (s *GetMissionResponseBodyBlueprintEvent) GetDebounceSeconds() *int32 {
	return s.DebounceSeconds
}

func (s *GetMissionResponseBodyBlueprintEvent) GetDescription() *string {
	return s.Description
}

func (s *GetMissionResponseBodyBlueprintEvent) GetDisplayName() *string {
	return s.DisplayName
}

func (s *GetMissionResponseBodyBlueprintEvent) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetMissionResponseBodyBlueprintEvent) GetId() *string {
	return s.Id
}

func (s *GetMissionResponseBodyBlueprintEvent) GetLogstore() *string {
	return s.Logstore
}

func (s *GetMissionResponseBodyBlueprintEvent) GetMaxConcurrency() *int32 {
	return s.MaxConcurrency
}

func (s *GetMissionResponseBodyBlueprintEvent) GetPriority() *int32 {
	return s.Priority
}

func (s *GetMissionResponseBodyBlueprintEvent) GetProject() *string {
	return s.Project
}

func (s *GetMissionResponseBodyBlueprintEvent) GetPrompt() *string {
	return s.Prompt
}

func (s *GetMissionResponseBodyBlueprintEvent) GetSpl() *string {
	return s.Spl
}

func (s *GetMissionResponseBodyBlueprintEvent) GetTimeoutSeconds() *int32 {
	return s.TimeoutSeconds
}

func (s *GetMissionResponseBodyBlueprintEvent) GetVariables() map[string]interface{} {
	return s.Variables
}

func (s *GetMissionResponseBodyBlueprintEvent) GetWorkspace() *string {
	return s.Workspace
}

func (s *GetMissionResponseBodyBlueprintEvent) SetConcurrencyPolicy(v string) *GetMissionResponseBodyBlueprintEvent {
	s.ConcurrencyPolicy = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintEvent) SetDebounceSeconds(v int32) *GetMissionResponseBodyBlueprintEvent {
	s.DebounceSeconds = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintEvent) SetDescription(v string) *GetMissionResponseBodyBlueprintEvent {
	s.Description = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintEvent) SetDisplayName(v string) *GetMissionResponseBodyBlueprintEvent {
	s.DisplayName = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintEvent) SetEnabled(v bool) *GetMissionResponseBodyBlueprintEvent {
	s.Enabled = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintEvent) SetId(v string) *GetMissionResponseBodyBlueprintEvent {
	s.Id = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintEvent) SetLogstore(v string) *GetMissionResponseBodyBlueprintEvent {
	s.Logstore = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintEvent) SetMaxConcurrency(v int32) *GetMissionResponseBodyBlueprintEvent {
	s.MaxConcurrency = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintEvent) SetPriority(v int32) *GetMissionResponseBodyBlueprintEvent {
	s.Priority = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintEvent) SetProject(v string) *GetMissionResponseBodyBlueprintEvent {
	s.Project = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintEvent) SetPrompt(v string) *GetMissionResponseBodyBlueprintEvent {
	s.Prompt = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintEvent) SetSpl(v string) *GetMissionResponseBodyBlueprintEvent {
	s.Spl = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintEvent) SetTimeoutSeconds(v int32) *GetMissionResponseBodyBlueprintEvent {
	s.TimeoutSeconds = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintEvent) SetVariables(v map[string]interface{}) *GetMissionResponseBodyBlueprintEvent {
	s.Variables = v
	return s
}

func (s *GetMissionResponseBodyBlueprintEvent) SetWorkspace(v string) *GetMissionResponseBodyBlueprintEvent {
	s.Workspace = &v
	return s
}

func (s *GetMissionResponseBodyBlueprintEvent) Validate() error {
	return dara.Validate(s)
}

type GetMissionResponseBodyConfiguration struct {
	// Reserved field. Not currently supported. The maximum credit quota for the mission. Currently, this value is only saved and echoed back, and does not trigger quota interception. Do not rely on this field.
	//
	// example:
	//
	// 100
	Credits *int32 `json:"credits,omitempty" xml:"credits,omitempty"`
	// The user-defined extended configuration key-value pairs. The value is a JSON object where values only support strings. The platform only persistently saves and echoes back the configuration without parsing the specific content.
	//
	// example:
	//
	// {"reportLanguage":"zh-CN"}
	CustomConfig map[string]interface{} `json:"customConfig,omitempty" xml:"customConfig,omitempty"`
	// Specifies whether to enable login-free share links for task report artifacts.
	EnableShareToken *bool `json:"enableShareToken,omitempty" xml:"enableShareToken,omitempty"`
	// The JSON string for model configuration. It supports specifying provider and modelId (which must be provided in pairs), as well as inference parameters such as temperature, maxTokens, contextWindow, enableThinking, thinkingBudget, preserveThinking, and reasoningEffort.
	//
	// example:
	//
	// {"provider":"qwen","modelId":"qwen3-max","temperature":0.3}
	ModelConfig *string `json:"modelConfig,omitempty" xml:"modelConfig,omitempty"`
	// The execution plan description of the mission in Markdown text. This parameter is optional and is used to guide task execution after configuration. If it is not empty, the length must be 256 to 40,960 bytes.
	//
	// example:
	//
	// # Daily inspection plan
	//
	// 1. Check the error rate and latency changes of core services in the target workspace over the past 24 hours.
	//
	// 2. Summarize anomaly alerts, locate the root cause, generate an inspection report, and send it to the notification channel.
	Plan *string `json:"plan,omitempty" xml:"plan,omitempty"`
}

func (s GetMissionResponseBodyConfiguration) String() string {
	return dara.Prettify(s)
}

func (s GetMissionResponseBodyConfiguration) GoString() string {
	return s.String()
}

func (s *GetMissionResponseBodyConfiguration) GetCredits() *int32 {
	return s.Credits
}

func (s *GetMissionResponseBodyConfiguration) GetCustomConfig() map[string]interface{} {
	return s.CustomConfig
}

func (s *GetMissionResponseBodyConfiguration) GetEnableShareToken() *bool {
	return s.EnableShareToken
}

func (s *GetMissionResponseBodyConfiguration) GetModelConfig() *string {
	return s.ModelConfig
}

func (s *GetMissionResponseBodyConfiguration) GetPlan() *string {
	return s.Plan
}

func (s *GetMissionResponseBodyConfiguration) SetCredits(v int32) *GetMissionResponseBodyConfiguration {
	s.Credits = &v
	return s
}

func (s *GetMissionResponseBodyConfiguration) SetCustomConfig(v map[string]interface{}) *GetMissionResponseBodyConfiguration {
	s.CustomConfig = v
	return s
}

func (s *GetMissionResponseBodyConfiguration) SetEnableShareToken(v bool) *GetMissionResponseBodyConfiguration {
	s.EnableShareToken = &v
	return s
}

func (s *GetMissionResponseBodyConfiguration) SetModelConfig(v string) *GetMissionResponseBodyConfiguration {
	s.ModelConfig = &v
	return s
}

func (s *GetMissionResponseBodyConfiguration) SetPlan(v string) *GetMissionResponseBodyConfiguration {
	s.Plan = &v
	return s
}

func (s *GetMissionResponseBodyConfiguration) Validate() error {
	return dara.Validate(s)
}

type GetMissionResponseBodyNotification struct {
	// Reserved field. This field is not currently supported. The voice call notification channel is disabled. Do not use this field.
	Call []*string `json:"call,omitempty" xml:"call,omitempty" type:"Repeated"`
	// The notification receiving target mapping grouped by IM platform identifier. The identifier is in lowercase and supports dingtalk, feishu, lark, wecom, slack, and msteams.
	Connector map[string][]*MissionConnectorTarget `json:"connector,omitempty" xml:"connector,omitempty"`
	// Reserved field. This field is not currently supported. The contact group notification channel is not active. Do not use this field.
	ContactGroup []*string `json:"contactGroup,omitempty" xml:"contactGroup,omitempty" type:"Repeated"`
	// The list of CloudMonitor DingTalk chatbot IDs.
	Dingtalk []*string `json:"dingtalk,omitempty" xml:"dingtalk,omitempty" type:"Repeated"`
	// The list of CloudMonitor contact IDs. Each contact must have an email address configured.
	Email []*string `json:"email,omitempty" xml:"email,omitempty" type:"Repeated"`
	// The list of CloudMonitor Lark chatbot IDs.
	Feishu []*string `json:"feishu,omitempty" xml:"feishu,omitempty" type:"Repeated"`
	// The list of CloudMonitor Slack chatbot IDs.
	Slack []*string `json:"slack,omitempty" xml:"slack,omitempty" type:"Repeated"`
	// The list of CloudMonitor contact IDs. Each contact must have a phone number configured.
	Sms []*string `json:"sms,omitempty" xml:"sms,omitempty" type:"Repeated"`
	// The list of CloudMonitor custom alert webhook IDs.
	Webhook []*string `json:"webhook,omitempty" xml:"webhook,omitempty" type:"Repeated"`
	// The list of CloudMonitor WeCom chatbot IDs.
	Wechat []*string `json:"wechat,omitempty" xml:"wechat,omitempty" type:"Repeated"`
}

func (s GetMissionResponseBodyNotification) String() string {
	return dara.Prettify(s)
}

func (s GetMissionResponseBodyNotification) GoString() string {
	return s.String()
}

func (s *GetMissionResponseBodyNotification) GetCall() []*string {
	return s.Call
}

func (s *GetMissionResponseBodyNotification) GetConnector() map[string][]*MissionConnectorTarget {
	return s.Connector
}

func (s *GetMissionResponseBodyNotification) GetContactGroup() []*string {
	return s.ContactGroup
}

func (s *GetMissionResponseBodyNotification) GetDingtalk() []*string {
	return s.Dingtalk
}

func (s *GetMissionResponseBodyNotification) GetEmail() []*string {
	return s.Email
}

func (s *GetMissionResponseBodyNotification) GetFeishu() []*string {
	return s.Feishu
}

func (s *GetMissionResponseBodyNotification) GetSlack() []*string {
	return s.Slack
}

func (s *GetMissionResponseBodyNotification) GetSms() []*string {
	return s.Sms
}

func (s *GetMissionResponseBodyNotification) GetWebhook() []*string {
	return s.Webhook
}

func (s *GetMissionResponseBodyNotification) GetWechat() []*string {
	return s.Wechat
}

func (s *GetMissionResponseBodyNotification) SetCall(v []*string) *GetMissionResponseBodyNotification {
	s.Call = v
	return s
}

func (s *GetMissionResponseBodyNotification) SetConnector(v map[string][]*MissionConnectorTarget) *GetMissionResponseBodyNotification {
	s.Connector = v
	return s
}

func (s *GetMissionResponseBodyNotification) SetContactGroup(v []*string) *GetMissionResponseBodyNotification {
	s.ContactGroup = v
	return s
}

func (s *GetMissionResponseBodyNotification) SetDingtalk(v []*string) *GetMissionResponseBodyNotification {
	s.Dingtalk = v
	return s
}

func (s *GetMissionResponseBodyNotification) SetEmail(v []*string) *GetMissionResponseBodyNotification {
	s.Email = v
	return s
}

func (s *GetMissionResponseBodyNotification) SetFeishu(v []*string) *GetMissionResponseBodyNotification {
	s.Feishu = v
	return s
}

func (s *GetMissionResponseBodyNotification) SetSlack(v []*string) *GetMissionResponseBodyNotification {
	s.Slack = v
	return s
}

func (s *GetMissionResponseBodyNotification) SetSms(v []*string) *GetMissionResponseBodyNotification {
	s.Sms = v
	return s
}

func (s *GetMissionResponseBodyNotification) SetWebhook(v []*string) *GetMissionResponseBodyNotification {
	s.Webhook = v
	return s
}

func (s *GetMissionResponseBodyNotification) SetWechat(v []*string) *GetMissionResponseBodyNotification {
	s.Wechat = v
	return s
}

func (s *GetMissionResponseBodyNotification) Validate() error {
	return dara.Validate(s)
}

type GetMissionResponseBodyNotificationPolicy struct {
	// The mapping of human-in-the-loop (HIL) interactive card recipients grouped by IM platform identifier. The identifiers are in lowercase and support dingtalk, feishu, lark, wecom, slack, and msteams.
	HilChannels map[string][]*MissionConnectorTarget `json:"hilChannels,omitempty" xml:"hilChannels,omitempty"`
	// The ID of the region associated with the notification policy. You must specify this parameter together with workspace.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The name of the observability workspace associated with the notification policy. You must specify this parameter together with region.
	//
	// example:
	//
	// default-workspace
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s GetMissionResponseBodyNotificationPolicy) String() string {
	return dara.Prettify(s)
}

func (s GetMissionResponseBodyNotificationPolicy) GoString() string {
	return s.String()
}

func (s *GetMissionResponseBodyNotificationPolicy) GetHilChannels() map[string][]*MissionConnectorTarget {
	return s.HilChannels
}

func (s *GetMissionResponseBodyNotificationPolicy) GetRegion() *string {
	return s.Region
}

func (s *GetMissionResponseBodyNotificationPolicy) GetWorkspace() *string {
	return s.Workspace
}

func (s *GetMissionResponseBodyNotificationPolicy) SetHilChannels(v map[string][]*MissionConnectorTarget) *GetMissionResponseBodyNotificationPolicy {
	s.HilChannels = v
	return s
}

func (s *GetMissionResponseBodyNotificationPolicy) SetRegion(v string) *GetMissionResponseBodyNotificationPolicy {
	s.Region = &v
	return s
}

func (s *GetMissionResponseBodyNotificationPolicy) SetWorkspace(v string) *GetMissionResponseBodyNotificationPolicy {
	s.Workspace = &v
	return s
}

func (s *GetMissionResponseBodyNotificationPolicy) Validate() error {
	return dara.Validate(s)
}
