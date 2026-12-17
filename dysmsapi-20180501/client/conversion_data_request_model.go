// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iConversionDataRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConversionRate(v string) *ConversionDataRequest
	GetConversionRate() *string
	SetReportTime(v int64) *ConversionDataRequest
	GetReportTime() *int64
}

type ConversionDataRequest struct {
	// The reported value for conversion rate monitoring.
	//
	// > The value must be of the double type and fall within the range of [0, 1].
	//
	// This parameter is required.
	//
	// example:
	//
	// 0.53
	ConversionRate *string `json:"ConversionRate,omitempty" xml:"ConversionRate,omitempty"`
	// The time when the conversion rate is observed. The value must be a UNIX timestamp in milliseconds.
	//
	// > If this parameter is not specified, the current timestamp is used by default.
	//
	// example:
	//
	// 1349055900000
	ReportTime *int64 `json:"ReportTime,omitempty" xml:"ReportTime,omitempty"`
}

func (s ConversionDataRequest) String() string {
	return dara.Prettify(s)
}

func (s ConversionDataRequest) GoString() string {
	return s.String()
}

func (s *ConversionDataRequest) GetConversionRate() *string {
	return s.ConversionRate
}

func (s *ConversionDataRequest) GetReportTime() *int64 {
	return s.ReportTime
}

func (s *ConversionDataRequest) SetConversionRate(v string) *ConversionDataRequest {
	s.ConversionRate = &v
	return s
}

func (s *ConversionDataRequest) SetReportTime(v int64) *ConversionDataRequest {
	s.ReportTime = &v
	return s
}

func (s *ConversionDataRequest) Validate() error {
	return dara.Validate(s)
}
