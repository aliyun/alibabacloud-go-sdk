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
	// The execution blueprint for long-running tasks. You can configure cron-based scheduled triggers and event triggers. When this parameter is specified, the blueprints are updated based on the submitted list, and existing blueprints retain their original trigger types.
	Blueprint *UpdateMissionRequestBlueprint `json:"blueprint,omitempty" xml:"blueprint,omitempty" type:"Struct"`
	// The runtime configuration of the mission, including the execution plan, model configuration, and custom configuration. Omitted configuration sub-fields retain their original values.
	Configuration *UpdateMissionRequestConfiguration `json:"configuration,omitempty" xml:"configuration,omitempty" type:"Struct"`
	// The description of the mission, which can summarize the mission objectives and inspection content.
	//
	// example:
	//
	// Check the error rate and response latency of core services every hour, and summarize exceptions
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The name of the digital employee currently bound to the mission. Enter the original bound name to retain the binding during the update.
	//
	// This parameter is required.
	//
	// example:
	//
	// test-employee
	DigitalEmployeeName *string `json:"digitalEmployeeName,omitempty" xml:"digitalEmployeeName,omitempty"`
	// The display name of the mission.
	//
	// example:
	//
	// Hourly service inspection
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The enabled status of the long-term task. Set to `true` to enable or `false` to disable. The settings are synchronized to the subordinate blueprints. If omitted, the existing enabled status is retained.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The notification settings for long-term nodes. You can specify CloudMonitor Notification Recipient IDs and the accept targets of instant messaging connectors.
	Notification *UpdateMissionRequestNotification `json:"notification,omitempty" xml:"notification,omitempty" type:"Struct"`
	// The notification policy for long-term nodes, including the routing region, workspace, and instant messaging notification channels for human-in-the-loop (HIL) interventions.
	NotificationPolicy *UpdateMissionRequestNotificationPolicy `json:"notificationPolicy,omitempty" xml:"notificationPolicy,omitempty" type:"Struct"`
	// The custom variables at the long-term task level. Represented as a JSON object, where variable values are strings. The original variables of the task are retained during updates.
	//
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
	// The reserved list of calendar scheduling blueprints. Passing a non-empty list returns `400 NotSupported`. Omit this field when updating through this operation.
	Calendar []*UpdateMissionRequestBlueprintCalendar `json:"calendar,omitempty" xml:"calendar,omitempty" type:"Repeated"`
	// The list of blueprints executed on a schedule based on cron expressions. Each blueprint configures the execution content and scheduling parameters for the scheduled trigger.
	Cron []*UpdateMissionRequestBlueprintCron `json:"cron,omitempty" xml:"cron,omitempty" type:"Repeated"`
	// The list of blueprints triggered by logs or workspace events. Each blueprint can specify the event source, filter conditions, and execution content.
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
	// Reserved. The concurrent execution policy of the calendar-triggered blueprint.
	//
	// example:
	//
	// skip
	ConcurrencyPolicy *string `json:"concurrencyPolicy,omitempty" xml:"concurrencyPolicy,omitempty"`
	// Reserved. The trigger delay for the calendar schedule, in seconds.
	//
	// example:
	//
	// 60
	Delay *int32 `json:"delay,omitempty" xml:"delay,omitempty"`
	// Reserved. The description of the calendar-triggered blueprint.
	//
	// example:
	//
	// Summarize the error rate of core services every day
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// Reserved. The display name of the calendar-triggered blueprint.
	//
	// example:
	//
	// Calendar inspection
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// Reserved. The unique identifier of the calendar-triggered blueprint in the mission.
	//
	// example:
	//
	// calendar-daily-check
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// Reserved. The scheduling priority of the calendar-triggered blueprint.
	//
	// example:
	//
	// 2
	Priority *int32 `json:"priority,omitempty" xml:"priority,omitempty"`
	// Reserved. The execution instruction passed to the digital employee when the calendar trigger fires.
	//
	// example:
	//
	// Check the error logs of core services and summarize exceptions
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
	// Reserved. The iCalendar recurrence rule expression for the calendar trigger.
	//
	// example:
	//
	// FREQ=DAILY
	Rrule *string `json:"rrule,omitempty" xml:"rrule,omitempty"`
	// Reserved. The switch for immediate triggering of the calendar schedule.
	RunImmediately *bool `json:"runImmediately,omitempty" xml:"runImmediately,omitempty"`
	// Reserved. The time zone offset for the calendar schedule, in the `±HHMM` format.
	//
	// example:
	//
	// +0800
	TimeZone *string `json:"timeZone,omitempty" xml:"timeZone,omitempty"`
	// Reserved. The execution timeout setting for a single calendar schedule, in seconds.
	//
	// example:
	//
	// 600
	TimeoutSeconds *int32 `json:"timeoutSeconds,omitempty" xml:"timeoutSeconds,omitempty"`
	// Reserved. The custom variables passed to the calendar blueprint. Use a JSON object to represent the variables, where the values are strings.
	//
	// example:
	//
	// {"reportFormat":"summary"}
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
	// The concurrent execution policy when cron triggers overlap. `skip` indicates skipping the current trigger, and `queue` indicates queuing.
	//
	// example:
	//
	// queue
	ConcurrencyPolicy *string `json:"concurrencyPolicy,omitempty" xml:"concurrencyPolicy,omitempty"`
	// The cron expression used to specify the trigger time of the blueprint.
	//
	// example:
	//
	// 0 	- 	- 	- *
	CronExpression *string `json:"cronExpression,omitempty" xml:"cronExpression,omitempty"`
	// The trigger delay for the cron schedule, in seconds.
	//
	// example:
	//
	// 1
	Delay *int32 `json:"delay,omitempty" xml:"delay,omitempty"`
	// The description of the cron-based blueprint.
	//
	// example:
	//
	// Summarize the error logs of core services every hour
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The display name of the cron-based blueprint.
	//
	// example:
	//
	// Hourly service inspection
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The identifier of the cron-based blueprint. The blueprint identifier must be unique within the same mission.
	//
	// example:
	//
	// cron-hourly-check
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The scheduling priority of the cron-triggered task.
	//
	// example:
	//
	// 2
	Priority *int32 `json:"priority,omitempty" xml:"priority,omitempty"`
	// The execution instruction passed to the digital employee when the cron trigger fires.
	//
	// example:
	//
	// Summarize the service error logs from the last hour and output an exception summary
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
	// The reserved switch for immediate triggering. Omit this field in the current call.
	RunImmediately *bool `json:"runImmediately,omitempty" xml:"runImmediately,omitempty"`
	// The time zone offset used for the cron expression, in the `±HHMM` format.
	//
	// example:
	//
	// +0800
	TimeZone *string `json:"timeZone,omitempty" xml:"timeZone,omitempty"`
	// The execution timeout duration for a single cron task, in seconds. Valid values: 60 to 7200.
	//
	// example:
	//
	// 60
	TimeoutSeconds *int32 `json:"timeoutSeconds,omitempty" xml:"timeoutSeconds,omitempty"`
	// The custom variables passed to the cron task. Use a JSON object to represent the variables, where the values are strings.
	//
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
	// The concurrency policy for event triggers. `skip` skips the current trigger when the concurrency limit is reached. `queue` directly attempts to trigger in the current implementation.
	//
	// example:
	//
	// skip
	ConcurrencyPolicy *string `json:"concurrencyPolicy,omitempty" xml:"concurrencyPolicy,omitempty"`
	// The aggregation debounce window for events, in seconds. Events within the window are aggregated before triggering a task.
	//
	// example:
	//
	// 60
	DebounceSeconds *int32 `json:"debounceSeconds,omitempty" xml:"debounceSeconds,omitempty"`
	// The description of the event-triggered blueprint.
	//
	// example:
	//
	// Generate an analysis summary when an error event occurs in core services
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The display name of the event-triggered blueprint.
	//
	// example:
	//
	// Service error event analysis
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The identifier of the event-triggered blueprint. The blueprint identifier must be unique within the same mission.
	//
	// example:
	//
	// event-error-check
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The name of the SLS Logstore for the custom event source, provided in pairs with `project`. The original Logstore is retained when updating an existing event blueprint.
	//
	// example:
	//
	// test-logstore
	Logstore *string `json:"logstore,omitempty" xml:"logstore,omitempty"`
	// The maximum number of concurrent tasks allowed for the event blueprint under the `skip` policy. New triggers are skipped when this concurrency limit is reached.
	//
	// example:
	//
	// 10
	MaxConcurrency *int32 `json:"maxConcurrency,omitempty" xml:"maxConcurrency,omitempty"`
	// The scheduling priority of the event-triggered task.
	//
	// example:
	//
	// 3
	Priority *int32 `json:"priority,omitempty" xml:"priority,omitempty"`
	// The name of the Simple Log Service (SLS) project for the custom event source, provided in pairs with `logstore`. The original project is retained when updating an existing event blueprint.
	//
	// example:
	//
	// test-project
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// The execution instruction passed to the digital employee when the event trigger fires.
	//
	// example:
	//
	// Analyze the matched error events, and summarize the impact scope and recommended handling steps
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
	// The Search Processing Language (SPL) filter statement for the event source, executed before triggering the digital employee. Use `*` as the input, followed by pipeline filter conditions. If left empty, all events are forwarded.
	//
	// example:
	//
	// 	- | where stage = \"ResponseStarted\"
	Spl *string `json:"spl,omitempty" xml:"spl,omitempty"`
	// The timeout setting for the event blueprint, in seconds. Valid values: 60 to 7200. It is used to check unfinished tasks during manual triggering.
	//
	// example:
	//
	// 600
	TimeoutSeconds *int32 `json:"timeoutSeconds,omitempty" xml:"timeoutSeconds,omitempty"`
	// The custom variables passed to the event task. Use a JSON object to represent the variables, where the values are strings.
	//
	// example:
	//
	// {"region":"cn-hangzhou"}
	Variables map[string]interface{} `json:"variables,omitempty" xml:"variables,omitempty"`
	// The name of the CloudMonitor workspace where the default event source is located. This can be omitted when using a custom `project` and `logstore`. The original workspace is retained when updating an existing default event source.
	//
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
	// The reserved credit limit for the mission. Currently, this configuration is only saved and echoed back.
	//
	// example:
	//
	// 99
	Credits *int32 `json:"credits,omitempty" xml:"credits,omitempty"`
	// The custom configuration of the mission. Use a JSON object to represent the configuration, where the values are strings. The service saves and returns the submitted configuration content.
	//
	// example:
	//
	// {"reportLanguage":"zh-CN"}
	CustomConfig map[string]interface{} `json:"customConfig,omitempty" xml:"customConfig,omitempty"`
	// Specifies whether to enable the login-free sharing link for task report artifacts. Set to `true` to enable, or `false` to disable.
	EnableShareToken *bool `json:"enableShareToken,omitempty" xml:"enableShareToken,omitempty"`
	// The model configuration, passed as a serialized JSON object string. When setting the model, both `provider` and `modelId` must be provided. You can also set only supported inference parameters such as `temperature`.
	//
	// example:
	//
	// {"temperature":0.3}
	ModelConfig *string `json:"modelConfig,omitempty" xml:"modelConfig,omitempty"`
	// The Markdown plan that guides the execution of the mission. When not empty, the length must be 256 to 40,960 bytes.
	//
	// example:
	//
	// # Hourly service inspection
	//
	// 1. Check the error rate, request volume, and response latency of core services in the current workspace every hour. Compare the results with the previous hour, and record the service names with significant changes and the time of occurrence.
	//
	// 2. View the error logs during the abnormal period, and summarize the error types and counts by service. Compare with the alerts during the same period, explain which alerts correspond to the exceptions in the logs, and highlight phenomena that require further verification.
	//
	// 3. Output the inspection report for this session, specifying the observation time range, main findings, and follow-up items. Send the report to the notification recipients bound to the node. If the core metrics remain stable, record the inspection scope and check time in the report.
	//
	// 4. Specify the data source and observation time window in the report, and attach log search conditions for easy review. Sort by impact scope, prioritizing exceptions that require confirmation by on-duty personnel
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
	// The reserved list of Notification Recipient IDs for voice call notifications. Omit this channel when you invoke the operation.
	Call []*string `json:"call,omitempty" xml:"call,omitempty" type:"Repeated"`
	// The IM connector notification targets.
	//
	// example:
	//
	// {"slack":[{"id":"C0DEMO12345","targetType":"group","displayName":"Inspection Notification Group"}]}
	Connector map[string][]*MissionConnectorTarget `json:"connector,omitempty" xml:"connector,omitempty"`
	// The reserved list of Notification Recipient IDs for alert contact group notifications. Omit this channel when you invoke the operation.
	ContactGroup []*string `json:"contactGroup,omitempty" xml:"contactGroup,omitempty" type:"Repeated"`
	// The list of object IDs for CloudMonitor DingTalk chatbots.
	Dingtalk []*string `json:"dingtalk,omitempty" xml:"dingtalk,omitempty" type:"Repeated"`
	// The list of CloudMonitor contact IDs for email notifications. You must configure a valid email address for the contacts.
	Email []*string `json:"email,omitempty" xml:"email,omitempty" type:"Repeated"`
	// The list of object IDs for CloudMonitor Lark chatbots.
	Feishu []*string `json:"feishu,omitempty" xml:"feishu,omitempty" type:"Repeated"`
	// The list of object IDs for CloudMonitor Slack chatbots.
	Slack []*string `json:"slack,omitempty" xml:"slack,omitempty" type:"Repeated"`
	// The list of CloudMonitor contact IDs for text message notifications. You must configure a valid mobile phone number for the contacts.
	Sms []*string `json:"sms,omitempty" xml:"sms,omitempty" type:"Repeated"`
	// The list of object IDs for CloudMonitor custom alert webhooks.
	Webhook []*string `json:"webhook,omitempty" xml:"webhook,omitempty" type:"Repeated"`
	// The list of object IDs for CloudMonitor WeCom chatbots.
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
	// The HIL IM notification channels.
	//
	// example:
	//
	// {"slack":[{"id":"C0DEMO12345","targetType":"group","displayName":"Inspection Notification Group"}]}
	HilChannels map[string][]*MissionConnectorTarget `json:"hilChannels,omitempty" xml:"hilChannels,omitempty"`
	// The region ID associated with the notification policy. Provide this parameter in pairs with `workspace`.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The name of the CloudMonitor workspace associated with the notification policy. Provide this parameter in pairs with `region`.
	//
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
