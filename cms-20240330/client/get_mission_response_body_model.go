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
	// The scheduling blueprint configuration of the long-term task, grouped by Cron, calendar, and event triggers.
	Blueprint *GetMissionResponseBodyBlueprint `json:"blueprint,omitempty" xml:"blueprint,omitempty" type:"Struct"`
	// The runtime configuration of the long-term task, including the execution plan, model configuration, and user-defined configuration.
	Configuration *GetMissionResponseBodyConfiguration `json:"configuration,omitempty" xml:"configuration,omitempty" type:"Struct"`
	// The creation time of the long-term task, returned in the YYYY-MM-DD HH:mm:ss format.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mmZ
	//
	// example:
	//
	// 2026-06-01 08:00:00
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The description of the long-term task, which describes the task objectives and execution content.
	//
	// example:
	//
	// Periodically check the application error rate and response latency, and summarize anomalies
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The name of the digital employee associated with the long-term task.
	//
	// example:
	//
	// ops-bot
	DigitalEmployeeName *string `json:"digitalEmployeeName,omitempty" xml:"digitalEmployeeName,omitempty"`
	// The display name of the long-term task.
	//
	// example:
	//
	// Application health inspection
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The overall enabled status of the long-term task.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The name of the long-term task, which identifies the task within the associated account.
	//
	// example:
	//
	// m-plain
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The notification receiving configuration of the long-term task, including the CloudMonitor notification recipient IDs and IM connector receiving targets.
	Notification *GetMissionResponseBodyNotification `json:"notification,omitempty" xml:"notification,omitempty" type:"Struct"`
	// The notification policy configuration for the long-term task, including the associated region, workspace, and human-in-the-loop (HIL) notification channels.
	NotificationPolicy *GetMissionResponseBodyNotificationPolicy `json:"notificationPolicy,omitempty" xml:"notificationPolicy,omitempty" type:"Struct"`
	// The request ID of the query, used to trace the call record.
	//
	// example:
	//
	// 41A7F2BC-7C30-49A2-8E11-10AB32CD45EF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The last update time of the long-term task, returned in the YYYY-MM-DD HH:mm:ss format.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mmZ
	//
	// example:
	//
	// 2026-06-02 09:30:00
	UpdateTime *string `json:"updateTime,omitempty" xml:"updateTime,omitempty"`
	// The variable object at the long-term task level. The value is a string, such as the workspace or region used by the task.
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
	// The list of saved calendar scheduling blueprints, which use RRULE to describe recurrence rules.
	Calendar []*GetMissionResponseBodyBlueprintCalendar `json:"calendar,omitempty" xml:"calendar,omitempty" type:"Repeated"`
	// The list of blueprints that are triggered on a schedule by using Cron expressions.
	Cron []*GetMissionResponseBodyBlueprintCron `json:"cron,omitempty" xml:"cron,omitempty" type:"Repeated"`
	// The list of blueprints triggered by logs or events within the workspace.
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
	// The concurrent execution policy configuration saved for the calendar blueprint. Valid values: skip and queue.
	//
	// example:
	//
	// skip
	ConcurrencyPolicy *string `json:"concurrencyPolicy,omitempty" xml:"concurrencyPolicy,omitempty"`
	// The delay in seconds after the scheduled trigger time for the blueprint.
	//
	// example:
	//
	// 0
	Delay *int32 `json:"delay,omitempty" xml:"delay,omitempty"`
	// The description of the calendar blueprint, which describes the execution content of the blueprint.
	//
	// example:
	//
	// Periodically check the application health status according to calendar rules
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The display name of the calendar blueprint.
	//
	// example:
	//
	// Calendar health check
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// Indicates whether the calendar blueprint is enabled.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The unique identifier of the blueprint in the current long-term task.
	//
	// example:
	//
	// ca
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The scheduling priority configuration when the blueprint triggers an item.
	//
	// example:
	//
	// 1
	Priority *int32 `json:"priority,omitempty" xml:"priority,omitempty"`
	// The execution instructions provided to the digital employee when the blueprint triggers an item.
	//
	// example:
	//
	// Check the application health status and record anomalies
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
	// The iCalendar RRULE recurrence rule for calendar scheduling.
	//
	// example:
	//
	// FREQ=DAILY
	Rrule *string `json:"rrule,omitempty" xml:"rrule,omitempty"`
	// Indicates whether to execute the item immediately when the schedule is created or enabled.
	RunImmediately *bool `json:"runImmediately,omitempty" xml:"runImmediately,omitempty"`
	// The scheduling time zone of the blueprint, represented as a ±HHMM offset from UTC.
	//
	// example:
	//
	// +0800
	TimeZone *string `json:"timeZone,omitempty" xml:"timeZone,omitempty"`
	// The timeout configuration in seconds for a single item triggered by the blueprint.
	//
	// example:
	//
	// 120
	TimeoutSeconds *int32 `json:"timeoutSeconds,omitempty" xml:"timeoutSeconds,omitempty"`
	// The variable object passed to the item triggered by the blueprint, where both keys and values are strings.
	//
	// example:
	//
	// {"region":"cn-hangzhou"}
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
	// The concurrent execution policy of the blueprint. Valid values:
	//
	// - skip: Skips the current trigger if an item is already running.
	//
	// - queue: Queues the trigger for later execution.
	//
	// example:
	//
	// queue
	ConcurrencyPolicy *string `json:"concurrencyPolicy,omitempty" xml:"concurrencyPolicy,omitempty"`
	// The Cron expression used to determine the trigger time of the scheduled item.
	//
	// example:
	//
	// 0 	- 	- 	- *
	CronExpression *string `json:"cronExpression,omitempty" xml:"cronExpression,omitempty"`
	// The delay in seconds after the scheduled trigger time for the blueprint.
	//
	// example:
	//
	// 1
	Delay *int32 `json:"delay,omitempty" xml:"delay,omitempty"`
	// The description of the Cron blueprint, which describes the execution content of the blueprint.
	//
	// example:
	//
	// Check the application error logs and response latency every hour
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The display name of the Cron blueprint.
	//
	// example:
	//
	// Hourly health check
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// Indicates whether the Cron blueprint is enabled.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The unique identifier of the blueprint in the current long-term task.
	//
	// example:
	//
	// id1
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The scheduling priority configuration when the blueprint triggers an item.
	//
	// example:
	//
	// 2
	Priority *int32 `json:"priority,omitempty" xml:"priority,omitempty"`
	// The execution instructions provided to the digital employee when the blueprint triggers an item.
	//
	// example:
	//
	// Summarize application errors and slow requests from the past hour
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
	// Indicates whether to execute the item immediately when the schedule is created or enabled.
	RunImmediately *bool `json:"runImmediately,omitempty" xml:"runImmediately,omitempty"`
	// The scheduling time zone of the blueprint, represented as a ±HHMM offset from UTC.
	//
	// example:
	//
	// +0000
	TimeZone *string `json:"timeZone,omitempty" xml:"timeZone,omitempty"`
	// The timeout configuration in seconds for a single item triggered by the blueprint.
	//
	// example:
	//
	// 60
	TimeoutSeconds *int32 `json:"timeoutSeconds,omitempty" xml:"timeoutSeconds,omitempty"`
	// The variable object passed to the item triggered by the blueprint, where both keys and values are strings.
	//
	// example:
	//
	// {"k":"v"}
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
	// The concurrency control policy for event triggers. Valid values: skip and queue.
	//
	// example:
	//
	// skip
	ConcurrencyPolicy *string `json:"concurrencyPolicy,omitempty" xml:"concurrencyPolicy,omitempty"`
	// The window length in seconds used to aggregate events after the first event enters the waiting state.
	//
	// example:
	//
	// 60
	DebounceSeconds *int32 `json:"debounceSeconds,omitempty" xml:"debounceSeconds,omitempty"`
	// The description of the event blueprint, which describes the execution content of the blueprint.
	//
	// example:
	//
	// Aggregate application error events and generate anomaly analysis
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The display name of the event blueprint.
	//
	// example:
	//
	// Application alert analysis
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// Indicates whether the event blueprint is enabled.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The unique identifier of the blueprint in the current long-term task.
	//
	// example:
	//
	// e1
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The name of the Simple Log Service Logstore where the custom event source is located, paired with project.
	//
	// example:
	//
	// test-logstore
	Logstore *string `json:"logstore,omitempty" xml:"logstore,omitempty"`
	// The maximum number of event-triggered items allowed to run concurrently for the blueprint.
	//
	// example:
	//
	// 10
	MaxConcurrency *int32 `json:"maxConcurrency,omitempty" xml:"maxConcurrency,omitempty"`
	// The scheduling priority configuration when the blueprint triggers an item.
	//
	// example:
	//
	// 3
	Priority *int32 `json:"priority,omitempty" xml:"priority,omitempty"`
	// The name of the Simple Log Service project where the custom event source is located, paired with logstore.
	//
	// example:
	//
	// test-project
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// The execution instructions provided to the digital employee when the blueprint triggers an item.
	//
	// example:
	//
	// Analyze the aggregated application error events and provide troubleshooting clues
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
	// The SPL filtering statement executed before events enter the trigger log. It starts with 	- and can include filtering conditions added through pipes.
	//
	// example:
	//
	// 	- | where level = \"ERROR\"
	Spl *string `json:"spl,omitempty" xml:"spl,omitempty"`
	// The timeout configuration in seconds for the event blueprint. When triggered manually, it is used to check whether there are unfinished items within the specified time.
	//
	// example:
	//
	// 600
	TimeoutSeconds *int32 `json:"timeoutSeconds,omitempty" xml:"timeoutSeconds,omitempty"`
	// The variable object passed to the item triggered by the blueprint, where both keys and values are strings.
	//
	// example:
	//
	// {"region":"cn-hangzhou"}
	Variables map[string]interface{} `json:"variables,omitempty" xml:"variables,omitempty"`
	// The name of the observability workspace associated with the event blueprint, returned with the blueprint if configured.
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
	// The reserved credit limit for the long-term task, echoed according to the saved configuration value.
	//
	// example:
	//
	// 42
	Credits *int32 `json:"credits,omitempty" xml:"credits,omitempty"`
	// The user-defined extended configuration object, where all values are strings.
	//
	// example:
	//
	// {"reportLanguage":"zh-CN"}
	CustomConfig map[string]interface{} `json:"customConfig,omitempty" xml:"customConfig,omitempty"`
	// Indicates whether to enable a login-free sharing link for task report artifacts.
	EnableShareToken *bool `json:"enableShareToken,omitempty" xml:"enableShareToken,omitempty"`
	// The model configuration, returned as a JSON string. When a model is specified, provider and modelId appear in pairs.
	//
	// example:
	//
	// {"temperature":0.3}
	ModelConfig *string `json:"modelConfig,omitempty" xml:"modelConfig,omitempty"`
	// The execution plan of the long-term task, returned as Markdown text.
	//
	// example:
	//
	// # Application health inspection plan
	//
	// 1. Query the application error logs, request volume, and response latency in the task workspace over the past hour, and record the services with anomalies.
	//
	// 2. Compare the anomalies with the time series metrics in the same time period to organize the occurrence time, impact scope, and locating clues.
	//
	// 3. Summarize the inspection results and generate an inspection report, and send it to the notification recipients configured for this task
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
	// Reserved field. The list of IDs of voice notification recipients.
	Call []*string `json:"call,omitempty" xml:"call,omitempty" type:"Repeated"`
	// The IM connector notification targets.
	//
	// example:
	//
	// {"slack":[{"id":"C01EXAMPLE1","displayName":"On-call notification group","targetType":"group"}]}
	Connector map[string][]*MissionConnectorTarget `json:"connector,omitempty" xml:"connector,omitempty"`
	// Reserved field. The list of IDs of CloudMonitor contact groups.
	ContactGroup []*string `json:"contactGroup,omitempty" xml:"contactGroup,omitempty" type:"Repeated"`
	// The list of CloudMonitor DingTalk chatbot IDs.
	Dingtalk []*string `json:"dingtalk,omitempty" xml:"dingtalk,omitempty" type:"Repeated"`
	// The list of IDs of CloudMonitor contacts configured with email addresses.
	Email []*string `json:"email,omitempty" xml:"email,omitempty" type:"Repeated"`
	// The list of IDs of CloudMonitor Lark chatbots.
	Feishu []*string `json:"feishu,omitempty" xml:"feishu,omitempty" type:"Repeated"`
	// The list of CloudMonitor Slack bot IDs.
	Slack []*string `json:"slack,omitempty" xml:"slack,omitempty" type:"Repeated"`
	// The list of IDs of CloudMonitor contacts configured with phone numbers.
	Sms []*string `json:"sms,omitempty" xml:"sms,omitempty" type:"Repeated"`
	// The list of IDs of CloudMonitor custom webhook objects.
	Webhook []*string `json:"webhook,omitempty" xml:"webhook,omitempty" type:"Repeated"`
	// The list of CloudMonitor WeCom bot IDs.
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
	// The HIL IM notification channels.
	//
	// example:
	//
	// {"slack":[{"id":"C02EXAMPLE2","displayName":"On-call confirmation group","targetType":"group"}]}
	HilChannels map[string][]*MissionConnectorTarget `json:"hilChannels,omitempty" xml:"hilChannels,omitempty"`
	// The ID of the region associated with the notification policy, paired with workspace.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The name of the observability workspace associated with the notification policy, paired with region.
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
