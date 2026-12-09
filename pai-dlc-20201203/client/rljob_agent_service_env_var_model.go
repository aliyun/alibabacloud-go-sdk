// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRLJobAgentServiceEnvVar interface {
	dara.Model
	String() string
	GoString() string
	SetName(v string) *RLJobAgentServiceEnvVar
	GetName() *string
	SetValue(v string) *RLJobAgentServiceEnvVar
	GetValue() *string
}

type RLJobAgentServiceEnvVar struct {
	// The name of the environment variable, which must be non-empty and unique within the list.
	//
	// This parameter is required.
	//
	// example:
	//
	// E2B_DOMAIN
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The value of the environment variable.
	//
	// example:
	//
	// example.com
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s RLJobAgentServiceEnvVar) String() string {
	return dara.Prettify(s)
}

func (s RLJobAgentServiceEnvVar) GoString() string {
	return s.String()
}

func (s *RLJobAgentServiceEnvVar) GetName() *string {
	return s.Name
}

func (s *RLJobAgentServiceEnvVar) GetValue() *string {
	return s.Value
}

func (s *RLJobAgentServiceEnvVar) SetName(v string) *RLJobAgentServiceEnvVar {
	s.Name = &v
	return s
}

func (s *RLJobAgentServiceEnvVar) SetValue(v string) *RLJobAgentServiceEnvVar {
	s.Value = &v
	return s
}

func (s *RLJobAgentServiceEnvVar) Validate() error {
	return dara.Validate(s)
}
