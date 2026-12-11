// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateMissionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBlueprint(v *CreateMissionRequestBlueprint) *CreateMissionRequest
	GetBlueprint() *CreateMissionRequestBlueprint
	SetConfiguration(v *CreateMissionRequestConfiguration) *CreateMissionRequest
	GetConfiguration() *CreateMissionRequestConfiguration
	SetDescription(v string) *CreateMissionRequest
	GetDescription() *string
	SetDigitalEmployeeName(v string) *CreateMissionRequest
	GetDigitalEmployeeName() *string
	SetDisplayName(v string) *CreateMissionRequest
	GetDisplayName() *string
	SetEnabled(v bool) *CreateMissionRequest
	GetEnabled() *bool
	SetName(v string) *CreateMissionRequest
	GetName() *string
	SetNotification(v *CreateMissionRequestNotification) *CreateMissionRequest
	GetNotification() *CreateMissionRequestNotification
	SetNotificationPolicy(v *CreateMissionRequestNotificationPolicy) *CreateMissionRequest
	GetNotificationPolicy() *CreateMissionRequestNotificationPolicy
	SetVariables(v map[string]interface{}) *CreateMissionRequest
	GetVariables() map[string]interface{}
}

type CreateMissionRequest struct {
	// The blueprint scheduling configuration of the mission. Currently, cron (scheduled) and event (event-triggered) types are supported. The calendar type is not supported. A single mission can contain up to 10 blueprints.
	Blueprint *CreateMissionRequestBlueprint `json:"blueprint,omitempty" xml:"blueprint,omitempty" type:"Struct"`
	// The runtime configuration of the mission.
	Configuration *CreateMissionRequestConfiguration `json:"configuration,omitempty" xml:"configuration,omitempty" type:"Struct"`
	// The description of the mission. The description can be up to 512 characters in length.
	//
	// example:
	//
	// Automatically checks the health status of core services daily and summarizes alerts
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The name of the associated digital employee.
	//
	// This parameter is required.
	//
	// example:
	//
	// ops-bot
	DigitalEmployeeName *string `json:"digitalEmployeeName,omitempty" xml:"digitalEmployeeName,omitempty"`
	// The display name of the mission. The name can be up to 255 characters in length.
	//
	// example:
	//
	// Daily inspection task
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// Specifies whether the mission is enabled. Default value: true. You cannot set this parameter to false during creation if an event-type blueprint is configured.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The name of the mission. The name can contain lowercase letters, digits, hyphens (-), and underscores (_). It must start with a lowercase letter or a digit and can be up to 64 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// daily-ops-mission
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The notification configuration for a mission, including a list of CloudMonitor notification recipient IDs (the total number of recipients excluding connectors must not exceed 10) and IM connector receiving targets.
	Notification *CreateMissionRequestNotification `json:"notification,omitempty" xml:"notification,omitempty" type:"Struct"`
	// The notification policy configuration for the mission, including the event routing region, workspace, and human-in-the-loop (HIL) notification channels.
	NotificationPolicy *CreateMissionRequestNotificationPolicy `json:"notificationPolicy,omitempty" xml:"notificationPolicy,omitempty" type:"Struct"`
	// The custom variable key-value pairs at the mission level. The value is a JSON object with string values. You can optionally specify workspace or project as the default observability context. If specified, resource ownership is verified. You can also optionally specify region to indicate the region where the workspace resides.
	//
	// example:
	//
	// {"workspace":"default-workspace","region":"cn-hangzhou"}
	Variables map[string]interface{} `json:"variables,omitempty" xml:"variables,omitempty"`
}

func (s CreateMissionRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateMissionRequest) GoString() string {
	return s.String()
}

func (s *CreateMissionRequest) GetBlueprint() *CreateMissionRequestBlueprint {
	return s.Blueprint
}

func (s *CreateMissionRequest) GetConfiguration() *CreateMissionRequestConfiguration {
	return s.Configuration
}

func (s *CreateMissionRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateMissionRequest) GetDigitalEmployeeName() *string {
	return s.DigitalEmployeeName
}

func (s *CreateMissionRequest) GetDisplayName() *string {
	return s.DisplayName
}

func (s *CreateMissionRequest) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateMissionRequest) GetName() *string {
	return s.Name
}

func (s *CreateMissionRequest) GetNotification() *CreateMissionRequestNotification {
	return s.Notification
}

func (s *CreateMissionRequest) GetNotificationPolicy() *CreateMissionRequestNotificationPolicy {
	return s.NotificationPolicy
}

func (s *CreateMissionRequest) GetVariables() map[string]interface{} {
	return s.Variables
}

func (s *CreateMissionRequest) SetBlueprint(v *CreateMissionRequestBlueprint) *CreateMissionRequest {
	s.Blueprint = v
	return s
}

func (s *CreateMissionRequest) SetConfiguration(v *CreateMissionRequestConfiguration) *CreateMissionRequest {
	s.Configuration = v
	return s
}

func (s *CreateMissionRequest) SetDescription(v string) *CreateMissionRequest {
	s.Description = &v
	return s
}

func (s *CreateMissionRequest) SetDigitalEmployeeName(v string) *CreateMissionRequest {
	s.DigitalEmployeeName = &v
	return s
}

func (s *CreateMissionRequest) SetDisplayName(v string) *CreateMissionRequest {
	s.DisplayName = &v
	return s
}

func (s *CreateMissionRequest) SetEnabled(v bool) *CreateMissionRequest {
	s.Enabled = &v
	return s
}

func (s *CreateMissionRequest) SetName(v string) *CreateMissionRequest {
	s.Name = &v
	return s
}

func (s *CreateMissionRequest) SetNotification(v *CreateMissionRequestNotification) *CreateMissionRequest {
	s.Notification = v
	return s
}

func (s *CreateMissionRequest) SetNotificationPolicy(v *CreateMissionRequestNotificationPolicy) *CreateMissionRequest {
	s.NotificationPolicy = v
	return s
}

func (s *CreateMissionRequest) SetVariables(v map[string]interface{}) *CreateMissionRequest {
	s.Variables = v
	return s
}

func (s *CreateMissionRequest) Validate() error {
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

type CreateMissionRequestBlueprint struct {
	// Reserved field. Not supported. The list of calendar-based scheduled blueprints. Do not use this field.
	Calendar []*CreateMissionRequestBlueprintCalendar `json:"calendar,omitempty" xml:"calendar,omitempty" type:"Repeated"`
	// The list of cron timed scheduling blueprints.
	Cron []*CreateMissionRequestBlueprintCron `json:"cron,omitempty" xml:"cron,omitempty" type:"Repeated"`
	// The list of event-triggered blueprints based on log or workspace events.
	Event []*CreateMissionRequestBlueprintEvent `json:"event,omitempty" xml:"event,omitempty" type:"Repeated"`
}

func (s CreateMissionRequestBlueprint) String() string {
	return dara.Prettify(s)
}

func (s CreateMissionRequestBlueprint) GoString() string {
	return s.String()
}

func (s *CreateMissionRequestBlueprint) GetCalendar() []*CreateMissionRequestBlueprintCalendar {
	return s.Calendar
}

func (s *CreateMissionRequestBlueprint) GetCron() []*CreateMissionRequestBlueprintCron {
	return s.Cron
}

func (s *CreateMissionRequestBlueprint) GetEvent() []*CreateMissionRequestBlueprintEvent {
	return s.Event
}

func (s *CreateMissionRequestBlueprint) SetCalendar(v []*CreateMissionRequestBlueprintCalendar) *CreateMissionRequestBlueprint {
	s.Calendar = v
	return s
}

func (s *CreateMissionRequestBlueprint) SetCron(v []*CreateMissionRequestBlueprintCron) *CreateMissionRequestBlueprint {
	s.Cron = v
	return s
}

func (s *CreateMissionRequestBlueprint) SetEvent(v []*CreateMissionRequestBlueprintEvent) *CreateMissionRequestBlueprint {
	s.Event = v
	return s
}

func (s *CreateMissionRequestBlueprint) Validate() error {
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

type CreateMissionRequestBlueprintCalendar struct {
	// (Reserved field. Not supported.) The concurrent execution policy. Valid values:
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
	// (Reserved field. Not supported.) The trigger delay time in seconds. Valid values: 0 to 86400. Default value: 0.
	//
	// example:
	//
	// 0
	Delay *int32 `json:"delay,omitempty" xml:"delay,omitempty"`
	// (Reserved field. Not supported.) The description of the blueprint. The description can be up to 512 characters in length.
	//
	// example:
	//
	// Periodically checks the health status of core services daily and outputs an inspection report
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// (Reserved field. Not supported.) The display name of the blueprint. The name can be up to 255 characters in length.
	//
	// example:
	//
	// Daily health inspection
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// (Reserved field. Not supported.) The unique identifier of the blueprint. The identifier must be unique within the current mission and can be 1 to 64 characters in length.
	//
	// example:
	//
	// calendar-daily-check
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// (Reserved field. Not supported.) The task scheduling priority. Valid values: 1 to 10. A larger value indicates a higher priority. Default value: 1.
	//
	// example:
	//
	// 1
	Priority *int32 `json:"priority,omitempty" xml:"priority,omitempty"`
	// (Reserved field. Not supported.) The execution prompt passed to the digital employee when the task is triggered. The prompt can be up to 65,536 characters in length.
	//
	// example:
	//
	// Check the error logs and latency metrics of core services over the past 24 hours and output an inspection summary
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
	// (Reserved field. Not supported.) The iCalendar RRULE recurrence rule expression that complies with RFC 5545. The expression can be up to 1,024 characters in length.
	//
	// example:
	//
	// FREQ=WEEKLY;BYDAY=MO,WE,FR;BYHOUR=9;BYMINUTE=0
	Rrule *string `json:"rrule,omitempty" xml:"rrule,omitempty"`
	// (Reserved field. Not supported.) Specifies whether to trigger an execution immediately after creation or enabling. Do not use this field.
	RunImmediately *bool `json:"runImmediately,omitempty" xml:"runImmediately,omitempty"`
	// (Reserved field. Not supported.) The scheduling time zone. The format is ±HHMM. Default value: +0800.
	//
	// example:
	//
	// +0800
	TimeZone *string `json:"timeZone,omitempty" xml:"timeZone,omitempty"`
	// (Reserved field. Not supported.) The timeout period for a single task execution in seconds. Valid values: 60 to 7200. Default value: 3600.
	//
	// example:
	//
	// 3600
	TimeoutSeconds *int32 `json:"timeoutSeconds,omitempty" xml:"timeoutSeconds,omitempty"`
	// (Reserved field. Not supported.) The custom variable key-value pairs passed to the blueprint task. The variables are specified as a JSON object where values are strings.
	//
	// example:
	//
	// {"workspace":"default-workspace","env":"prod"}
	Variables map[string]interface{} `json:"variables,omitempty" xml:"variables,omitempty"`
}

func (s CreateMissionRequestBlueprintCalendar) String() string {
	return dara.Prettify(s)
}

func (s CreateMissionRequestBlueprintCalendar) GoString() string {
	return s.String()
}

func (s *CreateMissionRequestBlueprintCalendar) GetConcurrencyPolicy() *string {
	return s.ConcurrencyPolicy
}

func (s *CreateMissionRequestBlueprintCalendar) GetDelay() *int32 {
	return s.Delay
}

func (s *CreateMissionRequestBlueprintCalendar) GetDescription() *string {
	return s.Description
}

func (s *CreateMissionRequestBlueprintCalendar) GetDisplayName() *string {
	return s.DisplayName
}

func (s *CreateMissionRequestBlueprintCalendar) GetId() *string {
	return s.Id
}

func (s *CreateMissionRequestBlueprintCalendar) GetPriority() *int32 {
	return s.Priority
}

func (s *CreateMissionRequestBlueprintCalendar) GetPrompt() *string {
	return s.Prompt
}

func (s *CreateMissionRequestBlueprintCalendar) GetRrule() *string {
	return s.Rrule
}

func (s *CreateMissionRequestBlueprintCalendar) GetRunImmediately() *bool {
	return s.RunImmediately
}

func (s *CreateMissionRequestBlueprintCalendar) GetTimeZone() *string {
	return s.TimeZone
}

func (s *CreateMissionRequestBlueprintCalendar) GetTimeoutSeconds() *int32 {
	return s.TimeoutSeconds
}

func (s *CreateMissionRequestBlueprintCalendar) GetVariables() map[string]interface{} {
	return s.Variables
}

func (s *CreateMissionRequestBlueprintCalendar) SetConcurrencyPolicy(v string) *CreateMissionRequestBlueprintCalendar {
	s.ConcurrencyPolicy = &v
	return s
}

func (s *CreateMissionRequestBlueprintCalendar) SetDelay(v int32) *CreateMissionRequestBlueprintCalendar {
	s.Delay = &v
	return s
}

func (s *CreateMissionRequestBlueprintCalendar) SetDescription(v string) *CreateMissionRequestBlueprintCalendar {
	s.Description = &v
	return s
}

func (s *CreateMissionRequestBlueprintCalendar) SetDisplayName(v string) *CreateMissionRequestBlueprintCalendar {
	s.DisplayName = &v
	return s
}

func (s *CreateMissionRequestBlueprintCalendar) SetId(v string) *CreateMissionRequestBlueprintCalendar {
	s.Id = &v
	return s
}

func (s *CreateMissionRequestBlueprintCalendar) SetPriority(v int32) *CreateMissionRequestBlueprintCalendar {
	s.Priority = &v
	return s
}

func (s *CreateMissionRequestBlueprintCalendar) SetPrompt(v string) *CreateMissionRequestBlueprintCalendar {
	s.Prompt = &v
	return s
}

func (s *CreateMissionRequestBlueprintCalendar) SetRrule(v string) *CreateMissionRequestBlueprintCalendar {
	s.Rrule = &v
	return s
}

func (s *CreateMissionRequestBlueprintCalendar) SetRunImmediately(v bool) *CreateMissionRequestBlueprintCalendar {
	s.RunImmediately = &v
	return s
}

func (s *CreateMissionRequestBlueprintCalendar) SetTimeZone(v string) *CreateMissionRequestBlueprintCalendar {
	s.TimeZone = &v
	return s
}

func (s *CreateMissionRequestBlueprintCalendar) SetTimeoutSeconds(v int32) *CreateMissionRequestBlueprintCalendar {
	s.TimeoutSeconds = &v
	return s
}

func (s *CreateMissionRequestBlueprintCalendar) SetVariables(v map[string]interface{}) *CreateMissionRequestBlueprintCalendar {
	s.Variables = v
	return s
}

func (s *CreateMissionRequestBlueprintCalendar) Validate() error {
	return dara.Validate(s)
}

type CreateMissionRequestBlueprintCron struct {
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
	// The standard cron expression. The minimum trigger interval is 5 minutes. The expression can be up to 256 characters in length.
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
	// The description of the blueprint. The description can be up to 512 characters in length.
	//
	// example:
	//
	// Periodically checks the health status of core services daily and outputs an inspection report
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The display name of the blueprint. The name can be up to 255 characters in length.
	//
	// example:
	//
	// Daily health inspection
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The unique identifier of the blueprint. The identifier must be unique within the current mission and can be 1 to 64 characters in length.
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
	// The execution prompt passed to the digital employee when the task is triggered. The prompt can be up to 65,536 characters in length.
	//
	// example:
	//
	// Check the error logs and latency metrics of core services over the past 24 hours and output an inspection summary
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
	// Reserved field. Not supported. Specifies whether to trigger an execution immediately after creation or enabling. Do not use this field.
	RunImmediately *bool `json:"runImmediately,omitempty" xml:"runImmediately,omitempty"`
	// The scheduling time zone. The format is ±HHMM. Default value: +0800.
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
	// The custom variable key-value pairs passed to the blueprint task. The variables are specified as a JSON object where values are strings.
	//
	// example:
	//
	// {"workspace":"default-workspace","env":"prod"}
	Variables map[string]interface{} `json:"variables,omitempty" xml:"variables,omitempty"`
}

func (s CreateMissionRequestBlueprintCron) String() string {
	return dara.Prettify(s)
}

func (s CreateMissionRequestBlueprintCron) GoString() string {
	return s.String()
}

func (s *CreateMissionRequestBlueprintCron) GetConcurrencyPolicy() *string {
	return s.ConcurrencyPolicy
}

func (s *CreateMissionRequestBlueprintCron) GetCronExpression() *string {
	return s.CronExpression
}

func (s *CreateMissionRequestBlueprintCron) GetDelay() *int32 {
	return s.Delay
}

func (s *CreateMissionRequestBlueprintCron) GetDescription() *string {
	return s.Description
}

func (s *CreateMissionRequestBlueprintCron) GetDisplayName() *string {
	return s.DisplayName
}

func (s *CreateMissionRequestBlueprintCron) GetId() *string {
	return s.Id
}

func (s *CreateMissionRequestBlueprintCron) GetPriority() *int32 {
	return s.Priority
}

func (s *CreateMissionRequestBlueprintCron) GetPrompt() *string {
	return s.Prompt
}

func (s *CreateMissionRequestBlueprintCron) GetRunImmediately() *bool {
	return s.RunImmediately
}

func (s *CreateMissionRequestBlueprintCron) GetTimeZone() *string {
	return s.TimeZone
}

func (s *CreateMissionRequestBlueprintCron) GetTimeoutSeconds() *int32 {
	return s.TimeoutSeconds
}

func (s *CreateMissionRequestBlueprintCron) GetVariables() map[string]interface{} {
	return s.Variables
}

func (s *CreateMissionRequestBlueprintCron) SetConcurrencyPolicy(v string) *CreateMissionRequestBlueprintCron {
	s.ConcurrencyPolicy = &v
	return s
}

func (s *CreateMissionRequestBlueprintCron) SetCronExpression(v string) *CreateMissionRequestBlueprintCron {
	s.CronExpression = &v
	return s
}

func (s *CreateMissionRequestBlueprintCron) SetDelay(v int32) *CreateMissionRequestBlueprintCron {
	s.Delay = &v
	return s
}

func (s *CreateMissionRequestBlueprintCron) SetDescription(v string) *CreateMissionRequestBlueprintCron {
	s.Description = &v
	return s
}

func (s *CreateMissionRequestBlueprintCron) SetDisplayName(v string) *CreateMissionRequestBlueprintCron {
	s.DisplayName = &v
	return s
}

func (s *CreateMissionRequestBlueprintCron) SetId(v string) *CreateMissionRequestBlueprintCron {
	s.Id = &v
	return s
}

func (s *CreateMissionRequestBlueprintCron) SetPriority(v int32) *CreateMissionRequestBlueprintCron {
	s.Priority = &v
	return s
}

func (s *CreateMissionRequestBlueprintCron) SetPrompt(v string) *CreateMissionRequestBlueprintCron {
	s.Prompt = &v
	return s
}

func (s *CreateMissionRequestBlueprintCron) SetRunImmediately(v bool) *CreateMissionRequestBlueprintCron {
	s.RunImmediately = &v
	return s
}

func (s *CreateMissionRequestBlueprintCron) SetTimeZone(v string) *CreateMissionRequestBlueprintCron {
	s.TimeZone = &v
	return s
}

func (s *CreateMissionRequestBlueprintCron) SetTimeoutSeconds(v int32) *CreateMissionRequestBlueprintCron {
	s.TimeoutSeconds = &v
	return s
}

func (s *CreateMissionRequestBlueprintCron) SetVariables(v map[string]interface{}) *CreateMissionRequestBlueprintCron {
	s.Variables = v
	return s
}

func (s *CreateMissionRequestBlueprintCron) Validate() error {
	return dara.Validate(s)
}

type CreateMissionRequestBlueprintEvent struct {
	// The concurrent execution control policy for event triggers. Settings:
	//
	// - skip: Skips the current trigger if the number of nodes in concurrent execution reaches the maxConcurrency value.
	//
	// - queue: Does not currently queue nodes, but will execute them as direct triggers.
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
	// The description of the blueprint. The description can be up to 512 characters in length.
	//
	// example:
	//
	// Periodically checks the health status of core services daily and outputs an inspection report
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The display name of the blueprint. The name can be up to 255 characters in length.
	//
	// example:
	//
	// Daily health inspection
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The unique identifier of the blueprint. The identifier must be unique within the current mission and can be 1 to 64 characters in length.
	//
	// example:
	//
	// event-daily-check
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The name of the Simple Log Service Logstore to which the event source belongs. You must specify this parameter together with project.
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
	// The name of the Simple Log Service project to which the event source belongs. You must specify this parameter together with logstore.
	//
	// example:
	//
	// ops-log-project
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// The execution prompt passed to the digital employee when the task is triggered. The prompt can be up to 65,536 characters in length.
	//
	// example:
	//
	// Check the error logs and latency metrics of core services over the past 24 hours and output an inspection summary
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
	// The Search Processing Language (SPL) statement for event filtering. The statement must start with an asterisk (*) and use pipe filtering, such as 	- | where level = \"ERROR\". If you leave this parameter empty, all events are forwarded.
	//
	// example:
	//
	// 	- | where level = \"ERROR\"
	Spl *string `json:"spl,omitempty" xml:"spl,omitempty"`
	// The task timeout period in seconds. Valid values: 60 to 7200. Default value: 3600. Automatic event triggers currently do not cancel tasks based on this timeout value. This value is only used to check the time window for incomplete tasks when manually triggered by using RunMissionTask.
	//
	// example:
	//
	// 3600
	TimeoutSeconds *int32 `json:"timeoutSeconds,omitempty" xml:"timeoutSeconds,omitempty"`
	// The custom variable key-value pairs passed to the blueprint task. The variables are specified as a JSON object where values are strings.
	//
	// example:
	//
	// {"workspace":"default-workspace","env":"prod"}
	Variables map[string]interface{} `json:"variables,omitempty" xml:"variables,omitempty"`
	// The name of the observable workspace to which the listened events belong. You can specify this parameter or the project and logstore parameters, or use them together.
	//
	// example:
	//
	// default-workspace
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s CreateMissionRequestBlueprintEvent) String() string {
	return dara.Prettify(s)
}

func (s CreateMissionRequestBlueprintEvent) GoString() string {
	return s.String()
}

func (s *CreateMissionRequestBlueprintEvent) GetConcurrencyPolicy() *string {
	return s.ConcurrencyPolicy
}

func (s *CreateMissionRequestBlueprintEvent) GetDebounceSeconds() *int32 {
	return s.DebounceSeconds
}

func (s *CreateMissionRequestBlueprintEvent) GetDescription() *string {
	return s.Description
}

func (s *CreateMissionRequestBlueprintEvent) GetDisplayName() *string {
	return s.DisplayName
}

func (s *CreateMissionRequestBlueprintEvent) GetId() *string {
	return s.Id
}

func (s *CreateMissionRequestBlueprintEvent) GetLogstore() *string {
	return s.Logstore
}

func (s *CreateMissionRequestBlueprintEvent) GetMaxConcurrency() *int32 {
	return s.MaxConcurrency
}

func (s *CreateMissionRequestBlueprintEvent) GetPriority() *int32 {
	return s.Priority
}

func (s *CreateMissionRequestBlueprintEvent) GetProject() *string {
	return s.Project
}

func (s *CreateMissionRequestBlueprintEvent) GetPrompt() *string {
	return s.Prompt
}

func (s *CreateMissionRequestBlueprintEvent) GetSpl() *string {
	return s.Spl
}

func (s *CreateMissionRequestBlueprintEvent) GetTimeoutSeconds() *int32 {
	return s.TimeoutSeconds
}

func (s *CreateMissionRequestBlueprintEvent) GetVariables() map[string]interface{} {
	return s.Variables
}

func (s *CreateMissionRequestBlueprintEvent) GetWorkspace() *string {
	return s.Workspace
}

func (s *CreateMissionRequestBlueprintEvent) SetConcurrencyPolicy(v string) *CreateMissionRequestBlueprintEvent {
	s.ConcurrencyPolicy = &v
	return s
}

func (s *CreateMissionRequestBlueprintEvent) SetDebounceSeconds(v int32) *CreateMissionRequestBlueprintEvent {
	s.DebounceSeconds = &v
	return s
}

func (s *CreateMissionRequestBlueprintEvent) SetDescription(v string) *CreateMissionRequestBlueprintEvent {
	s.Description = &v
	return s
}

func (s *CreateMissionRequestBlueprintEvent) SetDisplayName(v string) *CreateMissionRequestBlueprintEvent {
	s.DisplayName = &v
	return s
}

func (s *CreateMissionRequestBlueprintEvent) SetId(v string) *CreateMissionRequestBlueprintEvent {
	s.Id = &v
	return s
}

func (s *CreateMissionRequestBlueprintEvent) SetLogstore(v string) *CreateMissionRequestBlueprintEvent {
	s.Logstore = &v
	return s
}

func (s *CreateMissionRequestBlueprintEvent) SetMaxConcurrency(v int32) *CreateMissionRequestBlueprintEvent {
	s.MaxConcurrency = &v
	return s
}

func (s *CreateMissionRequestBlueprintEvent) SetPriority(v int32) *CreateMissionRequestBlueprintEvent {
	s.Priority = &v
	return s
}

func (s *CreateMissionRequestBlueprintEvent) SetProject(v string) *CreateMissionRequestBlueprintEvent {
	s.Project = &v
	return s
}

func (s *CreateMissionRequestBlueprintEvent) SetPrompt(v string) *CreateMissionRequestBlueprintEvent {
	s.Prompt = &v
	return s
}

func (s *CreateMissionRequestBlueprintEvent) SetSpl(v string) *CreateMissionRequestBlueprintEvent {
	s.Spl = &v
	return s
}

func (s *CreateMissionRequestBlueprintEvent) SetTimeoutSeconds(v int32) *CreateMissionRequestBlueprintEvent {
	s.TimeoutSeconds = &v
	return s
}

func (s *CreateMissionRequestBlueprintEvent) SetVariables(v map[string]interface{}) *CreateMissionRequestBlueprintEvent {
	s.Variables = v
	return s
}

func (s *CreateMissionRequestBlueprintEvent) SetWorkspace(v string) *CreateMissionRequestBlueprintEvent {
	s.Workspace = &v
	return s
}

func (s *CreateMissionRequestBlueprintEvent) Validate() error {
	return dara.Validate(s)
}

type CreateMissionRequestConfiguration struct {
	// Reserved field. Not supported. The maximum credit quota for the mission. Currently, this value is only saved and displayed, and does not trigger quota interception. Do not rely on this field.
	//
	// example:
	//
	// 100
	Credits *int32 `json:"credits,omitempty" xml:"credits,omitempty"`
	// The user-defined extended configuration key-value pairs. The configuration is specified as a JSON object where values must be strings. The platform only persistently saves and displays the configuration without parsing the specific content.
	//
	// example:
	//
	// {"reportLanguage":"zh-CN"}
	CustomConfig map[string]interface{} `json:"customConfig,omitempty" xml:"customConfig,omitempty"`
	// Specifies whether to enable a logon-free sharing link for task report artifacts.
	EnableShareToken *bool `json:"enableShareToken,omitempty" xml:"enableShareToken,omitempty"`
	// The JSON string for model configuration. You can specify the provider and modelId parameters, which must be provided in pairs, as well as inference parameters such as temperature, maxTokens, contextWindow, enableThinking, thinkingBudget, preserveThinking, and reasoningEffort.
	//
	// example:
	//
	// {"provider":"qwen","modelId":"qwen3-max","temperature":0.3}
	ModelConfig *string `json:"modelConfig,omitempty" xml:"modelConfig,omitempty"`
	// The execution plan description of the mission in Markdown text. This parameter is optional and is used to guide task execution after configuration. If specified, the length must be 256 to 40,960 bytes.
	//
	// example:
	//
	// # Daily inspection plan
	//
	// 1. Check the error rate, concurrent requests, and latency changes of core services in the target workspace over the past 24 hours.
	//
	// 2. Summarize anomaly alert and alerting records, locate the root cause, generate an inspection report, and send it to the notification channel.
	Plan *string `json:"plan,omitempty" xml:"plan,omitempty"`
}

func (s CreateMissionRequestConfiguration) String() string {
	return dara.Prettify(s)
}

func (s CreateMissionRequestConfiguration) GoString() string {
	return s.String()
}

func (s *CreateMissionRequestConfiguration) GetCredits() *int32 {
	return s.Credits
}

func (s *CreateMissionRequestConfiguration) GetCustomConfig() map[string]interface{} {
	return s.CustomConfig
}

func (s *CreateMissionRequestConfiguration) GetEnableShareToken() *bool {
	return s.EnableShareToken
}

func (s *CreateMissionRequestConfiguration) GetModelConfig() *string {
	return s.ModelConfig
}

func (s *CreateMissionRequestConfiguration) GetPlan() *string {
	return s.Plan
}

func (s *CreateMissionRequestConfiguration) SetCredits(v int32) *CreateMissionRequestConfiguration {
	s.Credits = &v
	return s
}

func (s *CreateMissionRequestConfiguration) SetCustomConfig(v map[string]interface{}) *CreateMissionRequestConfiguration {
	s.CustomConfig = v
	return s
}

func (s *CreateMissionRequestConfiguration) SetEnableShareToken(v bool) *CreateMissionRequestConfiguration {
	s.EnableShareToken = &v
	return s
}

func (s *CreateMissionRequestConfiguration) SetModelConfig(v string) *CreateMissionRequestConfiguration {
	s.ModelConfig = &v
	return s
}

func (s *CreateMissionRequestConfiguration) SetPlan(v string) *CreateMissionRequestConfiguration {
	s.Plan = &v
	return s
}

func (s *CreateMissionRequestConfiguration) Validate() error {
	return dara.Validate(s)
}

type CreateMissionRequestNotification struct {
	// Reserved field. This field is not supported. The voice notification channel is currently disabled. Do not use this field.
	Call []*string `json:"call,omitempty" xml:"call,omitempty" type:"Repeated"`
	// The mapping of notification targets grouped by IM platform identifier (lowercase; valid values include dingtalk, feishu, lark, wecom, slack, and msteams).
	Connector map[string][]*MissionConnectorTarget `json:"connector,omitempty" xml:"connector,omitempty"`
	// Reserved field. This field is not supported. The contact group notification channel is not currently active. Do not use this field.
	ContactGroup []*string `json:"contactGroup,omitempty" xml:"contactGroup,omitempty" type:"Repeated"`
	// The list of CloudMonitor DingTalk chatbot IDs.
	Dingtalk []*string `json:"dingtalk,omitempty" xml:"dingtalk,omitempty" type:"Repeated"`
	// The list of CloudMonitor contact IDs. The contacts must have email addresses configured.
	Email []*string `json:"email,omitempty" xml:"email,omitempty" type:"Repeated"`
	// The list of CloudMonitor Lark chatbot IDs.
	Feishu []*string `json:"feishu,omitempty" xml:"feishu,omitempty" type:"Repeated"`
	// The list of CloudMonitor Slack chatbot IDs.
	Slack []*string `json:"slack,omitempty" xml:"slack,omitempty" type:"Repeated"`
	// The list of CloudMonitor contact IDs. The contacts must have phone numbers configured.
	Sms []*string `json:"sms,omitempty" xml:"sms,omitempty" type:"Repeated"`
	// The list of CloudMonitor custom alert webhook IDs.
	Webhook []*string `json:"webhook,omitempty" xml:"webhook,omitempty" type:"Repeated"`
	// The list of CloudMonitor WeCom chatbot IDs.
	Wechat []*string `json:"wechat,omitempty" xml:"wechat,omitempty" type:"Repeated"`
}

func (s CreateMissionRequestNotification) String() string {
	return dara.Prettify(s)
}

func (s CreateMissionRequestNotification) GoString() string {
	return s.String()
}

func (s *CreateMissionRequestNotification) GetCall() []*string {
	return s.Call
}

func (s *CreateMissionRequestNotification) GetConnector() map[string][]*MissionConnectorTarget {
	return s.Connector
}

func (s *CreateMissionRequestNotification) GetContactGroup() []*string {
	return s.ContactGroup
}

func (s *CreateMissionRequestNotification) GetDingtalk() []*string {
	return s.Dingtalk
}

func (s *CreateMissionRequestNotification) GetEmail() []*string {
	return s.Email
}

func (s *CreateMissionRequestNotification) GetFeishu() []*string {
	return s.Feishu
}

func (s *CreateMissionRequestNotification) GetSlack() []*string {
	return s.Slack
}

func (s *CreateMissionRequestNotification) GetSms() []*string {
	return s.Sms
}

func (s *CreateMissionRequestNotification) GetWebhook() []*string {
	return s.Webhook
}

func (s *CreateMissionRequestNotification) GetWechat() []*string {
	return s.Wechat
}

func (s *CreateMissionRequestNotification) SetCall(v []*string) *CreateMissionRequestNotification {
	s.Call = v
	return s
}

func (s *CreateMissionRequestNotification) SetConnector(v map[string][]*MissionConnectorTarget) *CreateMissionRequestNotification {
	s.Connector = v
	return s
}

func (s *CreateMissionRequestNotification) SetContactGroup(v []*string) *CreateMissionRequestNotification {
	s.ContactGroup = v
	return s
}

func (s *CreateMissionRequestNotification) SetDingtalk(v []*string) *CreateMissionRequestNotification {
	s.Dingtalk = v
	return s
}

func (s *CreateMissionRequestNotification) SetEmail(v []*string) *CreateMissionRequestNotification {
	s.Email = v
	return s
}

func (s *CreateMissionRequestNotification) SetFeishu(v []*string) *CreateMissionRequestNotification {
	s.Feishu = v
	return s
}

func (s *CreateMissionRequestNotification) SetSlack(v []*string) *CreateMissionRequestNotification {
	s.Slack = v
	return s
}

func (s *CreateMissionRequestNotification) SetSms(v []*string) *CreateMissionRequestNotification {
	s.Sms = v
	return s
}

func (s *CreateMissionRequestNotification) SetWebhook(v []*string) *CreateMissionRequestNotification {
	s.Webhook = v
	return s
}

func (s *CreateMissionRequestNotification) SetWechat(v []*string) *CreateMissionRequestNotification {
	s.Wechat = v
	return s
}

func (s *CreateMissionRequestNotification) Validate() error {
	return dara.Validate(s)
}

type CreateMissionRequestNotificationPolicy struct {
	// The mapping of human-in-the-loop (HIL) interactive card targets grouped by IM platform identifier (lowercase; valid values include dingtalk, feishu, lark, wecom, slack, and msteams).
	HilChannels map[string][]*MissionConnectorTarget `json:"hilChannels,omitempty" xml:"hilChannels,omitempty"`
	// The region ID associated with the notification policy. This parameter must be specified together with workspace.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The name of the observability workspace associated with the notification policy. This parameter must be specified together with region.
	//
	// example:
	//
	// default-workspace
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s CreateMissionRequestNotificationPolicy) String() string {
	return dara.Prettify(s)
}

func (s CreateMissionRequestNotificationPolicy) GoString() string {
	return s.String()
}

func (s *CreateMissionRequestNotificationPolicy) GetHilChannels() map[string][]*MissionConnectorTarget {
	return s.HilChannels
}

func (s *CreateMissionRequestNotificationPolicy) GetRegion() *string {
	return s.Region
}

func (s *CreateMissionRequestNotificationPolicy) GetWorkspace() *string {
	return s.Workspace
}

func (s *CreateMissionRequestNotificationPolicy) SetHilChannels(v map[string][]*MissionConnectorTarget) *CreateMissionRequestNotificationPolicy {
	s.HilChannels = v
	return s
}

func (s *CreateMissionRequestNotificationPolicy) SetRegion(v string) *CreateMissionRequestNotificationPolicy {
	s.Region = &v
	return s
}

func (s *CreateMissionRequestNotificationPolicy) SetWorkspace(v string) *CreateMissionRequestNotificationPolicy {
	s.Workspace = &v
	return s
}

func (s *CreateMissionRequestNotificationPolicy) Validate() error {
	return dara.Validate(s)
}
