// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSessionManagedIdentityOAuthConfig interface {
	dara.Model
	String() string
	GoString() string
	SetAuthorizationContext(v *ManagedIdentityOAuthAuthorizationContext) *UpdateSessionManagedIdentityOAuthConfig
	GetAuthorizationContext() *ManagedIdentityOAuthAuthorizationContext
	SetM2mOptions(v map[string]*ManagedIdentityOAuthOptions) *UpdateSessionManagedIdentityOAuthConfig
	GetM2mOptions() map[string]*ManagedIdentityOAuthOptions
	SetUserFederationOptions(v map[string]*ManagedIdentityUserOAuthOptions) *UpdateSessionManagedIdentityOAuthConfig
	GetUserFederationOptions() map[string]*ManagedIdentityUserOAuthOptions
	SetUserId(v string) *UpdateSessionManagedIdentityOAuthConfig
	GetUserId() *string
	SetUserToken(v string) *UpdateSessionManagedIdentityOAuthConfig
	GetUserToken() *string
}

type UpdateSessionManagedIdentityOAuthConfig struct {
	// The optional request-only authorization context for user-delegated OAuth with session binding enabled. Omit or pass null when not supplied. An empty object is invalid. It is never inherited, persisted, or returned by read APIs. It does not change identity or provider options. If user authorization is required for affected credentials, the entire update fails without changing the current configuration and returns all required authorization URLs. Complete authorization before retrying.
	//
	// example:
	//
	// {"callbackUrl":"https://customer.example.com/oauth/callback","state":"example-state-7c318db61db44ea1"}
	AuthorizationContext *ManagedIdentityOAuthAuthorizationContext `json:"authorizationContext,omitempty" xml:"authorizationContext,omitempty"`
	// The per-provider M2M (2LO) OAuth options keyed by resource credential provider name. Omission retains the current table. A supplied object replaces the entire table, and an empty object clears it. Providers need not be referenced by the current rules.
	//
	// example:
	//
	// {"example-m2m-provider":{"scopes":["read"],"customParameters":{"audience":"https://api.example.com"}}}
	M2mOptions map[string]*ManagedIdentityOAuthOptions `json:"m2mOptions" xml:"m2mOptions"`
	// The per-provider user-delegated (USER_FEDERATION / 3LO) OAuth options keyed by resource credential provider name. Omission retains the current table. A supplied object replaces the entire table, and an empty object clears it. Providers need not be referenced by the current rules.
	//
	// example:
	//
	// {"example-user-provider":{"scopes":["openid","profile"],"customParameters":{"audience":"https://api.example.com"}}}
	UserFederationOptions map[string]*ManagedIdentityUserOAuthOptions `json:"userFederationOptions" xml:"userFederationOptions"`
	// A non-empty, case-sensitive user ID supplied by the authenticated customer backend. Mutually exclusive with userToken. Replaces the current user identity and clears any previous JWT. Omission retains the current identity. Never returned by Session read APIs.
	//
	// example:
	//
	// user-12345
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
	// The new non-empty user JWT without a Bearer prefix. It is mutually exclusive with userId. It replaces the current user identity and clears any previous userId. Omission retains the current identity. It is never returned by session read APIs. The example shows JWT format only. Use a valid JWT from the configured identity provider.
	//
	// example:
	//
	// eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJ1c2VyLTEyMzQ1In0.ZXhhbXBsZS1zaWduYXR1cmU
	UserToken *string `json:"userToken,omitempty" xml:"userToken,omitempty"`
}

func (s UpdateSessionManagedIdentityOAuthConfig) String() string {
	return dara.Prettify(s)
}

func (s UpdateSessionManagedIdentityOAuthConfig) GoString() string {
	return s.String()
}

func (s *UpdateSessionManagedIdentityOAuthConfig) GetAuthorizationContext() *ManagedIdentityOAuthAuthorizationContext {
	return s.AuthorizationContext
}

func (s *UpdateSessionManagedIdentityOAuthConfig) GetM2mOptions() map[string]*ManagedIdentityOAuthOptions {
	return s.M2mOptions
}

func (s *UpdateSessionManagedIdentityOAuthConfig) GetUserFederationOptions() map[string]*ManagedIdentityUserOAuthOptions {
	return s.UserFederationOptions
}

func (s *UpdateSessionManagedIdentityOAuthConfig) GetUserId() *string {
	return s.UserId
}

func (s *UpdateSessionManagedIdentityOAuthConfig) GetUserToken() *string {
	return s.UserToken
}

func (s *UpdateSessionManagedIdentityOAuthConfig) SetAuthorizationContext(v *ManagedIdentityOAuthAuthorizationContext) *UpdateSessionManagedIdentityOAuthConfig {
	s.AuthorizationContext = v
	return s
}

func (s *UpdateSessionManagedIdentityOAuthConfig) SetM2mOptions(v map[string]*ManagedIdentityOAuthOptions) *UpdateSessionManagedIdentityOAuthConfig {
	s.M2mOptions = v
	return s
}

func (s *UpdateSessionManagedIdentityOAuthConfig) SetUserFederationOptions(v map[string]*ManagedIdentityUserOAuthOptions) *UpdateSessionManagedIdentityOAuthConfig {
	s.UserFederationOptions = v
	return s
}

func (s *UpdateSessionManagedIdentityOAuthConfig) SetUserId(v string) *UpdateSessionManagedIdentityOAuthConfig {
	s.UserId = &v
	return s
}

func (s *UpdateSessionManagedIdentityOAuthConfig) SetUserToken(v string) *UpdateSessionManagedIdentityOAuthConfig {
	s.UserToken = &v
	return s
}

func (s *UpdateSessionManagedIdentityOAuthConfig) Validate() error {
	if s.AuthorizationContext != nil {
		if err := s.AuthorizationContext.Validate(); err != nil {
			return err
		}
	}
	return nil
}
