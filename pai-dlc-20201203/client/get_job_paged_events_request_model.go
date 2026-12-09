// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetJobPagedEventsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v string) *GetJobPagedEventsRequest
	GetEndTime() *string
	SetKeyWords(v string) *GetJobPagedEventsRequest
	GetKeyWords() *string
	SetMaxLines(v int32) *GetJobPagedEventsRequest
	GetMaxLines() *int32
	SetOffset(v int32) *GetJobPagedEventsRequest
	GetOffset() *int32
	SetPods(v string) *GetJobPagedEventsRequest
	GetPods() *string
	SetReverse(v bool) *GetJobPagedEventsRequest
	GetReverse() *bool
	SetStartTime(v string) *GetJobPagedEventsRequest
	GetStartTime() *string
	SetToken(v string) *GetJobPagedEventsRequest
	GetToken() *string
}

type GetJobPagedEventsRequest struct {
	// The end time of the time range for the query. Events within the [StartTime, EndTime) interval are queried. The time is in UTC. If the job is running, the default value is the current time. If the job has finished or stopped, the default value is the end time of the job.
	//
	// example:
	//
	// 2020-11-08T18:00:00Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The search keyword. If this parameter is not empty, the searched events are returned. If this parameter is left empty, all events are returned.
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
	// The offset for paging events. The starting value is 0. Default value: 0.
	//
	// example:
	//
	// 10
	Offset *int32 `json:"Offset,omitempty" xml:"Offset,omitempty"`
	// The IDs of the job pods to query. Separate multiple pod IDs with commas (,). If this parameter is left empty, events of all nodes are returned.
	//
	// example:
	//
	// dlcxxxxxxx-master-0,dlcxxxxxxx-worker-0
	Pods *string `json:"Pods,omitempty" xml:"Pods,omitempty"`
	// Specifies whether to search logs in reverse order. If this parameter is set to true, logs with an offset less than the specified offset are searched, and the returned logs are sorted in reverse chronological order. If this parameter is set to false, logs are returned in normal order.
	Reverse *bool `json:"Reverse,omitempty" xml:"Reverse,omitempty"`
	// The start time of the time range for the query. Events within the [StartTime, EndTime) interval are queried. If this parameter is left empty, the start time of the job is used by default.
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

func (s GetJobPagedEventsRequest) String() string {
	return dara.Prettify(s)
}

func (s GetJobPagedEventsRequest) GoString() string {
	return s.String()
}

func (s *GetJobPagedEventsRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *GetJobPagedEventsRequest) GetKeyWords() *string {
	return s.KeyWords
}

func (s *GetJobPagedEventsRequest) GetMaxLines() *int32 {
	return s.MaxLines
}

func (s *GetJobPagedEventsRequest) GetOffset() *int32 {
	return s.Offset
}

func (s *GetJobPagedEventsRequest) GetPods() *string {
	return s.Pods
}

func (s *GetJobPagedEventsRequest) GetReverse() *bool {
	return s.Reverse
}

func (s *GetJobPagedEventsRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *GetJobPagedEventsRequest) GetToken() *string {
	return s.Token
}

func (s *GetJobPagedEventsRequest) SetEndTime(v string) *GetJobPagedEventsRequest {
	s.EndTime = &v
	return s
}

func (s *GetJobPagedEventsRequest) SetKeyWords(v string) *GetJobPagedEventsRequest {
	s.KeyWords = &v
	return s
}

func (s *GetJobPagedEventsRequest) SetMaxLines(v int32) *GetJobPagedEventsRequest {
	s.MaxLines = &v
	return s
}

func (s *GetJobPagedEventsRequest) SetOffset(v int32) *GetJobPagedEventsRequest {
	s.Offset = &v
	return s
}

func (s *GetJobPagedEventsRequest) SetPods(v string) *GetJobPagedEventsRequest {
	s.Pods = &v
	return s
}

func (s *GetJobPagedEventsRequest) SetReverse(v bool) *GetJobPagedEventsRequest {
	s.Reverse = &v
	return s
}

func (s *GetJobPagedEventsRequest) SetStartTime(v string) *GetJobPagedEventsRequest {
	s.StartTime = &v
	return s
}

func (s *GetJobPagedEventsRequest) SetToken(v string) *GetJobPagedEventsRequest {
	s.Token = &v
	return s
}

func (s *GetJobPagedEventsRequest) Validate() error {
	return dara.Validate(s)
}
