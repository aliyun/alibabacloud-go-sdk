// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetRLTrajectoryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v string) *GetRLTrajectoryRequest
	GetEndTime() *string
	SetPromptUid(v string) *GetRLTrajectoryRequest
	GetPromptUid() *string
	SetSampleIndex(v string) *GetRLTrajectoryRequest
	GetSampleIndex() *string
	SetStartTime(v string) *GetRLTrajectoryRequest
	GetStartTime() *string
}

type GetRLTrajectoryRequest struct {
	// The end time of the query window in UTC RFC 3339 format. Default value: the current time.
	//
	// example:
	//
	// 2026-08-07T00:00:00Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The sample UID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 3afcfbdf-3956-4ab2-b9cb-f9c204b8fc9c
	PromptUid *string `json:"PromptUid,omitempty" xml:"PromptUid,omitempty"`
	// The trajectory index.
	//
	// This parameter is required.
	//
	// example:
	//
	// 14
	SampleIndex *string `json:"SampleIndex,omitempty" xml:"SampleIndex,omitempty"`
	// The start time of the query window in UTC RFC 3339 format. Default value: 7 days before the end time.
	//
	// example:
	//
	// 2026-08-04T00:00:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s GetRLTrajectoryRequest) String() string {
	return dara.Prettify(s)
}

func (s GetRLTrajectoryRequest) GoString() string {
	return s.String()
}

func (s *GetRLTrajectoryRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *GetRLTrajectoryRequest) GetPromptUid() *string {
	return s.PromptUid
}

func (s *GetRLTrajectoryRequest) GetSampleIndex() *string {
	return s.SampleIndex
}

func (s *GetRLTrajectoryRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *GetRLTrajectoryRequest) SetEndTime(v string) *GetRLTrajectoryRequest {
	s.EndTime = &v
	return s
}

func (s *GetRLTrajectoryRequest) SetPromptUid(v string) *GetRLTrajectoryRequest {
	s.PromptUid = &v
	return s
}

func (s *GetRLTrajectoryRequest) SetSampleIndex(v string) *GetRLTrajectoryRequest {
	s.SampleIndex = &v
	return s
}

func (s *GetRLTrajectoryRequest) SetStartTime(v string) *GetRLTrajectoryRequest {
	s.StartTime = &v
	return s
}

func (s *GetRLTrajectoryRequest) Validate() error {
	return dara.Validate(s)
}
