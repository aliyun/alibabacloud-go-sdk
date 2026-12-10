// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateApplicationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppId(v string) *UpdateApplicationRequest
	GetAppId() *string
	SetNewAccessTokenValidity(v int32) *UpdateApplicationRequest
	GetNewAccessTokenValidity() *int32
	SetNewAssignmentType(v string) *UpdateApplicationRequest
	GetNewAssignmentType() *string
	SetNewDisplayName(v string) *UpdateApplicationRequest
	GetNewDisplayName() *string
	SetNewIsMultiTenant(v bool) *UpdateApplicationRequest
	GetNewIsMultiTenant() *bool
	SetNewNeedPrincipalConsent(v bool) *UpdateApplicationRequest
	GetNewNeedPrincipalConsent() *bool
	SetNewPredefinedScopes(v string) *UpdateApplicationRequest
	GetNewPredefinedScopes() *string
	SetNewRedirectUris(v string) *UpdateApplicationRequest
	GetNewRedirectUris() *string
	SetNewRefreshTokenValidity(v int32) *UpdateApplicationRequest
	GetNewRefreshTokenValidity() *int32
	SetNewRequiredScopes(v string) *UpdateApplicationRequest
	GetNewRequiredScopes() *string
	SetNewSecretRequired(v bool) *UpdateApplicationRequest
	GetNewSecretRequired() *bool
}

type UpdateApplicationRequest struct {
	// The application ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 472457090344041****
	AppId *string `json:"AppId,omitempty" xml:"AppId,omitempty"`
	// The validity period of the access token.
	//
	// Valid values: 900 to 10800. Unit: seconds.
	//
	// example:
	//
	// 3600
	NewAccessTokenValidity *int32 `json:"NewAccessTokenValidity,omitempty" xml:"NewAccessTokenValidity,omitempty"`
	// The application assignment type. Valid values:
	//
	// + AllowAll: Full assignment. All RAM users and roles under the account are allowed to use the application.
	//
	// + OnDemand: On-demand assignment. Only specified RAM users and roles under the account are allowed to use the application.
	//
	// example:
	//
	// AlloAll
	NewAssignmentType *string `json:"NewAssignmentType,omitempty" xml:"NewAssignmentType,omitempty"`
	// The display name.
	//
	// example:
	//
	// NewApp
	NewDisplayName *string `json:"NewDisplayName,omitempty" xml:"NewDisplayName,omitempty"`
	// Specifies whether the application can be installed by other accounts. Valid values:
	//
	// - true: Allowed.
	//
	// - false: Not allowed.
	//
	// example:
	//
	// true
	NewIsMultiTenant *bool `json:"NewIsMultiTenant,omitempty" xml:"NewIsMultiTenant,omitempty"`
	// Specifies whether user authorization is required. Valid values:
	//
	// + true: In addition to the authorization required during application installation, the user must also authorize the application **each time*	- they use it for OAuth logon.
	//
	// + false: Authorization is required only during application installation. No additional authorization is required when the user uses the application for OAuth logon later.
	//
	// example:
	//
	// true
	NewNeedPrincipalConsent *bool `json:"NewNeedPrincipalConsent,omitempty" xml:"NewNeedPrincipalConsent,omitempty"`
	// The application permission scopes.
	//
	// For the valid values and descriptions of application permission scopes, see [OAuth scopes](https://help.aliyun.com/document_detail/93693.html). You can also call the [ListPredefinedScopes](https://help.aliyun.com/document_detail/187206.html) operation to obtain the application permission scopes supported by different application types.
	//
	// Separate multiple scopes with semicolons (;).
	//
	// The new scopes overwrite the original scopes. For example, if the original scope is /acs/ccc and the new scope is /acs/alidns, the effective scope is /acs/alidns. To add /acs/alidns to the original scopes, set the new scopes to /acs/ccc;/acs/alidns.
	//
	// example:
	//
	// openid
	NewPredefinedScopes *string `json:"NewPredefinedScopes,omitempty" xml:"NewPredefinedScopes,omitempty"`
	// The callback URLs. Separate multiple URLs with semicolons (;).
	//
	// example:
	//
	// https://www.example.com
	NewRedirectUris *string `json:"NewRedirectUris,omitempty" xml:"NewRedirectUris,omitempty"`
	// The validity period of the refresh token.
	//
	// Valid values: 7200 to 31536000. Unit: seconds.
	//
	// example:
	//
	// 7776000
	NewRefreshTokenValidity *int32 `json:"NewRefreshTokenValidity,omitempty" xml:"NewRefreshTokenValidity,omitempty"`
	// The required application permission scopes.
	//
	// You can set one or more scopes in RequiredScopes as required. After a scope is set as required, it is selected by default and cannot be deselected when a user authorizes the application.
	//
	// If you also specify NewPredefinedScopes, the scope list of the application is reset by using NewPredefinedScopes first, and then this parameter is used to specify whether the scopes are required.
	//
	// Separate multiple scopes with semicolons (;).
	//
	// The new required scopes overwrite the original required scopes.
	//
	// > If a scope specified in RequiredScopes is not included in PredefinedScopes, the required setting for this scope does not take effect.
	//
	// example:
	//
	// profile;aliuid
	NewRequiredScopes *string `json:"NewRequiredScopes,omitempty" xml:"NewRequiredScopes,omitempty"`
	// Specifies whether an application secret is required. Valid values:
	//
	// - true
	//
	// - false
	//
	// > - + For WebApp and ServerApp applications, this value is forcibly set to true and cannot be modified.
	//
	// > - + For NativeApp applications, you can set this value to true or false. If you do not specify this parameter, the default value is false. Because such applications usually run in untrusted environments and cannot effectively protect application secrets, do not set this value to true unless necessary. For more information, see [Log on to Alibaba Cloud from a native application](https://help.aliyun.com/document_detail/93697.html).
	//
	// example:
	//
	// true
	NewSecretRequired *bool `json:"NewSecretRequired,omitempty" xml:"NewSecretRequired,omitempty"`
}

func (s UpdateApplicationRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateApplicationRequest) GoString() string {
	return s.String()
}

func (s *UpdateApplicationRequest) GetAppId() *string {
	return s.AppId
}

func (s *UpdateApplicationRequest) GetNewAccessTokenValidity() *int32 {
	return s.NewAccessTokenValidity
}

func (s *UpdateApplicationRequest) GetNewAssignmentType() *string {
	return s.NewAssignmentType
}

func (s *UpdateApplicationRequest) GetNewDisplayName() *string {
	return s.NewDisplayName
}

func (s *UpdateApplicationRequest) GetNewIsMultiTenant() *bool {
	return s.NewIsMultiTenant
}

func (s *UpdateApplicationRequest) GetNewNeedPrincipalConsent() *bool {
	return s.NewNeedPrincipalConsent
}

func (s *UpdateApplicationRequest) GetNewPredefinedScopes() *string {
	return s.NewPredefinedScopes
}

func (s *UpdateApplicationRequest) GetNewRedirectUris() *string {
	return s.NewRedirectUris
}

func (s *UpdateApplicationRequest) GetNewRefreshTokenValidity() *int32 {
	return s.NewRefreshTokenValidity
}

func (s *UpdateApplicationRequest) GetNewRequiredScopes() *string {
	return s.NewRequiredScopes
}

func (s *UpdateApplicationRequest) GetNewSecretRequired() *bool {
	return s.NewSecretRequired
}

func (s *UpdateApplicationRequest) SetAppId(v string) *UpdateApplicationRequest {
	s.AppId = &v
	return s
}

func (s *UpdateApplicationRequest) SetNewAccessTokenValidity(v int32) *UpdateApplicationRequest {
	s.NewAccessTokenValidity = &v
	return s
}

func (s *UpdateApplicationRequest) SetNewAssignmentType(v string) *UpdateApplicationRequest {
	s.NewAssignmentType = &v
	return s
}

func (s *UpdateApplicationRequest) SetNewDisplayName(v string) *UpdateApplicationRequest {
	s.NewDisplayName = &v
	return s
}

func (s *UpdateApplicationRequest) SetNewIsMultiTenant(v bool) *UpdateApplicationRequest {
	s.NewIsMultiTenant = &v
	return s
}

func (s *UpdateApplicationRequest) SetNewNeedPrincipalConsent(v bool) *UpdateApplicationRequest {
	s.NewNeedPrincipalConsent = &v
	return s
}

func (s *UpdateApplicationRequest) SetNewPredefinedScopes(v string) *UpdateApplicationRequest {
	s.NewPredefinedScopes = &v
	return s
}

func (s *UpdateApplicationRequest) SetNewRedirectUris(v string) *UpdateApplicationRequest {
	s.NewRedirectUris = &v
	return s
}

func (s *UpdateApplicationRequest) SetNewRefreshTokenValidity(v int32) *UpdateApplicationRequest {
	s.NewRefreshTokenValidity = &v
	return s
}

func (s *UpdateApplicationRequest) SetNewRequiredScopes(v string) *UpdateApplicationRequest {
	s.NewRequiredScopes = &v
	return s
}

func (s *UpdateApplicationRequest) SetNewSecretRequired(v bool) *UpdateApplicationRequest {
	s.NewSecretRequired = &v
	return s
}

func (s *UpdateApplicationRequest) Validate() error {
	return dara.Validate(s)
}
