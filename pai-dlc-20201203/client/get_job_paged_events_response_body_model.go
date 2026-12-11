// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetJobPagedEventsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v string) *GetJobPagedEventsResponseBody
	GetEndTime() *string
	SetEvents(v []*EventInfo) *GetJobPagedEventsResponseBody
	GetEvents() []*EventInfo
	SetJobId(v string) *GetJobPagedEventsResponseBody
	GetJobId() *string
	SetLatestEventOffest(v int32) *GetJobPagedEventsResponseBody
	GetLatestEventOffest() *int32
	SetMaxLines(v int32) *GetJobPagedEventsResponseBody
	GetMaxLines() *int32
	SetPods(v []*string) *GetJobPagedEventsResponseBody
	GetPods() []*string
	SetRequestId(v string) *GetJobPagedEventsResponseBody
	GetRequestId() *string
	SetReverse(v bool) *GetJobPagedEventsResponseBody
	GetReverse() *bool
	SetStartTime(v string) *GetJobPagedEventsResponseBody
	GetStartTime() *string
	SetTotalEventsCount(v int32) *GetJobPagedEventsResponseBody
	GetTotalEventsCount() *int32
}

type GetJobPagedEventsResponseBody struct {
	// The end time of the event query. The time is in UTC.
	//
	// example:
	//
	// 2020-11-08T18:00:00Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The list of job events returned in this query.
	Events []*EventInfo `json:"Events,omitempty" xml:"Events,omitempty" type:"Repeated"`
	// The job ID.
	//
	// example:
	//
	// dlcxxxxxx
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The offset of the last event returned in this query.
	//
	// example:
	//
	// 109
	LatestEventOffest *int32 `json:"LatestEventOffest,omitempty" xml:"LatestEventOffest,omitempty"`
	// The number of events returned in this query.
	//
	// example:
	//
	// 100
	MaxLines *int32 `json:"MaxLines,omitempty" xml:"MaxLines,omitempty"`
	// The list of requested pod IDs.
	Pods []*string `json:"Pods,omitempty" xml:"Pods,omitempty" type:"Repeated"`
	// The ID of the request, which can be used for troubleshooting and support.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3C83E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the events are sorted in descending order. Valid values:
	//
	// - **true**: The events are sorted in descending order.
	//
	// - **false**: The events are sorted in ascending order.
	Reverse *bool `json:"Reverse,omitempty" xml:"Reverse,omitempty"`
	// The start time of the event query. The time is in UTC.
	//
	// example:
	//
	// 2020-11-08T16:00:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The total number of events that match the query.
	//
	// example:
	//
	// 1000
	TotalEventsCount *int32 `json:"TotalEventsCount,omitempty" xml:"TotalEventsCount,omitempty"`
}

func (s GetJobPagedEventsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetJobPagedEventsResponseBody) GoString() string {
	return s.String()
}

func (s *GetJobPagedEventsResponseBody) GetEndTime() *string {
	return s.EndTime
}

func (s *GetJobPagedEventsResponseBody) GetEvents() []*EventInfo {
	return s.Events
}

func (s *GetJobPagedEventsResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *GetJobPagedEventsResponseBody) GetLatestEventOffest() *int32 {
	return s.LatestEventOffest
}

func (s *GetJobPagedEventsResponseBody) GetMaxLines() *int32 {
	return s.MaxLines
}

func (s *GetJobPagedEventsResponseBody) GetPods() []*string {
	return s.Pods
}

func (s *GetJobPagedEventsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetJobPagedEventsResponseBody) GetReverse() *bool {
	return s.Reverse
}

func (s *GetJobPagedEventsResponseBody) GetStartTime() *string {
	return s.StartTime
}

func (s *GetJobPagedEventsResponseBody) GetTotalEventsCount() *int32 {
	return s.TotalEventsCount
}

func (s *GetJobPagedEventsResponseBody) SetEndTime(v string) *GetJobPagedEventsResponseBody {
	s.EndTime = &v
	return s
}

func (s *GetJobPagedEventsResponseBody) SetEvents(v []*EventInfo) *GetJobPagedEventsResponseBody {
	s.Events = v
	return s
}

func (s *GetJobPagedEventsResponseBody) SetJobId(v string) *GetJobPagedEventsResponseBody {
	s.JobId = &v
	return s
}

func (s *GetJobPagedEventsResponseBody) SetLatestEventOffest(v int32) *GetJobPagedEventsResponseBody {
	s.LatestEventOffest = &v
	return s
}

func (s *GetJobPagedEventsResponseBody) SetMaxLines(v int32) *GetJobPagedEventsResponseBody {
	s.MaxLines = &v
	return s
}

func (s *GetJobPagedEventsResponseBody) SetPods(v []*string) *GetJobPagedEventsResponseBody {
	s.Pods = v
	return s
}

func (s *GetJobPagedEventsResponseBody) SetRequestId(v string) *GetJobPagedEventsResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetJobPagedEventsResponseBody) SetReverse(v bool) *GetJobPagedEventsResponseBody {
	s.Reverse = &v
	return s
}

func (s *GetJobPagedEventsResponseBody) SetStartTime(v string) *GetJobPagedEventsResponseBody {
	s.StartTime = &v
	return s
}

func (s *GetJobPagedEventsResponseBody) SetTotalEventsCount(v int32) *GetJobPagedEventsResponseBody {
	s.TotalEventsCount = &v
	return s
}

func (s *GetJobPagedEventsResponseBody) Validate() error {
	if s.Events != nil {
		for _, item := range s.Events {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
