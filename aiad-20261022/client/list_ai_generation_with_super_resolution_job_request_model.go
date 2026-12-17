// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAiGenerationWithSuperResolutionJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v string) *ListAiGenerationWithSuperResolutionJobRequest
	GetEndTime() *string
	SetPageNumber(v int32) *ListAiGenerationWithSuperResolutionJobRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListAiGenerationWithSuperResolutionJobRequest
	GetPageSize() *int32
	SetStartTime(v string) *ListAiGenerationWithSuperResolutionJobRequest
	GetStartTime() *string
	SetStatuses(v []*string) *ListAiGenerationWithSuperResolutionJobRequest
	GetStatuses() []*string
	SetTeamId(v string) *ListAiGenerationWithSuperResolutionJobRequest
	GetTeamId() *string
	SetYikeLang(v string) *ListAiGenerationWithSuperResolutionJobRequest
	GetYikeLang() *string
}

type ListAiGenerationWithSuperResolutionJobRequest struct {
	// The upper limit of the creation time, inclusive. Specify the time in the ISO 8601 standard with a time zone. The value cannot be earlier than StartTime.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mmZ
	//
	// example:
	//
	// 2026-12-17T08:00:00Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The page number. Pages start from 1. Default value: 1. The pagination offset, which is calculated by using the formula (PageNumber - 1) × PageSize, cannot exceed 2147483647.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of tasks to return on each page. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The lower limit of the creation time, inclusive. Specify the time in the ISO 8601 standard with a time zone.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mmZ
	//
	// example:
	//
	// 2026-12-17T00:00:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// Filters tasks by status. You can specify up to four statuses. If you omit this parameter or pass an empty array, tasks of all statuses are queried.
	Statuses []*string `json:"Statuses,omitempty" xml:"Statuses,omitempty" type:"Repeated"`
	// The ID of the team that defines the query scope. Only teams under the current account are supported. If you omit this parameter, the default team is used.
	//
	// example:
	//
	// 1234567890123456_default
	TeamId *string `json:"TeamId,omitempty" xml:"TeamId,omitempty"`
	// The language for error messages when a request fails. Valid values: zh-CN (Simplified Chinese) and en-US (English). Default value: zh-CN. The ErrorMessage for a failed task is always in English.
	//
	// example:
	//
	// zh-CN
	YikeLang *string `json:"YikeLang,omitempty" xml:"YikeLang,omitempty"`
}

func (s ListAiGenerationWithSuperResolutionJobRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAiGenerationWithSuperResolutionJobRequest) GoString() string {
	return s.String()
}

func (s *ListAiGenerationWithSuperResolutionJobRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *ListAiGenerationWithSuperResolutionJobRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListAiGenerationWithSuperResolutionJobRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListAiGenerationWithSuperResolutionJobRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *ListAiGenerationWithSuperResolutionJobRequest) GetStatuses() []*string {
	return s.Statuses
}

func (s *ListAiGenerationWithSuperResolutionJobRequest) GetTeamId() *string {
	return s.TeamId
}

func (s *ListAiGenerationWithSuperResolutionJobRequest) GetYikeLang() *string {
	return s.YikeLang
}

func (s *ListAiGenerationWithSuperResolutionJobRequest) SetEndTime(v string) *ListAiGenerationWithSuperResolutionJobRequest {
	s.EndTime = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobRequest) SetPageNumber(v int32) *ListAiGenerationWithSuperResolutionJobRequest {
	s.PageNumber = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobRequest) SetPageSize(v int32) *ListAiGenerationWithSuperResolutionJobRequest {
	s.PageSize = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobRequest) SetStartTime(v string) *ListAiGenerationWithSuperResolutionJobRequest {
	s.StartTime = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobRequest) SetStatuses(v []*string) *ListAiGenerationWithSuperResolutionJobRequest {
	s.Statuses = v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobRequest) SetTeamId(v string) *ListAiGenerationWithSuperResolutionJobRequest {
	s.TeamId = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobRequest) SetYikeLang(v string) *ListAiGenerationWithSuperResolutionJobRequest {
	s.YikeLang = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobRequest) Validate() error {
	return dara.Validate(s)
}
