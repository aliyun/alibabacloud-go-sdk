// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAiGenerationWithSuperResolutionJobShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v string) *ListAiGenerationWithSuperResolutionJobShrinkRequest
	GetEndTime() *string
	SetPageNumber(v int32) *ListAiGenerationWithSuperResolutionJobShrinkRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListAiGenerationWithSuperResolutionJobShrinkRequest
	GetPageSize() *int32
	SetStartTime(v string) *ListAiGenerationWithSuperResolutionJobShrinkRequest
	GetStartTime() *string
	SetStatusesShrink(v string) *ListAiGenerationWithSuperResolutionJobShrinkRequest
	GetStatusesShrink() *string
	SetTeamId(v string) *ListAiGenerationWithSuperResolutionJobShrinkRequest
	GetTeamId() *string
	SetYikeLang(v string) *ListAiGenerationWithSuperResolutionJobShrinkRequest
	GetYikeLang() *string
}

type ListAiGenerationWithSuperResolutionJobShrinkRequest struct {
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
	StatusesShrink *string `json:"Statuses,omitempty" xml:"Statuses,omitempty"`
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

func (s ListAiGenerationWithSuperResolutionJobShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAiGenerationWithSuperResolutionJobShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListAiGenerationWithSuperResolutionJobShrinkRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *ListAiGenerationWithSuperResolutionJobShrinkRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListAiGenerationWithSuperResolutionJobShrinkRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListAiGenerationWithSuperResolutionJobShrinkRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *ListAiGenerationWithSuperResolutionJobShrinkRequest) GetStatusesShrink() *string {
	return s.StatusesShrink
}

func (s *ListAiGenerationWithSuperResolutionJobShrinkRequest) GetTeamId() *string {
	return s.TeamId
}

func (s *ListAiGenerationWithSuperResolutionJobShrinkRequest) GetYikeLang() *string {
	return s.YikeLang
}

func (s *ListAiGenerationWithSuperResolutionJobShrinkRequest) SetEndTime(v string) *ListAiGenerationWithSuperResolutionJobShrinkRequest {
	s.EndTime = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobShrinkRequest) SetPageNumber(v int32) *ListAiGenerationWithSuperResolutionJobShrinkRequest {
	s.PageNumber = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobShrinkRequest) SetPageSize(v int32) *ListAiGenerationWithSuperResolutionJobShrinkRequest {
	s.PageSize = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobShrinkRequest) SetStartTime(v string) *ListAiGenerationWithSuperResolutionJobShrinkRequest {
	s.StartTime = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobShrinkRequest) SetStatusesShrink(v string) *ListAiGenerationWithSuperResolutionJobShrinkRequest {
	s.StatusesShrink = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobShrinkRequest) SetTeamId(v string) *ListAiGenerationWithSuperResolutionJobShrinkRequest {
	s.TeamId = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobShrinkRequest) SetYikeLang(v string) *ListAiGenerationWithSuperResolutionJobShrinkRequest {
	s.YikeLang = &v
	return s
}

func (s *ListAiGenerationWithSuperResolutionJobShrinkRequest) Validate() error {
	return dara.Validate(s)
}
