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
	// UTC RFC3339，秒精度；聚合桶使用最后一个有效源点的时间，不表示极值发生时间
	//
	// example:
	//
	// 2026-09-10T06:00:00Z
	GmtTime *string `json:"GmtTime,omitempty" xml:"GmtTime,omitempty"`
	// 去重且排除非有限值后的有效源点数，正整数；仅聚合桶返回
	//
	// example:
	//
	// 3
	SampleCount *int64 `json:"SampleCount,omitempty" xml:"SampleCount,omitempty"`
	// 桶内有效点的最小步数，包含；仅聚合桶返回
	//
	// example:
	//
	// 1
	StartStep *int64 `json:"StartStep,omitempty" xml:"StartStep,omitempty"`
	// 非负框架步数，0 有效；聚合桶使用最后一个有效源点的步数
	//
	// example:
	//
	// 1
	Step *int64 `json:"Step,omitempty" xml:"Step,omitempty"`
	// 原始有限数值或桶聚合结果。非有限点省略；缺失区间不补点或填 0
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
