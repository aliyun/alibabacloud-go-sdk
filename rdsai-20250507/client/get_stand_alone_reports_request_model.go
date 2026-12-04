// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStandAloneReportsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v string) *GetStandAloneReportsRequest
	GetEndTime() *string
	SetPageNumber(v int64) *GetStandAloneReportsRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *GetStandAloneReportsRequest
	GetPageSize() *int64
	SetReportType(v string) *GetStandAloneReportsRequest
	GetReportType() *string
	SetStartTime(v string) *GetStandAloneReportsRequest
	GetStartTime() *string
}

type GetStandAloneReportsRequest struct {
	// The end time for filtering in the YYYY-MM-DDTHH:mm:ssZ format. If not specified, no filtering is applied.
	//
	// example:
	//
	// 2026-01-19T02:20:20Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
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
	// The report type. Valid values: mysql: standard inspection compatible type. rds_custom_report: extended report type. If not specified, no filtering by report type is applied.
	//
	// example:
	//
	// mysql
	ReportType *string `json:"ReportType,omitempty" xml:"ReportType,omitempty"`
	// The start time for filtering in the YYYY-MM-DDTHH:mm:ssZ format. If not specified, no filtering is applied.
	//
	// example:
	//
	// 2025-03-11T02:09:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s GetStandAloneReportsRequest) String() string {
	return dara.Prettify(s)
}

func (s GetStandAloneReportsRequest) GoString() string {
	return s.String()
}

func (s *GetStandAloneReportsRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *GetStandAloneReportsRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *GetStandAloneReportsRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *GetStandAloneReportsRequest) GetReportType() *string {
	return s.ReportType
}

func (s *GetStandAloneReportsRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *GetStandAloneReportsRequest) SetEndTime(v string) *GetStandAloneReportsRequest {
	s.EndTime = &v
	return s
}

func (s *GetStandAloneReportsRequest) SetPageNumber(v int64) *GetStandAloneReportsRequest {
	s.PageNumber = &v
	return s
}

func (s *GetStandAloneReportsRequest) SetPageSize(v int64) *GetStandAloneReportsRequest {
	s.PageSize = &v
	return s
}

func (s *GetStandAloneReportsRequest) SetReportType(v string) *GetStandAloneReportsRequest {
	s.ReportType = &v
	return s
}

func (s *GetStandAloneReportsRequest) SetStartTime(v string) *GetStandAloneReportsRequest {
	s.StartTime = &v
	return s
}

func (s *GetStandAloneReportsRequest) Validate() error {
	return dara.Validate(s)
}
