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
	// 是否为作业开通伴生 AgentService，缺省 false
	//
	// example:
	//
	// true
	Enable *bool `json:"Enable,omitempty" xml:"Enable,omitempty"`
	// Name/Value 环境变量列表，不能覆盖平台保留变量。GetRLJob 对 E2B_API_KEY 和平台指定凭据项的 Value 返回 *，其他值保持不变；不保证所有自定义敏感值均会自动脱敏。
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
