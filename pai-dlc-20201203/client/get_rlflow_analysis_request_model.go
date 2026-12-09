// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetRLFlowAnalysisRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v string) *GetRLFlowAnalysisRequest
	GetEndTime() *string
	SetStartTime(v string) *GetRLFlowAnalysisRequest
	GetStartTime() *string
}

type GetRLFlowAnalysisRequest struct {
	// The end time of the query window in UTC RFC 3339 format. Default value: now.
	//
	// example:
	//
	// 2026-08-07T00:00:00Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The start time of the query window in UTC RFC 3339 format. Default value: EndTime-7d.
	//
	// example:
	//
	// 2026-08-04T00:00:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s GetRLFlowAnalysisRequest) String() string {
	return dara.Prettify(s)
}

func (s GetRLFlowAnalysisRequest) GoString() string {
	return s.String()
}

func (s *GetRLFlowAnalysisRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *GetRLFlowAnalysisRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *GetRLFlowAnalysisRequest) SetEndTime(v string) *GetRLFlowAnalysisRequest {
	s.EndTime = &v
	return s
}

func (s *GetRLFlowAnalysisRequest) SetStartTime(v string) *GetRLFlowAnalysisRequest {
	s.StartTime = &v
	return s
}

func (s *GetRLFlowAnalysisRequest) Validate() error {
	return dara.Validate(s)
}
