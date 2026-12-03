// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateParameterSetAttributeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *UpdateParameterSetAttributeRequest
	GetDescription() *string
	SetName(v string) *UpdateParameterSetAttributeRequest
	GetName() *string
	SetParameters(v []*UpdateParameterSetAttributeRequestParameters) *UpdateParameterSetAttributeRequest
	GetParameters() []*UpdateParameterSetAttributeRequestParameters
}

type UpdateParameterSetAttributeRequest struct {
	// The description of the parameter set. The maximum length is 1,024 characters.
	//
	// example:
	//
	// This is parameterSet
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The name of the parameter set. The maximum length is 128 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// demo
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The list of parameters.
	//
	// example:
	//
	// {"region":"cn-hangzhou","vpcId":"vpc-bp145sc90s26q0qbkfb6i","functionName":"filemgr-cn-hangzhou-063fd4aead","mountPointsServerAddr":"063fd4aead-dex50.cn-hangzhou.nas.aliyuncs.com"}
	Parameters []*UpdateParameterSetAttributeRequestParameters `json:"parameters,omitempty" xml:"parameters,omitempty" type:"Repeated"`
}

func (s UpdateParameterSetAttributeRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateParameterSetAttributeRequest) GoString() string {
	return s.String()
}

func (s *UpdateParameterSetAttributeRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateParameterSetAttributeRequest) GetName() *string {
	return s.Name
}

func (s *UpdateParameterSetAttributeRequest) GetParameters() []*UpdateParameterSetAttributeRequestParameters {
	return s.Parameters
}

func (s *UpdateParameterSetAttributeRequest) SetDescription(v string) *UpdateParameterSetAttributeRequest {
	s.Description = &v
	return s
}

func (s *UpdateParameterSetAttributeRequest) SetName(v string) *UpdateParameterSetAttributeRequest {
	s.Name = &v
	return s
}

func (s *UpdateParameterSetAttributeRequest) SetParameters(v []*UpdateParameterSetAttributeRequestParameters) *UpdateParameterSetAttributeRequest {
	s.Parameters = v
	return s
}

func (s *UpdateParameterSetAttributeRequest) Validate() error {
	if s.Parameters != nil {
		for _, item := range s.Parameters {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateParameterSetAttributeRequestParameters struct {
	// The description of the parameter.
	//
	// example:
	//
	// workspace api monitor update test
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The name of the parameter.
	//
	// example:
	//
	// region
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// Specifies whether the parameter is a secret parameter. Secret parameters are hidden in API responses and the console, and are stored in an encrypted manner.
	Secret *bool `json:"secret,omitempty" xml:"secret,omitempty"`
	// The status of the parameter. Valid values:
	//
	// - HAS_VALUE: A specific value is defined. This is the default value.
	//
	// - EXPLICIT_NULL: The value is explicitly set to null.
	//
	// example:
	//
	// HAS_VALUE
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The type of the parameter. Valid values: string, number, bool, map(string), and list(string).
	//
	// example:
	//
	// string
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The value of the parameter. For complex types, use a JSON string.
	//
	// example:
	//
	// cn-zhangjiakou
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s UpdateParameterSetAttributeRequestParameters) String() string {
	return dara.Prettify(s)
}

func (s UpdateParameterSetAttributeRequestParameters) GoString() string {
	return s.String()
}

func (s *UpdateParameterSetAttributeRequestParameters) GetDescription() *string {
	return s.Description
}

func (s *UpdateParameterSetAttributeRequestParameters) GetName() *string {
	return s.Name
}

func (s *UpdateParameterSetAttributeRequestParameters) GetSecret() *bool {
	return s.Secret
}

func (s *UpdateParameterSetAttributeRequestParameters) GetStatus() *string {
	return s.Status
}

func (s *UpdateParameterSetAttributeRequestParameters) GetType() *string {
	return s.Type
}

func (s *UpdateParameterSetAttributeRequestParameters) GetValue() *string {
	return s.Value
}

func (s *UpdateParameterSetAttributeRequestParameters) SetDescription(v string) *UpdateParameterSetAttributeRequestParameters {
	s.Description = &v
	return s
}

func (s *UpdateParameterSetAttributeRequestParameters) SetName(v string) *UpdateParameterSetAttributeRequestParameters {
	s.Name = &v
	return s
}

func (s *UpdateParameterSetAttributeRequestParameters) SetSecret(v bool) *UpdateParameterSetAttributeRequestParameters {
	s.Secret = &v
	return s
}

func (s *UpdateParameterSetAttributeRequestParameters) SetStatus(v string) *UpdateParameterSetAttributeRequestParameters {
	s.Status = &v
	return s
}

func (s *UpdateParameterSetAttributeRequestParameters) SetType(v string) *UpdateParameterSetAttributeRequestParameters {
	s.Type = &v
	return s
}

func (s *UpdateParameterSetAttributeRequestParameters) SetValue(v string) *UpdateParameterSetAttributeRequestParameters {
	s.Value = &v
	return s
}

func (s *UpdateParameterSetAttributeRequestParameters) Validate() error {
	return dara.Validate(s)
}
