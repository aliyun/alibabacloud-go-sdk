// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListLiveTranscodeJobsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetKeyWord(v string) *ListLiveTranscodeJobsRequest
	GetKeyWord() *string
	SetPageNo(v int32) *ListLiveTranscodeJobsRequest
	GetPageNo() *int32
	SetPageSize(v int32) *ListLiveTranscodeJobsRequest
	GetPageSize() *int32
	SetSortBy(v string) *ListLiveTranscodeJobsRequest
	GetSortBy() *string
	SetStartMode(v int32) *ListLiveTranscodeJobsRequest
	GetStartMode() *int32
	SetStatus(v int32) *ListLiveTranscodeJobsRequest
	GetStatus() *int32
	SetType(v string) *ListLiveTranscodeJobsRequest
	GetType() *string
}

type ListLiveTranscodeJobsRequest struct {
	// The search keyword. You can search by job ID or name. Fuzzy match is supported for job names.
	//
	// example:
	//
	// 24ecbb5c-4f98-4194-9400-f17102e27fc5
	KeyWord *string `json:"KeyWord,omitempty" xml:"KeyWord,omitempty"`
	// The page number. Default value: 1.
	//
	// example:
	//
	// 1
	PageNo *int32 `json:"PageNo,omitempty" xml:"PageNo,omitempty"`
	// The number of entries per page. Default value: 10. Maximum value: 100.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The sort order based on CreateTime. Default value: desc. Valid values:
	//
	// - asc: Ascending order.
	//
	// - desc: Descending order.
	//
	// example:
	//
	// asc
	SortBy *string `json:"SortBy,omitempty" xml:"SortBy,omitempty"`
	// The start mode. Valid values:
	//
	// - 0: Starts immediately.
	//
	// - 1: Starts at a scheduled time.
	//
	// example:
	//
	// 0
	StartMode *int32 `json:"StartMode,omitempty" xml:"StartMode,omitempty"`
	// The job status. Valid values:
	//
	// - 0: Not started.
	//
	// - 1: Running.
	//
	// - 2: Stopped.
	//
	// example:
	//
	// 1
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The template type corresponding to the transcoding job. Valid values:
	//
	// - normal: Standard template.
	//
	// - narrow-band: Narrowband HD template.
	//
	// - audio-only: Audio-only template.
	//
	// - origin: Original quality template.
	//
	// example:
	//
	// normal
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListLiveTranscodeJobsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListLiveTranscodeJobsRequest) GoString() string {
	return s.String()
}

func (s *ListLiveTranscodeJobsRequest) GetKeyWord() *string {
	return s.KeyWord
}

func (s *ListLiveTranscodeJobsRequest) GetPageNo() *int32 {
	return s.PageNo
}

func (s *ListLiveTranscodeJobsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListLiveTranscodeJobsRequest) GetSortBy() *string {
	return s.SortBy
}

func (s *ListLiveTranscodeJobsRequest) GetStartMode() *int32 {
	return s.StartMode
}

func (s *ListLiveTranscodeJobsRequest) GetStatus() *int32 {
	return s.Status
}

func (s *ListLiveTranscodeJobsRequest) GetType() *string {
	return s.Type
}

func (s *ListLiveTranscodeJobsRequest) SetKeyWord(v string) *ListLiveTranscodeJobsRequest {
	s.KeyWord = &v
	return s
}

func (s *ListLiveTranscodeJobsRequest) SetPageNo(v int32) *ListLiveTranscodeJobsRequest {
	s.PageNo = &v
	return s
}

func (s *ListLiveTranscodeJobsRequest) SetPageSize(v int32) *ListLiveTranscodeJobsRequest {
	s.PageSize = &v
	return s
}

func (s *ListLiveTranscodeJobsRequest) SetSortBy(v string) *ListLiveTranscodeJobsRequest {
	s.SortBy = &v
	return s
}

func (s *ListLiveTranscodeJobsRequest) SetStartMode(v int32) *ListLiveTranscodeJobsRequest {
	s.StartMode = &v
	return s
}

func (s *ListLiveTranscodeJobsRequest) SetStatus(v int32) *ListLiveTranscodeJobsRequest {
	s.Status = &v
	return s
}

func (s *ListLiveTranscodeJobsRequest) SetType(v string) *ListLiveTranscodeJobsRequest {
	s.Type = &v
	return s
}

func (s *ListLiveTranscodeJobsRequest) Validate() error {
	return dara.Validate(s)
}
