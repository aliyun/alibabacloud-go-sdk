// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetInspectionReportRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *GetInspectionReportRequest
	GetInstanceId() *string
	SetReportType(v string) *GetInspectionReportRequest
	GetReportType() *string
	SetTaskId(v string) *GetInspectionReportRequest
	GetTaskId() *string
}

type GetInspectionReportRequest struct {
	// The ID of the inspected instance. If this parameter is not specified, the entire report is returned. If this parameter is specified, only the content for this instance is returned.
	//
	// example:
	//
	// rm-2zep6e5u6l2yu****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The report type. A value of mysql indicates the standard inspection compatibility type, and a value of rds_custom_report indicates the extended report type. This parameter is used to select the report query path.
	//
	// example:
	//
	// mysql
	ReportType *string `json:"ReportType,omitempty" xml:"ReportType,omitempty"`
	// The inspection report ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 9d246af2-a0cd-4f69-857d-3785048f****
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s GetInspectionReportRequest) String() string {
	return dara.Prettify(s)
}

func (s GetInspectionReportRequest) GoString() string {
	return s.String()
}

func (s *GetInspectionReportRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetInspectionReportRequest) GetReportType() *string {
	return s.ReportType
}

func (s *GetInspectionReportRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *GetInspectionReportRequest) SetInstanceId(v string) *GetInspectionReportRequest {
	s.InstanceId = &v
	return s
}

func (s *GetInspectionReportRequest) SetReportType(v string) *GetInspectionReportRequest {
	s.ReportType = &v
	return s
}

func (s *GetInspectionReportRequest) SetTaskId(v string) *GetInspectionReportRequest {
	s.TaskId = &v
	return s
}

func (s *GetInspectionReportRequest) Validate() error {
	return dara.Validate(s)
}
