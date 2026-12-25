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
	// 该标量的源事件时间，UTC RFC3339，秒精度
	//
	// example:
	//
	// 2026-09-10T06:00:00Z
	GmtTime *string `json:"GmtTime,omitempty" xml:"GmtTime,omitempty"`
	// 精确且区分大小写的原生指标键
	//
	// example:
	//
	// actor/ppo_kl
	MetricName *string `json:"MetricName,omitempty" xml:"MetricName,omitempty"`
	// 该指标在生效日志窗口内最高已观测步数，0 有效；稀疏指标的步数可以不同
	//
	// example:
	//
	// 5
	Step *int64 `json:"Step,omitempty" xml:"Step,omitempty"`
	// 最新已观测值；空值或非有限值为 null，不回退到较早有限值，也不填 0。完整读取时为 Available，空值本身不产生原因码；查询受限或记录损坏时仍为 Partial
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
