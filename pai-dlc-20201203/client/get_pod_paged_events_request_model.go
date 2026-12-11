// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPodPagedEventsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v string) *GetPodPagedEventsRequest
	GetEndTime() *string
	SetKeyWords(v string) *GetPodPagedEventsRequest
	GetKeyWords() *string
	SetMaxLines(v int32) *GetPodPagedEventsRequest
	GetMaxLines() *int32
	SetOffset(v int32) *GetPodPagedEventsRequest
	GetOffset() *int32
	SetPodUids(v string) *GetPodPagedEventsRequest
	GetPodUids() *string
	SetReverse(v bool) *GetPodPagedEventsRequest
	GetReverse() *bool
	SetStartTime(v string) *GetPodPagedEventsRequest
	GetStartTime() *string
	SetToken(v string) *GetPodPagedEventsRequest
	GetToken() *string
}

type GetPodPagedEventsRequest struct {
	// The end time of the time range for the query. Events within the [StartTime, EndTime) range are queried. The time is in UTC. If the job is running, the default value is the current time. If the job has finished or stopped, the default value is the end time of the job.
	//
	// example:
	//
	// 2020-11-08T18:00:00Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The search keyword. If this parameter is specified, the filtered events are returned. By default, this parameter is empty and all events are retrieved.
	//
	// example:
	//
	// Error
	KeyWords *string `json:"KeyWords,omitempty" xml:"KeyWords,omitempty"`
	// The maximum number of events to return.
	//
	// example:
	//
	// 100
	MaxLines *int32 `json:"MaxLines,omitempty" xml:"MaxLines,omitempty"`
	// The bias for paging in the paged query of events. The starting value is 0. Default value: 0.
	//
	// example:
	//
	// 10
	Offset *int32 `json:"Offset,omitempty" xml:"Offset,omitempty"`
	// The list of UIDs of the historical nodes to query. If this parameter is left empty, the events of the current pod and historical pods are queried by default. Multiple UIDs are concatenated into a string with commas (,).
	//
	// example:
	//
	// 5e4afefa-cc1e-49cf-bc87-xxxx,3ba4f9de-c4a8-45d3-972a-75645bxxxx
	PodUids *string `json:"PodUids,omitempty" xml:"PodUids,omitempty"`
	// Specifies whether to search logs in reverse order. If this parameter is set to true, logs with an offset less than the specified value are searched, and the returned logs are sorted in reverse chronological order. If this parameter is set to false, logs are returned in normal order.
	Reverse *bool `json:"Reverse,omitempty" xml:"Reverse,omitempty"`
	// The start time of the time range for the query. Events within the [StartTime, EndTime) range are queried. If this parameter is left empty, the start time of the job is used by default.
	//
	// example:
	//
	// 2020-11-08T16:00:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The temporary token used for authentication.
	//
	// example:
	//
	// eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9*****
	Token *string `json:"Token,omitempty" xml:"Token,omitempty"`
}

func (s GetPodPagedEventsRequest) String() string {
	return dara.Prettify(s)
}

func (s GetPodPagedEventsRequest) GoString() string {
	return s.String()
}

func (s *GetPodPagedEventsRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *GetPodPagedEventsRequest) GetKeyWords() *string {
	return s.KeyWords
}

func (s *GetPodPagedEventsRequest) GetMaxLines() *int32 {
	return s.MaxLines
}

func (s *GetPodPagedEventsRequest) GetOffset() *int32 {
	return s.Offset
}

func (s *GetPodPagedEventsRequest) GetPodUids() *string {
	return s.PodUids
}

func (s *GetPodPagedEventsRequest) GetReverse() *bool {
	return s.Reverse
}

func (s *GetPodPagedEventsRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *GetPodPagedEventsRequest) GetToken() *string {
	return s.Token
}

func (s *GetPodPagedEventsRequest) SetEndTime(v string) *GetPodPagedEventsRequest {
	s.EndTime = &v
	return s
}

func (s *GetPodPagedEventsRequest) SetKeyWords(v string) *GetPodPagedEventsRequest {
	s.KeyWords = &v
	return s
}

func (s *GetPodPagedEventsRequest) SetMaxLines(v int32) *GetPodPagedEventsRequest {
	s.MaxLines = &v
	return s
}

func (s *GetPodPagedEventsRequest) SetOffset(v int32) *GetPodPagedEventsRequest {
	s.Offset = &v
	return s
}

func (s *GetPodPagedEventsRequest) SetPodUids(v string) *GetPodPagedEventsRequest {
	s.PodUids = &v
	return s
}

func (s *GetPodPagedEventsRequest) SetReverse(v bool) *GetPodPagedEventsRequest {
	s.Reverse = &v
	return s
}

func (s *GetPodPagedEventsRequest) SetStartTime(v string) *GetPodPagedEventsRequest {
	s.StartTime = &v
	return s
}

func (s *GetPodPagedEventsRequest) SetToken(v string) *GetPodPagedEventsRequest {
	s.Token = &v
	return s
}

func (s *GetPodPagedEventsRequest) Validate() error {
	return dara.Validate(s)
}
