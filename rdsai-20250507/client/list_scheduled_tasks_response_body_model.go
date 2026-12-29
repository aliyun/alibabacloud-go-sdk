// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListScheduledTasksResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMessage(v string) *ListScheduledTasksResponseBody
	GetMessage() *string
	SetPageNumber(v int64) *ListScheduledTasksResponseBody
	GetPageNumber() *int64
	SetPageSize(v int64) *ListScheduledTasksResponseBody
	GetPageSize() *int64
	SetRequestId(v string) *ListScheduledTasksResponseBody
	GetRequestId() *string
	SetSchedules(v []*ListScheduledTasksResponseBodySchedules) *ListScheduledTasksResponseBody
	GetSchedules() []*ListScheduledTasksResponseBodySchedules
	SetSuccess(v bool) *ListScheduledTasksResponseBody
	GetSuccess() *bool
	SetTotalCount(v int64) *ListScheduledTasksResponseBody
	GetTotalCount() *int64
}

type ListScheduledTasksResponseBody struct {
	// The returned message.
	//
	// example:
	//
	// Task information queried successfully
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// FE9C65D7-930F-57A5-A207-8C396329****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The list of scheduled inspection tasks.
	Schedules []*ListScheduledTasksResponseBodySchedules `json:"Schedules,omitempty" xml:"Schedules,omitempty" type:"Repeated"`
	// The request result.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 20
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListScheduledTasksResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListScheduledTasksResponseBody) GoString() string {
	return s.String()
}

func (s *ListScheduledTasksResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListScheduledTasksResponseBody) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListScheduledTasksResponseBody) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListScheduledTasksResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListScheduledTasksResponseBody) GetSchedules() []*ListScheduledTasksResponseBodySchedules {
	return s.Schedules
}

func (s *ListScheduledTasksResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListScheduledTasksResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListScheduledTasksResponseBody) SetMessage(v string) *ListScheduledTasksResponseBody {
	s.Message = &v
	return s
}

func (s *ListScheduledTasksResponseBody) SetPageNumber(v int64) *ListScheduledTasksResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListScheduledTasksResponseBody) SetPageSize(v int64) *ListScheduledTasksResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListScheduledTasksResponseBody) SetRequestId(v string) *ListScheduledTasksResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListScheduledTasksResponseBody) SetSchedules(v []*ListScheduledTasksResponseBodySchedules) *ListScheduledTasksResponseBody {
	s.Schedules = v
	return s
}

func (s *ListScheduledTasksResponseBody) SetSuccess(v bool) *ListScheduledTasksResponseBody {
	s.Success = &v
	return s
}

func (s *ListScheduledTasksResponseBody) SetTotalCount(v int64) *ListScheduledTasksResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListScheduledTasksResponseBody) Validate() error {
	if s.Schedules != nil {
		for _, item := range s.Schedules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListScheduledTasksResponseBodySchedules struct {
	// The creation time.
	//
	// example:
	//
	// 2026-02-04T06:51:24Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The description of the inspection.
	//
	// example:
	//
	// Automatically inspect production ApsaraDB RDS instances at 2:00 AM every day
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Indicates whether the scheduled inspection is enabled. A value of false indicates that the inspection is paused.
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	// The inspection frequency. Separate multiple values with commas (,). Default value: DAILY. Valid values:
	//
	// 	- DAILY: Every day.
	//
	// 	- Monday: Monday.
	//
	// 	- Tuesday: Tuesday.
	//
	// 	- Wednesday: Wednesday.
	//
	// 	- Thursday: Thursday.
	//
	// 	- Friday: Friday.
	//
	// 	- Saturday: Saturday.
	//
	// 	- Sunday: Sunday.
	//
	// ### Note: DAILY overrides specific days of the week. For example, if you specify DAILY,Monday, the system uses DAILY as the inspection frequency.
	//
	// example:
	//
	// Monday
	Frequency *string `json:"Frequency,omitempty" xml:"Frequency,omitempty"`
	// The list of legacy inspection items. Separate multiple values with commas (,). This field is used for compatibility with existing clients. The complete execution scope of a custom template is subject to the template content.
	//
	// example:
	//
	// instance_info,resource_usage
	InspectionItems *string `json:"InspectionItems,omitempty" xml:"InspectionItems,omitempty"`
	// The number of task instances.
	//
	// example:
	//
	// 1
	InstanceCount *int64 `json:"InstanceCount,omitempty" xml:"InstanceCount,omitempty"`
	// The name of the task.
	//
	// example:
	//
	// Inspection test
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The language of the report. zh-CN indicates Simplified Chinese, zh-TW indicates Traditional Chinese, en-US indicates English, and ja-JP indicates Japanese.
	//
	// example:
	//
	// zh-CN
	ReportLanguage *string `json:"ReportLanguage,omitempty" xml:"ReportLanguage,omitempty"`
	// The report type. mysql indicates the standard inspection compatibility type, and rds_custom_report indicates the extended report type.
	//
	// example:
	//
	// mysql
	ReportType *string `json:"ReportType,omitempty" xml:"ReportType,omitempty"`
	// The ID of the scheduled inspection configuration.
	//
	// example:
	//
	// 9d246af2-a0cd-4f69-857d-3785048f****
	ScheduledId *string `json:"ScheduledId,omitempty" xml:"ScheduledId,omitempty"`
	// The actual start time of the task.
	//
	// example:
	//
	// 18:00:00Z
	TaskStartTime *string `json:"TaskStartTime,omitempty" xml:"TaskStartTime,omitempty"`
	// The ID of the inspection template associated with the scheduled inspection task.
	//
	// example:
	//
	// system-default-mysql-template
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
	// The name of the inspection template associated with the scheduled inspection task.
	//
	// example:
	//
	// MySQL default inspection template
	TemplateName *string `json:"TemplateName,omitempty" xml:"TemplateName,omitempty"`
	// The inspection time range. Default value: the last 24 hours. Valid values: 1 to 168 (up to 7 days).
	//
	// example:
	//
	// 24 hours
	TimeRange *string `json:"TimeRange,omitempty" xml:"TimeRange,omitempty"`
}

func (s ListScheduledTasksResponseBodySchedules) String() string {
	return dara.Prettify(s)
}

func (s ListScheduledTasksResponseBodySchedules) GoString() string {
	return s.String()
}

func (s *ListScheduledTasksResponseBodySchedules) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListScheduledTasksResponseBodySchedules) GetDescription() *string {
	return s.Description
}

func (s *ListScheduledTasksResponseBodySchedules) GetEnabled() *bool {
	return s.Enabled
}

func (s *ListScheduledTasksResponseBodySchedules) GetFrequency() *string {
	return s.Frequency
}

func (s *ListScheduledTasksResponseBodySchedules) GetInspectionItems() *string {
	return s.InspectionItems
}

func (s *ListScheduledTasksResponseBodySchedules) GetInstanceCount() *int64 {
	return s.InstanceCount
}

func (s *ListScheduledTasksResponseBodySchedules) GetName() *string {
	return s.Name
}

func (s *ListScheduledTasksResponseBodySchedules) GetRegionId() *string {
	return s.RegionId
}

func (s *ListScheduledTasksResponseBodySchedules) GetReportLanguage() *string {
	return s.ReportLanguage
}

func (s *ListScheduledTasksResponseBodySchedules) GetReportType() *string {
	return s.ReportType
}

func (s *ListScheduledTasksResponseBodySchedules) GetScheduledId() *string {
	return s.ScheduledId
}

func (s *ListScheduledTasksResponseBodySchedules) GetTaskStartTime() *string {
	return s.TaskStartTime
}

func (s *ListScheduledTasksResponseBodySchedules) GetTemplateId() *string {
	return s.TemplateId
}

func (s *ListScheduledTasksResponseBodySchedules) GetTemplateName() *string {
	return s.TemplateName
}

func (s *ListScheduledTasksResponseBodySchedules) GetTimeRange() *string {
	return s.TimeRange
}

func (s *ListScheduledTasksResponseBodySchedules) SetCreateTime(v string) *ListScheduledTasksResponseBodySchedules {
	s.CreateTime = &v
	return s
}

func (s *ListScheduledTasksResponseBodySchedules) SetDescription(v string) *ListScheduledTasksResponseBodySchedules {
	s.Description = &v
	return s
}

func (s *ListScheduledTasksResponseBodySchedules) SetEnabled(v bool) *ListScheduledTasksResponseBodySchedules {
	s.Enabled = &v
	return s
}

func (s *ListScheduledTasksResponseBodySchedules) SetFrequency(v string) *ListScheduledTasksResponseBodySchedules {
	s.Frequency = &v
	return s
}

func (s *ListScheduledTasksResponseBodySchedules) SetInspectionItems(v string) *ListScheduledTasksResponseBodySchedules {
	s.InspectionItems = &v
	return s
}

func (s *ListScheduledTasksResponseBodySchedules) SetInstanceCount(v int64) *ListScheduledTasksResponseBodySchedules {
	s.InstanceCount = &v
	return s
}

func (s *ListScheduledTasksResponseBodySchedules) SetName(v string) *ListScheduledTasksResponseBodySchedules {
	s.Name = &v
	return s
}

func (s *ListScheduledTasksResponseBodySchedules) SetRegionId(v string) *ListScheduledTasksResponseBodySchedules {
	s.RegionId = &v
	return s
}

func (s *ListScheduledTasksResponseBodySchedules) SetReportLanguage(v string) *ListScheduledTasksResponseBodySchedules {
	s.ReportLanguage = &v
	return s
}

func (s *ListScheduledTasksResponseBodySchedules) SetReportType(v string) *ListScheduledTasksResponseBodySchedules {
	s.ReportType = &v
	return s
}

func (s *ListScheduledTasksResponseBodySchedules) SetScheduledId(v string) *ListScheduledTasksResponseBodySchedules {
	s.ScheduledId = &v
	return s
}

func (s *ListScheduledTasksResponseBodySchedules) SetTaskStartTime(v string) *ListScheduledTasksResponseBodySchedules {
	s.TaskStartTime = &v
	return s
}

func (s *ListScheduledTasksResponseBodySchedules) SetTemplateId(v string) *ListScheduledTasksResponseBodySchedules {
	s.TemplateId = &v
	return s
}

func (s *ListScheduledTasksResponseBodySchedules) SetTemplateName(v string) *ListScheduledTasksResponseBodySchedules {
	s.TemplateName = &v
	return s
}

func (s *ListScheduledTasksResponseBodySchedules) SetTimeRange(v string) *ListScheduledTasksResponseBodySchedules {
	s.TimeRange = &v
	return s
}

func (s *ListScheduledTasksResponseBodySchedules) Validate() error {
	return dara.Validate(s)
}
