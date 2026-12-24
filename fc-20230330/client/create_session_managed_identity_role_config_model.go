// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSessionManagedIdentityRoleConfig interface {
	dara.Model
	String() string
	GoString() string
	SetDomains(v []*string) *CreateSessionManagedIdentityRoleConfig
	GetDomains() []*string
	SetFailStrategy(v string) *CreateSessionManagedIdentityRoleConfig
	GetFailStrategy() *string
	SetSessionPolicy(v string) *CreateSessionManagedIdentityRoleConfig
	GetSessionPolicy() *string
}

type CreateSessionManagedIdentityRoleConfig struct {
	// The domains eligible for request signing. If omitted or set to null, the platform defaults are used. An empty array disables managed identity signing. Exact domains and wildcard suffixes such as *.aliyuncs.com are supported.
	//
	// example:
	//
	// ["*.aliyuncs.com"]
	Domains []*string `json:"domains" xml:"domains" type:"Repeated"`
	// The behavior when managed identity credentials cannot be obtained. Valid values: Block and Allow.
	//
	// example:
	//
	// Block
	FailStrategy *string `json:"failStrategy,omitempty" xml:"failStrategy,omitempty"`
	// A JSON object string that further restricts the temporary credentials.
	//
	// example:
	//
	// {"Version":"1","Statement":[{"Effect":"Allow","Action":["oss:GetObject"],"Resource":["acs:oss:*:*:example-bucket/*"]}]}
	SessionPolicy *string `json:"sessionPolicy,omitempty" xml:"sessionPolicy,omitempty"`
}

func (s CreateSessionManagedIdentityRoleConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateSessionManagedIdentityRoleConfig) GoString() string {
	return s.String()
}

func (s *CreateSessionManagedIdentityRoleConfig) GetDomains() []*string {
	return s.Domains
}

func (s *CreateSessionManagedIdentityRoleConfig) GetFailStrategy() *string {
	return s.FailStrategy
}

func (s *CreateSessionManagedIdentityRoleConfig) GetSessionPolicy() *string {
	return s.SessionPolicy
}

func (s *CreateSessionManagedIdentityRoleConfig) SetDomains(v []*string) *CreateSessionManagedIdentityRoleConfig {
	s.Domains = v
	return s
}

func (s *CreateSessionManagedIdentityRoleConfig) SetFailStrategy(v string) *CreateSessionManagedIdentityRoleConfig {
	s.FailStrategy = &v
	return s
}

func (s *CreateSessionManagedIdentityRoleConfig) SetSessionPolicy(v string) *CreateSessionManagedIdentityRoleConfig {
	s.SessionPolicy = &v
	return s
}

func (s *CreateSessionManagedIdentityRoleConfig) Validate() error {
	return dara.Validate(s)
}
