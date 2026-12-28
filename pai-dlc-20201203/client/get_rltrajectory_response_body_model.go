// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetRLTrajectoryResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJobId(v string) *GetRLTrajectoryResponseBody
	GetJobId() *string
	SetPromptUid(v string) *GetRLTrajectoryResponseBody
	GetPromptUid() *string
	SetRequestId(v string) *GetRLTrajectoryResponseBody
	GetRequestId() *string
	SetSampleIndex(v string) *GetRLTrajectoryResponseBody
	GetSampleIndex() *string
	SetTotalCount(v int32) *GetRLTrajectoryResponseBody
	GetTotalCount() *int32
	SetTurns(v []map[string]interface{}) *GetRLTrajectoryResponseBody
	GetTurns() []map[string]interface{}
}

type GetRLTrajectoryResponseBody struct {
	// The job ID.
	//
	// example:
	//
	// dlc-20210114104214-vf9lowjt3pso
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
	// The number of turn rows. The maximum number of turns per trajectory is 100.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
	// The raw rows of sgl-metric for each turn. The schema is dynamic. Logstore column names are retained. JSON strings are parsed back into objects, and system fields with the __ prefix are removed.
	Turns []map[string]interface{} `json:"Turns,omitempty" xml:"Turns,omitempty" type:"Repeated"`
}

func (s GetRLTrajectoryResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetRLTrajectoryResponseBody) GoString() string {
	return s.String()
}

func (s *GetRLTrajectoryResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *GetRLTrajectoryResponseBody) GetPromptUid() *string {
	return s.PromptUid
}

func (s *GetRLTrajectoryResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetRLTrajectoryResponseBody) GetSampleIndex() *string {
	return s.SampleIndex
}

func (s *GetRLTrajectoryResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *GetRLTrajectoryResponseBody) GetTurns() []map[string]interface{} {
	return s.Turns
}

func (s *GetRLTrajectoryResponseBody) SetJobId(v string) *GetRLTrajectoryResponseBody {
	s.JobId = &v
	return s
}

func (s *GetRLTrajectoryResponseBody) SetPromptUid(v string) *GetRLTrajectoryResponseBody {
	s.PromptUid = &v
	return s
}

func (s *GetRLTrajectoryResponseBody) SetRequestId(v string) *GetRLTrajectoryResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetRLTrajectoryResponseBody) SetSampleIndex(v string) *GetRLTrajectoryResponseBody {
	s.SampleIndex = &v
	return s
}

func (s *GetRLTrajectoryResponseBody) SetTotalCount(v int32) *GetRLTrajectoryResponseBody {
	s.TotalCount = &v
	return s
}

func (s *GetRLTrajectoryResponseBody) SetTurns(v []map[string]interface{}) *GetRLTrajectoryResponseBody {
	s.Turns = v
	return s
}

func (s *GetRLTrajectoryResponseBody) Validate() error {
	return dara.Validate(s)
}
