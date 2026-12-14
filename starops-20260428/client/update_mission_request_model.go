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
	// The scheduling blueprint configuration of the mission. Currently, cron (scheduled) and event (event-triggered) types are supported. The calendar type is not supported. A single mission can have up to 10 blueprints. When updating, the type of an existing blueprint cannot be changed. For the event type, the workspace, project, and logstore fields cannot be modified.
	Blueprint *UpdateMissionRequestBlueprint `json:"blueprint,omitempty" xml:"blueprint,omitempty" type:"Struct"`
	// The runtime configuration of the mission. Subfields that are not provided retain their original values.
	Configuration *UpdateMissionRequestConfiguration `json:"configuration,omitempty" xml:"configuration,omitempty" type:"Struct"`
	// The description of the mission. The description can be up to 512 characters in length.
	//
	// example:
	//
	// Automatically checks the health status of core services daily and summarizes alerts
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The name of the associated digital employee. You must pass the original digital employee name when calling this operation. This field cannot be modified through the update operation.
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
	// Specifies the overall enablement status of the mission. Setting this parameter to true or false synchronously starts or stops the subordinate blueprints. If this parameter is not specified, the original status is retained.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The mission notification configuration, including a list of CloudMonitor notification recipient IDs (the total number of recipients, excluding connectors, must not exceed 10) and IM connector receiving targets.
	Notification *UpdateMissionRequestNotification `json:"notification,omitempty" xml:"notification,omitempty" type:"Struct"`
	// The mission notification policy configuration, which includes the event routing region, workspace, and human-in-the-loop (HIL) notification channels.
	NotificationPolicy *UpdateMissionRequestNotificationPolicy `json:"notificationPolicy,omitempty" xml:"notificationPolicy,omitempty" type:"Struct"`
	// The mission-level custom variable key-value pairs (JSON object, where values are strings). These variables cannot be modified after creation. If this field is passed during an update, it is ignored and the original values are retained.
	//
	// example:
	//
	// {"workspace":"default-workspace","region":"cn-hangzhou"}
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
	// Reserved field. Not currently supported. The list of calendar-based scheduled blueprints. Do not use this field.
	Calendar []*UpdateMissionRequestBlueprintCalendar `json:"calendar,omitempty" xml:"calendar,omitempty" type:"Repeated"`
	// The list of cron timed scheduling blueprints.
	Cron []*UpdateMissionRequestBlueprintCron `json:"cron,omitempty" xml:"cron,omitempty" type:"Repeated"`
	// The list of event-triggered blueprints based on log or workspace events.
	Event []*UpdateMissionRequestBlueprintEvent `json:"event,omitempty" xml:"event,omitempty" type:"Repeated"`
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
	// (Reserved field. Not currently supported.) The description of the blueprint. The description can be up to 512 characters in length.
	//
	// example:
	//
	// Periodically checks the health status of core services daily and outputs an inspection report
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// (Reserved field. Not currently supported.) The display name of the blueprint. The name can be up to 255 characters in length.
	//
	// example:
	//
	// Daily health inspection
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// (Reserved field. Not currently supported.) The unique identifier of the blueprint. The identifier must be unique within the current mission and can be 1 to 64 characters in length.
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
	// (Reserved field. Not currently supported.) The execution instruction (prompt) passed to the digital employee when the task is triggered. The prompt can be up to 65,536 characters in length.
	//
	// example:
	//
	// Check the error logs and latency metrics of core services over the past 24 hours and output an inspection summary
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
	// (Reserved field. Not currently supported.) The iCalendar RRULE recurrence rule expression that complies with RFC 5545. The expression can be up to 1,024 characters in length.
	//
	// example:
	//
	// FREQ=WEEKLY;BYDAY=MO,WE,FR;BYHOUR=9;BYMINUTE=0
	Rrule *string `json:"rrule,omitempty" xml:"rrule,omitempty"`
	// (Reserved field. Not currently supported.) Specifies whether to trigger an execution immediately after creation or enablement. Do not use this field.
	RunImmediately *bool `json:"runImmediately,omitempty" xml:"runImmediately,omitempty"`
	// (Reserved field. Not currently supported.) The scheduling time zone. The format is ±HHMM. Default value: +0800.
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
	// (Reserved field. Not currently supported.) The custom variable key-value pairs passed to the blueprint task. The variables are specified as a JSON object where values are strings.
	//
	// example:
	//
	// {"workspace":"default-workspace","env":"prod"}
	Variables map[string]interface{} `json:"variables,omitempty" xml:"variables,omitempty"`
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
	// The execution instruction (prompt) passed to the digital employee when the task is triggered. The prompt can be up to 65,536 characters in length.
	//
	// example:
	//
	// Check the error logs and latency metrics of core services over the past 24 hours and output an inspection summary
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
	// Reserved field. Not currently supported. Specifies whether to trigger an execution immediately after creation or enablement. Do not use this field.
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
	// The concurrent control policy for event triggers. Valid values:
	//
	// - skip: If set to skip, the current trigger is skipped when the number of tasks that execute concurrently reaches maxConcurrency.
	//
	// - queue: If set to queue, tasks are not currently queued and are processed as direct triggers.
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
	// The name of the Simple Log Service (SLS) Logstore to which the event source belongs. This field must be specified together with project.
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
	// The name of the Simple Log Service (SLS) project to which the event source belongs. This field must be specified together with logstore.
	//
	// example:
	//
	// ops-log-project
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// The execution instruction (prompt) passed to the digital employee when the task is triggered. The prompt can be up to 65,536 characters in length.
	//
	// example:
	//
	// Check the error logs and latency metrics of core services over the past 24 hours and output an inspection summary
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
	// The Search Processing Language (SPL) statement for event filtering. The statement must start with an asterisk (*) and use pipe filtering (for example, 	- | where level = \"ERROR\"). If left empty, all events are forwarded.
	//
	// example:
	//
	// 	- | where level = \"ERROR\"
	Spl *string `json:"spl,omitempty" xml:"spl,omitempty"`
	// The task timeout period in seconds. Valid values: 60 to 7200. Default value: 3600. Automatic event triggers currently do not cancel tasks based on this timeout value. This value is only used to check the time window for incomplete tasks when manually triggered through RunMissionTask.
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
	// The name of the observability workspace to which the monitored events belong. Specify either this field or project/logstore, or use them in combination.
	//
	// example:
	//
	// default-workspace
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
	// Reserved field. Not currently supported. The maximum credit quota for the mission. Currently, this value is only saved and displayed, and does not trigger quota interception. Do not rely on this field.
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
	// Specifies whether to enable a login-free sharing link for task report artifacts.
	EnableShareToken *bool `json:"enableShareToken,omitempty" xml:"enableShareToken,omitempty"`
	// The JSON string for model configuration. Supports specifying provider and modelId (which must be provided in pairs), as well as inference parameters such as temperature, maxTokens, contextWindow, enableThinking, thinkingBudget, preserveThinking, and reasoningEffort.
	//
	// example:
	//
	// {"provider":"qwen","modelId":"qwen3-max","temperature":0.3}
	ModelConfig *string `json:"modelConfig,omitempty" xml:"modelConfig,omitempty"`
	// The execution plan description of the mission in Markdown text. This field is optional. If configured, it is used to guide task execution. If not empty, the length must be 256 to 40,960 bytes.
	//
	// example:
	//
	// # Daily inspection plan
	//
	// 1. Check the error rate and latency changes of core services in the target workspace over the past 24 hours.
	//
	// 2. Summarize anomaly alerting and locate the root cause, generate an inspection report, and send it to the notification channel.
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
	// Reserved field. This field is not currently supported. The voice notification channel is currently disabled. Do not use this field.
	Call []*string `json:"call,omitempty" xml:"call,omitempty" type:"Repeated"`
	// The notification recipient mapping grouped by IM platform identifier (lowercase; supported values: dingtalk, feishu, lark, wecom, slack, and msteams).
	Connector map[string][]*MissionConnectorTarget `json:"connector,omitempty" xml:"connector,omitempty"`
	// Reserved field. This field is not currently supported. The contact group notification channel is not currently active. Do not use this field.
	ContactGroup []*string `json:"contactGroup,omitempty" xml:"contactGroup,omitempty" type:"Repeated"`
	// The list of CloudMonitor DingTalk chatbot IDs.
	Dingtalk []*string `json:"dingtalk,omitempty" xml:"dingtalk,omitempty" type:"Repeated"`
	// The list of CloudMonitor contact IDs (the contacts must have email addresses configured).
	Email []*string `json:"email,omitempty" xml:"email,omitempty" type:"Repeated"`
	// The list of CloudMonitor Lark bot IDs.
	Feishu []*string `json:"feishu,omitempty" xml:"feishu,omitempty" type:"Repeated"`
	// The list of CloudMonitor Slack bot IDs.
	Slack []*string `json:"slack,omitempty" xml:"slack,omitempty" type:"Repeated"`
	// The list of CloudMonitor contact IDs (the contacts must have phone numbers configured).
	Sms []*string `json:"sms,omitempty" xml:"sms,omitempty" type:"Repeated"`
	// The list of CloudMonitor custom alert webhook IDs.
	Webhook []*string `json:"webhook,omitempty" xml:"webhook,omitempty" type:"Repeated"`
	// The list of CloudMonitor WeCom bot IDs.
	Wechat []*string `json:"wechat,omitempty" xml:"wechat,omitempty" type:"Repeated"`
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
	// The human-in-the-loop (HIL) interactive card recipient mapping grouped by IM platform identifier (lowercase; supported values: dingtalk, feishu, lark, wecom, slack, and msteams).
	HilChannels map[string][]*MissionConnectorTarget `json:"hilChannels,omitempty" xml:"hilChannels,omitempty"`
	// The ID of the region associated with the notification policy. This parameter must be specified together with the workspace parameter.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The name of the observability workspace associated with the notification policy. This parameter must be specified together with the region parameter.
	//
	// example:
	//
	// default-workspace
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
