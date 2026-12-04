// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateInspectionTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v string) *CreateInspectionTaskRequest
	GetEndTime() *string
	SetInspectionItems(v string) *CreateInspectionTaskRequest
	GetInspectionItems() *string
	SetInstanceIds(v string) *CreateInspectionTaskRequest
	GetInstanceIds() *string
	SetRegionId(v string) *CreateInspectionTaskRequest
	GetRegionId() *string
	SetReportLanguage(v string) *CreateInspectionTaskRequest
	GetReportLanguage() *string
	SetReportRegionId(v string) *CreateInspectionTaskRequest
	GetReportRegionId() *string
	SetReportType(v string) *CreateInspectionTaskRequest
	GetReportType() *string
	SetStartTime(v string) *CreateInspectionTaskRequest
	GetStartTime() *string
	SetTemplateId(v string) *CreateInspectionTaskRequest
	GetTemplateId() *string
}

type CreateInspectionTaskRequest struct {
	// The end time of the inspection range. Format: YYYY-MM-DDTHH:mm:ssZ (ISO 8601 standard UTC time format). Default value: the last 24 hours.
	//
	// example:
	//
	// 2026-01-30T02:10:48Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The inspection items. Separate multiple items with commas (,). If this parameter is empty or not provided, all inspection items are executed.
	//
	// ### Available inspection items:
	//
	// 	- instance_info (Instance information)
	//
	// 	- resource_usage (Resource usage)
	//
	// 	- connection_session_management (Connection and session management)
	//
	// 	- performance_metrics (Performance metrics)
	//
	// 	- slow_query_analysis (Slow query analysis)
	//
	// 	- error_log_analysis (Error log analysis)
	//
	// 	- lock_wait_deadlock_analysis (Lock wait and deadlock analysis)
	//
	// 	- backup_recovery_analysis (Backup and recovery analysis)
	//
	// 	- high_availability_disaster_recovery_analysis (High availability and disaster recovery inspection)
	//
	// 	- security_configuration_analysis (Security configuration inspection)
	//
	// 	- storage_engine_analysis (Storage engine inspection)
	//
	// 	- schema_object_analysis (Schema and object inspection)
	//
	// example:
	//
	// instance_info, resource_usage
	InspectionItems *string `json:"InspectionItems,omitempty" xml:"InspectionItems,omitempty"`
	// The list of associated instance IDs. Separate multiple values with commas (,).
	//
	// example:
	//
	// rm-2ze6mk259v322****,rm-2zef3b65430j0****
	InstanceIds *string `json:"InstanceIds,omitempty" xml:"InstanceIds,omitempty"`
	// The region ID of the OpenAPI request.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The language of the report. Default value: zh-CN. Valid values: zh-CN, zh-TW, ja-JP, and en-US.
	//
	// example:
	//
	// zh-CN
	ReportLanguage *string `json:"ReportLanguage,omitempty" xml:"ReportLanguage,omitempty"`
	// The region ID to which the report business belongs. This parameter takes effect only when ReportType is set to rds_custom_report. It is not required for standard inspections.
	//
	// example:
	//
	// cn-beijing
	ReportRegionId *string `json:"ReportRegionId,omitempty" xml:"ReportRegionId,omitempty"`
	// The report type. A value of mysql indicates the standard inspection compatibility type. A value of rds_custom_report indicates the extended report type. If this parameter is not specified, the standard inspection pipeline is used.
	//
	// example:
	//
	// mysql
	ReportType *string `json:"ReportType,omitempty" xml:"ReportType,omitempty"`
	// The start time of the inspection range. Format: YYYY-MM-DDTHH:mm:ssZ (ISO 8601 standard UTC time format). Default value: the last 24 hours.
	//
	// example:
	//
	// 2025-12-28T16:00:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The ID of the inspection template. You can call the ListInspectionConfigs operation with ConfigType set to template to query the templates accessible to the current user. If this parameter is not specified for a standard MySQL inspection, the system default template is used. For other database engines, specify a template that matches the target engine.
	//
	// example:
	//
	// system-default-mysql-template
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
}

func (s CreateInspectionTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateInspectionTaskRequest) GoString() string {
	return s.String()
}

func (s *CreateInspectionTaskRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *CreateInspectionTaskRequest) GetInspectionItems() *string {
	return s.InspectionItems
}

func (s *CreateInspectionTaskRequest) GetInstanceIds() *string {
	return s.InstanceIds
}

func (s *CreateInspectionTaskRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateInspectionTaskRequest) GetReportLanguage() *string {
	return s.ReportLanguage
}

func (s *CreateInspectionTaskRequest) GetReportRegionId() *string {
	return s.ReportRegionId
}

func (s *CreateInspectionTaskRequest) GetReportType() *string {
	return s.ReportType
}

func (s *CreateInspectionTaskRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *CreateInspectionTaskRequest) GetTemplateId() *string {
	return s.TemplateId
}

func (s *CreateInspectionTaskRequest) SetEndTime(v string) *CreateInspectionTaskRequest {
	s.EndTime = &v
	return s
}

func (s *CreateInspectionTaskRequest) SetInspectionItems(v string) *CreateInspectionTaskRequest {
	s.InspectionItems = &v
	return s
}

func (s *CreateInspectionTaskRequest) SetInstanceIds(v string) *CreateInspectionTaskRequest {
	s.InstanceIds = &v
	return s
}

func (s *CreateInspectionTaskRequest) SetRegionId(v string) *CreateInspectionTaskRequest {
	s.RegionId = &v
	return s
}

func (s *CreateInspectionTaskRequest) SetReportLanguage(v string) *CreateInspectionTaskRequest {
	s.ReportLanguage = &v
	return s
}

func (s *CreateInspectionTaskRequest) SetReportRegionId(v string) *CreateInspectionTaskRequest {
	s.ReportRegionId = &v
	return s
}

func (s *CreateInspectionTaskRequest) SetReportType(v string) *CreateInspectionTaskRequest {
	s.ReportType = &v
	return s
}

func (s *CreateInspectionTaskRequest) SetStartTime(v string) *CreateInspectionTaskRequest {
	s.StartTime = &v
	return s
}

func (s *CreateInspectionTaskRequest) SetTemplateId(v string) *CreateInspectionTaskRequest {
	s.TemplateId = &v
	return s
}

func (s *CreateInspectionTaskRequest) Validate() error {
	return dara.Validate(s)
}
