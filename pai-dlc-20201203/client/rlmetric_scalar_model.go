// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRLMetricScalar interface {
	dara.Model
	String() string
	GoString() string
	SetGmtTime(v string) *RLMetricScalar
	GetGmtTime() *string
	SetMetricName(v string) *RLMetricScalar
	GetMetricName() *string
	SetStep(v int64) *RLMetricScalar
	GetStep() *int64
	SetValue(v float64) *RLMetricScalar
	GetValue() *float64
}

type RLMetricScalar struct {
	// The source event time of this scalar in UTC RFC3339 format with second precision.
	//
	// example:
	//
	// 2026-09-10T06:00:00Z
	GmtTime *string `json:"GmtTime,omitempty" xml:"GmtTime,omitempty"`
	// The exact and case-sensitive native metric key.
	//
	// example:
	//
	// actor/ppo_kl
	MetricName *string `json:"MetricName,omitempty" xml:"MetricName,omitempty"`
	// The highest observed step for this metric within the effective log window, where 0 is valid. Steps for sparse metrics may vary.
	//
	// example:
	//
	// 5
	Step *int64 `json:"Step,omitempty" xml:"Step,omitempty"`
	// The latest observed value. Null or non-finite values are null, without falling back to earlier finite values or defaulting to 0. The status is Available for complete reads, and a null value itself does not generate a reason code. The status remains Partial when the query is restricted or the record is corrupted.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 0.012
	Value *float64 `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s RLMetricScalar) String() string {
	return dara.Prettify(s)
}

func (s RLMetricScalar) GoString() string {
	return s.String()
}

func (s *RLMetricScalar) GetGmtTime() *string {
	return s.GmtTime
}

func (s *RLMetricScalar) GetMetricName() *string {
	return s.MetricName
}

func (s *RLMetricScalar) GetStep() *int64 {
	return s.Step
}

func (s *RLMetricScalar) GetValue() *float64 {
	return s.Value
}

func (s *RLMetricScalar) SetGmtTime(v string) *RLMetricScalar {
	s.GmtTime = &v
	return s
}

func (s *RLMetricScalar) SetMetricName(v string) *RLMetricScalar {
	s.MetricName = &v
	return s
}

func (s *RLMetricScalar) SetStep(v int64) *RLMetricScalar {
	s.Step = &v
	return s
}

func (s *RLMetricScalar) SetValue(v float64) *RLMetricScalar {
	s.Value = &v
	return s
}

func (s *RLMetricScalar) Validate() error {
	return dara.Validate(s)
}
