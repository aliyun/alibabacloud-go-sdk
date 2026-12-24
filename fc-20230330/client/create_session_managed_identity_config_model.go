// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSessionManagedIdentityConfig interface {
	dara.Model
	String() string
	GoString() string
	SetOauth(v *CreateSessionManagedIdentityOAuthConfig) *CreateSessionManagedIdentityConfig
	GetOauth() *CreateSessionManagedIdentityOAuthConfig
	SetRole(v *CreateSessionManagedIdentityRoleConfig) *CreateSessionManagedIdentityConfig
	GetRole() *CreateSessionManagedIdentityRoleConfig
	SetWorkloadIdentityName(v string) *CreateSessionManagedIdentityConfig
	GetWorkloadIdentityName() *string
}

type CreateSessionManagedIdentityConfig struct {
	// OAuth resource credential settings for the managed identity, including M2M and user-delegated OAuth options and the user identity used for user-delegated flows.
	//
	// example:
	//
	// {"m2mOptions":{"example-m2m-provider":{"scopes":["read"],"customParameters":{"audience":"https://api.example.com"}}}}
	Oauth *CreateSessionManagedIdentityOAuthConfig `json:"oauth,omitempty" xml:"oauth,omitempty"`
	// Role settings for temporary credentials. Omitted or null uses the default settings.
	//
	// example:
	//
	// {"failStrategy":"Block","domains":["*.aliyuncs.com"]}
	Role *CreateSessionManagedIdentityRoleConfig `json:"role,omitempty" xml:"role,omitempty"`
	// The workload identity name used to obtain temporary credentials.
	//
	// example:
	//
	// example-workload
	WorkloadIdentityName *string `json:"workloadIdentityName,omitempty" xml:"workloadIdentityName,omitempty"`
}

func (s CreateSessionManagedIdentityConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateSessionManagedIdentityConfig) GoString() string {
	return s.String()
}

func (s *CreateSessionManagedIdentityConfig) GetOauth() *CreateSessionManagedIdentityOAuthConfig {
	return s.Oauth
}

func (s *CreateSessionManagedIdentityConfig) GetRole() *CreateSessionManagedIdentityRoleConfig {
	return s.Role
}

func (s *CreateSessionManagedIdentityConfig) GetWorkloadIdentityName() *string {
	return s.WorkloadIdentityName
}

func (s *CreateSessionManagedIdentityConfig) SetOauth(v *CreateSessionManagedIdentityOAuthConfig) *CreateSessionManagedIdentityConfig {
	s.Oauth = v
	return s
}

func (s *CreateSessionManagedIdentityConfig) SetRole(v *CreateSessionManagedIdentityRoleConfig) *CreateSessionManagedIdentityConfig {
	s.Role = v
	return s
}

func (s *CreateSessionManagedIdentityConfig) SetWorkloadIdentityName(v string) *CreateSessionManagedIdentityConfig {
	s.WorkloadIdentityName = &v
	return s
}

func (s *CreateSessionManagedIdentityConfig) Validate() error {
	if s.Oauth != nil {
		if err := s.Oauth.Validate(); err != nil {
			return err
		}
	}
	if s.Role != nil {
		if err := s.Role.Validate(); err != nil {
			return err
		}
	}
	return nil
}
