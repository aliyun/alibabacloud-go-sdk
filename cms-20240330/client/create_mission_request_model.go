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
	// The execution blueprint of the long-term mission. You can configure Cron schedules or event triggers. Omit the calendar schedule configuration or pass an empty list.
	Blueprint *CreateMissionRequestBlueprint `json:"blueprint,omitempty" xml:"blueprint,omitempty" type:"Struct"`
	// The runtime configuration of the long-term mission, including the execution plan, model parameters, and custom configurations.
	Configuration *CreateMissionRequestConfiguration `json:"configuration,omitempty" xml:"configuration,omitempty" type:"Struct"`
	// The description of the long-term mission.
	//
	// example:
	//
	// Checks the service error rate daily and summarizes exceptions
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The name of the digital employee responsible for executing the long-term mission. The system verifies that the digital employee is in an available state during creation.
	//
	// This parameter is required.
	//
	// example:
	//
	// test-employee
	DigitalEmployeeName *string `json:"digitalEmployeeName,omitempty" xml:"digitalEmployeeName,omitempty"`
	// The display name of the long-term mission in the user interface.
	//
	// example:
	//
	// Daily service inspection
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The enabled status of the long-term task. When using an event-triggered blueprint, the task in the creation request must be enabled.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The name of the long-term mission, used to identify the mission. It must start with a lowercase letter or a digit, and can contain lowercase letters, digits, hyphens, and underscores. Maximum length: 64 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// daily-check
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The notification target configuration for a long-term task, including target identifiers for each channel and IM Connector receiving targets.
	Notification *CreateMissionRequestNotification `json:"notification,omitempty" xml:"notification,omitempty" type:"Struct"`
	// The notification policy for the long-term task. You can associate it with the region of a workspace and set the recipients for human-in-the-loop notifications.
	NotificationPolicy *CreateMissionRequestNotificationPolicy `json:"notificationPolicy,omitempty" xml:"notificationPolicy,omitempty" type:"Struct"`
	// The custom key-value pairs at the long-term task level. Use a JSON object with string values. You can configure workspace or project to specify the observability context.
	//
	// example:
	//
	// {"reportFormat":"summary","Message":"api success","source":"console"}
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
	// The reserved list of calendar schedule blueprints. When creating a mission, omit this field or pass an empty list. Non-empty lists will be rejected. Sub-field examples are provided to demonstrate the format of the reserved model.
	Calendar []*CreateMissionRequestBlueprintCalendar `json:"calendar,omitempty" xml:"calendar,omitempty" type:"Repeated"`
	// The list of execution blueprints triggered by Cron expressions.
	Cron []*CreateMissionRequestBlueprintCron `json:"cron,omitempty" xml:"cron,omitempty" type:"Repeated"`
	// The list of execution blueprints triggered by events from an observability workspace or logstore.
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
	// The concurrent execution policy of the calendar blueprint. Reserved field. Omit calendar when creating a task.
	//
	// example:
	//
	// skip
	ConcurrencyPolicy *string `json:"concurrencyPolicy,omitempty" xml:"concurrencyPolicy,omitempty"`
	// The trigger delay for the calendar schedule. Reserved field. Omit calendar when creating a task.
	//
	// example:
	//
	// 60
	Delay *int32 `json:"delay,omitempty" xml:"delay,omitempty"`
	// The description of the calendar blueprint. Reserved field. Omit calendar when creating a task.
	//
	// example:
	//
	// Summarizes the error rate of core services daily
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The display name of the calendar blueprint. Reserved field. Omit calendar when creating a task.
	//
	// example:
	//
	// Calendar inspection
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The identifier of the calendar blueprint. Reserved field. Omit calendar when creating a task.
	//
	// example:
	//
	// calendar-daily-check
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The scheduling priority of the calendar blueprint. Reserved field. Omit calendar when creating a task.
	//
	// example:
	//
	// 2
	Priority *int32 `json:"priority,omitempty" xml:"priority,omitempty"`
	// The execution instruction intended for the digital employee upon a calendar trigger. Reserved field. Omit calendar when creating a task.
	//
	// example:
	//
	// Check the error logs of core services and summarize exceptions
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
	// The recurrence rule expression for the calendar schedule. Reserved field. Omit calendar when creating a task.
	//
	// example:
	//
	// FREQ=DAILY
	Rrule *string `json:"rrule,omitempty" xml:"rrule,omitempty"`
	// The immediate trigger flag for the calendar schedule. Reserved field. Omit calendar when creating a task.
	RunImmediately *bool `json:"runImmediately,omitempty" xml:"runImmediately,omitempty"`
	// The time zone for the calendar schedule. Reserved field. Omit calendar when creating a task.
	//
	// example:
	//
	// +0800
	TimeZone *string `json:"timeZone,omitempty" xml:"timeZone,omitempty"`
	// The task timeout setting for the calendar blueprint, in seconds. Reserved field. Omit calendar when creating a task.
	//
	// example:
	//
	// 600
	TimeoutSeconds *int32 `json:"timeoutSeconds,omitempty" xml:"timeoutSeconds,omitempty"`
	// The task variables for the calendar blueprint. Reserved field. Omit calendar when creating a task.
	//
	// example:
	//
	// {"reportFormat":"summary"}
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
	// The processing policy when the previous run is still executing upon a Cron trigger. skip indicates skipping the current run, and queue indicates queuing the current run.
	//
	// example:
	//
	// skip
	ConcurrencyPolicy *string `json:"concurrencyPolicy,omitempty" xml:"concurrencyPolicy,omitempty"`
	// The Cron expression that controls the trigger time.
	//
	// example:
	//
	// 0 9 	- 	- *
	CronExpression *string `json:"cronExpression,omitempty" xml:"cronExpression,omitempty"`
	// The additional waiting time from the scheduled trigger time, in seconds.
	//
	// example:
	//
	// 1
	Delay *int32 `json:"delay,omitempty" xml:"delay,omitempty"`
	// The description of the Cron blueprint.
	//
	// example:
	//
	// Checks the service error rate on a daily schedule
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The display name of the Cron blueprint.
	//
	// example:
	//
	// Daily scheduled inspection
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The unique identifier of the Cron blueprint in the current mission.
	//
	// example:
	//
	// daily-cron
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The scheduling priority of the Cron task.
	//
	// example:
	//
	// 2
	Priority *int32 `json:"priority,omitempty" xml:"priority,omitempty"`
	// The execution instruction passed to the digital employee after the scheduled trigger.
	//
	// example:
	//
	// Summarize service errors from the past day and highlight abnormal trends
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
	// Specifies whether the Cron schedule requests an immediate execution.
	RunImmediately *bool `json:"runImmediately,omitempty" xml:"runImmediately,omitempty"`
	// The UTC offset used to interpret the Cron expression, in the format of ±HHMM.
	//
	// example:
	//
	// +0800
	TimeZone *string `json:"timeZone,omitempty" xml:"timeZone,omitempty"`
	// The execution timeout setting for a single Cron task, in seconds. Valid values: 60 to 7200.
	//
	// example:
	//
	// 60
	TimeoutSeconds *int32 `json:"timeoutSeconds,omitempty" xml:"timeoutSeconds,omitempty"`
	// The custom key-value pairs passed to the Cron blueprint task. Use a JSON object with string values.
	//
	// example:
	//
	// {"reportFormat":"summary"}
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
	// The concurrency control policy for event triggers. skip indicates skipping the current trigger when maxConcurrency is reached.
	//
	// example:
	//
	// skip
	ConcurrencyPolicy *string `json:"concurrencyPolicy,omitempty" xml:"concurrencyPolicy,omitempty"`
	// The waiting time to aggregate subsequent events after the first event enters the pending state, in seconds.
	//
	// example:
	//
	// 60
	DebounceSeconds *int32 `json:"debounceSeconds,omitempty" xml:"debounceSeconds,omitempty"`
	// The description of the event blueprint.
	//
	// example:
	//
	// Summarizes service exceptions when error logs are received
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The display name of the event blueprint.
	//
	// example:
	//
	// Error log analysis
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The unique identifier of the event blueprint in the current mission.
	//
	// example:
	//
	// error-event
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The name of the Simple Log Service Logstore that serves as the event source. Specify this parameter together with project.
	//
	// example:
	//
	// test-logstore
	Logstore *string `json:"logstore,omitempty" xml:"logstore,omitempty"`
	// The maximum number of tasks allowed to execute concurrently for the same event blueprint.
	//
	// example:
	//
	// 10
	MaxConcurrency *int32 `json:"maxConcurrency,omitempty" xml:"maxConcurrency,omitempty"`
	// The scheduling priority of the event task.
	//
	// example:
	//
	// 3
	Priority *int32 `json:"priority,omitempty" xml:"priority,omitempty"`
	// The name of the Simple Log Service project to which the event source logstore belongs. Specify this parameter together with logstore.
	//
	// example:
	//
	// test-project
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// The execution instruction passed to the digital employee after the event is triggered.
	//
	// example:
	//
	// Analyze the received error logs and provide an exception summary
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
	// The SPL filter expression executed before event forwarding. It must start with an asterisk (*), and you can use pipes to add filter conditions. If left empty, all events are forwarded.
	//
	// example:
	//
	// 	- | where level = \"ERROR\"
	Spl *string `json:"spl,omitempty" xml:"spl,omitempty"`
	// The task execution timeout setting, in seconds. Valid values: 60 to 7200. For manual triggers, this value is used to calculate the time window for checking incomplete tasks.
	//
	// example:
	//
	// 600
	TimeoutSeconds *int32 `json:"timeoutSeconds,omitempty" xml:"timeoutSeconds,omitempty"`
	// The custom key-value pairs passed to the event blueprint task. Use a JSON object with string values.
	//
	// example:
	//
	// {"reportFormat":"summary"}
	Variables map[string]interface{} `json:"variables,omitempty" xml:"variables,omitempty"`
	// The name of the observability workspace for the event source. If project and logstore are not specified, provide workspace.
	//
	// example:
	//
	// ws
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
	// The reserved credit quota configuration. The entered integer will be saved.
	//
	// example:
	//
	// 99
	Credits *int32 `json:"credits,omitempty" xml:"credits,omitempty"`
	// The user-defined runtime configuration. Pass a JSON object with string values. The system saves the configuration content.
	//
	// example:
	//
	// {"reportLanguage":"zh-CN"}
	CustomConfig map[string]interface{} `json:"customConfig,omitempty" xml:"customConfig,omitempty"`
	// Specifies whether to enable a login-free sharing link for task report artifacts.
	EnableShareToken *bool `json:"enableShareToken,omitempty" xml:"enableShareToken,omitempty"`
	// The JSON string for model configuration. When specifying a model, provide both provider and modelId. Alternatively, you can provide only inference parameters such as temperature.
	//
	// example:
	//
	// {"temperature":0.3}
	ModelConfig *string `json:"modelConfig,omitempty" xml:"modelConfig,omitempty"`
	// The plan description that guides task execution. Markdown is supported. If not empty, provide 256 to 40,960 bytes.
	//
	// example:
	//
	// # Daily inspection plan
	//
	// 1. Summarize the error rate, request latency, and availability of core services over the past day, and list the time periods when exceptions occurred by service.
	//
	// 2. Verify the impact scope of exceptions based on monitoring trends and corresponding logs, and record confirmed phenomena and information that requires further investigation.
	//
	// 3. Compile the inspection summary, write the findings, involved services, and subsequent investigation items into the report, and send the summary through the configured notification channels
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
	// The list of voice notification targets. Omit this configuration when creating a task.
	Call []*string `json:"call,omitempty" xml:"call,omitempty" type:"Repeated"`
	// The IM Connector notification targets.
	//
	// example:
	//
	// {"slack":[{"id":"U0DEMO001","targetType":"user"}]}
	Connector map[string][]*MissionConnectorTarget `json:"connector,omitempty" xml:"connector,omitempty"`
	// The list of contact group notification targets. Omit this configuration when creating a task.
	ContactGroup []*string `json:"contactGroup,omitempty" xml:"contactGroup,omitempty" type:"Repeated"`
	// The list of notification targets for the DingTalk channel.
	Dingtalk []*string `json:"dingtalk,omitempty" xml:"dingtalk,omitempty" type:"Repeated"`
	// The list of notification targets for the email channel.
	Email []*string `json:"email,omitempty" xml:"email,omitempty" type:"Repeated"`
	// The list of notification targets for the Lark channel.
	Feishu []*string `json:"feishu,omitempty" xml:"feishu,omitempty" type:"Repeated"`
	// The list of notification targets for the Slack channel.
	Slack []*string `json:"slack,omitempty" xml:"slack,omitempty" type:"Repeated"`
	// The list of notification targets for the text message channel.
	Sms []*string `json:"sms,omitempty" xml:"sms,omitempty" type:"Repeated"`
	// The list of notification targets for the webhook channel.
	Webhook []*string `json:"webhook,omitempty" xml:"webhook,omitempty" type:"Repeated"`
	// The list of notification targets for the WeCom channel.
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
	// The HIL IM notification channels.
	//
	// example:
	//
	// {"slack":[{"id":"U0DEMO001","targetType":"user"}]}
	HilChannels map[string][]*MissionConnectorTarget `json:"hilChannels,omitempty" xml:"hilChannels,omitempty"`
	// The region ID associated with the notification policy. This must be specified when configuring a workspace.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The name of the observability workspace associated with the notification policy. This must be specified when configuring a region.
	//
	// example:
	//
	// test_workspace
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
