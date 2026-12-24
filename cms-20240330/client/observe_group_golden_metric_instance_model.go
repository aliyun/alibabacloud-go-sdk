// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iObserveGroupGoldenMetricInstance interface {
	dara.Model
	String() string
	GoString() string
	SetIdentityField(v string) *ObserveGroupGoldenMetricInstance
	GetIdentityField() *string
	SetKey(v string) *ObserveGroupGoldenMetricInstance
	GetKey() *string
	SetRegion(v string) *ObserveGroupGoldenMetricInstance
	GetRegion() *string
	SetValue(v float64) *ObserveGroupGoldenMetricInstance
	GetValue() *float64
}

type ObserveGroupGoldenMetricInstance struct {
	// 实体标识字段。
	IdentityField *string `json:"identityField,omitempty" xml:"identityField,omitempty"`
	// 实体键。
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// 资源地域。
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// 样本值。
	Value *float64 `json:"value,omitempty" xml:"value,omitempty"`
}

func (s ObserveGroupGoldenMetricInstance) String() string {
	return dara.Prettify(s)
}

func (s ObserveGroupGoldenMetricInstance) GoString() string {
	return s.String()
}

func (s *ObserveGroupGoldenMetricInstance) GetIdentityField() *string {
	return s.IdentityField
}

func (s *ObserveGroupGoldenMetricInstance) GetKey() *string {
	return s.Key
}

func (s *ObserveGroupGoldenMetricInstance) GetRegion() *string {
	return s.Region
}

func (s *ObserveGroupGoldenMetricInstance) GetValue() *float64 {
	return s.Value
}

func (s *ObserveGroupGoldenMetricInstance) SetIdentityField(v string) *ObserveGroupGoldenMetricInstance {
	s.IdentityField = &v
	return s
}

func (s *ObserveGroupGoldenMetricInstance) SetKey(v string) *ObserveGroupGoldenMetricInstance {
	s.Key = &v
	return s
}

func (s *ObserveGroupGoldenMetricInstance) SetRegion(v string) *ObserveGroupGoldenMetricInstance {
	s.Region = &v
	return s
}

func (s *ObserveGroupGoldenMetricInstance) SetValue(v float64) *ObserveGroupGoldenMetricInstance {
	s.Value = &v
	return s
}

func (s *ObserveGroupGoldenMetricInstance) Validate() error {
	return dara.Validate(s)
}
