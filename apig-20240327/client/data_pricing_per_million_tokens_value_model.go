// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDataPricingPerMillionTokensValue interface {
	dara.Model
	String() string
	GoString() string
	SetInput(v float64) *DataPricingPerMillionTokensValue
	GetInput() *float64
	SetOutput(v float64) *DataPricingPerMillionTokensValue
	GetOutput() *float64
	SetCachedInput(v float64) *DataPricingPerMillionTokensValue
	GetCachedInput() *float64
}

type DataPricingPerMillionTokensValue struct {
	// The input tokens with a cache miss.
	//
	// example:
	//
	// 10
	Input *float64 `json:"input,omitempty" xml:"input,omitempty"`
	// The credits unit price per million output tokens.
	//
	// example:
	//
	// 30
	Output *float64 `json:"output,omitempty" xml:"output,omitempty"`
	// The input tokens with a cache hit.
	//
	// example:
	//
	// 0.5
	CachedInput *float64 `json:"cachedInput,omitempty" xml:"cachedInput,omitempty"`
}

func (s DataPricingPerMillionTokensValue) String() string {
	return dara.Prettify(s)
}

func (s DataPricingPerMillionTokensValue) GoString() string {
	return s.String()
}

func (s *DataPricingPerMillionTokensValue) GetInput() *float64 {
	return s.Input
}

func (s *DataPricingPerMillionTokensValue) GetOutput() *float64 {
	return s.Output
}

func (s *DataPricingPerMillionTokensValue) GetCachedInput() *float64 {
	return s.CachedInput
}

func (s *DataPricingPerMillionTokensValue) SetInput(v float64) *DataPricingPerMillionTokensValue {
	s.Input = &v
	return s
}

func (s *DataPricingPerMillionTokensValue) SetOutput(v float64) *DataPricingPerMillionTokensValue {
	s.Output = &v
	return s
}

func (s *DataPricingPerMillionTokensValue) SetCachedInput(v float64) *DataPricingPerMillionTokensValue {
	s.CachedInput = &v
	return s
}

func (s *DataPricingPerMillionTokensValue) Validate() error {
	return dara.Validate(s)
}
