// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetRLSampleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v string) *GetRLSampleRequest
	GetEndTime() *string
	SetPromptUid(v string) *GetRLSampleRequest
	GetPromptUid() *string
	SetSampleIndex(v string) *GetRLSampleRequest
	GetSampleIndex() *string
	SetStartTime(v string) *GetRLSampleRequest
	GetStartTime() *string
}

type GetRLSampleRequest struct {
	// The end time of the query window.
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
	// The start time of the query window.
	//
	// example:
	//
	// 2026-08-04T00:00:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s GetRLSampleRequest) String() string {
	return dara.Prettify(s)
}

func (s GetRLSampleRequest) GoString() string {
	return s.String()
}

func (s *GetRLSampleRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *GetRLSampleRequest) GetPromptUid() *string {
	return s.PromptUid
}

func (s *GetRLSampleRequest) GetSampleIndex() *string {
	return s.SampleIndex
}

func (s *GetRLSampleRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *GetRLSampleRequest) SetEndTime(v string) *GetRLSampleRequest {
	s.EndTime = &v
	return s
}

func (s *GetRLSampleRequest) SetPromptUid(v string) *GetRLSampleRequest {
	s.PromptUid = &v
	return s
}

func (s *GetRLSampleRequest) SetSampleIndex(v string) *GetRLSampleRequest {
	s.SampleIndex = &v
	return s
}

func (s *GetRLSampleRequest) SetStartTime(v string) *GetRLSampleRequest {
	s.StartTime = &v
	return s
}

func (s *GetRLSampleRequest) Validate() error {
	return dara.Validate(s)
}
