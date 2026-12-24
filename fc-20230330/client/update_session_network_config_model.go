// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSessionNetworkConfig interface {
	dara.Model
	String() string
	GoString() string
	SetAllowOut(v []*string) *UpdateSessionNetworkConfig
	GetAllowOut() []*string
	SetDenyOut(v []*string) *UpdateSessionNetworkConfig
	GetDenyOut() []*string
	SetManagedIdentity(v *UpdateSessionManagedIdentityConfig) *UpdateSessionNetworkConfig
	GetManagedIdentity() *UpdateSessionManagedIdentityConfig
	SetRules(v map[string][]*SessionNetworkRule) *UpdateSessionNetworkConfig
	GetRules() map[string][]*SessionNetworkRule
}

type UpdateSessionNetworkConfig struct {
	// Allowed outbound destinations. Entries may be IP addresses, CIDR blocks, exact domains, or domains with a left-most wildcard label such as *.example.com. Allow rules take precedence over deny rules.
	AllowOut []*string `json:"allowOut" xml:"allowOut" type:"Repeated"`
	// Denied outbound destinations. Entries accept the same IP, CIDR, and domain formats as allowOut. A matching allow rule takes precedence over a deny rule.
	DenyOut []*string `json:"denyOut" xml:"denyOut" type:"Repeated"`
	// Updates OAuth provider options and user identity for an existing managed identity. Supports m2mOptions, userFederationOptions, userToken and userId through oauth. Workload identity name and role settings cannot be updated.
	ManagedIdentity *UpdateSessionManagedIdentityConfig `json:"managedIdentity,omitempty" xml:"managedIdentity,omitempty"`
	// The request transform rules configured by exact target host. If omitted, existing rules are retained. An empty object clears the rules, and a non-empty object replaces them entirely. Null is not supported. transform.headers and transform.headerValueReplacements are supported.
	Rules map[string][]*SessionNetworkRule `json:"rules" xml:"rules"`
}

func (s UpdateSessionNetworkConfig) String() string {
	return dara.Prettify(s)
}

func (s UpdateSessionNetworkConfig) GoString() string {
	return s.String()
}

func (s *UpdateSessionNetworkConfig) GetAllowOut() []*string {
	return s.AllowOut
}

func (s *UpdateSessionNetworkConfig) GetDenyOut() []*string {
	return s.DenyOut
}

func (s *UpdateSessionNetworkConfig) GetManagedIdentity() *UpdateSessionManagedIdentityConfig {
	return s.ManagedIdentity
}

func (s *UpdateSessionNetworkConfig) GetRules() map[string][]*SessionNetworkRule {
	return s.Rules
}

func (s *UpdateSessionNetworkConfig) SetAllowOut(v []*string) *UpdateSessionNetworkConfig {
	s.AllowOut = v
	return s
}

func (s *UpdateSessionNetworkConfig) SetDenyOut(v []*string) *UpdateSessionNetworkConfig {
	s.DenyOut = v
	return s
}

func (s *UpdateSessionNetworkConfig) SetManagedIdentity(v *UpdateSessionManagedIdentityConfig) *UpdateSessionNetworkConfig {
	s.ManagedIdentity = v
	return s
}

func (s *UpdateSessionNetworkConfig) SetRules(v map[string][]*SessionNetworkRule) *UpdateSessionNetworkConfig {
	s.Rules = v
	return s
}

func (s *UpdateSessionNetworkConfig) Validate() error {
	if s.ManagedIdentity != nil {
		if err := s.ManagedIdentity.Validate(); err != nil {
			return err
		}
	}
	return nil
}
