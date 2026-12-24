// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSessionResourceCredentialOptions interface {
	dara.Model
	String() string
	GoString() string
	SetM2mOptions(v map[string]*ManagedIdentityOAuthOptions) *SessionResourceCredentialOptions
	GetM2mOptions() map[string]*ManagedIdentityOAuthOptions
	SetUserFederationOptions(v map[string]*ManagedIdentityUserOAuthOptions) *SessionResourceCredentialOptions
	GetUserFederationOptions() map[string]*ManagedIdentityUserOAuthOptions
}

type SessionResourceCredentialOptions struct {
	// Current effective, non-sensitive M2M OAuth options. An empty object means no additional options.
	//
	// example:
	//
	// {"example-m2m-provider":{"scopes":["read"],"customParameters":{"audience":"https://api.example.com"}}}
	M2mOptions map[string]*ManagedIdentityOAuthOptions `json:"m2mOptions" xml:"m2mOptions"`
	// Current effective, non-sensitive user-delegated OAuth options. An empty object means no additional options. User identity and tokens are never returned.
	//
	// example:
	//
	// {"example-user-provider":{"scopes":["openid","profile"],"customParameters":{"audience":"https://api.example.com"}}}
	UserFederationOptions map[string]*ManagedIdentityUserOAuthOptions `json:"userFederationOptions" xml:"userFederationOptions"`
}

func (s SessionResourceCredentialOptions) String() string {
	return dara.Prettify(s)
}

func (s SessionResourceCredentialOptions) GoString() string {
	return s.String()
}

func (s *SessionResourceCredentialOptions) GetM2mOptions() map[string]*ManagedIdentityOAuthOptions {
	return s.M2mOptions
}

func (s *SessionResourceCredentialOptions) GetUserFederationOptions() map[string]*ManagedIdentityUserOAuthOptions {
	return s.UserFederationOptions
}

func (s *SessionResourceCredentialOptions) SetM2mOptions(v map[string]*ManagedIdentityOAuthOptions) *SessionResourceCredentialOptions {
	s.M2mOptions = v
	return s
}

func (s *SessionResourceCredentialOptions) SetUserFederationOptions(v map[string]*ManagedIdentityUserOAuthOptions) *SessionResourceCredentialOptions {
	s.UserFederationOptions = v
	return s
}

func (s *SessionResourceCredentialOptions) Validate() error {
	return dara.Validate(s)
}
