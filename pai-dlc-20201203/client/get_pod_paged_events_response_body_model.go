// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPodPagedEventsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v string) *GetPodPagedEventsResponseBody
	GetEndTime() *string
	SetEvents(v []*EventInfo) *GetPodPagedEventsResponseBody
	GetEvents() []*EventInfo
	SetJobId(v string) *GetPodPagedEventsResponseBody
	GetJobId() *string
	SetLatestEventOffset(v int32) *GetPodPagedEventsResponseBody
	GetLatestEventOffset() *int32
	SetMaxLines(v int32) *GetPodPagedEventsResponseBody
	GetMaxLines() *int32
	SetPodId(v string) *GetPodPagedEventsResponseBody
	GetPodId() *string
	SetPodUids(v []*string) *GetPodPagedEventsResponseBody
	GetPodUids() []*string
	SetRequestId(v string) *GetPodPagedEventsResponseBody
	GetRequestId() *string
	SetReverse(v bool) *GetPodPagedEventsResponseBody
	GetReverse() *bool
	SetStartTime(v string) *GetPodPagedEventsResponseBody
	GetStartTime() *string
	SetTotalEventsCount(v int32) *GetPodPagedEventsResponseBody
	GetTotalEventsCount() *int32
}

type GetPodPagedEventsResponseBody struct {
	// The end time of this event query. The time is in UTC.
	//
	// example:
	//
	// 2020-11-08T18:00:00Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The job events returned in this query.
	Events []*EventInfo `json:"Events,omitempty" xml:"Events,omitempty" type:"Repeated"`
	// The job ID.
	//
	// example:
	//
	// dlcxxxxxx
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The offset of the last event in this query.
	//
	// example:
	//
	// 109
	LatestEventOffset *int32 `json:"LatestEventOffset,omitempty" xml:"LatestEventOffset,omitempty"`
	// The number of events returned in this query.
	//
	// example:
	//
	// 100
	MaxLines *int32 `json:"MaxLines,omitempty" xml:"MaxLines,omitempty"`
	// The ID of the job node to which the events to be queried belong.
	//
	// example:
	//
	// dlcxxxxxx-master-0
	PodId *string `json:"PodId,omitempty" xml:"PodId,omitempty"`
	// The UIDs of the requested pods.
	PodUids []*string `json:"PodUids,omitempty" xml:"PodUids,omitempty" type:"Repeated"`
	// The request ID, which is used for diagnostics and troubleshooting.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3C83E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Specifies whether to sort events in descending order. Valid values:
	//
	//   - **true**: Sorts events in descending order.
	//
	//   - **false**: Sorts events in ascending order.
	Reverse *bool `json:"Reverse,omitempty" xml:"Reverse,omitempty"`
	// The start time of this event query. The time is in UTC.
	//
	// example:
	//
	// 2020-11-08T16:00:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The total number of events that match this query.
	//
	// example:
	//
	// 1000
	TotalEventsCount *int32 `json:"TotalEventsCount,omitempty" xml:"TotalEventsCount,omitempty"`
}

func (s GetPodPagedEventsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetPodPagedEventsResponseBody) GoString() string {
	return s.String()
}

func (s *GetPodPagedEventsResponseBody) GetEndTime() *string {
	return s.EndTime
}

func (s *GetPodPagedEventsResponseBody) GetEvents() []*EventInfo {
	return s.Events
}

func (s *GetPodPagedEventsResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *GetPodPagedEventsResponseBody) GetLatestEventOffset() *int32 {
	return s.LatestEventOffset
}

func (s *GetPodPagedEventsResponseBody) GetMaxLines() *int32 {
	return s.MaxLines
}

func (s *GetPodPagedEventsResponseBody) GetPodId() *string {
	return s.PodId
}

func (s *GetPodPagedEventsResponseBody) GetPodUids() []*string {
	return s.PodUids
}

func (s *GetPodPagedEventsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetPodPagedEventsResponseBody) GetReverse() *bool {
	return s.Reverse
}

func (s *GetPodPagedEventsResponseBody) GetStartTime() *string {
	return s.StartTime
}

func (s *GetPodPagedEventsResponseBody) GetTotalEventsCount() *int32 {
	return s.TotalEventsCount
}

func (s *GetPodPagedEventsResponseBody) SetEndTime(v string) *GetPodPagedEventsResponseBody {
	s.EndTime = &v
	return s
}

func (s *GetPodPagedEventsResponseBody) SetEvents(v []*EventInfo) *GetPodPagedEventsResponseBody {
	s.Events = v
	return s
}

func (s *GetPodPagedEventsResponseBody) SetJobId(v string) *GetPodPagedEventsResponseBody {
	s.JobId = &v
	return s
}

func (s *GetPodPagedEventsResponseBody) SetLatestEventOffset(v int32) *GetPodPagedEventsResponseBody {
	s.LatestEventOffset = &v
	return s
}

func (s *GetPodPagedEventsResponseBody) SetMaxLines(v int32) *GetPodPagedEventsResponseBody {
	s.MaxLines = &v
	return s
}

func (s *GetPodPagedEventsResponseBody) SetPodId(v string) *GetPodPagedEventsResponseBody {
	s.PodId = &v
	return s
}

func (s *GetPodPagedEventsResponseBody) SetPodUids(v []*string) *GetPodPagedEventsResponseBody {
	s.PodUids = v
	return s
}

func (s *GetPodPagedEventsResponseBody) SetRequestId(v string) *GetPodPagedEventsResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetPodPagedEventsResponseBody) SetReverse(v bool) *GetPodPagedEventsResponseBody {
	s.Reverse = &v
	return s
}

func (s *GetPodPagedEventsResponseBody) SetStartTime(v string) *GetPodPagedEventsResponseBody {
	s.StartTime = &v
	return s
}

func (s *GetPodPagedEventsResponseBody) SetTotalEventsCount(v int32) *GetPodPagedEventsResponseBody {
	s.TotalEventsCount = &v
	return s
}

func (s *GetPodPagedEventsResponseBody) Validate() error {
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
