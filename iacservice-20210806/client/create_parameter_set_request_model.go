// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateParameterSetRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateParameterSetRequest
	GetClientToken() *string
	SetDescription(v string) *CreateParameterSetRequest
	GetDescription() *string
	SetName(v string) *CreateParameterSetRequest
	GetName() *string
	SetParameters(v []*CreateParameterSetRequestParameters) *CreateParameterSetRequest
	GetParameters() []*CreateParameterSetRequestParameters
}

type CreateParameterSetRequest struct {
	// The client token used to ensure request idempotence. Format: [0-9a-zA-Z-]{1,64}. We recommend that you use a UUID.
	//
	// This parameter is required.
	//
	// example:
	//
	// a65451293e64979ba7a4b573950217fe
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
	// The description of the parameter set. The description can be up to 1,024 characters in length.
	//
	// example:
	//
	// This is parameterSet
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The name of the parameter set. The name can be up to 128 characters in length and can contain letters, digits, hyphens (-), and underscores (_). The name cannot start with aliyun, acs, alibaba, alicloud, or oos.
	//
	// This parameter is required.
	//
	// example:
	//
	// demo
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The list of parameters.
	Parameters []*CreateParameterSetRequestParameters `json:"parameters,omitempty" xml:"parameters,omitempty" type:"Repeated"`
}

func (s CreateParameterSetRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateParameterSetRequest) GoString() string {
	return s.String()
}

func (s *CreateParameterSetRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateParameterSetRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateParameterSetRequest) GetName() *string {
	return s.Name
}

func (s *CreateParameterSetRequest) GetParameters() []*CreateParameterSetRequestParameters {
	return s.Parameters
}

func (s *CreateParameterSetRequest) SetClientToken(v string) *CreateParameterSetRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateParameterSetRequest) SetDescription(v string) *CreateParameterSetRequest {
	s.Description = &v
	return s
}

func (s *CreateParameterSetRequest) SetName(v string) *CreateParameterSetRequest {
	s.Name = &v
	return s
}

func (s *CreateParameterSetRequest) SetParameters(v []*CreateParameterSetRequestParameters) *CreateParameterSetRequest {
	s.Parameters = v
	return s
}

func (s *CreateParameterSetRequest) Validate() error {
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

type CreateParameterSetRequestParameters struct {
	// The description of the parameter.
	//
	// example:
	//
	// preprod OpenPI Paimon training; CPU head + A10 worker; official workerType CPU with gpuSpec
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The name of the parameter.
	//
	// example:
	//
	// region
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// Specifies whether the parameter is confidential. Confidential parameters are hidden in API responses and the console, and are encrypted for storage.
	Secret *bool `json:"secret,omitempty" xml:"secret,omitempty"`
	// The status of the parameter. Valid values:
	//
	// HAS_VALUE: A specific value is defined. This is the default value.
	//
	// EXPLICIT_NULL: The value is explicitly set to null.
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
	// The value of the parameter. For nested lists or maps, submit the value as a JSON string.
	//
	// example:
	//
	// cn-hangzhou
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s CreateParameterSetRequestParameters) String() string {
	return dara.Prettify(s)
}

func (s CreateParameterSetRequestParameters) GoString() string {
	return s.String()
}

func (s *CreateParameterSetRequestParameters) GetDescription() *string {
	return s.Description
}

func (s *CreateParameterSetRequestParameters) GetName() *string {
	return s.Name
}

func (s *CreateParameterSetRequestParameters) GetSecret() *bool {
	return s.Secret
}

func (s *CreateParameterSetRequestParameters) GetStatus() *string {
	return s.Status
}

func (s *CreateParameterSetRequestParameters) GetType() *string {
	return s.Type
}

func (s *CreateParameterSetRequestParameters) GetValue() *string {
	return s.Value
}

func (s *CreateParameterSetRequestParameters) SetDescription(v string) *CreateParameterSetRequestParameters {
	s.Description = &v
	return s
}

func (s *CreateParameterSetRequestParameters) SetName(v string) *CreateParameterSetRequestParameters {
	s.Name = &v
	return s
}

func (s *CreateParameterSetRequestParameters) SetSecret(v bool) *CreateParameterSetRequestParameters {
	s.Secret = &v
	return s
}

func (s *CreateParameterSetRequestParameters) SetStatus(v string) *CreateParameterSetRequestParameters {
	s.Status = &v
	return s
}

func (s *CreateParameterSetRequestParameters) SetType(v string) *CreateParameterSetRequestParameters {
	s.Type = &v
	return s
}

func (s *CreateParameterSetRequestParameters) SetValue(v string) *CreateParameterSetRequestParameters {
	s.Value = &v
	return s
}

func (s *CreateParameterSetRequestParameters) Validate() error {
	return dara.Validate(s)
}
