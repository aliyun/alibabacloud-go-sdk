// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMetricSetTriggerSimpleExpression interface {
	dara.Model
	String() string
	GoString() string
	SetAbsDeviation(v float64) *MetricSetTriggerSimpleExpression
	GetAbsDeviation() *float64
	SetBaselinePeriod(v string) *MetricSetTriggerSimpleExpression
	GetBaselinePeriod() *string
	SetExpressionType(v string) *MetricSetTriggerSimpleExpression
	GetExpressionType() *string
	SetMax(v float64) *MetricSetTriggerSimpleExpression
	GetMax() *float64
	SetMin(v float64) *MetricSetTriggerSimpleExpression
	GetMin() *float64
	SetOperator(v string) *MetricSetTriggerSimpleExpression
	GetOperator() *string
	SetQueryName(v string) *MetricSetTriggerSimpleExpression
	GetQueryName() *string
	SetSensitivity(v string) *MetricSetTriggerSimpleExpression
	GetSensitivity() *string
	SetThreshold(v float64) *MetricSetTriggerSimpleExpression
	GetThreshold() *float64
}

type MetricSetTriggerSimpleExpression struct {
	// example:
	//
	// 0.0
	AbsDeviation *float64 `json:"absDeviation,omitempty" xml:"absDeviation,omitempty"`
	// example:
	//
	// AUTO
	BaselinePeriod *string  `json:"baselinePeriod,omitempty" xml:"baselinePeriod,omitempty"`
	ExpressionType *string  `json:"expressionType,omitempty" xml:"expressionType,omitempty"`
	Max            *float64 `json:"max,omitempty" xml:"max,omitempty"`
	Min            *float64 `json:"min,omitempty" xml:"min,omitempty"`
	// example:
	//
	// OUT_OF_BAND
	Operator  *string `json:"operator,omitempty" xml:"operator,omitempty"`
	QueryName *string `json:"queryName,omitempty" xml:"queryName,omitempty"`
	// example:
	//
	// MEDIUM
	Sensitivity *string  `json:"sensitivity,omitempty" xml:"sensitivity,omitempty"`
	Threshold   *float64 `json:"threshold,omitempty" xml:"threshold,omitempty"`
}

func (s MetricSetTriggerSimpleExpression) String() string {
	return dara.Prettify(s)
}

func (s MetricSetTriggerSimpleExpression) GoString() string {
	return s.String()
}

func (s *MetricSetTriggerSimpleExpression) GetAbsDeviation() *float64 {
	return s.AbsDeviation
}

func (s *MetricSetTriggerSimpleExpression) GetBaselinePeriod() *string {
	return s.BaselinePeriod
}

func (s *MetricSetTriggerSimpleExpression) GetExpressionType() *string {
	return s.ExpressionType
}

func (s *MetricSetTriggerSimpleExpression) GetMax() *float64 {
	return s.Max
}

func (s *MetricSetTriggerSimpleExpression) GetMin() *float64 {
	return s.Min
}

func (s *MetricSetTriggerSimpleExpression) GetOperator() *string {
	return s.Operator
}

func (s *MetricSetTriggerSimpleExpression) GetQueryName() *string {
	return s.QueryName
}

func (s *MetricSetTriggerSimpleExpression) GetSensitivity() *string {
	return s.Sensitivity
}

func (s *MetricSetTriggerSimpleExpression) GetThreshold() *float64 {
	return s.Threshold
}

func (s *MetricSetTriggerSimpleExpression) SetAbsDeviation(v float64) *MetricSetTriggerSimpleExpression {
	s.AbsDeviation = &v
	return s
}

func (s *MetricSetTriggerSimpleExpression) SetBaselinePeriod(v string) *MetricSetTriggerSimpleExpression {
	s.BaselinePeriod = &v
	return s
}

func (s *MetricSetTriggerSimpleExpression) SetExpressionType(v string) *MetricSetTriggerSimpleExpression {
	s.ExpressionType = &v
	return s
}

func (s *MetricSetTriggerSimpleExpression) SetMax(v float64) *MetricSetTriggerSimpleExpression {
	s.Max = &v
	return s
}

func (s *MetricSetTriggerSimpleExpression) SetMin(v float64) *MetricSetTriggerSimpleExpression {
	s.Min = &v
	return s
}

func (s *MetricSetTriggerSimpleExpression) SetOperator(v string) *MetricSetTriggerSimpleExpression {
	s.Operator = &v
	return s
}

func (s *MetricSetTriggerSimpleExpression) SetQueryName(v string) *MetricSetTriggerSimpleExpression {
	s.QueryName = &v
	return s
}

func (s *MetricSetTriggerSimpleExpression) SetSensitivity(v string) *MetricSetTriggerSimpleExpression {
	s.Sensitivity = &v
	return s
}

func (s *MetricSetTriggerSimpleExpression) SetThreshold(v float64) *MetricSetTriggerSimpleExpression {
	s.Threshold = &v
	return s
}

func (s *MetricSetTriggerSimpleExpression) Validate() error {
	return dara.Validate(s)
}
