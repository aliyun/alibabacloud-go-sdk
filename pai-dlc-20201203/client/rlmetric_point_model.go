// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRLMetricPoint interface {
	dara.Model
	String() string
	GoString() string
	SetGmtTime(v string) *RLMetricPoint
	GetGmtTime() *string
	SetSampleCount(v int64) *RLMetricPoint
	GetSampleCount() *int64
	SetStartStep(v int64) *RLMetricPoint
	GetStartStep() *int64
	SetStep(v int64) *RLMetricPoint
	GetStep() *int64
	SetValue(v float64) *RLMetricPoint
	GetValue() *float64
}

type RLMetricPoint struct {
	// The source event time in UTC RFC3339 format with second precision. Aggregation buckets use the time of the last valid source point, which does not indicate when the extreme value occurred.
	//
	// example:
	//
	// 2026-09-10T06:00:00Z
	GmtTime *string `json:"GmtTime,omitempty" xml:"GmtTime,omitempty"`
	// The number of valid source points after deduplication and the exclusion of non-finite values. The value is a positive integer. This field is returned only for aggregation buckets.
	//
	// example:
	//
	// 3
	SampleCount *int64 `json:"SampleCount,omitempty" xml:"SampleCount,omitempty"`
	// The minimum step of valid points within the bucket, inclusive. This field is returned only for aggregation buckets.
	//
	// example:
	//
	// 1
	StartStep *int64 `json:"StartStep,omitempty" xml:"StartStep,omitempty"`
	// The non-negative framework step, where 0 is valid. Aggregation buckets use the step of the last valid source point.
	//
	// example:
	//
	// 1
	Step *int64 `json:"Step,omitempty" xml:"Step,omitempty"`
	// The raw finite value or bucket aggregation result. Non-finite points are omitted, and missing intervals are not padded with points or filled with zeros.
	//
	// example:
	//
	// 0.012
	Value *float64 `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s RLMetricPoint) String() string {
	return dara.Prettify(s)
}

func (s RLMetricPoint) GoString() string {
	return s.String()
}

func (s *RLMetricPoint) GetGmtTime() *string {
	return s.GmtTime
}

func (s *RLMetricPoint) GetSampleCount() *int64 {
	return s.SampleCount
}

func (s *RLMetricPoint) GetStartStep() *int64 {
	return s.StartStep
}

func (s *RLMetricPoint) GetStep() *int64 {
	return s.Step
}

func (s *RLMetricPoint) GetValue() *float64 {
	return s.Value
}

func (s *RLMetricPoint) SetGmtTime(v string) *RLMetricPoint {
	s.GmtTime = &v
	return s
}

func (s *RLMetricPoint) SetSampleCount(v int64) *RLMetricPoint {
	s.SampleCount = &v
	return s
}

func (s *RLMetricPoint) SetStartStep(v int64) *RLMetricPoint {
	s.StartStep = &v
	return s
}

func (s *RLMetricPoint) SetStep(v int64) *RLMetricPoint {
	s.Step = &v
	return s
}

func (s *RLMetricPoint) SetValue(v float64) *RLMetricPoint {
	s.Value = &v
	return s
}

func (s *RLMetricPoint) Validate() error {
	return dara.Validate(s)
}
