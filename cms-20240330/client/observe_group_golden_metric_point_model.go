// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iObserveGroupGoldenMetricPoint interface {
	dara.Model
	String() string
	GoString() string
	SetCovered(v int32) *ObserveGroupGoldenMetricPoint
	GetCovered() *int32
	SetMembers(v int32) *ObserveGroupGoldenMetricPoint
	GetMembers() *int32
	SetTime(v int64) *ObserveGroupGoldenMetricPoint
	GetTime() *int64
	SetValue(v float64) *ObserveGroupGoldenMetricPoint
	GetValue() *float64
}

type ObserveGroupGoldenMetricPoint struct {
	// 有样本的成员数量。
	Covered *int32 `json:"covered,omitempty" xml:"covered,omitempty"`
	// 成员数量。
	Members *int32 `json:"members,omitempty" xml:"members,omitempty"`
	// 样本的 Unix 毫秒时间戳。
	Time *int64 `json:"time,omitempty" xml:"time,omitempty"`
	// 指标样本值。
	Value *float64 `json:"value,omitempty" xml:"value,omitempty"`
}

func (s ObserveGroupGoldenMetricPoint) String() string {
	return dara.Prettify(s)
}

func (s ObserveGroupGoldenMetricPoint) GoString() string {
	return s.String()
}

func (s *ObserveGroupGoldenMetricPoint) GetCovered() *int32 {
	return s.Covered
}

func (s *ObserveGroupGoldenMetricPoint) GetMembers() *int32 {
	return s.Members
}

func (s *ObserveGroupGoldenMetricPoint) GetTime() *int64 {
	return s.Time
}

func (s *ObserveGroupGoldenMetricPoint) GetValue() *float64 {
	return s.Value
}

func (s *ObserveGroupGoldenMetricPoint) SetCovered(v int32) *ObserveGroupGoldenMetricPoint {
	s.Covered = &v
	return s
}

func (s *ObserveGroupGoldenMetricPoint) SetMembers(v int32) *ObserveGroupGoldenMetricPoint {
	s.Members = &v
	return s
}

func (s *ObserveGroupGoldenMetricPoint) SetTime(v int64) *ObserveGroupGoldenMetricPoint {
	s.Time = &v
	return s
}

func (s *ObserveGroupGoldenMetricPoint) SetValue(v float64) *ObserveGroupGoldenMetricPoint {
	s.Value = &v
	return s
}

func (s *ObserveGroupGoldenMetricPoint) Validate() error {
	return dara.Validate(s)
}
