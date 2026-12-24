// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iObserveGroupGoldenMetricInstancePoint interface {
	dara.Model
	String() string
	GoString() string
	SetTime(v int64) *ObserveGroupGoldenMetricInstancePoint
	GetTime() *int64
	SetValue(v float64) *ObserveGroupGoldenMetricInstancePoint
	GetValue() *float64
}

type ObserveGroupGoldenMetricInstancePoint struct {
	// 样本 Unix 时间戳，单位为秒。
	Time *int64 `json:"time,omitempty" xml:"time,omitempty"`
	// 指标样本值。
	Value *float64 `json:"value,omitempty" xml:"value,omitempty"`
}

func (s ObserveGroupGoldenMetricInstancePoint) String() string {
	return dara.Prettify(s)
}

func (s ObserveGroupGoldenMetricInstancePoint) GoString() string {
	return s.String()
}

func (s *ObserveGroupGoldenMetricInstancePoint) GetTime() *int64 {
	return s.Time
}

func (s *ObserveGroupGoldenMetricInstancePoint) GetValue() *float64 {
	return s.Value
}

func (s *ObserveGroupGoldenMetricInstancePoint) SetTime(v int64) *ObserveGroupGoldenMetricInstancePoint {
	s.Time = &v
	return s
}

func (s *ObserveGroupGoldenMetricInstancePoint) SetValue(v float64) *ObserveGroupGoldenMetricInstancePoint {
	s.Value = &v
	return s
}

func (s *ObserveGroupGoldenMetricInstancePoint) Validate() error {
	return dara.Validate(s)
}
