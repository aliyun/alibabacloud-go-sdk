// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetInstanceGroupInspectReportListResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetInstanceGroupInspectReportListResponseBody
	GetCode() *string
	SetData(v []*GetInstanceGroupInspectReportListResponseBodyData) *GetInstanceGroupInspectReportListResponseBody
	GetData() []*GetInstanceGroupInspectReportListResponseBodyData
	SetMessage(v string) *GetInstanceGroupInspectReportListResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetInstanceGroupInspectReportListResponseBody
	GetRequestId() *string
	SetSuccess(v string) *GetInstanceGroupInspectReportListResponseBody
	GetSuccess() *string
}

type GetInstanceGroupInspectReportListResponseBody struct {
	// The returned status code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// List<ReportStatus>
	Data []*GetInstanceGroupInspectReportListResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The message returned for the request.
	//
	// >If the request is successful, **Successful*	- is returned. If the request fails, an exception message such as an error code is returned.
	//
	// example:
	//
	// Successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// B6D17591-B48B-4D31-9CD6-9B9796B2****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful. Valid values:
	//
	// 	- **true**: The request was successful.
	//
	// 	- **false**: The request failed.
	//
	// example:
	//
	// true
	Success *string `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetInstanceGroupInspectReportListResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetInstanceGroupInspectReportListResponseBody) GoString() string {
	return s.String()
}

func (s *GetInstanceGroupInspectReportListResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetInstanceGroupInspectReportListResponseBody) GetData() []*GetInstanceGroupInspectReportListResponseBodyData {
	return s.Data
}

func (s *GetInstanceGroupInspectReportListResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetInstanceGroupInspectReportListResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetInstanceGroupInspectReportListResponseBody) GetSuccess() *string {
	return s.Success
}

func (s *GetInstanceGroupInspectReportListResponseBody) SetCode(v string) *GetInstanceGroupInspectReportListResponseBody {
	s.Code = &v
	return s
}

func (s *GetInstanceGroupInspectReportListResponseBody) SetData(v []*GetInstanceGroupInspectReportListResponseBodyData) *GetInstanceGroupInspectReportListResponseBody {
	s.Data = v
	return s
}

func (s *GetInstanceGroupInspectReportListResponseBody) SetMessage(v string) *GetInstanceGroupInspectReportListResponseBody {
	s.Message = &v
	return s
}

func (s *GetInstanceGroupInspectReportListResponseBody) SetRequestId(v string) *GetInstanceGroupInspectReportListResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetInstanceGroupInspectReportListResponseBody) SetSuccess(v string) *GetInstanceGroupInspectReportListResponseBody {
	s.Success = &v
	return s
}

func (s *GetInstanceGroupInspectReportListResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetInstanceGroupInspectReportListResponseBodyData struct {
	// The time when the task was created. The format is YYYY-MM-DD HH:mm:ss.
	//
	// example:
	//
	// 2025-12-11 00:39:00
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The end date of the report period. The format is yyyy-MM-dd. This parameter may return null for daily reports.
	//
	// example:
	//
	// 2026-10-30
	EndDate *string `json:"EndDate,omitempty" xml:"EndDate,omitempty"`
	// The aggregated region to which the report belongs. For security daily reports, this value is fixed to cn-shanghai. This parameter is returned only for security daily reports.
	//
	// example:
	//
	// cn-shanghai
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// The diagnosis date. The format is YYYY-MM-DD.
	//
	// example:
	//
	// 2025-12-10
	ReportDate *string `json:"ReportDate,omitempty" xml:"ReportDate,omitempty"`
	// The ID of the report.
	//
	// example:
	//
	// 13f52040-5a6e-42c3-bb84-051f5d6d****
	ReportId *string `json:"ReportId,omitempty" xml:"ReportId,omitempty"`
	// The language of the report, such as zh-CN or en-US. This parameter is returned only for security daily reports.
	//
	// example:
	//
	// zh-CN
	ReportLanguage *string `json:"ReportLanguage,omitempty" xml:"ReportLanguage,omitempty"`
	// The type of the report. Valid values: daily (daily report), weekly (weekly report), and monthly (monthly report). If null is returned for historical data, it is processed as a daily report.
	//
	// example:
	//
	// monthly
	ReportType *string `json:"ReportType,omitempty" xml:"ReportType,omitempty"`
	// The sections enabled for the security daily report. This parameter is returned only for security daily reports.
	Sections []*string `json:"Sections,omitempty" xml:"Sections,omitempty" type:"Repeated"`
	// The start date of the report period. The format is yyyy-MM-dd. This parameter may return null for daily reports.
	//
	// example:
	//
	// 2026-10-01
	StartDate *string `json:"StartDate,omitempty" xml:"StartDate,omitempty"`
	// The task status. Valid values: WAITING_UNREADY = 0, WAITING_READY = 1, PROCESSING = 2, FINISHED = 3, ERROR = 4, and STOPPED = -1.
	//
	// example:
	//
	// 3
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s GetInstanceGroupInspectReportListResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetInstanceGroupInspectReportListResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetInstanceGroupInspectReportListResponseBodyData) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetInstanceGroupInspectReportListResponseBodyData) GetEndDate() *string {
	return s.EndDate
}

func (s *GetInstanceGroupInspectReportListResponseBodyData) GetRegion() *string {
	return s.Region
}

func (s *GetInstanceGroupInspectReportListResponseBodyData) GetReportDate() *string {
	return s.ReportDate
}

func (s *GetInstanceGroupInspectReportListResponseBodyData) GetReportId() *string {
	return s.ReportId
}

func (s *GetInstanceGroupInspectReportListResponseBodyData) GetReportLanguage() *string {
	return s.ReportLanguage
}

func (s *GetInstanceGroupInspectReportListResponseBodyData) GetReportType() *string {
	return s.ReportType
}

func (s *GetInstanceGroupInspectReportListResponseBodyData) GetSections() []*string {
	return s.Sections
}

func (s *GetInstanceGroupInspectReportListResponseBodyData) GetStartDate() *string {
	return s.StartDate
}

func (s *GetInstanceGroupInspectReportListResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetInstanceGroupInspectReportListResponseBodyData) SetCreateTime(v string) *GetInstanceGroupInspectReportListResponseBodyData {
	s.CreateTime = &v
	return s
}

func (s *GetInstanceGroupInspectReportListResponseBodyData) SetEndDate(v string) *GetInstanceGroupInspectReportListResponseBodyData {
	s.EndDate = &v
	return s
}

func (s *GetInstanceGroupInspectReportListResponseBodyData) SetRegion(v string) *GetInstanceGroupInspectReportListResponseBodyData {
	s.Region = &v
	return s
}

func (s *GetInstanceGroupInspectReportListResponseBodyData) SetReportDate(v string) *GetInstanceGroupInspectReportListResponseBodyData {
	s.ReportDate = &v
	return s
}

func (s *GetInstanceGroupInspectReportListResponseBodyData) SetReportId(v string) *GetInstanceGroupInspectReportListResponseBodyData {
	s.ReportId = &v
	return s
}

func (s *GetInstanceGroupInspectReportListResponseBodyData) SetReportLanguage(v string) *GetInstanceGroupInspectReportListResponseBodyData {
	s.ReportLanguage = &v
	return s
}

func (s *GetInstanceGroupInspectReportListResponseBodyData) SetReportType(v string) *GetInstanceGroupInspectReportListResponseBodyData {
	s.ReportType = &v
	return s
}

func (s *GetInstanceGroupInspectReportListResponseBodyData) SetSections(v []*string) *GetInstanceGroupInspectReportListResponseBodyData {
	s.Sections = v
	return s
}

func (s *GetInstanceGroupInspectReportListResponseBodyData) SetStartDate(v string) *GetInstanceGroupInspectReportListResponseBodyData {
	s.StartDate = &v
	return s
}

func (s *GetInstanceGroupInspectReportListResponseBodyData) SetStatus(v string) *GetInstanceGroupInspectReportListResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetInstanceGroupInspectReportListResponseBodyData) Validate() error {
	return dara.Validate(s)
}
