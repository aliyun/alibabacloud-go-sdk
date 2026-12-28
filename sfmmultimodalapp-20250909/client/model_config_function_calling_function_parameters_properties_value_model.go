// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModelConfigFunctionCallingFunctionParametersPropertiesValue interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *ModelConfigFunctionCallingFunctionParametersPropertiesValue
	GetDescription() *string
	SetType(v string) *ModelConfigFunctionCallingFunctionParametersPropertiesValue
	GetType() *string
}

type ModelConfigFunctionCallingFunctionParametersPropertiesValue struct {
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	Type        *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ModelConfigFunctionCallingFunctionParametersPropertiesValue) String() string {
	return dara.Prettify(s)
}

func (s ModelConfigFunctionCallingFunctionParametersPropertiesValue) GoString() string {
	return s.String()
}

func (s *ModelConfigFunctionCallingFunctionParametersPropertiesValue) GetDescription() *string {
	return s.Description
}

func (s *ModelConfigFunctionCallingFunctionParametersPropertiesValue) GetType() *string {
	return s.Type
}

func (s *ModelConfigFunctionCallingFunctionParametersPropertiesValue) SetDescription(v string) *ModelConfigFunctionCallingFunctionParametersPropertiesValue {
	s.Description = &v
	return s
}

func (s *ModelConfigFunctionCallingFunctionParametersPropertiesValue) SetType(v string) *ModelConfigFunctionCallingFunctionParametersPropertiesValue {
	s.Type = &v
	return s
}

func (s *ModelConfigFunctionCallingFunctionParametersPropertiesValue) Validate() error {
	return dara.Validate(s)
}
