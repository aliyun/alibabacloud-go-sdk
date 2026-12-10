// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateApplicationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessTokenValidity(v int32) *CreateApplicationRequest
	GetAccessTokenValidity() *int32
	SetAppName(v string) *CreateApplicationRequest
	GetAppName() *string
	SetAppType(v string) *CreateApplicationRequest
	GetAppType() *string
	SetAssignmentType(v string) *CreateApplicationRequest
	GetAssignmentType() *string
	SetDisplayName(v string) *CreateApplicationRequest
	GetDisplayName() *string
	SetIsMultiTenant(v bool) *CreateApplicationRequest
	GetIsMultiTenant() *bool
	SetNeedPrincipalConsent(v bool) *CreateApplicationRequest
	GetNeedPrincipalConsent() *bool
	SetPredefinedScopes(v string) *CreateApplicationRequest
	GetPredefinedScopes() *string
	SetProtocolVersion(v string) *CreateApplicationRequest
	GetProtocolVersion() *string
	SetRedirectUris(v string) *CreateApplicationRequest
	GetRedirectUris() *string
	SetRefreshTokenValidity(v int32) *CreateApplicationRequest
	GetRefreshTokenValidity() *int32
	SetRequiredScopes(v string) *CreateApplicationRequest
	GetRequiredScopes() *string
	SetSecretRequired(v bool) *CreateApplicationRequest
	GetSecretRequired() *bool
}

type CreateApplicationRequest struct {
	// The validity period of the access token.
	//
	// Valid values: 900 to 10800. Unit: seconds.
	//
	// Default value: 3600.
	//
	// example:
	//
	// 3600
	AccessTokenValidity *int32 `json:"AccessTokenValidity,omitempty" xml:"AccessTokenValidity,omitempty"`
	// The application name.
	//
	// The maximum length is 64 characters. Only letters, digits, periods (.), underscores (_), and hyphens (-) are allowed.
	//
	// example:
	//
	// myapp
	AppName *string `json:"AppName,omitempty" xml:"AppName,omitempty"`
	// The application type. Valid values:
	//
	// - WebApp: web applications that interact with users through browsers.
	//
	// - NativeApp: native applications that run in operating systems, primarily on desktop or shift operating systems.
	//
	// - ServerApp: applications that directly access Alibaba Cloud services without requiring user logons. Currently, only user synchronization applications based on the System for Cross-domain Identity Management protocol are supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// WebApp
	AppType *string `json:"AppType,omitempty" xml:"AppType,omitempty"`
	// The application assignment type. Valid values:
	//
	// + AllowAll: assigns the application to all RAM users and roles in the account, allowing them to use the application.
	//
	// + OnDemand: assigns the application only to specified RAM users and roles in the account, allowing only them to use the application.
	//
	// example:
	//
	// AllowAll
	AssignmentType *string `json:"AssignmentType,omitempty" xml:"AssignmentType,omitempty"`
	// The display name of the application.
	//
	// Maximum length: 24 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// myapp
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// Specifies whether the application can be installed by other accounts. Valid values:
	//
	// - true: For NativeApp and ServerApp applications, if this value is empty, the default value is true.
	//
	// - false: For WebApp applications, if this value is empty, the default value is false.
	//
	// example:
	//
	// false
	IsMultiTenant *bool `json:"IsMultiTenant,omitempty" xml:"IsMultiTenant,omitempty"`
	// Specifies whether user authorization is required. Valid values:
	//
	// + true: In addition to the authorization required during application installation, users must also authorize the application **each time*	- they use it for OAuth logon.
	//
	// + false: Authorization is required only during application installation. Users do not need additional authorization when they use the application for OAuth logon later.
	//
	// example:
	//
	// true
	NeedPrincipalConsent *bool `json:"NeedPrincipalConsent,omitempty" xml:"NeedPrincipalConsent,omitempty"`
	// The scopes of the application.
	//
	// For the valid values and descriptions of application scopes, see [OAuth scopes](https://help.aliyun.com/document_detail/93693.html). You can also call the [ListPredefinedScopes](https://help.aliyun.com/document_detail/187206.html) operation to obtain the scopes supported by different application types.
	//
	// Separate multiple scopes with semicolons (;).
	//
	// example:
	//
	// aliuid;profile
	PredefinedScopes *string `json:"PredefinedScopes,omitempty" xml:"PredefinedScopes,omitempty"`
	// The OAuth protocol version of the application. Valid values:
	//
	// + 2.0: OAuth 2.0 protocol.
	//
	// + 2.1: OAuth 2.1 protocol.
	//
	// Default value: 2.0.
	//
	// example:
	//
	// 2.0
	ProtocolVersion *string `json:"ProtocolVersion,omitempty" xml:"ProtocolVersion,omitempty"`
	// The redirect URIs.
	//
	// Separate multiple URIs with semicolons (;).
	//
	// example:
	//
	// https://www.example.com
	RedirectUris *string `json:"RedirectUris,omitempty" xml:"RedirectUris,omitempty"`
	// The validity period of the refresh token.
	//
	// Valid values: 7200 to 31536000. Unit: seconds.
	//
	// Default value:
	//
	// - For NativeApp and ServerApp applications, if this value is empty, the default value is 2592000 seconds (30 days).
	//
	// - For WebApp applications, if this value is empty, the default value is 7776000 seconds (90 days).
	//
	// example:
	//
	// 2592000
	RefreshTokenValidity *int32 `json:"RefreshTokenValidity,omitempty" xml:"RefreshTokenValidity,omitempty"`
	// The required scopes of the application.
	//
	// You can set one or more scopes in RequiredScopes as required. After a scope is set as required, it is selected by default and cannot be deselected when a user authorizes the application.
	//
	// Separate multiple scopes with semicolons (;).
	//
	// > If a scope that you specify in RequiredScopes is not included in PredefinedScopes, the required scope does not take effect.
	//
	// example:
	//
	// aliuid
	RequiredScopes *string `json:"RequiredScopes,omitempty" xml:"RequiredScopes,omitempty"`
	// Specifies whether an application secret is required. Valid values:
	//
	// - true
	//
	// - false
	//
	// > - + For WebApp and ServerApp applications, this value is forcibly set to true and cannot be modified.
	//
	// > - + For NativeApp applications, you can set this value to true or false. If you do not specify this value, the default value is false. Because such applications often run in untrusted environments and cannot effectively protect application secrets, do not set this value to true unless necessary. For more information, see [Log on to Alibaba Cloud from a native application](https://help.aliyun.com/document_detail/93697.html).
	//
	// example:
	//
	// true
	SecretRequired *bool `json:"SecretRequired,omitempty" xml:"SecretRequired,omitempty"`
}

func (s CreateApplicationRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateApplicationRequest) GoString() string {
	return s.String()
}

func (s *CreateApplicationRequest) GetAccessTokenValidity() *int32 {
	return s.AccessTokenValidity
}

func (s *CreateApplicationRequest) GetAppName() *string {
	return s.AppName
}

func (s *CreateApplicationRequest) GetAppType() *string {
	return s.AppType
}

func (s *CreateApplicationRequest) GetAssignmentType() *string {
	return s.AssignmentType
}

func (s *CreateApplicationRequest) GetDisplayName() *string {
	return s.DisplayName
}

func (s *CreateApplicationRequest) GetIsMultiTenant() *bool {
	return s.IsMultiTenant
}

func (s *CreateApplicationRequest) GetNeedPrincipalConsent() *bool {
	return s.NeedPrincipalConsent
}

func (s *CreateApplicationRequest) GetPredefinedScopes() *string {
	return s.PredefinedScopes
}

func (s *CreateApplicationRequest) GetProtocolVersion() *string {
	return s.ProtocolVersion
}

func (s *CreateApplicationRequest) GetRedirectUris() *string {
	return s.RedirectUris
}

func (s *CreateApplicationRequest) GetRefreshTokenValidity() *int32 {
	return s.RefreshTokenValidity
}

func (s *CreateApplicationRequest) GetRequiredScopes() *string {
	return s.RequiredScopes
}

func (s *CreateApplicationRequest) GetSecretRequired() *bool {
	return s.SecretRequired
}

func (s *CreateApplicationRequest) SetAccessTokenValidity(v int32) *CreateApplicationRequest {
	s.AccessTokenValidity = &v
	return s
}

func (s *CreateApplicationRequest) SetAppName(v string) *CreateApplicationRequest {
	s.AppName = &v
	return s
}

func (s *CreateApplicationRequest) SetAppType(v string) *CreateApplicationRequest {
	s.AppType = &v
	return s
}

func (s *CreateApplicationRequest) SetAssignmentType(v string) *CreateApplicationRequest {
	s.AssignmentType = &v
	return s
}

func (s *CreateApplicationRequest) SetDisplayName(v string) *CreateApplicationRequest {
	s.DisplayName = &v
	return s
}

func (s *CreateApplicationRequest) SetIsMultiTenant(v bool) *CreateApplicationRequest {
	s.IsMultiTenant = &v
	return s
}

func (s *CreateApplicationRequest) SetNeedPrincipalConsent(v bool) *CreateApplicationRequest {
	s.NeedPrincipalConsent = &v
	return s
}

func (s *CreateApplicationRequest) SetPredefinedScopes(v string) *CreateApplicationRequest {
	s.PredefinedScopes = &v
	return s
}

func (s *CreateApplicationRequest) SetProtocolVersion(v string) *CreateApplicationRequest {
	s.ProtocolVersion = &v
	return s
}

func (s *CreateApplicationRequest) SetRedirectUris(v string) *CreateApplicationRequest {
	s.RedirectUris = &v
	return s
}

func (s *CreateApplicationRequest) SetRefreshTokenValidity(v int32) *CreateApplicationRequest {
	s.RefreshTokenValidity = &v
	return s
}

func (s *CreateApplicationRequest) SetRequiredScopes(v string) *CreateApplicationRequest {
	s.RequiredScopes = &v
	return s
}

func (s *CreateApplicationRequest) SetSecretRequired(v bool) *CreateApplicationRequest {
	s.SecretRequired = &v
	return s
}

func (s *CreateApplicationRequest) Validate() error {
	return dara.Validate(s)
}
