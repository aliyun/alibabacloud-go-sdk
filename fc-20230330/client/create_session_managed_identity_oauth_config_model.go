// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSessionManagedIdentityOAuthConfig interface {
	dara.Model
	String() string
	GoString() string
	SetAuthorizationContext(v *ManagedIdentityOAuthAuthorizationContext) *CreateSessionManagedIdentityOAuthConfig
	GetAuthorizationContext() *ManagedIdentityOAuthAuthorizationContext
	SetM2mOptions(v map[string]*ManagedIdentityOAuthOptions) *CreateSessionManagedIdentityOAuthConfig
	GetM2mOptions() map[string]*ManagedIdentityOAuthOptions
	SetUserFederationOptions(v map[string]*ManagedIdentityUserOAuthOptions) *CreateSessionManagedIdentityOAuthConfig
	GetUserFederationOptions() map[string]*ManagedIdentityUserOAuthOptions
	SetUserId(v string) *CreateSessionManagedIdentityOAuthConfig
	GetUserId() *string
	SetUserToken(v string) *CreateSessionManagedIdentityOAuthConfig
	GetUserToken() *string
}

type CreateSessionManagedIdentityOAuthConfig struct {
	// The optional request-only authorization context for user-delegated OAuth with session binding enabled. Omit or pass null when not supplied. An empty object is invalid. It is not persisted or returned by read APIs. If user authorization is required, creation fails without creating a session and returns all required authorization URLs. Complete authorization before retrying.
	//
	// example:
	//
	// {"callbackUrl":"https://customer.example.com/oauth/callback","state":"example-state-7c318db61db44ea1"}
	AuthorizationContext *ManagedIdentityOAuthAuthorizationContext `json:"authorizationContext,omitempty" xml:"authorizationContext,omitempty"`
	// Per-provider M2M (2LO) OAuth options keyed by resource credential provider name. Each entry configures the scopes and customParameters passed to the provider.
	//
	// example:
	//
	// {"example-m2m-provider":{"scopes":["read"],"customParameters":{"audience":"https://api.example.com"}}}
	M2mOptions map[string]*ManagedIdentityOAuthOptions `json:"m2mOptions" xml:"m2mOptions"`
	// Per-provider user-delegated (USER_FEDERATION / 3LO) OAuth options keyed by resource credential provider name. Each entry configures the scopes and customParameters passed to the provider.
	//
	// example:
	//
	// {"example-user-provider":{"scopes":["openid","profile"],"customParameters":{"audience":"https://api.example.com"}}}
	UserFederationOptions map[string]*ManagedIdentityUserOAuthOptions `json:"userFederationOptions" xml:"userFederationOptions"`
	// The authenticated customer backend\"s stable, case-sensitive user ID. Mutually exclusive with userToken. Never returned by Session read APIs.
	//
	// example:
	//
	// user-12345
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
	// The user JWT without a Bearer prefix. It is mutually exclusive with userId. It is never returned by session read APIs. The example shows the JWT format only. Use a valid JWT from the configured identity provider.
	//
	// example:
	//
	// eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJ1c2VyLTEyMzQ1In0.ZXhhbXBsZS1zaWduYXR1cmU
	UserToken *string `json:"userToken,omitempty" xml:"userToken,omitempty"`
}

func (s CreateSessionManagedIdentityOAuthConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateSessionManagedIdentityOAuthConfig) GoString() string {
	return s.String()
}

func (s *CreateSessionManagedIdentityOAuthConfig) GetAuthorizationContext() *ManagedIdentityOAuthAuthorizationContext {
	return s.AuthorizationContext
}

func (s *CreateSessionManagedIdentityOAuthConfig) GetM2mOptions() map[string]*ManagedIdentityOAuthOptions {
	return s.M2mOptions
}

func (s *CreateSessionManagedIdentityOAuthConfig) GetUserFederationOptions() map[string]*ManagedIdentityUserOAuthOptions {
	return s.UserFederationOptions
}

func (s *CreateSessionManagedIdentityOAuthConfig) GetUserId() *string {
	return s.UserId
}

func (s *CreateSessionManagedIdentityOAuthConfig) GetUserToken() *string {
	return s.UserToken
}

func (s *CreateSessionManagedIdentityOAuthConfig) SetAuthorizationContext(v *ManagedIdentityOAuthAuthorizationContext) *CreateSessionManagedIdentityOAuthConfig {
	s.AuthorizationContext = v
	return s
}

func (s *CreateSessionManagedIdentityOAuthConfig) SetM2mOptions(v map[string]*ManagedIdentityOAuthOptions) *CreateSessionManagedIdentityOAuthConfig {
	s.M2mOptions = v
	return s
}

func (s *CreateSessionManagedIdentityOAuthConfig) SetUserFederationOptions(v map[string]*ManagedIdentityUserOAuthOptions) *CreateSessionManagedIdentityOAuthConfig {
	s.UserFederationOptions = v
	return s
}

func (s *CreateSessionManagedIdentityOAuthConfig) SetUserId(v string) *CreateSessionManagedIdentityOAuthConfig {
	s.UserId = &v
	return s
}

func (s *CreateSessionManagedIdentityOAuthConfig) SetUserToken(v string) *CreateSessionManagedIdentityOAuthConfig {
	s.UserToken = &v
	return s
}

func (s *CreateSessionManagedIdentityOAuthConfig) Validate() error {
	if s.AuthorizationContext != nil {
		if err := s.AuthorizationContext.Validate(); err != nil {
			return err
		}
	}
	return nil
}
