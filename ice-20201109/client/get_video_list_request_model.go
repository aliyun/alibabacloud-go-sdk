// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetVideoListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCateId(v int64) *GetVideoListRequest
	GetCateId() *int64
	SetEndTime(v string) *GetVideoListRequest
	GetEndTime() *string
	SetPageNo(v int32) *GetVideoListRequest
	GetPageNo() *int32
	SetPageSize(v int32) *GetVideoListRequest
	GetPageSize() *int32
	SetSortBy(v string) *GetVideoListRequest
	GetSortBy() *string
	SetStartTime(v string) *GetVideoListRequest
	GetStartTime() *string
	SetStatus(v string) *GetVideoListRequest
	GetStatus() *string
}

type GetVideoListRequest struct {
	// The category ID.
	//
	// example:
	//
	// 781111
	CateId *int64 `json:"CateId,omitempty" xml:"CateId,omitempty"`
	// The end time for the creation time filter. The end time must be later than the start time. Format: yyyy-MM-ddTHH:mm:ssZ (UTC time).
	//
	// example:
	//
	// 2017-01-11T12:59:00Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The current page number. Default value: 1.
	//
	// example:
	//
	// 1
	PageNo *int32 `json:"PageNo,omitempty" xml:"PageNo,omitempty"`
	// The number of entries to return on each page. Default value: 10. Maximum value: 50.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The sorting method for query results. Valid values:
	//
	// - CreationTime:Desc: Sorts query results by creation time in descending order. This is the default value.
	//
	// - CreationTime:Asc: Sorts query results by creation time in ascending order.
	//
	// example:
	//
	// CreationTime:Asc
	SortBy *string `json:"SortBy,omitempty" xml:"SortBy,omitempty"`
	// The start time for the creation time filter. Format: yyyy-MM-ddTHH:mm:ssZ (UTC time).
	//
	// example:
	//
	// 2017-01-11T12:00:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The video status. You can specify multiple statuses separated by commas (,).
	//
	// example:
	//
	// Uploading,Normal
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s GetVideoListRequest) String() string {
	return dara.Prettify(s)
}

func (s GetVideoListRequest) GoString() string {
	return s.String()
}

func (s *GetVideoListRequest) GetCateId() *int64 {
	return s.CateId
}

func (s *GetVideoListRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *GetVideoListRequest) GetPageNo() *int32 {
	return s.PageNo
}

func (s *GetVideoListRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *GetVideoListRequest) GetSortBy() *string {
	return s.SortBy
}

func (s *GetVideoListRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *GetVideoListRequest) GetStatus() *string {
	return s.Status
}

func (s *GetVideoListRequest) SetCateId(v int64) *GetVideoListRequest {
	s.CateId = &v
	return s
}

func (s *GetVideoListRequest) SetEndTime(v string) *GetVideoListRequest {
	s.EndTime = &v
	return s
}

func (s *GetVideoListRequest) SetPageNo(v int32) *GetVideoListRequest {
	s.PageNo = &v
	return s
}

func (s *GetVideoListRequest) SetPageSize(v int32) *GetVideoListRequest {
	s.PageSize = &v
	return s
}

func (s *GetVideoListRequest) SetSortBy(v string) *GetVideoListRequest {
	s.SortBy = &v
	return s
}

func (s *GetVideoListRequest) SetStartTime(v string) *GetVideoListRequest {
	s.StartTime = &v
	return s
}

func (s *GetVideoListRequest) SetStatus(v string) *GetVideoListRequest {
	s.Status = &v
	return s
}

func (s *GetVideoListRequest) Validate() error {
	return dara.Validate(s)
}
