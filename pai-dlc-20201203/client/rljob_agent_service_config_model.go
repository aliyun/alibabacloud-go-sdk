// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRLJobAgentServiceConfig interface {
	dara.Model
	String() string
	GoString() string
	SetEnable(v bool) *RLJobAgentServiceConfig
	GetEnable() *bool
	SetEnv(v []*RLJobAgentServiceEnvVar) *RLJobAgentServiceConfig
	GetEnv() []*RLJobAgentServiceEnvVar
}

type RLJobAgentServiceConfig struct {
	// Specifies whether to enable the associated AgentService for the job. Default value: false.
	//
	// example:
	//
	// true
	Enable *bool `json:"Enable,omitempty" xml:"Enable,omitempty"`
	// The list of name-value environment variables. You cannot override platform-reserved variables. The GetRLJob operation returns an asterisk (*) for the values of E2B_API_KEY and platform-specified credentials, and keeps other values unchanged. Automatic masking is not guaranteed for all custom sensitive values.
	Env []*RLJobAgentServiceEnvVar `json:"Env,omitempty" xml:"Env,omitempty" type:"Repeated"`
}

func (s RLJobAgentServiceConfig) String() string {
	return dara.Prettify(s)
}

func (s RLJobAgentServiceConfig) GoString() string {
	return s.String()
}

func (s *RLJobAgentServiceConfig) GetEnable() *bool {
	return s.Enable
}

func (s *RLJobAgentServiceConfig) GetEnv() []*RLJobAgentServiceEnvVar {
	return s.Env
}

func (s *RLJobAgentServiceConfig) SetEnable(v bool) *RLJobAgentServiceConfig {
	s.Enable = &v
	return s
}

func (s *RLJobAgentServiceConfig) SetEnv(v []*RLJobAgentServiceEnvVar) *RLJobAgentServiceConfig {
	s.Env = v
	return s
}

func (s *RLJobAgentServiceConfig) Validate() error {
	if s.Env != nil {
		for _, item := range s.Env {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
