// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyScheduledTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *ModifyScheduledTaskRequest
	GetDescription() *string
	SetEnabled(v bool) *ModifyScheduledTaskRequest
	GetEnabled() *bool
	SetFrequency(v string) *ModifyScheduledTaskRequest
	GetFrequency() *string
	SetInspectionItems(v string) *ModifyScheduledTaskRequest
	GetInspectionItems() *string
	SetInstanceIds(v string) *ModifyScheduledTaskRequest
	GetInstanceIds() *string
	SetName(v string) *ModifyScheduledTaskRequest
	GetName() *string
	SetReportLanguage(v string) *ModifyScheduledTaskRequest
	GetReportLanguage() *string
	SetScheduledId(v string) *ModifyScheduledTaskRequest
	GetScheduledId() *string
	SetStartTime(v string) *ModifyScheduledTaskRequest
	GetStartTime() *string
	SetTemplateId(v string) *ModifyScheduledTaskRequest
	GetTemplateId() *string
	SetTimeRange(v string) *ModifyScheduledTaskRequest
	GetTimeRange() *string
}

type ModifyScheduledTaskRequest struct {
	// The new description of the inspection configuration.
	//
	// example:
	//
	// Scheduled RDS instance inspection task
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Specifies whether to enable the scheduled inspection. This parameter is valid only when passed together with ScheduledId. Set this parameter to false to pause subsequent schedules and retain the task, or set it to true to resume the task at the next scheduled time. If this parameter is not specified, the original state is retained.
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	// The new inspection frequency. Separate multiple values with commas (,). Default value: DAILY. Valid values:
	//
	// 	- DAILY: every day
	//
	// 	- Monday: Monday
	//
	// 	- Tuesday: Tuesday
	//
	// 	- Wednesday: Wednesday
	//
	// 	- Thursday: Thursday
	//
	// 	- Friday: Friday
	//
	// 	- Saturday: Saturday
	//
	// 	- Sunday: Sunday
	//
	// ### Note: DAILY overrides the days of the week. For example, if you specify DAILY,Monday, the system uses DAILY as the inspection frequency.
	//
	// example:
	//
	// Monday
	Frequency *string `json:"Frequency,omitempty" xml:"Frequency,omitempty"`
	// The filter parameter for legacy inspection items. Separate multiple values with commas (,). This parameter takes effect only in the default MySQL template scenario. For custom templates, the inspection is executed based on the template content. If this parameter is not specified or no valid items are provided, the original settings are retained.
	//
	// example:
	//
	// instance_info, resource_usage
	InspectionItems *string `json:"InspectionItems,omitempty" xml:"InspectionItems,omitempty"`
	// The new list of associated instances. Separate multiple values with commas (,).
	//
	// example:
	//
	// rm-2ze6mk259v322****,rm-2zef3b65430j0****
	InstanceIds *string `json:"InstanceIds,omitempty" xml:"InstanceIds,omitempty"`
	// The new name of the inspection configuration.
	//
	// example:
	//
	// RDS inspection task
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The new language of the report. If this parameter is not specified, the original configuration is retained. Valid values: zh-CN (Simplified Chinese), zh-TW (Traditional Chinese), en-US (English), and ja-JP (Japanese).
	//
	// example:
	//
	// zh-CN
	ReportLanguage *string `json:"ReportLanguage,omitempty" xml:"ReportLanguage,omitempty"`
	// The ID of the scheduled inspection configuration.
	//
	// This parameter is required.
	//
	// example:
	//
	// 847268a4-196f-416b-aa12-bfe0c115****
	ScheduledId *string `json:"ScheduledId,omitempty" xml:"ScheduledId,omitempty"`
	// The new time to execute the inspection task. Format: HH:mm:ssZ (UTC time).
	//
	// example:
	//
	// 02:00:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The new ID of the inspection template. You can call the ListInspectionConfigs operation with ConfigType set to template to query the templates accessible to the current user. If a non-empty and accessible template ID is specified, the original template is replaced. If this parameter is not specified or is left empty, the original template is retained.
	//
	// example:
	//
	// system-default-mysql-template
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
	// The time range for the inspection. Default value: the last 24 hours. Valid values: 1 to 168 (up to 7 days).
	//
	// example:
	//
	// 24
	TimeRange *string `json:"TimeRange,omitempty" xml:"TimeRange,omitempty"`
}

func (s ModifyScheduledTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyScheduledTaskRequest) GoString() string {
	return s.String()
}

func (s *ModifyScheduledTaskRequest) GetDescription() *string {
	return s.Description
}

func (s *ModifyScheduledTaskRequest) GetEnabled() *bool {
	return s.Enabled
}

func (s *ModifyScheduledTaskRequest) GetFrequency() *string {
	return s.Frequency
}

func (s *ModifyScheduledTaskRequest) GetInspectionItems() *string {
	return s.InspectionItems
}

func (s *ModifyScheduledTaskRequest) GetInstanceIds() *string {
	return s.InstanceIds
}

func (s *ModifyScheduledTaskRequest) GetName() *string {
	return s.Name
}

func (s *ModifyScheduledTaskRequest) GetReportLanguage() *string {
	return s.ReportLanguage
}

func (s *ModifyScheduledTaskRequest) GetScheduledId() *string {
	return s.ScheduledId
}

func (s *ModifyScheduledTaskRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *ModifyScheduledTaskRequest) GetTemplateId() *string {
	return s.TemplateId
}

func (s *ModifyScheduledTaskRequest) GetTimeRange() *string {
	return s.TimeRange
}

func (s *ModifyScheduledTaskRequest) SetDescription(v string) *ModifyScheduledTaskRequest {
	s.Description = &v
	return s
}

func (s *ModifyScheduledTaskRequest) SetEnabled(v bool) *ModifyScheduledTaskRequest {
	s.Enabled = &v
	return s
}

func (s *ModifyScheduledTaskRequest) SetFrequency(v string) *ModifyScheduledTaskRequest {
	s.Frequency = &v
	return s
}

func (s *ModifyScheduledTaskRequest) SetInspectionItems(v string) *ModifyScheduledTaskRequest {
	s.InspectionItems = &v
	return s
}

func (s *ModifyScheduledTaskRequest) SetInstanceIds(v string) *ModifyScheduledTaskRequest {
	s.InstanceIds = &v
	return s
}

func (s *ModifyScheduledTaskRequest) SetName(v string) *ModifyScheduledTaskRequest {
	s.Name = &v
	return s
}

func (s *ModifyScheduledTaskRequest) SetReportLanguage(v string) *ModifyScheduledTaskRequest {
	s.ReportLanguage = &v
	return s
}

func (s *ModifyScheduledTaskRequest) SetScheduledId(v string) *ModifyScheduledTaskRequest {
	s.ScheduledId = &v
	return s
}

func (s *ModifyScheduledTaskRequest) SetStartTime(v string) *ModifyScheduledTaskRequest {
	s.StartTime = &v
	return s
}

func (s *ModifyScheduledTaskRequest) SetTemplateId(v string) *ModifyScheduledTaskRequest {
	s.TemplateId = &v
	return s
}

func (s *ModifyScheduledTaskRequest) SetTimeRange(v string) *ModifyScheduledTaskRequest {
	s.TimeRange = &v
	return s
}

func (s *ModifyScheduledTaskRequest) Validate() error {
	return dara.Validate(s)
}
