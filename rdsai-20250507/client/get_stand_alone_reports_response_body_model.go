// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStandAloneReportsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMessage(v string) *GetStandAloneReportsResponseBody
	GetMessage() *string
	SetPageNumber(v int64) *GetStandAloneReportsResponseBody
	GetPageNumber() *int64
	SetPageSize(v int64) *GetStandAloneReportsResponseBody
	GetPageSize() *int64
	SetReports(v []*GetStandAloneReportsResponseBodyReports) *GetStandAloneReportsResponseBody
	GetReports() []*GetStandAloneReportsResponseBodyReports
	SetRequestId(v string) *GetStandAloneReportsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetStandAloneReportsResponseBody
	GetSuccess() *bool
	SetTotalCount(v int64) *GetStandAloneReportsResponseBody
	GetTotalCount() *int64
}

type GetStandAloneReportsResponseBody struct {
	// The returned message.
	//
	// example:
	//
	// The inspection report list was retrieved successfully
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The page number. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Default value: 20. Maximum value: 100.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The list of reports.
	Reports []*GetStandAloneReportsResponseBodyReports `json:"Reports,omitempty" xml:"Reports,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// FE9C65D7-930F-57A5-A207-8C396329****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of records.
	//
	// example:
	//
	// 20
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s GetStandAloneReportsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetStandAloneReportsResponseBody) GoString() string {
	return s.String()
}

func (s *GetStandAloneReportsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetStandAloneReportsResponseBody) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *GetStandAloneReportsResponseBody) GetPageSize() *int64 {
	return s.PageSize
}

func (s *GetStandAloneReportsResponseBody) GetReports() []*GetStandAloneReportsResponseBodyReports {
	return s.Reports
}

func (s *GetStandAloneReportsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetStandAloneReportsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetStandAloneReportsResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *GetStandAloneReportsResponseBody) SetMessage(v string) *GetStandAloneReportsResponseBody {
	s.Message = &v
	return s
}

func (s *GetStandAloneReportsResponseBody) SetPageNumber(v int64) *GetStandAloneReportsResponseBody {
	s.PageNumber = &v
	return s
}

func (s *GetStandAloneReportsResponseBody) SetPageSize(v int64) *GetStandAloneReportsResponseBody {
	s.PageSize = &v
	return s
}

func (s *GetStandAloneReportsResponseBody) SetReports(v []*GetStandAloneReportsResponseBodyReports) *GetStandAloneReportsResponseBody {
	s.Reports = v
	return s
}

func (s *GetStandAloneReportsResponseBody) SetRequestId(v string) *GetStandAloneReportsResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetStandAloneReportsResponseBody) SetSuccess(v bool) *GetStandAloneReportsResponseBody {
	s.Success = &v
	return s
}

func (s *GetStandAloneReportsResponseBody) SetTotalCount(v int64) *GetStandAloneReportsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *GetStandAloneReportsResponseBody) Validate() error {
	if s.Reports != nil {
		for _, item := range s.Reports {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetStandAloneReportsResponseBodyReports struct {
	// The creation time.
	//
	// example:
	//
	// 2026-01-22T08:20:31Z
	CreatedTime *string `json:"CreatedTime,omitempty" xml:"CreatedTime,omitempty"`
	// The end time of the inspection in the YYYY-MM-DDTHH:mm:ssZ format.
	//
	// example:
	//
	// 2026-01-23T08:20:31Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The list of legacy inspection items. Separate multiple values with commas (,). This field is used for compatibility with existing clients. For custom templates, the complete execution scope is subject to the template content.
	//
	// example:
	//
	// instance_info,resource_usage
	InspectionItems *string `json:"InspectionItems,omitempty" xml:"InspectionItems,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The language used in the report. Valid values: zh-CN: Simplified Chinese. zh-TW: Traditional Chinese. en-US: English. ja-JP: Japanese.
	//
	// example:
	//
	// zh-CN
	ReportLanguage *string `json:"ReportLanguage,omitempty" xml:"ReportLanguage,omitempty"`
	// The report type. Valid values: mysql: standard inspection compatible type. rds_custom_report: extended report type.
	//
	// example:
	//
	// mysql
	ReportType *string `json:"ReportType,omitempty" xml:"ReportType,omitempty"`
	// The start time of the inspection in the YYYY-MM-DDTHH:mm:ssZ format.
	//
	// example:
	//
	// 2026-01-23T08:00:31Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The status.
	//
	// example:
	//
	// success
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The ID of the inspection report.
	//
	// example:
	//
	// 0f19210c-7bb8-4e38-a099-f94152df****
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The ID of the inspection template used to generate the inspection report.
	//
	// example:
	//
	// system-default-mysql-template
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
	// The name of the inspection template used to generate the inspection report.
	//
	// example:
	//
	// MySQL default inspection template
	TemplateName *string `json:"TemplateName,omitempty" xml:"TemplateName,omitempty"`
}

func (s GetStandAloneReportsResponseBodyReports) String() string {
	return dara.Prettify(s)
}

func (s GetStandAloneReportsResponseBodyReports) GoString() string {
	return s.String()
}

func (s *GetStandAloneReportsResponseBodyReports) GetCreatedTime() *string {
	return s.CreatedTime
}

func (s *GetStandAloneReportsResponseBodyReports) GetEndTime() *string {
	return s.EndTime
}

func (s *GetStandAloneReportsResponseBodyReports) GetInspectionItems() *string {
	return s.InspectionItems
}

func (s *GetStandAloneReportsResponseBodyReports) GetRegionId() *string {
	return s.RegionId
}

func (s *GetStandAloneReportsResponseBodyReports) GetReportLanguage() *string {
	return s.ReportLanguage
}

func (s *GetStandAloneReportsResponseBodyReports) GetReportType() *string {
	return s.ReportType
}

func (s *GetStandAloneReportsResponseBodyReports) GetStartTime() *string {
	return s.StartTime
}

func (s *GetStandAloneReportsResponseBodyReports) GetStatus() *string {
	return s.Status
}

func (s *GetStandAloneReportsResponseBodyReports) GetTaskId() *string {
	return s.TaskId
}

func (s *GetStandAloneReportsResponseBodyReports) GetTemplateId() *string {
	return s.TemplateId
}

func (s *GetStandAloneReportsResponseBodyReports) GetTemplateName() *string {
	return s.TemplateName
}

func (s *GetStandAloneReportsResponseBodyReports) SetCreatedTime(v string) *GetStandAloneReportsResponseBodyReports {
	s.CreatedTime = &v
	return s
}

func (s *GetStandAloneReportsResponseBodyReports) SetEndTime(v string) *GetStandAloneReportsResponseBodyReports {
	s.EndTime = &v
	return s
}

func (s *GetStandAloneReportsResponseBodyReports) SetInspectionItems(v string) *GetStandAloneReportsResponseBodyReports {
	s.InspectionItems = &v
	return s
}

func (s *GetStandAloneReportsResponseBodyReports) SetRegionId(v string) *GetStandAloneReportsResponseBodyReports {
	s.RegionId = &v
	return s
}

func (s *GetStandAloneReportsResponseBodyReports) SetReportLanguage(v string) *GetStandAloneReportsResponseBodyReports {
	s.ReportLanguage = &v
	return s
}

func (s *GetStandAloneReportsResponseBodyReports) SetReportType(v string) *GetStandAloneReportsResponseBodyReports {
	s.ReportType = &v
	return s
}

func (s *GetStandAloneReportsResponseBodyReports) SetStartTime(v string) *GetStandAloneReportsResponseBodyReports {
	s.StartTime = &v
	return s
}

func (s *GetStandAloneReportsResponseBodyReports) SetStatus(v string) *GetStandAloneReportsResponseBodyReports {
	s.Status = &v
	return s
}

func (s *GetStandAloneReportsResponseBodyReports) SetTaskId(v string) *GetStandAloneReportsResponseBodyReports {
	s.TaskId = &v
	return s
}

func (s *GetStandAloneReportsResponseBodyReports) SetTemplateId(v string) *GetStandAloneReportsResponseBodyReports {
	s.TemplateId = &v
	return s
}

func (s *GetStandAloneReportsResponseBodyReports) SetTemplateName(v string) *GetStandAloneReportsResponseBodyReports {
	s.TemplateName = &v
	return s
}

func (s *GetStandAloneReportsResponseBodyReports) Validate() error {
	return dara.Validate(s)
}
