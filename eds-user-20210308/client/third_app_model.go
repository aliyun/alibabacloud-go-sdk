// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iThirdApp interface {
	dara.Model
	String() string
	GoString() string
	SetAppKey(v string) *ThirdApp
	GetAppKey() *string
	SetName(v string) *ThirdApp
	GetName() *string
	SetOidcSsoConfig(v *ThirdAppOidcSsoConfig) *ThirdApp
	GetOidcSsoConfig() *ThirdAppOidcSsoConfig
	SetSecrets(v []*ThirdAppSecrets) *ThirdApp
	GetSecrets() []*ThirdAppSecrets
}

type ThirdApp struct {
	// The application ID.
	//
	// example:
	//
	// app-example
	AppKey *string `json:"AppKey,omitempty" xml:"AppKey,omitempty"`
	// The application name.
	//
	// example:
	//
	// Sample business application
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The OIDC configuration.
	OidcSsoConfig *ThirdAppOidcSsoConfig `json:"OidcSsoConfig,omitempty" xml:"OidcSsoConfig,omitempty" type:"Struct"`
	// The secrets.
	Secrets []*ThirdAppSecrets `json:"Secrets,omitempty" xml:"Secrets,omitempty" type:"Repeated"`
}

func (s ThirdApp) String() string {
	return dara.Prettify(s)
}

func (s ThirdApp) GoString() string {
	return s.String()
}

func (s *ThirdApp) GetAppKey() *string {
	return s.AppKey
}

func (s *ThirdApp) GetName() *string {
	return s.Name
}

func (s *ThirdApp) GetOidcSsoConfig() *ThirdAppOidcSsoConfig {
	return s.OidcSsoConfig
}

func (s *ThirdApp) GetSecrets() []*ThirdAppSecrets {
	return s.Secrets
}

func (s *ThirdApp) SetAppKey(v string) *ThirdApp {
	s.AppKey = &v
	return s
}

func (s *ThirdApp) SetName(v string) *ThirdApp {
	s.Name = &v
	return s
}

func (s *ThirdApp) SetOidcSsoConfig(v *ThirdAppOidcSsoConfig) *ThirdApp {
	s.OidcSsoConfig = v
	return s
}

func (s *ThirdApp) SetSecrets(v []*ThirdAppSecrets) *ThirdApp {
	s.Secrets = v
	return s
}

func (s *ThirdApp) Validate() error {
	if s.OidcSsoConfig != nil {
		if err := s.OidcSsoConfig.Validate(); err != nil {
			return err
		}
	}
	if s.Secrets != nil {
		for _, item := range s.Secrets {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ThirdAppOidcSsoConfig struct {
	// 1
	//
	// example:
	//
	// 1200
	AccessTokenEffectiveTime *int32 `json:"AccessTokenEffectiveTime,omitempty" xml:"AccessTokenEffectiveTime,omitempty"`
	// 1
	//
	// example:
	//
	// 300
	CodeEffectiveTime *int32 `json:"CodeEffectiveTime,omitempty" xml:"CodeEffectiveTime,omitempty"`
	// Specifies whether authorization logon is enabled.
	EnableAuthLogin *bool `json:"EnableAuthLogin,omitempty" xml:"EnableAuthLogin,omitempty"`
	// The domain name.
	Endpoints *ThirdAppOidcSsoConfigEndpoints `json:"Endpoints,omitempty" xml:"Endpoints,omitempty" type:"Struct"`
	// The authorization.
	GrantScopes []*string `json:"GrantScopes,omitempty" xml:"GrantScopes,omitempty" type:"Repeated"`
	// The type.
	GrantTypes []*string `json:"GrantTypes,omitempty" xml:"GrantTypes,omitempty" type:"Repeated"`
	// The signature type.
	//
	// example:
	//
	// RSA-SHA256
	IdTokenAlgorithmType *string `json:"IdTokenAlgorithmType,omitempty" xml:"IdTokenAlgorithmType,omitempty"`
	// 1
	//
	// example:
	//
	// 300
	IdTokenEffectiveTime *int32 `json:"IdTokenEffectiveTime,omitempty" xml:"IdTokenEffectiveTime,omitempty"`
	// The URI whitelist.
	RedirectUris []*string `json:"RedirectUris,omitempty" xml:"RedirectUris,omitempty" type:"Repeated"`
	// 1
	//
	// example:
	//
	// 86400
	RefreshTokenEffective *int32 `json:"RefreshTokenEffective,omitempty" xml:"RefreshTokenEffective,omitempty"`
}

func (s ThirdAppOidcSsoConfig) String() string {
	return dara.Prettify(s)
}

func (s ThirdAppOidcSsoConfig) GoString() string {
	return s.String()
}

func (s *ThirdAppOidcSsoConfig) GetAccessTokenEffectiveTime() *int32 {
	return s.AccessTokenEffectiveTime
}

func (s *ThirdAppOidcSsoConfig) GetCodeEffectiveTime() *int32 {
	return s.CodeEffectiveTime
}

func (s *ThirdAppOidcSsoConfig) GetEnableAuthLogin() *bool {
	return s.EnableAuthLogin
}

func (s *ThirdAppOidcSsoConfig) GetEndpoints() *ThirdAppOidcSsoConfigEndpoints {
	return s.Endpoints
}

func (s *ThirdAppOidcSsoConfig) GetGrantScopes() []*string {
	return s.GrantScopes
}

func (s *ThirdAppOidcSsoConfig) GetGrantTypes() []*string {
	return s.GrantTypes
}

func (s *ThirdAppOidcSsoConfig) GetIdTokenAlgorithmType() *string {
	return s.IdTokenAlgorithmType
}

func (s *ThirdAppOidcSsoConfig) GetIdTokenEffectiveTime() *int32 {
	return s.IdTokenEffectiveTime
}

func (s *ThirdAppOidcSsoConfig) GetRedirectUris() []*string {
	return s.RedirectUris
}

func (s *ThirdAppOidcSsoConfig) GetRefreshTokenEffective() *int32 {
	return s.RefreshTokenEffective
}

func (s *ThirdAppOidcSsoConfig) SetAccessTokenEffectiveTime(v int32) *ThirdAppOidcSsoConfig {
	s.AccessTokenEffectiveTime = &v
	return s
}

func (s *ThirdAppOidcSsoConfig) SetCodeEffectiveTime(v int32) *ThirdAppOidcSsoConfig {
	s.CodeEffectiveTime = &v
	return s
}

func (s *ThirdAppOidcSsoConfig) SetEnableAuthLogin(v bool) *ThirdAppOidcSsoConfig {
	s.EnableAuthLogin = &v
	return s
}

func (s *ThirdAppOidcSsoConfig) SetEndpoints(v *ThirdAppOidcSsoConfigEndpoints) *ThirdAppOidcSsoConfig {
	s.Endpoints = v
	return s
}

func (s *ThirdAppOidcSsoConfig) SetGrantScopes(v []*string) *ThirdAppOidcSsoConfig {
	s.GrantScopes = v
	return s
}

func (s *ThirdAppOidcSsoConfig) SetGrantTypes(v []*string) *ThirdAppOidcSsoConfig {
	s.GrantTypes = v
	return s
}

func (s *ThirdAppOidcSsoConfig) SetIdTokenAlgorithmType(v string) *ThirdAppOidcSsoConfig {
	s.IdTokenAlgorithmType = &v
	return s
}

func (s *ThirdAppOidcSsoConfig) SetIdTokenEffectiveTime(v int32) *ThirdAppOidcSsoConfig {
	s.IdTokenEffectiveTime = &v
	return s
}

func (s *ThirdAppOidcSsoConfig) SetRedirectUris(v []*string) *ThirdAppOidcSsoConfig {
	s.RedirectUris = v
	return s
}

func (s *ThirdAppOidcSsoConfig) SetRefreshTokenEffective(v int32) *ThirdAppOidcSsoConfig {
	s.RefreshTokenEffective = &v
	return s
}

func (s *ThirdAppOidcSsoConfig) Validate() error {
	if s.Endpoints != nil {
		if err := s.Endpoints.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ThirdAppOidcSsoConfigEndpoints struct {
	// The authorization endpoint.
	//
	// example:
	//
	// https://eds-local.wuying.aliyuncs.com/login
	AuthorizationEndpoint *string `json:"AuthorizationEndpoint,omitempty" xml:"AuthorizationEndpoint,omitempty"`
	// The discovery endpoint.
	//
	// example:
	//
	// https://example.com/app/app-example/oidc/.well-known/openid-configuration
	DiscoveryEndpoint *string `json:"DiscoveryEndpoint,omitempty" xml:"DiscoveryEndpoint,omitempty"`
	// The guest authorization endpoint.
	//
	// example:
	//
	// https://eds-local.wuying.aliyuncs.com/authorize_native
	GuestAuthorizationEndpoint *string `json:"GuestAuthorizationEndpoint,omitempty" xml:"GuestAuthorizationEndpoint,omitempty"`
	// Issuer
	//
	// example:
	//
	// https://example.com/app/login/app-example/oidc
	Issuer *string `json:"Issuer,omitempty" xml:"Issuer,omitempty"`
	// The signature public key endpoint.
	//
	// example:
	//
	// https://example.com/app/login/app-example/oidc/jwks
	JwksEndpoint *string `json:"JwksEndpoint,omitempty" xml:"JwksEndpoint,omitempty"`
	// The logout endpoint.
	//
	// example:
	//
	// https://example.com/app/login/app-example/oidc/logout
	LogoutEndpoint *string `json:"LogoutEndpoint,omitempty" xml:"LogoutEndpoint,omitempty"`
	// The revocation endpoint.
	//
	// example:
	//
	// https://example.com/app/login/app-example/oidc/revoke
	RevokeEndpoint *string `json:"RevokeEndpoint,omitempty" xml:"RevokeEndpoint,omitempty"`
	// The token endpoint.
	//
	// example:
	//
	// https://example.com/app/login/app-example/oidc/token
	TokenEndpoint *string `json:"TokenEndpoint,omitempty" xml:"TokenEndpoint,omitempty"`
	// The user information endpoint.
	//
	// example:
	//
	// https://example.com/app/login/app-example/oidc/userinfo
	UserinfoEndpoint *string `json:"UserinfoEndpoint,omitempty" xml:"UserinfoEndpoint,omitempty"`
}

func (s ThirdAppOidcSsoConfigEndpoints) String() string {
	return dara.Prettify(s)
}

func (s ThirdAppOidcSsoConfigEndpoints) GoString() string {
	return s.String()
}

func (s *ThirdAppOidcSsoConfigEndpoints) GetAuthorizationEndpoint() *string {
	return s.AuthorizationEndpoint
}

func (s *ThirdAppOidcSsoConfigEndpoints) GetDiscoveryEndpoint() *string {
	return s.DiscoveryEndpoint
}

func (s *ThirdAppOidcSsoConfigEndpoints) GetGuestAuthorizationEndpoint() *string {
	return s.GuestAuthorizationEndpoint
}

func (s *ThirdAppOidcSsoConfigEndpoints) GetIssuer() *string {
	return s.Issuer
}

func (s *ThirdAppOidcSsoConfigEndpoints) GetJwksEndpoint() *string {
	return s.JwksEndpoint
}

func (s *ThirdAppOidcSsoConfigEndpoints) GetLogoutEndpoint() *string {
	return s.LogoutEndpoint
}

func (s *ThirdAppOidcSsoConfigEndpoints) GetRevokeEndpoint() *string {
	return s.RevokeEndpoint
}

func (s *ThirdAppOidcSsoConfigEndpoints) GetTokenEndpoint() *string {
	return s.TokenEndpoint
}

func (s *ThirdAppOidcSsoConfigEndpoints) GetUserinfoEndpoint() *string {
	return s.UserinfoEndpoint
}

func (s *ThirdAppOidcSsoConfigEndpoints) SetAuthorizationEndpoint(v string) *ThirdAppOidcSsoConfigEndpoints {
	s.AuthorizationEndpoint = &v
	return s
}

func (s *ThirdAppOidcSsoConfigEndpoints) SetDiscoveryEndpoint(v string) *ThirdAppOidcSsoConfigEndpoints {
	s.DiscoveryEndpoint = &v
	return s
}

func (s *ThirdAppOidcSsoConfigEndpoints) SetGuestAuthorizationEndpoint(v string) *ThirdAppOidcSsoConfigEndpoints {
	s.GuestAuthorizationEndpoint = &v
	return s
}

func (s *ThirdAppOidcSsoConfigEndpoints) SetIssuer(v string) *ThirdAppOidcSsoConfigEndpoints {
	s.Issuer = &v
	return s
}

func (s *ThirdAppOidcSsoConfigEndpoints) SetJwksEndpoint(v string) *ThirdAppOidcSsoConfigEndpoints {
	s.JwksEndpoint = &v
	return s
}

func (s *ThirdAppOidcSsoConfigEndpoints) SetLogoutEndpoint(v string) *ThirdAppOidcSsoConfigEndpoints {
	s.LogoutEndpoint = &v
	return s
}

func (s *ThirdAppOidcSsoConfigEndpoints) SetRevokeEndpoint(v string) *ThirdAppOidcSsoConfigEndpoints {
	s.RevokeEndpoint = &v
	return s
}

func (s *ThirdAppOidcSsoConfigEndpoints) SetTokenEndpoint(v string) *ThirdAppOidcSsoConfigEndpoints {
	s.TokenEndpoint = &v
	return s
}

func (s *ThirdAppOidcSsoConfigEndpoints) SetUserinfoEndpoint(v string) *ThirdAppOidcSsoConfigEndpoints {
	s.UserinfoEndpoint = &v
	return s
}

func (s *ThirdAppOidcSsoConfigEndpoints) Validate() error {
	return dara.Validate(s)
}

type ThirdAppSecrets struct {
	// Specifies whether the secret is enabled.
	Enable *bool `json:"Enable,omitempty" xml:"Enable,omitempty"`
	// The ciphertext.
	//
	// example:
	//
	// A1b2C3d4E5f6G7****j0K1l2M3n4O5p6
	Secret *string `json:"Secret,omitempty" xml:"Secret,omitempty"`
}

func (s ThirdAppSecrets) String() string {
	return dara.Prettify(s)
}

func (s ThirdAppSecrets) GoString() string {
	return s.String()
}

func (s *ThirdAppSecrets) GetEnable() *bool {
	return s.Enable
}

func (s *ThirdAppSecrets) GetSecret() *string {
	return s.Secret
}

func (s *ThirdAppSecrets) SetEnable(v bool) *ThirdAppSecrets {
	s.Enable = &v
	return s
}

func (s *ThirdAppSecrets) SetSecret(v string) *ThirdAppSecrets {
	s.Secret = &v
	return s
}

func (s *ThirdAppSecrets) Validate() error {
	return dara.Validate(s)
}
