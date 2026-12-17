// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCspmAiReportHistoryResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetList(v []*ListCspmAiReportHistoryResponseBodyList) *ListCspmAiReportHistoryResponseBody
	GetList() []*ListCspmAiReportHistoryResponseBodyList
	SetMaxResults(v int32) *ListCspmAiReportHistoryResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListCspmAiReportHistoryResponseBody
	GetNextToken() *string
	SetPageInfo(v *ListCspmAiReportHistoryResponseBodyPageInfo) *ListCspmAiReportHistoryResponseBody
	GetPageInfo() *ListCspmAiReportHistoryResponseBodyPageInfo
	SetRequestId(v string) *ListCspmAiReportHistoryResponseBody
	GetRequestId() *string
}

type ListCspmAiReportHistoryResponseBody struct {
	// The list of historical task records for AI-generated reports.
	List []*ListCspmAiReportHistoryResponseBodyList `json:"List,omitempty" xml:"List,omitempty" type:"Repeated"`
	// The maximum number of entries per page for token-based pagination. This is a reserved field. The current implementation does not return this field, and it is always empty.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token for fetching the next page. This is a reserved field. The current implementation does not return this field, and it is always empty. Use PageInfo for pagination.
	//
	// example:
	//
	// demo-next-token
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The pagination information.
	PageInfo *ListCspmAiReportHistoryResponseBodyPageInfo `json:"PageInfo,omitempty" xml:"PageInfo,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// example:
	//
	// E67A3BDF-934E-17FA-81EB-4A562465714B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListCspmAiReportHistoryResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListCspmAiReportHistoryResponseBody) GoString() string {
	return s.String()
}

func (s *ListCspmAiReportHistoryResponseBody) GetList() []*ListCspmAiReportHistoryResponseBodyList {
	return s.List
}

func (s *ListCspmAiReportHistoryResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListCspmAiReportHistoryResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListCspmAiReportHistoryResponseBody) GetPageInfo() *ListCspmAiReportHistoryResponseBodyPageInfo {
	return s.PageInfo
}

func (s *ListCspmAiReportHistoryResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListCspmAiReportHistoryResponseBody) SetList(v []*ListCspmAiReportHistoryResponseBodyList) *ListCspmAiReportHistoryResponseBody {
	s.List = v
	return s
}

func (s *ListCspmAiReportHistoryResponseBody) SetMaxResults(v int32) *ListCspmAiReportHistoryResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListCspmAiReportHistoryResponseBody) SetNextToken(v string) *ListCspmAiReportHistoryResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListCspmAiReportHistoryResponseBody) SetPageInfo(v *ListCspmAiReportHistoryResponseBodyPageInfo) *ListCspmAiReportHistoryResponseBody {
	s.PageInfo = v
	return s
}

func (s *ListCspmAiReportHistoryResponseBody) SetRequestId(v string) *ListCspmAiReportHistoryResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListCspmAiReportHistoryResponseBody) Validate() error {
	if s.List != nil {
		for _, item := range s.List {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PageInfo != nil {
		if err := s.PageInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListCspmAiReportHistoryResponseBodyList struct {
	// The check scope.
	CheckScope []*ListCspmAiReportHistoryResponseBodyListCheckScope `json:"CheckScope,omitempty" xml:"CheckScope,omitempty" type:"Repeated"`
	// The download URL.
	//
	// example:
	//
	// https://example-bucket.oss-cn-hangzhou.aliyuncs.com/cspm-report/example.pdf
	DownloadUrl *string `json:"DownloadUrl,omitempty" xml:"DownloadUrl,omitempty"`
	// The end time of the report data, in milliseconds.
	//
	// example:
	//
	// 1779178400000
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The reason for the failure.
	//
	// example:
	//
	// GenerateEmail timeout
	FailReason *string `json:"FailReason,omitempty" xml:"FailReason,omitempty"`
	// The generation mode.
	//
	// example:
	//
	// HISTORY_DATA
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The ID of the report.
	//
	// example:
	//
	// e25d171bf21a487b819a96d607641e36
	ReportId *string `json:"ReportId,omitempty" xml:"ReportId,omitempty"`
	// The name of the report.
	//
	// example:
	//
	// CSPM AI-generated report
	ReportName *string `json:"ReportName,omitempty" xml:"ReportName,omitempty"`
	// The start time of the report data, in milliseconds.
	//
	// example:
	//
	// 1778573600000
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The status of the report.
	//
	// example:
	//
	// SUCCESS
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The task type. Valid values:
	//
	// - **1**: Manual, initiated by an API operation.
	//
	// - **2**: Automatic, triggered by a scheduled task.
	//
	// If the historical data is empty, 1 is returned.
	//
	// example:
	//
	// 1
	TaskType *int32 `json:"TaskType,omitempty" xml:"TaskType,omitempty"`
	// The list of cloud providers covered by the report. This is a snapshot of the provider filter when the report was submitted. Valid values are the same as those of the Vendor request parameter, such as ALIYUN, AWS, and AZURE.
	Vendors []*string `json:"Vendors,omitempty" xml:"Vendors,omitempty" type:"Repeated"`
}

func (s ListCspmAiReportHistoryResponseBodyList) String() string {
	return dara.Prettify(s)
}

func (s ListCspmAiReportHistoryResponseBodyList) GoString() string {
	return s.String()
}

func (s *ListCspmAiReportHistoryResponseBodyList) GetCheckScope() []*ListCspmAiReportHistoryResponseBodyListCheckScope {
	return s.CheckScope
}

func (s *ListCspmAiReportHistoryResponseBodyList) GetDownloadUrl() *string {
	return s.DownloadUrl
}

func (s *ListCspmAiReportHistoryResponseBodyList) GetEndTime() *int64 {
	return s.EndTime
}

func (s *ListCspmAiReportHistoryResponseBodyList) GetFailReason() *string {
	return s.FailReason
}

func (s *ListCspmAiReportHistoryResponseBodyList) GetMode() *string {
	return s.Mode
}

func (s *ListCspmAiReportHistoryResponseBodyList) GetReportId() *string {
	return s.ReportId
}

func (s *ListCspmAiReportHistoryResponseBodyList) GetReportName() *string {
	return s.ReportName
}

func (s *ListCspmAiReportHistoryResponseBodyList) GetStartTime() *int64 {
	return s.StartTime
}

func (s *ListCspmAiReportHistoryResponseBodyList) GetStatus() *string {
	return s.Status
}

func (s *ListCspmAiReportHistoryResponseBodyList) GetTaskType() *int32 {
	return s.TaskType
}

func (s *ListCspmAiReportHistoryResponseBodyList) GetVendors() []*string {
	return s.Vendors
}

func (s *ListCspmAiReportHistoryResponseBodyList) SetCheckScope(v []*ListCspmAiReportHistoryResponseBodyListCheckScope) *ListCspmAiReportHistoryResponseBodyList {
	s.CheckScope = v
	return s
}

func (s *ListCspmAiReportHistoryResponseBodyList) SetDownloadUrl(v string) *ListCspmAiReportHistoryResponseBodyList {
	s.DownloadUrl = &v
	return s
}

func (s *ListCspmAiReportHistoryResponseBodyList) SetEndTime(v int64) *ListCspmAiReportHistoryResponseBodyList {
	s.EndTime = &v
	return s
}

func (s *ListCspmAiReportHistoryResponseBodyList) SetFailReason(v string) *ListCspmAiReportHistoryResponseBodyList {
	s.FailReason = &v
	return s
}

func (s *ListCspmAiReportHistoryResponseBodyList) SetMode(v string) *ListCspmAiReportHistoryResponseBodyList {
	s.Mode = &v
	return s
}

func (s *ListCspmAiReportHistoryResponseBodyList) SetReportId(v string) *ListCspmAiReportHistoryResponseBodyList {
	s.ReportId = &v
	return s
}

func (s *ListCspmAiReportHistoryResponseBodyList) SetReportName(v string) *ListCspmAiReportHistoryResponseBodyList {
	s.ReportName = &v
	return s
}

func (s *ListCspmAiReportHistoryResponseBodyList) SetStartTime(v int64) *ListCspmAiReportHistoryResponseBodyList {
	s.StartTime = &v
	return s
}

func (s *ListCspmAiReportHistoryResponseBodyList) SetStatus(v string) *ListCspmAiReportHistoryResponseBodyList {
	s.Status = &v
	return s
}

func (s *ListCspmAiReportHistoryResponseBodyList) SetTaskType(v int32) *ListCspmAiReportHistoryResponseBodyList {
	s.TaskType = &v
	return s
}

func (s *ListCspmAiReportHistoryResponseBodyList) SetVendors(v []*string) *ListCspmAiReportHistoryResponseBodyList {
	s.Vendors = v
	return s
}

func (s *ListCspmAiReportHistoryResponseBodyList) Validate() error {
	if s.CheckScope != nil {
		for _, item := range s.CheckScope {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListCspmAiReportHistoryResponseBodyListCheckScope struct {
	// The secondary category of the check scope: the list of standard IDs. These values are obtained from the standard IDs returned by ListCheckStandard and represent a snapshot of the check scope when the report was submitted.
	StandardIds []*int64 `json:"StandardIds,omitempty" xml:"StandardIds,omitempty" type:"Repeated"`
	// The primary category of the check scope, which is the check item standard type. This value is obtained from the standard Type returned by ListCheckStandard and is driven by configuration. Valid values in the code: AISPM (AI security posture), IDENTITY_PERMISSION (identity and permissions), RISK (risk), and COMPLIANCE (compliance).
	//
	// example:
	//
	// IDENTITY_PERMISSION
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListCspmAiReportHistoryResponseBodyListCheckScope) String() string {
	return dara.Prettify(s)
}

func (s ListCspmAiReportHistoryResponseBodyListCheckScope) GoString() string {
	return s.String()
}

func (s *ListCspmAiReportHistoryResponseBodyListCheckScope) GetStandardIds() []*int64 {
	return s.StandardIds
}

func (s *ListCspmAiReportHistoryResponseBodyListCheckScope) GetType() *string {
	return s.Type
}

func (s *ListCspmAiReportHistoryResponseBodyListCheckScope) SetStandardIds(v []*int64) *ListCspmAiReportHistoryResponseBodyListCheckScope {
	s.StandardIds = v
	return s
}

func (s *ListCspmAiReportHistoryResponseBodyListCheckScope) SetType(v string) *ListCspmAiReportHistoryResponseBodyListCheckScope {
	s.Type = &v
	return s
}

func (s *ListCspmAiReportHistoryResponseBodyListCheckScope) Validate() error {
	return dara.Validate(s)
}

type ListCspmAiReportHistoryResponseBodyPageInfo struct {
	// The actual number of entries returned on the current page.
	//
	// example:
	//
	// 10
	Count *int32 `json:"Count,omitempty" xml:"Count,omitempty"`
	// The current page number.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The number of entries displayed per page. This value is the effective value of the PageSize parameter in the echo request.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of reports that meet the filter conditions.
	//
	// example:
	//
	// 30
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListCspmAiReportHistoryResponseBodyPageInfo) String() string {
	return dara.Prettify(s)
}

func (s ListCspmAiReportHistoryResponseBodyPageInfo) GoString() string {
	return s.String()
}

func (s *ListCspmAiReportHistoryResponseBodyPageInfo) GetCount() *int32 {
	return s.Count
}

func (s *ListCspmAiReportHistoryResponseBodyPageInfo) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListCspmAiReportHistoryResponseBodyPageInfo) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListCspmAiReportHistoryResponseBodyPageInfo) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListCspmAiReportHistoryResponseBodyPageInfo) SetCount(v int32) *ListCspmAiReportHistoryResponseBodyPageInfo {
	s.Count = &v
	return s
}

func (s *ListCspmAiReportHistoryResponseBodyPageInfo) SetCurrentPage(v int32) *ListCspmAiReportHistoryResponseBodyPageInfo {
	s.CurrentPage = &v
	return s
}

func (s *ListCspmAiReportHistoryResponseBodyPageInfo) SetPageSize(v int32) *ListCspmAiReportHistoryResponseBodyPageInfo {
	s.PageSize = &v
	return s
}

func (s *ListCspmAiReportHistoryResponseBodyPageInfo) SetTotalCount(v int32) *ListCspmAiReportHistoryResponseBodyPageInfo {
	s.TotalCount = &v
	return s
}

func (s *ListCspmAiReportHistoryResponseBodyPageInfo) Validate() error {
	return dara.Validate(s)
}
