// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSessionNetworkConfig interface {
	dara.Model
	String() string
	GoString() string
	SetAllowOut(v []*string) *CreateSessionNetworkConfig
	GetAllowOut() []*string
	SetAllowPublicTraffic(v bool) *CreateSessionNetworkConfig
	GetAllowPublicTraffic() *bool
	SetDenyOut(v []*string) *CreateSessionNetworkConfig
	GetDenyOut() []*string
	SetManagedIdentity(v *CreateSessionManagedIdentityConfig) *CreateSessionNetworkConfig
	GetManagedIdentity() *CreateSessionManagedIdentityConfig
	SetMaskRequestHost(v string) *CreateSessionNetworkConfig
	GetMaskRequestHost() *string
	SetResourceCredentialOptions(v *SessionResourceCredentialOptions) *CreateSessionNetworkConfig
	GetResourceCredentialOptions() *SessionResourceCredentialOptions
	SetRules(v map[string][]*SessionNetworkRule) *CreateSessionNetworkConfig
	GetRules() map[string][]*SessionNetworkRule
}

type CreateSessionNetworkConfig struct {
	// Allowed outbound destinations. Entries may be IP addresses, CIDR blocks, exact domains, or domains with a left-most wildcard label such as *.example.com. Allow rules take precedence over deny rules.
	//
	// example:
	//
	// ["api.example.com","10.0.0.0/8"]
	AllowOut []*string `json:"allowOut" xml:"allowOut" type:"Repeated"`
	// Specifies whether unauthenticated public traffic is allowed on the session ingress path. This parameter can only be set during creation. If omitted, the server default is used.
	//
	// example:
	//
	// false
	AllowPublicTraffic *bool `json:"allowPublicTraffic,omitempty" xml:"allowPublicTraffic,omitempty"`
	// Denied outbound destinations. Entries accept the same IP, CIDR, and domain formats as allowOut. A matching allow rule takes precedence over a deny rule.
	//
	// example:
	//
	// ["blocked.example.com","192.168.0.0/16"]
	DenyOut []*string `json:"denyOut" xml:"denyOut" type:"Repeated"`
	// Managed identity configuration supplied at session creation, including the workload identity, signing settings, and optional OAuth configuration. This declaration is not echoed in Session responses.
	//
	// example:
	//
	// {"workloadIdentityName":"example-workload","role":{"failStrategy":"Block","domains":["*.aliyuncs.com"]}}
	ManagedIdentity *CreateSessionManagedIdentityConfig `json:"managedIdentity,omitempty" xml:"managedIdentity,omitempty"`
	// The literal Host header value used when forwarding incoming requests to the sandbox. This parameter can only be set during creation. If omitted or left empty, the Host header remains unchanged. Variable placeholders are not supported.
	//
	// example:
	//
	// app.example.com
	MaskRequestHost *string `json:"maskRequestHost,omitempty" xml:"maskRequestHost,omitempty"`
	// Current effective, non-sensitive OAuth options returned by Session read APIs. This field is read-only.
	//
	// example:
	//
	// {"m2mOptions":{"example-m2m-provider":{"scopes":["read"]}},"userFederationOptions":{}}
	ResourceCredentialOptions *SessionResourceCredentialOptions `json:"resourceCredentialOptions,omitempty" xml:"resourceCredentialOptions,omitempty"`
	// The request transformation rules configured for exact target hosts. It supports transform.headers and transform.headerValueReplacements.
	//
	// example:
	//
	// {"api.example.com":[{"transform":{"headers":{"X-Example":"example-value"}}}]}
	Rules map[string][]*SessionNetworkRule `json:"rules" xml:"rules"`
}

func (s CreateSessionNetworkConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateSessionNetworkConfig) GoString() string {
	return s.String()
}

func (s *CreateSessionNetworkConfig) GetAllowOut() []*string {
	return s.AllowOut
}

func (s *CreateSessionNetworkConfig) GetAllowPublicTraffic() *bool {
	return s.AllowPublicTraffic
}

func (s *CreateSessionNetworkConfig) GetDenyOut() []*string {
	return s.DenyOut
}

func (s *CreateSessionNetworkConfig) GetManagedIdentity() *CreateSessionManagedIdentityConfig {
	return s.ManagedIdentity
}

func (s *CreateSessionNetworkConfig) GetMaskRequestHost() *string {
	return s.MaskRequestHost
}

func (s *CreateSessionNetworkConfig) GetResourceCredentialOptions() *SessionResourceCredentialOptions {
	return s.ResourceCredentialOptions
}

func (s *CreateSessionNetworkConfig) GetRules() map[string][]*SessionNetworkRule {
	return s.Rules
}

func (s *CreateSessionNetworkConfig) SetAllowOut(v []*string) *CreateSessionNetworkConfig {
	s.AllowOut = v
	return s
}

func (s *CreateSessionNetworkConfig) SetAllowPublicTraffic(v bool) *CreateSessionNetworkConfig {
	s.AllowPublicTraffic = &v
	return s
}

func (s *CreateSessionNetworkConfig) SetDenyOut(v []*string) *CreateSessionNetworkConfig {
	s.DenyOut = v
	return s
}

func (s *CreateSessionNetworkConfig) SetManagedIdentity(v *CreateSessionManagedIdentityConfig) *CreateSessionNetworkConfig {
	s.ManagedIdentity = v
	return s
}

func (s *CreateSessionNetworkConfig) SetMaskRequestHost(v string) *CreateSessionNetworkConfig {
	s.MaskRequestHost = &v
	return s
}

func (s *CreateSessionNetworkConfig) SetResourceCredentialOptions(v *SessionResourceCredentialOptions) *CreateSessionNetworkConfig {
	s.ResourceCredentialOptions = v
	return s
}

func (s *CreateSessionNetworkConfig) SetRules(v map[string][]*SessionNetworkRule) *CreateSessionNetworkConfig {
	s.Rules = v
	return s
}

func (s *CreateSessionNetworkConfig) Validate() error {
	if s.ManagedIdentity != nil {
		if err := s.ManagedIdentity.Validate(); err != nil {
			return err
		}
	}
	if s.ResourceCredentialOptions != nil {
		if err := s.ResourceCredentialOptions.Validate(); err != nil {
			return err
		}
	}
	return nil
}
