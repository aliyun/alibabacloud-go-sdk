// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSpeedRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEnd(v string) *GetSpeedRequest
	GetEnd() *string
	SetInterval(v string) *GetSpeedRequest
	GetInterval() *string
	SetStart(v string) *GetSpeedRequest
	GetStart() *string
}

type GetSpeedRequest struct {
	// The end time for statistics collection. If interval is set to DAY, statistics are collected by date, and the first 10 characters of the value must be in the yyyy-MM-dd format. If interval is set to HOUR, the value must be in the yyyy-MM-ddTHH:mm:ss format, with the date and time separated by the letter T.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2025-01-20T00:00:00
	End *string `json:"end,omitempty" xml:"end,omitempty"`
	// The statistical granularity. Valid values:
	//
	// - DAY: Collects statistics by day.
	//
	// - HOUR: Collects statistics by hour.
	//
	// Default value: DAY. The value is case-insensitive.
	//
	// example:
	//
	// DAY
	Interval *string `json:"interval,omitempty" xml:"interval,omitempty"`
	// The start time for statistics collection. If interval is set to DAY, statistics are collected by date, and the first 10 characters of the value must be in the yyyy-MM-dd format. If interval is set to HOUR, the value must be in the yyyy-MM-ddTHH:mm:ss format, with the date and time separated by the letter T.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2025-01-01T00:00:00
	Start *string `json:"start,omitempty" xml:"start,omitempty"`
}

func (s GetSpeedRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSpeedRequest) GoString() string {
	return s.String()
}

func (s *GetSpeedRequest) GetEnd() *string {
	return s.End
}

func (s *GetSpeedRequest) GetInterval() *string {
	return s.Interval
}

func (s *GetSpeedRequest) GetStart() *string {
	return s.Start
}

func (s *GetSpeedRequest) SetEnd(v string) *GetSpeedRequest {
	s.End = &v
	return s
}

func (s *GetSpeedRequest) SetInterval(v string) *GetSpeedRequest {
	s.Interval = &v
	return s
}

func (s *GetSpeedRequest) SetStart(v string) *GetSpeedRequest {
	s.Start = &v
	return s
}

func (s *GetSpeedRequest) Validate() error {
	return dara.Validate(s)
}
