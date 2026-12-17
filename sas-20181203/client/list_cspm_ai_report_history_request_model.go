// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCspmAiReportHistoryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *ListCspmAiReportHistoryRequest
	GetCurrentPage() *int32
	SetEndTime(v int32) *ListCspmAiReportHistoryRequest
	GetEndTime() *int32
	SetKeyword(v string) *ListCspmAiReportHistoryRequest
	GetKeyword() *string
	SetMaxResults(v int32) *ListCspmAiReportHistoryRequest
	GetMaxResults() *int32
	SetMode(v string) *ListCspmAiReportHistoryRequest
	GetMode() *string
	SetNextToken(v string) *ListCspmAiReportHistoryRequest
	GetNextToken() *string
	SetPageSize(v int32) *ListCspmAiReportHistoryRequest
	GetPageSize() *int32
	SetStartTime(v int32) *ListCspmAiReportHistoryRequest
	GetStartTime() *int32
	SetStatus(v string) *ListCspmAiReportHistoryRequest
	GetStatus() *string
	SetVendor(v string) *ListCspmAiReportHistoryRequest
	GetVendor() *string
}

type ListCspmAiReportHistoryRequest struct {
	// The current page number. Default value: 1.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The end time of the creation time range.
	//
	// example:
	//
	// 1779178400
	EndTime *int32 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The keyword used for fuzzy matching of report names or ReportId.
	//
	// example:
	//
	// AI-generated report
	Keyword *string `json:"Keyword,omitempty" xml:"Keyword,omitempty"`
	// The maximum number of entries per page for token-based pagination. This is a reserved parameter and does not take effect in the current version. Use CurrentPage and PageSize for pagination.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The generation mode used for filtering.
	//
	// example:
	//
	// HISTORY_DATA
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The token for fetching the next page in token-based pagination. This is a reserved parameter and does not take effect in the current version. Use CurrentPage and PageSize for pagination.
	//
	// example:
	//
	// demo-next-token
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The number of entries per page. Default value: 20.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The start time of the creation time range.
	//
	// example:
	//
	// 1778515200
	StartTime *int32 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The report status used for filtering.
	//
	// example:
	//
	// SUCCESS
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The cloud provider used for filtering.
	//
	// example:
	//
	// AZURE
	Vendor *string `json:"Vendor,omitempty" xml:"Vendor,omitempty"`
}

func (s ListCspmAiReportHistoryRequest) String() string {
	return dara.Prettify(s)
}

func (s ListCspmAiReportHistoryRequest) GoString() string {
	return s.String()
}

func (s *ListCspmAiReportHistoryRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListCspmAiReportHistoryRequest) GetEndTime() *int32 {
	return s.EndTime
}

func (s *ListCspmAiReportHistoryRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListCspmAiReportHistoryRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListCspmAiReportHistoryRequest) GetMode() *string {
	return s.Mode
}

func (s *ListCspmAiReportHistoryRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListCspmAiReportHistoryRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListCspmAiReportHistoryRequest) GetStartTime() *int32 {
	return s.StartTime
}

func (s *ListCspmAiReportHistoryRequest) GetStatus() *string {
	return s.Status
}

func (s *ListCspmAiReportHistoryRequest) GetVendor() *string {
	return s.Vendor
}

func (s *ListCspmAiReportHistoryRequest) SetCurrentPage(v int32) *ListCspmAiReportHistoryRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListCspmAiReportHistoryRequest) SetEndTime(v int32) *ListCspmAiReportHistoryRequest {
	s.EndTime = &v
	return s
}

func (s *ListCspmAiReportHistoryRequest) SetKeyword(v string) *ListCspmAiReportHistoryRequest {
	s.Keyword = &v
	return s
}

func (s *ListCspmAiReportHistoryRequest) SetMaxResults(v int32) *ListCspmAiReportHistoryRequest {
	s.MaxResults = &v
	return s
}

func (s *ListCspmAiReportHistoryRequest) SetMode(v string) *ListCspmAiReportHistoryRequest {
	s.Mode = &v
	return s
}

func (s *ListCspmAiReportHistoryRequest) SetNextToken(v string) *ListCspmAiReportHistoryRequest {
	s.NextToken = &v
	return s
}

func (s *ListCspmAiReportHistoryRequest) SetPageSize(v int32) *ListCspmAiReportHistoryRequest {
	s.PageSize = &v
	return s
}

func (s *ListCspmAiReportHistoryRequest) SetStartTime(v int32) *ListCspmAiReportHistoryRequest {
	s.StartTime = &v
	return s
}

func (s *ListCspmAiReportHistoryRequest) SetStatus(v string) *ListCspmAiReportHistoryRequest {
	s.Status = &v
	return s
}

func (s *ListCspmAiReportHistoryRequest) SetVendor(v string) *ListCspmAiReportHistoryRequest {
	s.Vendor = &v
	return s
}

func (s *ListCspmAiReportHistoryRequest) Validate() error {
	return dara.Validate(s)
}
