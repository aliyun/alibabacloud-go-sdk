// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateGatewayAuthShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAcceptLanguage(v string) *UpdateGatewayAuthShrinkRequest
	GetAcceptLanguage() *string
	SetAuthResourceConfig(v string) *UpdateGatewayAuthShrinkRequest
	GetAuthResourceConfig() *string
	SetAuthResourceListShrink(v string) *UpdateGatewayAuthShrinkRequest
	GetAuthResourceListShrink() *string
	SetAuthResourceMode(v int32) *UpdateGatewayAuthShrinkRequest
	GetAuthResourceMode() *int32
	SetClientId(v string) *UpdateGatewayAuthShrinkRequest
	GetClientId() *string
	SetClientSecret(v string) *UpdateGatewayAuthShrinkRequest
	GetClientSecret() *string
	SetCookieDomain(v string) *UpdateGatewayAuthShrinkRequest
	GetCookieDomain() *string
	SetDeleteResourceIdListShrink(v string) *UpdateGatewayAuthShrinkRequest
	GetDeleteResourceIdListShrink() *string
	SetExternalAuthZJSONShrink(v string) *UpdateGatewayAuthShrinkRequest
	GetExternalAuthZJSONShrink() *string
	SetGatewayUniqueId(v string) *UpdateGatewayAuthShrinkRequest
	GetGatewayUniqueId() *string
	SetId(v int64) *UpdateGatewayAuthShrinkRequest
	GetId() *int64
	SetIsWhite(v bool) *UpdateGatewayAuthShrinkRequest
	GetIsWhite() *bool
	SetIssuer(v string) *UpdateGatewayAuthShrinkRequest
	GetIssuer() *string
	SetJwks(v string) *UpdateGatewayAuthShrinkRequest
	GetJwks() *string
	SetLoginUrl(v string) *UpdateGatewayAuthShrinkRequest
	GetLoginUrl() *string
	SetName(v string) *UpdateGatewayAuthShrinkRequest
	GetName() *string
	SetRedirectUrl(v string) *UpdateGatewayAuthShrinkRequest
	GetRedirectUrl() *string
	SetScopesListShrink(v string) *UpdateGatewayAuthShrinkRequest
	GetScopesListShrink() *string
	SetStatus(v bool) *UpdateGatewayAuthShrinkRequest
	GetStatus() *bool
	SetSub(v string) *UpdateGatewayAuthShrinkRequest
	GetSub() *string
	SetTokenName(v string) *UpdateGatewayAuthShrinkRequest
	GetTokenName() *string
	SetTokenNamePrefix(v string) *UpdateGatewayAuthShrinkRequest
	GetTokenNamePrefix() *string
	SetTokenPass(v bool) *UpdateGatewayAuthShrinkRequest
	GetTokenPass() *bool
	SetTokenPosition(v string) *UpdateGatewayAuthShrinkRequest
	GetTokenPosition() *string
	SetType(v string) *UpdateGatewayAuthShrinkRequest
	GetType() *string
}

type UpdateGatewayAuthShrinkRequest struct {
	// The language of the returned result. Valid values:
	//
	// - zh: Chinese. This is the default value.
	//
	// - en: English.
	//
	// example:
	//
	// zh
	AcceptLanguage *string `json:"AcceptLanguage,omitempty" xml:"AcceptLanguage,omitempty"`
	// The YAML configuration for the complex mode.
	//
	// example:
	//
	// \"\"
	AuthResourceConfig *string `json:"AuthResourceConfig,omitempty" xml:"AuthResourceConfig,omitempty"`
	// The list of authorization rules for authentication. Multiple rule conditions have an "OR" relationship, and multiple matching items within a rule condition have an "AND" relationship.
	AuthResourceListShrink *string `json:"AuthResourceList,omitempty" xml:"AuthResourceList,omitempty"`
	// The authorization resource mode. Valid values:
	//
	// - 0: simple mode.
	//
	// - 1: complex mode.
	//
	// example:
	//
	// 1
	AuthResourceMode *int32 `json:"AuthResourceMode,omitempty" xml:"AuthResourceMode,omitempty"`
	// The application ID registered in the service. This parameter is used for OIDC or IDaaS.
	//
	// example:
	//
	// app_mnvxaavggw7hcdcnr6usi6***
	ClientId *string `json:"ClientId,omitempty" xml:"ClientId,omitempty"`
	// The application secret registered in the OIDC authentication service.
	//
	// example:
	//
	// CS6EYfx3k9yTRR9EtQ2MXWP97P6UAUwFg4teoWJ19Z****
	ClientSecret *string `json:"ClientSecret,omitempty" xml:"ClientSecret,omitempty"`
	// The domain name of the cookie. After authentication, the cookie is sent to the specified domain name to maintain the logon state.
	//
	// For example, if you set `Cookie-domain=a.example.com`, the cookie is sent to the `a.example.com` domain name. If you set `Cookie-domain=.example.com`, the cookie is sent to all subdomains of `example.com`.
	//
	// example:
	//
	// test.com
	CookieDomain *string `json:"CookieDomain,omitempty" xml:"CookieDomain,omitempty"`
	// The list of IDs of the deleted resource records.
	DeleteResourceIdListShrink *string `json:"DeleteResourceIdList,omitempty" xml:"DeleteResourceIdList,omitempty"`
	// The custom authentication information.
	ExternalAuthZJSONShrink *string `json:"ExternalAuthZJSON,omitempty" xml:"ExternalAuthZJSON,omitempty"`
	// The unique ID of the gateway.
	//
	// example:
	//
	// gw-9cdcf8e4f58144059e73ff4c5ef9****
	GatewayUniqueId *string `json:"GatewayUniqueId,omitempty" xml:"GatewayUniqueId,omitempty"`
	// The ID of the authentication rule.
	//
	// example:
	//
	// 719
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The authorization blacklist and whitelist mode. Valid values:
	//
	// - true: whitelist mode. Hosts and paths in the whitelist can be accessed without verification, while all other hosts and paths require verification.
	//
	// - false: blacklist mode. Hosts and paths in the blacklist require verification, while all other hosts and paths can be accessed directly.
	//
	// example:
	//
	// true
	IsWhite *bool `json:"IsWhite,omitempty" xml:"IsWhite,omitempty"`
	// The issuer. This parameter is used when the authentication type is JWT or OIDC.
	//
	// - JWT: specifies the `iss` (issuer) claim in the JWT.
	//
	// - OIDC: specifies the `iss` (issuer) claim in the OIDC token.
	//
	// example:
	//
	// test
	Issuer *string `json:"Issuer,omitempty" xml:"Issuer,omitempty"`
	// The JWT public key. JSON format is supported.
	//
	// example:
	//
	// {"keys":[{"e":"AQAB","kid":"DHFbpoIUqrY8t2zpA2qXfCmr5VO5ZEr4RzHU_-envvQ","kty":"RSA","n":"xAE7eB6qugXyCAG3yhh7pkDkT65pHymX-P7KfIupjf59vsdo91bSP9C8H07pSAGQO1MV_xFj9VswgsCg4R6otmg5PV2He95lZdHtOcU5DXIg_pbhLdKXbi66GlVeK6ABZOUW3WYtnNHD-91gVuoeJT_DwtGGcp4ignkgXfkiEm4sw-4sfb4qdt5oLbyVpmW6x9cfa7vs2WTfURiCrBoUqgBo_-4WTiULmmHSGZHOjzwa8WtrtOQGsAFjIbno85jp6MnGGGZPYZbDAa_b3y5u-YpW7ypZrvD8BgtKVjgtQgZhLAGezMt0ua3DRrWnKqTZ0BJ_EyxOGuHJrLsn00fnMQ"}]}
	Jwks *string `json:"Jwks,omitempty" xml:"Jwks,omitempty"`
	// The URL of the user logon page for the IDaaS instance. This parameter is used for IDaaS.
	//
	// example:
	//
	// https://daxxxxcn.aliyunidaas.com/
	LoginUrl *string `json:"LoginUrl,omitempty" xml:"LoginUrl,omitempty"`
	// The authentication name.
	//
	// example:
	//
	// test
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The redirect URL after successful authorization. This parameter is used for OIDC or IDaaS and must be consistent with the redirect URL configured in OIDC or IDaaS.
	//
	// example:
	//
	// https://test-.com/oauth2/callback
	RedirectUrl *string `json:"RedirectUrl,omitempty" xml:"RedirectUrl,omitempty"`
	// The OIDC authorization scopes. This parameter is used for OIDC.
	ScopesListShrink *string `json:"ScopesList,omitempty" xml:"ScopesList,omitempty"`
	// The enabling status. Valid values:
	//
	// - false: disabled.
	//
	// - true: enabled.
	//
	// example:
	//
	// true
	Status *bool `json:"Status,omitempty" xml:"Status,omitempty"`
	// The subject. This parameter is used when the authentication type is JWT. It specifies the `sub` (subject) claim in the JWT. Make sure that the value of the `sub` field in the JWT payload is consistent with the value configured here. If this parameter is not specified or is empty, the default value is the same as the value of the Issuer parameter.
	//
	// example:
	//
	// example-app
	Sub *string `json:"Sub,omitempty" xml:"Sub,omitempty"`
	// The name of the JWT token.
	//
	// The token parameter to be verified. By default, the token is prefixed with `Bearer` and placed in the `Authorization` header, for example, `Authorization: Bearer token`.
	//
	// example:
	//
	// Authorization
	TokenName *string `json:"TokenName,omitempty" xml:"TokenName,omitempty"`
	// The prefix of the JWT token.
	//
	// The token parameter to be verified. By default, the token is prefixed with `Bearer` and placed in the `Authorization` header, for example, `Authorization: Bearer token`.
	//
	// example:
	//
	// Bearer
	TokenNamePrefix *string `json:"TokenNamePrefix,omitempty" xml:"TokenNamePrefix,omitempty"`
	// Specifies whether to pass through the token.
	//
	// example:
	//
	// true
	TokenPass *bool `json:"TokenPass,omitempty" xml:"TokenPass,omitempty"`
	// The JWT token position. Valid values:
	//
	// - HEADER: transmitted through the HTTP header.
	//
	// The token parameter to be verified. By default, the token is prefixed with `Bearer` and placed in the `Authorization` header, for example, `Authorization: Bearer token`.
	//
	// example:
	//
	// HEADER
	TokenPosition *string `json:"TokenPosition,omitempty" xml:"TokenPosition,omitempty"`
	// The authentication type. Valid values:
	//
	// - JWT
	//
	// - OIDC
	//
	// - IDaaS
	//
	// - ExternalAuthZ: self-managed authentication service
	//
	// example:
	//
	// ExternalAuthZ
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s UpdateGatewayAuthShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateGatewayAuthShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateGatewayAuthShrinkRequest) GetAcceptLanguage() *string {
	return s.AcceptLanguage
}

func (s *UpdateGatewayAuthShrinkRequest) GetAuthResourceConfig() *string {
	return s.AuthResourceConfig
}

func (s *UpdateGatewayAuthShrinkRequest) GetAuthResourceListShrink() *string {
	return s.AuthResourceListShrink
}

func (s *UpdateGatewayAuthShrinkRequest) GetAuthResourceMode() *int32 {
	return s.AuthResourceMode
}

func (s *UpdateGatewayAuthShrinkRequest) GetClientId() *string {
	return s.ClientId
}

func (s *UpdateGatewayAuthShrinkRequest) GetClientSecret() *string {
	return s.ClientSecret
}

func (s *UpdateGatewayAuthShrinkRequest) GetCookieDomain() *string {
	return s.CookieDomain
}

func (s *UpdateGatewayAuthShrinkRequest) GetDeleteResourceIdListShrink() *string {
	return s.DeleteResourceIdListShrink
}

func (s *UpdateGatewayAuthShrinkRequest) GetExternalAuthZJSONShrink() *string {
	return s.ExternalAuthZJSONShrink
}

func (s *UpdateGatewayAuthShrinkRequest) GetGatewayUniqueId() *string {
	return s.GatewayUniqueId
}

func (s *UpdateGatewayAuthShrinkRequest) GetId() *int64 {
	return s.Id
}

func (s *UpdateGatewayAuthShrinkRequest) GetIsWhite() *bool {
	return s.IsWhite
}

func (s *UpdateGatewayAuthShrinkRequest) GetIssuer() *string {
	return s.Issuer
}

func (s *UpdateGatewayAuthShrinkRequest) GetJwks() *string {
	return s.Jwks
}

func (s *UpdateGatewayAuthShrinkRequest) GetLoginUrl() *string {
	return s.LoginUrl
}

func (s *UpdateGatewayAuthShrinkRequest) GetName() *string {
	return s.Name
}

func (s *UpdateGatewayAuthShrinkRequest) GetRedirectUrl() *string {
	return s.RedirectUrl
}

func (s *UpdateGatewayAuthShrinkRequest) GetScopesListShrink() *string {
	return s.ScopesListShrink
}

func (s *UpdateGatewayAuthShrinkRequest) GetStatus() *bool {
	return s.Status
}

func (s *UpdateGatewayAuthShrinkRequest) GetSub() *string {
	return s.Sub
}

func (s *UpdateGatewayAuthShrinkRequest) GetTokenName() *string {
	return s.TokenName
}

func (s *UpdateGatewayAuthShrinkRequest) GetTokenNamePrefix() *string {
	return s.TokenNamePrefix
}

func (s *UpdateGatewayAuthShrinkRequest) GetTokenPass() *bool {
	return s.TokenPass
}

func (s *UpdateGatewayAuthShrinkRequest) GetTokenPosition() *string {
	return s.TokenPosition
}

func (s *UpdateGatewayAuthShrinkRequest) GetType() *string {
	return s.Type
}

func (s *UpdateGatewayAuthShrinkRequest) SetAcceptLanguage(v string) *UpdateGatewayAuthShrinkRequest {
	s.AcceptLanguage = &v
	return s
}

func (s *UpdateGatewayAuthShrinkRequest) SetAuthResourceConfig(v string) *UpdateGatewayAuthShrinkRequest {
	s.AuthResourceConfig = &v
	return s
}

func (s *UpdateGatewayAuthShrinkRequest) SetAuthResourceListShrink(v string) *UpdateGatewayAuthShrinkRequest {
	s.AuthResourceListShrink = &v
	return s
}

func (s *UpdateGatewayAuthShrinkRequest) SetAuthResourceMode(v int32) *UpdateGatewayAuthShrinkRequest {
	s.AuthResourceMode = &v
	return s
}

func (s *UpdateGatewayAuthShrinkRequest) SetClientId(v string) *UpdateGatewayAuthShrinkRequest {
	s.ClientId = &v
	return s
}

func (s *UpdateGatewayAuthShrinkRequest) SetClientSecret(v string) *UpdateGatewayAuthShrinkRequest {
	s.ClientSecret = &v
	return s
}

func (s *UpdateGatewayAuthShrinkRequest) SetCookieDomain(v string) *UpdateGatewayAuthShrinkRequest {
	s.CookieDomain = &v
	return s
}

func (s *UpdateGatewayAuthShrinkRequest) SetDeleteResourceIdListShrink(v string) *UpdateGatewayAuthShrinkRequest {
	s.DeleteResourceIdListShrink = &v
	return s
}

func (s *UpdateGatewayAuthShrinkRequest) SetExternalAuthZJSONShrink(v string) *UpdateGatewayAuthShrinkRequest {
	s.ExternalAuthZJSONShrink = &v
	return s
}

func (s *UpdateGatewayAuthShrinkRequest) SetGatewayUniqueId(v string) *UpdateGatewayAuthShrinkRequest {
	s.GatewayUniqueId = &v
	return s
}

func (s *UpdateGatewayAuthShrinkRequest) SetId(v int64) *UpdateGatewayAuthShrinkRequest {
	s.Id = &v
	return s
}

func (s *UpdateGatewayAuthShrinkRequest) SetIsWhite(v bool) *UpdateGatewayAuthShrinkRequest {
	s.IsWhite = &v
	return s
}

func (s *UpdateGatewayAuthShrinkRequest) SetIssuer(v string) *UpdateGatewayAuthShrinkRequest {
	s.Issuer = &v
	return s
}

func (s *UpdateGatewayAuthShrinkRequest) SetJwks(v string) *UpdateGatewayAuthShrinkRequest {
	s.Jwks = &v
	return s
}

func (s *UpdateGatewayAuthShrinkRequest) SetLoginUrl(v string) *UpdateGatewayAuthShrinkRequest {
	s.LoginUrl = &v
	return s
}

func (s *UpdateGatewayAuthShrinkRequest) SetName(v string) *UpdateGatewayAuthShrinkRequest {
	s.Name = &v
	return s
}

func (s *UpdateGatewayAuthShrinkRequest) SetRedirectUrl(v string) *UpdateGatewayAuthShrinkRequest {
	s.RedirectUrl = &v
	return s
}

func (s *UpdateGatewayAuthShrinkRequest) SetScopesListShrink(v string) *UpdateGatewayAuthShrinkRequest {
	s.ScopesListShrink = &v
	return s
}

func (s *UpdateGatewayAuthShrinkRequest) SetStatus(v bool) *UpdateGatewayAuthShrinkRequest {
	s.Status = &v
	return s
}

func (s *UpdateGatewayAuthShrinkRequest) SetSub(v string) *UpdateGatewayAuthShrinkRequest {
	s.Sub = &v
	return s
}

func (s *UpdateGatewayAuthShrinkRequest) SetTokenName(v string) *UpdateGatewayAuthShrinkRequest {
	s.TokenName = &v
	return s
}

func (s *UpdateGatewayAuthShrinkRequest) SetTokenNamePrefix(v string) *UpdateGatewayAuthShrinkRequest {
	s.TokenNamePrefix = &v
	return s
}

func (s *UpdateGatewayAuthShrinkRequest) SetTokenPass(v bool) *UpdateGatewayAuthShrinkRequest {
	s.TokenPass = &v
	return s
}

func (s *UpdateGatewayAuthShrinkRequest) SetTokenPosition(v string) *UpdateGatewayAuthShrinkRequest {
	s.TokenPosition = &v
	return s
}

func (s *UpdateGatewayAuthShrinkRequest) SetType(v string) *UpdateGatewayAuthShrinkRequest {
	s.Type = &v
	return s
}

func (s *UpdateGatewayAuthShrinkRequest) Validate() error {
	return dara.Validate(s)
}
