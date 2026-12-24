// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iObserveGroupGoldenMetric interface {
	dara.Model
	String() string
	GoString() string
	SetAggregation(v string) *ObserveGroupGoldenMetric
	GetAggregation() *string
	SetId(v string) *ObserveGroupGoldenMetric
	GetId() *string
	SetIntervalSeconds(v int64) *ObserveGroupGoldenMetric
	GetIntervalSeconds() *int64
	SetName(v string) *ObserveGroupGoldenMetric
	GetName() *string
	SetNameEn(v string) *ObserveGroupGoldenMetric
	GetNameEn() *string
	SetNameZh(v string) *ObserveGroupGoldenMetric
	GetNameZh() *string
	SetStatus(v string) *ObserveGroupGoldenMetric
	GetStatus() *string
	SetUnit(v string) *ObserveGroupGoldenMetric
	GetUnit() *string
}

type ObserveGroupGoldenMetric struct {
	// 聚合方式。
	Aggregation *string `json:"aggregation,omitempty" xml:"aggregation,omitempty"`
	// 指标唯一标识。
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// 采样周期秒数。
	IntervalSeconds *int64 `json:"intervalSeconds,omitempty" xml:"intervalSeconds,omitempty"`
	// 指标名。
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// 指标英文名称。
	NameEn *string `json:"nameEn,omitempty" xml:"nameEn,omitempty"`
	// 指标中文名称。
	NameZh *string `json:"nameZh,omitempty" xml:"nameZh,omitempty"`
	// 指标可用性。
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 指标单位。
	Unit *string `json:"unit,omitempty" xml:"unit,omitempty"`
}

func (s ObserveGroupGoldenMetric) String() string {
	return dara.Prettify(s)
}

func (s ObserveGroupGoldenMetric) GoString() string {
	return s.String()
}

func (s *ObserveGroupGoldenMetric) GetAggregation() *string {
	return s.Aggregation
}

func (s *ObserveGroupGoldenMetric) GetId() *string {
	return s.Id
}

func (s *ObserveGroupGoldenMetric) GetIntervalSeconds() *int64 {
	return s.IntervalSeconds
}

func (s *ObserveGroupGoldenMetric) GetName() *string {
	return s.Name
}

func (s *ObserveGroupGoldenMetric) GetNameEn() *string {
	return s.NameEn
}

func (s *ObserveGroupGoldenMetric) GetNameZh() *string {
	return s.NameZh
}

func (s *ObserveGroupGoldenMetric) GetStatus() *string {
	return s.Status
}

func (s *ObserveGroupGoldenMetric) GetUnit() *string {
	return s.Unit
}

func (s *ObserveGroupGoldenMetric) SetAggregation(v string) *ObserveGroupGoldenMetric {
	s.Aggregation = &v
	return s
}

func (s *ObserveGroupGoldenMetric) SetId(v string) *ObserveGroupGoldenMetric {
	s.Id = &v
	return s
}

func (s *ObserveGroupGoldenMetric) SetIntervalSeconds(v int64) *ObserveGroupGoldenMetric {
	s.IntervalSeconds = &v
	return s
}

func (s *ObserveGroupGoldenMetric) SetName(v string) *ObserveGroupGoldenMetric {
	s.Name = &v
	return s
}

func (s *ObserveGroupGoldenMetric) SetNameEn(v string) *ObserveGroupGoldenMetric {
	s.NameEn = &v
	return s
}

func (s *ObserveGroupGoldenMetric) SetNameZh(v string) *ObserveGroupGoldenMetric {
	s.NameZh = &v
	return s
}

func (s *ObserveGroupGoldenMetric) SetStatus(v string) *ObserveGroupGoldenMetric {
	s.Status = &v
	return s
}

func (s *ObserveGroupGoldenMetric) SetUnit(v string) *ObserveGroupGoldenMetric {
	s.Unit = &v
	return s
}

func (s *ObserveGroupGoldenMetric) Validate() error {
	return dara.Validate(s)
}
