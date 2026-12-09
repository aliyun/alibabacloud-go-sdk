// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetRLTrainingProgressRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v string) *GetRLTrainingProgressRequest
	GetEndTime() *string
	SetStartTime(v string) *GetRLTrainingProgressRequest
	GetStartTime() *string
}

type GetRLTrainingProgressRequest struct {
	// The end time of the query window in UTC RFC3339 format. Default value: now.
	//
	// example:
	//
	// 2026-08-07T00:00:00Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The start time of the query window in UTC RFC3339 format. Default value: EndTime-7d.
	//
	// example:
	//
	// 2026-08-04T00:00:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s GetRLTrainingProgressRequest) String() string {
	return dara.Prettify(s)
}

func (s GetRLTrainingProgressRequest) GoString() string {
	return s.String()
}

func (s *GetRLTrainingProgressRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *GetRLTrainingProgressRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *GetRLTrainingProgressRequest) SetEndTime(v string) *GetRLTrainingProgressRequest {
	s.EndTime = &v
	return s
}

func (s *GetRLTrainingProgressRequest) SetStartTime(v string) *GetRLTrainingProgressRequest {
	s.StartTime = &v
	return s
}

func (s *GetRLTrainingProgressRequest) Validate() error {
	return dara.Validate(s)
}
