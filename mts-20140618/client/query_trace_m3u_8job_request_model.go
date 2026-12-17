// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryTraceM3u8JobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCreateTimeEnd(v int64) *QueryTraceM3u8JobRequest
	GetCreateTimeEnd() *int64
	SetCreateTimeStart(v int64) *QueryTraceM3u8JobRequest
	GetCreateTimeStart() *int64
	SetJobId(v string) *QueryTraceM3u8JobRequest
	GetJobId() *string
	SetPageNumber(v int64) *QueryTraceM3u8JobRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *QueryTraceM3u8JobRequest
	GetPageSize() *int64
}

type QueryTraceM3u8JobRequest struct {
	// The end of the creation time range. The value is a UNIX timestamp.
	//
	// example:
	//
	// 1527441303
	CreateTimeEnd *int64 `json:"CreateTimeEnd,omitempty" xml:"CreateTimeEnd,omitempty"`
	// The start of the creation time range. The value is a UNIX timestamp.
	//
	// example:
	//
	// 1527441300
	CreateTimeStart *int64 `json:"CreateTimeStart,omitempty" xml:"CreateTimeStart,omitempty"`
	// The job ID. You can obtain the job ID from the response parameters of the API operation used to submit a video tracing watermark M3U8 job.
	//
	// example:
	//
	// 88c6ca184c0e47098a5b665e2a12****
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
}

func (s QueryTraceM3u8JobRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryTraceM3u8JobRequest) GoString() string {
	return s.String()
}

func (s *QueryTraceM3u8JobRequest) GetCreateTimeEnd() *int64 {
	return s.CreateTimeEnd
}

func (s *QueryTraceM3u8JobRequest) GetCreateTimeStart() *int64 {
	return s.CreateTimeStart
}

func (s *QueryTraceM3u8JobRequest) GetJobId() *string {
	return s.JobId
}

func (s *QueryTraceM3u8JobRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *QueryTraceM3u8JobRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *QueryTraceM3u8JobRequest) SetCreateTimeEnd(v int64) *QueryTraceM3u8JobRequest {
	s.CreateTimeEnd = &v
	return s
}

func (s *QueryTraceM3u8JobRequest) SetCreateTimeStart(v int64) *QueryTraceM3u8JobRequest {
	s.CreateTimeStart = &v
	return s
}

func (s *QueryTraceM3u8JobRequest) SetJobId(v string) *QueryTraceM3u8JobRequest {
	s.JobId = &v
	return s
}

func (s *QueryTraceM3u8JobRequest) SetPageNumber(v int64) *QueryTraceM3u8JobRequest {
	s.PageNumber = &v
	return s
}

func (s *QueryTraceM3u8JobRequest) SetPageSize(v int64) *QueryTraceM3u8JobRequest {
	s.PageSize = &v
	return s
}

func (s *QueryTraceM3u8JobRequest) Validate() error {
	return dara.Validate(s)
}
