// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListLiveSnapshotJobsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v string) *ListLiveSnapshotJobsRequest
	GetEndTime() *string
	SetPageNo(v int32) *ListLiveSnapshotJobsRequest
	GetPageNo() *int32
	SetPageSize(v int32) *ListLiveSnapshotJobsRequest
	GetPageSize() *int32
	SetSearchKeyWord(v string) *ListLiveSnapshotJobsRequest
	GetSearchKeyWord() *string
	SetSortBy(v string) *ListLiveSnapshotJobsRequest
	GetSortBy() *string
	SetStartTime(v string) *ListLiveSnapshotJobsRequest
	GetStartTime() *string
	SetStatus(v string) *ListLiveSnapshotJobsRequest
	GetStatus() *string
}

type ListLiveSnapshotJobsRequest struct {
	// The end time of the query. Specify the time in the ISO 8601 standard in the yyyy-MM-ddTHH:mm:ssZ format. The time must be in UTC.
	//
	// - Default value: 7 days after the start time.
	//
	// - The interval between StartTime and EndTime cannot exceed 30 days.
	//
	// example:
	//
	// 2022-02-02T23:59:59Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The page number. Valid values: [1, n). Default value: 1.
	//
	// example:
	//
	// 1
	PageNo *int32 `json:"PageNo,omitempty" xml:"PageNo,omitempty"`
	// The number of entries per page. Valid values: [1, 100]. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The search keyword. You can search by job ID or job name. Fuzzy match is supported for job names.
	//
	// - The maximum length is 128 characters.
	//
	// example:
	//
	// ****a046-263c-3560-978a-fb287782****
	SearchKeyWord *string `json:"SearchKeyWord,omitempty" xml:"SearchKeyWord,omitempty"`
	// The sort order. Jobs are sorted by creation time. Default value: desc.
	//
	// example:
	//
	// desc
	SortBy *string `json:"SortBy,omitempty" xml:"SortBy,omitempty"`
	// The start time of the query. Specify the time in the ISO 8601 standard in the yyyy-MM-ddTHH:mm:ssZ format. The time must be in UTC.
	//
	// - Default value: 7 days ago.
	//
	// - The interval between StartTime and EndTime cannot exceed 30 days.
	//
	// example:
	//
	// 2022-02-02T00:00:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The status used to filter jobs. By default, jobs in all states are queried.
	//
	// example:
	//
	// started
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ListLiveSnapshotJobsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListLiveSnapshotJobsRequest) GoString() string {
	return s.String()
}

func (s *ListLiveSnapshotJobsRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *ListLiveSnapshotJobsRequest) GetPageNo() *int32 {
	return s.PageNo
}

func (s *ListLiveSnapshotJobsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListLiveSnapshotJobsRequest) GetSearchKeyWord() *string {
	return s.SearchKeyWord
}

func (s *ListLiveSnapshotJobsRequest) GetSortBy() *string {
	return s.SortBy
}

func (s *ListLiveSnapshotJobsRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *ListLiveSnapshotJobsRequest) GetStatus() *string {
	return s.Status
}

func (s *ListLiveSnapshotJobsRequest) SetEndTime(v string) *ListLiveSnapshotJobsRequest {
	s.EndTime = &v
	return s
}

func (s *ListLiveSnapshotJobsRequest) SetPageNo(v int32) *ListLiveSnapshotJobsRequest {
	s.PageNo = &v
	return s
}

func (s *ListLiveSnapshotJobsRequest) SetPageSize(v int32) *ListLiveSnapshotJobsRequest {
	s.PageSize = &v
	return s
}

func (s *ListLiveSnapshotJobsRequest) SetSearchKeyWord(v string) *ListLiveSnapshotJobsRequest {
	s.SearchKeyWord = &v
	return s
}

func (s *ListLiveSnapshotJobsRequest) SetSortBy(v string) *ListLiveSnapshotJobsRequest {
	s.SortBy = &v
	return s
}

func (s *ListLiveSnapshotJobsRequest) SetStartTime(v string) *ListLiveSnapshotJobsRequest {
	s.StartTime = &v
	return s
}

func (s *ListLiveSnapshotJobsRequest) SetStatus(v string) *ListLiveSnapshotJobsRequest {
	s.Status = &v
	return s
}

func (s *ListLiveSnapshotJobsRequest) Validate() error {
	return dara.Validate(s)
}
