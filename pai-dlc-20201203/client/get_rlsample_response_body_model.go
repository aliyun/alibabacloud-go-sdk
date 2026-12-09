// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetRLSampleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEvents(v []*RLSampleEvent) *GetRLSampleResponseBody
	GetEvents() []*RLSampleEvent
	SetJobId(v string) *GetRLSampleResponseBody
	GetJobId() *string
	SetPromptUid(v string) *GetRLSampleResponseBody
	GetPromptUid() *string
	SetRequestId(v string) *GetRLSampleResponseBody
	GetRequestId() *string
	SetSampleIndex(v string) *GetRLSampleResponseBody
	GetSampleIndex() *string
	SetTotalCount(v int32) *GetRLSampleResponseBody
	GetTotalCount() *int32
}

type GetRLSampleResponseBody struct {
	// The event stream sorted in ascending order by time.
	Events []*RLSampleEvent `json:"Events,omitempty" xml:"Events,omitempty" type:"Repeated"`
	// The job ID.
	//
	// example:
	//
	// dlc5yfk7eyg95lac
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The sample UID.
	//
	// example:
	//
	// 3afcfbdf-3956-4ab2-b9cb-f9c204b8fc9c
	PromptUid *string `json:"PromptUid,omitempty" xml:"PromptUid,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3C83E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The trajectory index.
	//
	// example:
	//
	// 14
	SampleIndex *string `json:"SampleIndex,omitempty" xml:"SampleIndex,omitempty"`
	// The total number of returned events.
	//
	// example:
	//
	// 116
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s GetRLSampleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetRLSampleResponseBody) GoString() string {
	return s.String()
}

func (s *GetRLSampleResponseBody) GetEvents() []*RLSampleEvent {
	return s.Events
}

func (s *GetRLSampleResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *GetRLSampleResponseBody) GetPromptUid() *string {
	return s.PromptUid
}

func (s *GetRLSampleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetRLSampleResponseBody) GetSampleIndex() *string {
	return s.SampleIndex
}

func (s *GetRLSampleResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *GetRLSampleResponseBody) SetEvents(v []*RLSampleEvent) *GetRLSampleResponseBody {
	s.Events = v
	return s
}

func (s *GetRLSampleResponseBody) SetJobId(v string) *GetRLSampleResponseBody {
	s.JobId = &v
	return s
}

func (s *GetRLSampleResponseBody) SetPromptUid(v string) *GetRLSampleResponseBody {
	s.PromptUid = &v
	return s
}

func (s *GetRLSampleResponseBody) SetRequestId(v string) *GetRLSampleResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetRLSampleResponseBody) SetSampleIndex(v string) *GetRLSampleResponseBody {
	s.SampleIndex = &v
	return s
}

func (s *GetRLSampleResponseBody) SetTotalCount(v int32) *GetRLSampleResponseBody {
	s.TotalCount = &v
	return s
}

func (s *GetRLSampleResponseBody) Validate() error {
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
