// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iApmCompositeCompareConfig interface {
	dara.Model
	String() string
	GoString() string
	SetAggregate(v string) *ApmCompositeCompareConfig
	GetAggregate() *string
	SetOperator(v string) *ApmCompositeCompareConfig
	GetOperator() *string
	SetThreshold(v float32) *ApmCompositeCompareConfig
	GetThreshold() *float32
	SetYoyTimeUnit(v string) *ApmCompositeCompareConfig
	GetYoyTimeUnit() *string
	SetYoyTimeValue(v int32) *ApmCompositeCompareConfig
	GetYoyTimeValue() *int32
}

type ApmCompositeCompareConfig struct {
	// This parameter is required.
	Aggregate *string `json:"aggregate,omitempty" xml:"aggregate,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// OUT_OF_BAND
	Operator *string `json:"operator,omitempty" xml:"operator,omitempty"`
	// This parameter is required.
	Threshold    *float32 `json:"threshold,omitempty" xml:"threshold,omitempty"`
	YoyTimeUnit  *string  `json:"yoyTimeUnit,omitempty" xml:"yoyTimeUnit,omitempty"`
	YoyTimeValue *int32   `json:"yoyTimeValue,omitempty" xml:"yoyTimeValue,omitempty"`
}

func (s ApmCompositeCompareConfig) String() string {
	return dara.Prettify(s)
}

func (s ApmCompositeCompareConfig) GoString() string {
	return s.String()
}

func (s *ApmCompositeCompareConfig) GetAggregate() *string {
	return s.Aggregate
}

func (s *ApmCompositeCompareConfig) GetOperator() *string {
	return s.Operator
}

func (s *ApmCompositeCompareConfig) GetThreshold() *float32 {
	return s.Threshold
}

func (s *ApmCompositeCompareConfig) GetYoyTimeUnit() *string {
	return s.YoyTimeUnit
}

func (s *ApmCompositeCompareConfig) GetYoyTimeValue() *int32 {
	return s.YoyTimeValue
}

func (s *ApmCompositeCompareConfig) SetAggregate(v string) *ApmCompositeCompareConfig {
	s.Aggregate = &v
	return s
}

func (s *ApmCompositeCompareConfig) SetOperator(v string) *ApmCompositeCompareConfig {
	s.Operator = &v
	return s
}

func (s *ApmCompositeCompareConfig) SetThreshold(v float32) *ApmCompositeCompareConfig {
	s.Threshold = &v
	return s
}

func (s *ApmCompositeCompareConfig) SetYoyTimeUnit(v string) *ApmCompositeCompareConfig {
	s.YoyTimeUnit = &v
	return s
}

func (s *ApmCompositeCompareConfig) SetYoyTimeValue(v int32) *ApmCompositeCompareConfig {
	s.YoyTimeValue = &v
	return s
}

func (s *ApmCompositeCompareConfig) Validate() error {
	return dara.Validate(s)
}
