// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAppInfoListModelConfigFunctionCallingFunctionParametersPropertiesValue interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *AppInfoListModelConfigFunctionCallingFunctionParametersPropertiesValue
	GetDescription() *string
	SetType(v string) *AppInfoListModelConfigFunctionCallingFunctionParametersPropertiesValue
	GetType() *string
}

type AppInfoListModelConfigFunctionCallingFunctionParametersPropertiesValue struct {
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	Type        *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s AppInfoListModelConfigFunctionCallingFunctionParametersPropertiesValue) String() string {
	return dara.Prettify(s)
}

func (s AppInfoListModelConfigFunctionCallingFunctionParametersPropertiesValue) GoString() string {
	return s.String()
}

func (s *AppInfoListModelConfigFunctionCallingFunctionParametersPropertiesValue) GetDescription() *string {
	return s.Description
}

func (s *AppInfoListModelConfigFunctionCallingFunctionParametersPropertiesValue) GetType() *string {
	return s.Type
}

func (s *AppInfoListModelConfigFunctionCallingFunctionParametersPropertiesValue) SetDescription(v string) *AppInfoListModelConfigFunctionCallingFunctionParametersPropertiesValue {
	s.Description = &v
	return s
}

func (s *AppInfoListModelConfigFunctionCallingFunctionParametersPropertiesValue) SetType(v string) *AppInfoListModelConfigFunctionCallingFunctionParametersPropertiesValue {
	s.Type = &v
	return s
}

func (s *AppInfoListModelConfigFunctionCallingFunctionParametersPropertiesValue) Validate() error {
	return dara.Validate(s)
}
