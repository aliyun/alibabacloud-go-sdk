// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListVideoSuperResolutionJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *ListVideoSuperResolutionJobRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListVideoSuperResolutionJobRequest
	GetPageSize() *int32
	SetStatus(v string) *ListVideoSuperResolutionJobRequest
	GetStatus() *string
	SetTeamId(v string) *ListVideoSuperResolutionJobRequest
	GetTeamId() *string
	SetYikeLang(v string) *ListVideoSuperResolutionJobRequest
	GetYikeLang() *string
}

type ListVideoSuperResolutionJobRequest struct {
	// The page number. Pages start from 1. Default value: 1. Do not set this parameter to null. The pagination offset, which is calculated by using the formula (PageNumber - 1) × PageSize, cannot exceed 2147483647.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of jobs to return on each page. Valid values: 1 to 100. Default value: 20. Do not set this parameter to null.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The status of the jobs to query. Valid values: CREATED, EXECUTING, FINISHED, and FAILED. You can specify only one status at a time. The value is case-insensitive and leading or trailing spaces are ignored. If this parameter is omitted or an empty string is passed, jobs in all statuses are queried. The value can be up to 32 characters in length and cannot contain control characters.
	//
	// example:
	//
	// FINISHED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The ID of the team to which the query scope belongs. Only teams under the current account are supported. If this parameter is omitted, the default team is used.
	//
	// example:
	//
	// 1234567890123456_default
	TeamId *string `json:"TeamId,omitempty" xml:"TeamId,omitempty"`
	// The optional language for displaying error messages, such as zh-CN and en-US. This parameter only affects the displayed text and does not change the error code or job status.
	//
	// example:
	//
	// zh-CN
	YikeLang *string `json:"YikeLang,omitempty" xml:"YikeLang,omitempty"`
}

func (s ListVideoSuperResolutionJobRequest) String() string {
	return dara.Prettify(s)
}

func (s ListVideoSuperResolutionJobRequest) GoString() string {
	return s.String()
}

func (s *ListVideoSuperResolutionJobRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListVideoSuperResolutionJobRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListVideoSuperResolutionJobRequest) GetStatus() *string {
	return s.Status
}

func (s *ListVideoSuperResolutionJobRequest) GetTeamId() *string {
	return s.TeamId
}

func (s *ListVideoSuperResolutionJobRequest) GetYikeLang() *string {
	return s.YikeLang
}

func (s *ListVideoSuperResolutionJobRequest) SetPageNumber(v int32) *ListVideoSuperResolutionJobRequest {
	s.PageNumber = &v
	return s
}

func (s *ListVideoSuperResolutionJobRequest) SetPageSize(v int32) *ListVideoSuperResolutionJobRequest {
	s.PageSize = &v
	return s
}

func (s *ListVideoSuperResolutionJobRequest) SetStatus(v string) *ListVideoSuperResolutionJobRequest {
	s.Status = &v
	return s
}

func (s *ListVideoSuperResolutionJobRequest) SetTeamId(v string) *ListVideoSuperResolutionJobRequest {
	s.TeamId = &v
	return s
}

func (s *ListVideoSuperResolutionJobRequest) SetYikeLang(v string) *ListVideoSuperResolutionJobRequest {
	s.YikeLang = &v
	return s
}

func (s *ListVideoSuperResolutionJobRequest) Validate() error {
	return dara.Validate(s)
}
