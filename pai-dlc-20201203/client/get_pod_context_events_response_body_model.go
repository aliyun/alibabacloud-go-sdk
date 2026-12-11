// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPodContextEventsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEvents(v []*EventInfo) *GetPodContextEventsResponseBody
	GetEvents() []*EventInfo
	SetJobId(v string) *GetPodContextEventsResponseBody
	GetJobId() *string
	SetPodId(v string) *GetPodContextEventsResponseBody
	GetPodId() *string
	SetRequestId(v string) *GetPodContextEventsResponseBody
	GetRequestId() *string
}

type GetPodContextEventsResponseBody struct {
	// The list of context events retrieved in this query.
	Events []*EventInfo `json:"Events,omitempty" xml:"Events,omitempty" type:"Repeated"`
	// The job ID.
	//
	// example:
	//
	// dlcxxxxxx
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The ID of the task node to which the queried event belongs.
	//
	// example:
	//
	// dlcxxxxxx-master-0
	PodId *string `json:"PodId,omitempty" xml:"PodId,omitempty"`
	// The ID of the request, which is used for diagnostics and troubleshooting.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3C83E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetPodContextEventsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetPodContextEventsResponseBody) GoString() string {
	return s.String()
}

func (s *GetPodContextEventsResponseBody) GetEvents() []*EventInfo {
	return s.Events
}

func (s *GetPodContextEventsResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *GetPodContextEventsResponseBody) GetPodId() *string {
	return s.PodId
}

func (s *GetPodContextEventsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetPodContextEventsResponseBody) SetEvents(v []*EventInfo) *GetPodContextEventsResponseBody {
	s.Events = v
	return s
}

func (s *GetPodContextEventsResponseBody) SetJobId(v string) *GetPodContextEventsResponseBody {
	s.JobId = &v
	return s
}

func (s *GetPodContextEventsResponseBody) SetPodId(v string) *GetPodContextEventsResponseBody {
	s.PodId = &v
	return s
}

func (s *GetPodContextEventsResponseBody) SetRequestId(v string) *GetPodContextEventsResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetPodContextEventsResponseBody) Validate() error {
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
