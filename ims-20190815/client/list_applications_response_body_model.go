// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListApplicationsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetApplications(v *ListApplicationsResponseBodyApplications) *ListApplicationsResponseBody
	GetApplications() *ListApplicationsResponseBodyApplications
	SetRequestId(v string) *ListApplicationsResponseBody
	GetRequestId() *string
}

type ListApplicationsResponseBody struct {
	Applications *ListApplicationsResponseBodyApplications `json:"Applications,omitempty" xml:"Applications,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// CE458B58-8C40-46F7-A9D4-CB85136B0C06
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListApplicationsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListApplicationsResponseBody) GoString() string {
	return s.String()
}

func (s *ListApplicationsResponseBody) GetApplications() *ListApplicationsResponseBodyApplications {
	return s.Applications
}

func (s *ListApplicationsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListApplicationsResponseBody) SetApplications(v *ListApplicationsResponseBodyApplications) *ListApplicationsResponseBody {
	s.Applications = v
	return s
}

func (s *ListApplicationsResponseBody) SetRequestId(v string) *ListApplicationsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListApplicationsResponseBody) Validate() error {
	if s.Applications != nil {
		if err := s.Applications.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListApplicationsResponseBodyApplications struct {
	Application []*ListApplicationsResponseBodyApplicationsApplication `json:"Application,omitempty" xml:"Application,omitempty" type:"Repeated"`
}

func (s ListApplicationsResponseBodyApplications) String() string {
	return dara.Prettify(s)
}

func (s ListApplicationsResponseBodyApplications) GoString() string {
	return s.String()
}

func (s *ListApplicationsResponseBodyApplications) GetApplication() []*ListApplicationsResponseBodyApplicationsApplication {
	return s.Application
}

func (s *ListApplicationsResponseBodyApplications) SetApplication(v []*ListApplicationsResponseBodyApplicationsApplication) *ListApplicationsResponseBodyApplications {
	s.Application = v
	return s
}

func (s *ListApplicationsResponseBodyApplications) Validate() error {
	if s.Application != nil {
		for _, item := range s.Application {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListApplicationsResponseBodyApplicationsApplication struct {
	AccessTokenValidity  *int32                                                             `json:"AccessTokenValidity,omitempty" xml:"AccessTokenValidity,omitempty"`
	AccountId            *string                                                            `json:"AccountId,omitempty" xml:"AccountId,omitempty"`
	AppId                *string                                                            `json:"AppId,omitempty" xml:"AppId,omitempty"`
	AppName              *string                                                            `json:"AppName,omitempty" xml:"AppName,omitempty"`
	AppType              *string                                                            `json:"AppType,omitempty" xml:"AppType,omitempty"`
	AssignmentType       *string                                                            `json:"AssignmentType,omitempty" xml:"AssignmentType,omitempty"`
	CreateDate           *string                                                            `json:"CreateDate,omitempty" xml:"CreateDate,omitempty"`
	DelegatedScope       *ListApplicationsResponseBodyApplicationsApplicationDelegatedScope `json:"DelegatedScope,omitempty" xml:"DelegatedScope,omitempty" type:"Struct"`
	DisplayName          *string                                                            `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	IsMultiTenant        *bool                                                              `json:"IsMultiTenant,omitempty" xml:"IsMultiTenant,omitempty"`
	NeedPrincipalConsent *bool                                                              `json:"NeedPrincipalConsent,omitempty" xml:"NeedPrincipalConsent,omitempty"`
	ProtocolVersion      *string                                                            `json:"ProtocolVersion,omitempty" xml:"ProtocolVersion,omitempty"`
	RedirectUris         *ListApplicationsResponseBodyApplicationsApplicationRedirectUris   `json:"RedirectUris,omitempty" xml:"RedirectUris,omitempty" type:"Struct"`
	RefreshTokenValidity *int32                                                             `json:"RefreshTokenValidity,omitempty" xml:"RefreshTokenValidity,omitempty"`
	SecretRequired       *bool                                                              `json:"SecretRequired,omitempty" xml:"SecretRequired,omitempty"`
	UpdateDate           *string                                                            `json:"UpdateDate,omitempty" xml:"UpdateDate,omitempty"`
}

func (s ListApplicationsResponseBodyApplicationsApplication) String() string {
	return dara.Prettify(s)
}

func (s ListApplicationsResponseBodyApplicationsApplication) GoString() string {
	return s.String()
}

func (s *ListApplicationsResponseBodyApplicationsApplication) GetAccessTokenValidity() *int32 {
	return s.AccessTokenValidity
}

func (s *ListApplicationsResponseBodyApplicationsApplication) GetAccountId() *string {
	return s.AccountId
}

func (s *ListApplicationsResponseBodyApplicationsApplication) GetAppId() *string {
	return s.AppId
}

func (s *ListApplicationsResponseBodyApplicationsApplication) GetAppName() *string {
	return s.AppName
}

func (s *ListApplicationsResponseBodyApplicationsApplication) GetAppType() *string {
	return s.AppType
}

func (s *ListApplicationsResponseBodyApplicationsApplication) GetAssignmentType() *string {
	return s.AssignmentType
}

func (s *ListApplicationsResponseBodyApplicationsApplication) GetCreateDate() *string {
	return s.CreateDate
}

func (s *ListApplicationsResponseBodyApplicationsApplication) GetDelegatedScope() *ListApplicationsResponseBodyApplicationsApplicationDelegatedScope {
	return s.DelegatedScope
}

func (s *ListApplicationsResponseBodyApplicationsApplication) GetDisplayName() *string {
	return s.DisplayName
}

func (s *ListApplicationsResponseBodyApplicationsApplication) GetIsMultiTenant() *bool {
	return s.IsMultiTenant
}

func (s *ListApplicationsResponseBodyApplicationsApplication) GetNeedPrincipalConsent() *bool {
	return s.NeedPrincipalConsent
}

func (s *ListApplicationsResponseBodyApplicationsApplication) GetProtocolVersion() *string {
	return s.ProtocolVersion
}

func (s *ListApplicationsResponseBodyApplicationsApplication) GetRedirectUris() *ListApplicationsResponseBodyApplicationsApplicationRedirectUris {
	return s.RedirectUris
}

func (s *ListApplicationsResponseBodyApplicationsApplication) GetRefreshTokenValidity() *int32 {
	return s.RefreshTokenValidity
}

func (s *ListApplicationsResponseBodyApplicationsApplication) GetSecretRequired() *bool {
	return s.SecretRequired
}

func (s *ListApplicationsResponseBodyApplicationsApplication) GetUpdateDate() *string {
	return s.UpdateDate
}

func (s *ListApplicationsResponseBodyApplicationsApplication) SetAccessTokenValidity(v int32) *ListApplicationsResponseBodyApplicationsApplication {
	s.AccessTokenValidity = &v
	return s
}

func (s *ListApplicationsResponseBodyApplicationsApplication) SetAccountId(v string) *ListApplicationsResponseBodyApplicationsApplication {
	s.AccountId = &v
	return s
}

func (s *ListApplicationsResponseBodyApplicationsApplication) SetAppId(v string) *ListApplicationsResponseBodyApplicationsApplication {
	s.AppId = &v
	return s
}

func (s *ListApplicationsResponseBodyApplicationsApplication) SetAppName(v string) *ListApplicationsResponseBodyApplicationsApplication {
	s.AppName = &v
	return s
}

func (s *ListApplicationsResponseBodyApplicationsApplication) SetAppType(v string) *ListApplicationsResponseBodyApplicationsApplication {
	s.AppType = &v
	return s
}

func (s *ListApplicationsResponseBodyApplicationsApplication) SetAssignmentType(v string) *ListApplicationsResponseBodyApplicationsApplication {
	s.AssignmentType = &v
	return s
}

func (s *ListApplicationsResponseBodyApplicationsApplication) SetCreateDate(v string) *ListApplicationsResponseBodyApplicationsApplication {
	s.CreateDate = &v
	return s
}

func (s *ListApplicationsResponseBodyApplicationsApplication) SetDelegatedScope(v *ListApplicationsResponseBodyApplicationsApplicationDelegatedScope) *ListApplicationsResponseBodyApplicationsApplication {
	s.DelegatedScope = v
	return s
}

func (s *ListApplicationsResponseBodyApplicationsApplication) SetDisplayName(v string) *ListApplicationsResponseBodyApplicationsApplication {
	s.DisplayName = &v
	return s
}

func (s *ListApplicationsResponseBodyApplicationsApplication) SetIsMultiTenant(v bool) *ListApplicationsResponseBodyApplicationsApplication {
	s.IsMultiTenant = &v
	return s
}

func (s *ListApplicationsResponseBodyApplicationsApplication) SetNeedPrincipalConsent(v bool) *ListApplicationsResponseBodyApplicationsApplication {
	s.NeedPrincipalConsent = &v
	return s
}

func (s *ListApplicationsResponseBodyApplicationsApplication) SetProtocolVersion(v string) *ListApplicationsResponseBodyApplicationsApplication {
	s.ProtocolVersion = &v
	return s
}

func (s *ListApplicationsResponseBodyApplicationsApplication) SetRedirectUris(v *ListApplicationsResponseBodyApplicationsApplicationRedirectUris) *ListApplicationsResponseBodyApplicationsApplication {
	s.RedirectUris = v
	return s
}

func (s *ListApplicationsResponseBodyApplicationsApplication) SetRefreshTokenValidity(v int32) *ListApplicationsResponseBodyApplicationsApplication {
	s.RefreshTokenValidity = &v
	return s
}

func (s *ListApplicationsResponseBodyApplicationsApplication) SetSecretRequired(v bool) *ListApplicationsResponseBodyApplicationsApplication {
	s.SecretRequired = &v
	return s
}

func (s *ListApplicationsResponseBodyApplicationsApplication) SetUpdateDate(v string) *ListApplicationsResponseBodyApplicationsApplication {
	s.UpdateDate = &v
	return s
}

func (s *ListApplicationsResponseBodyApplicationsApplication) Validate() error {
	if s.DelegatedScope != nil {
		if err := s.DelegatedScope.Validate(); err != nil {
			return err
		}
	}
	if s.RedirectUris != nil {
		if err := s.RedirectUris.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListApplicationsResponseBodyApplicationsApplicationDelegatedScope struct {
	PredefinedScopes *ListApplicationsResponseBodyApplicationsApplicationDelegatedScopePredefinedScopes `json:"PredefinedScopes,omitempty" xml:"PredefinedScopes,omitempty" type:"Struct"`
}

func (s ListApplicationsResponseBodyApplicationsApplicationDelegatedScope) String() string {
	return dara.Prettify(s)
}

func (s ListApplicationsResponseBodyApplicationsApplicationDelegatedScope) GoString() string {
	return s.String()
}

func (s *ListApplicationsResponseBodyApplicationsApplicationDelegatedScope) GetPredefinedScopes() *ListApplicationsResponseBodyApplicationsApplicationDelegatedScopePredefinedScopes {
	return s.PredefinedScopes
}

func (s *ListApplicationsResponseBodyApplicationsApplicationDelegatedScope) SetPredefinedScopes(v *ListApplicationsResponseBodyApplicationsApplicationDelegatedScopePredefinedScopes) *ListApplicationsResponseBodyApplicationsApplicationDelegatedScope {
	s.PredefinedScopes = v
	return s
}

func (s *ListApplicationsResponseBodyApplicationsApplicationDelegatedScope) Validate() error {
	if s.PredefinedScopes != nil {
		if err := s.PredefinedScopes.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListApplicationsResponseBodyApplicationsApplicationDelegatedScopePredefinedScopes struct {
	PredefinedScope []*ListApplicationsResponseBodyApplicationsApplicationDelegatedScopePredefinedScopesPredefinedScope `json:"PredefinedScope,omitempty" xml:"PredefinedScope,omitempty" type:"Repeated"`
}

func (s ListApplicationsResponseBodyApplicationsApplicationDelegatedScopePredefinedScopes) String() string {
	return dara.Prettify(s)
}

func (s ListApplicationsResponseBodyApplicationsApplicationDelegatedScopePredefinedScopes) GoString() string {
	return s.String()
}

func (s *ListApplicationsResponseBodyApplicationsApplicationDelegatedScopePredefinedScopes) GetPredefinedScope() []*ListApplicationsResponseBodyApplicationsApplicationDelegatedScopePredefinedScopesPredefinedScope {
	return s.PredefinedScope
}

func (s *ListApplicationsResponseBodyApplicationsApplicationDelegatedScopePredefinedScopes) SetPredefinedScope(v []*ListApplicationsResponseBodyApplicationsApplicationDelegatedScopePredefinedScopesPredefinedScope) *ListApplicationsResponseBodyApplicationsApplicationDelegatedScopePredefinedScopes {
	s.PredefinedScope = v
	return s
}

func (s *ListApplicationsResponseBodyApplicationsApplicationDelegatedScopePredefinedScopes) Validate() error {
	if s.PredefinedScope != nil {
		for _, item := range s.PredefinedScope {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListApplicationsResponseBodyApplicationsApplicationDelegatedScopePredefinedScopesPredefinedScope struct {
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	Name        *string `json:"Name,omitempty" xml:"Name,omitempty"`
	Required    *bool   `json:"Required,omitempty" xml:"Required,omitempty"`
}

func (s ListApplicationsResponseBodyApplicationsApplicationDelegatedScopePredefinedScopesPredefinedScope) String() string {
	return dara.Prettify(s)
}

func (s ListApplicationsResponseBodyApplicationsApplicationDelegatedScopePredefinedScopesPredefinedScope) GoString() string {
	return s.String()
}

func (s *ListApplicationsResponseBodyApplicationsApplicationDelegatedScopePredefinedScopesPredefinedScope) GetDescription() *string {
	return s.Description
}

func (s *ListApplicationsResponseBodyApplicationsApplicationDelegatedScopePredefinedScopesPredefinedScope) GetName() *string {
	return s.Name
}

func (s *ListApplicationsResponseBodyApplicationsApplicationDelegatedScopePredefinedScopesPredefinedScope) GetRequired() *bool {
	return s.Required
}

func (s *ListApplicationsResponseBodyApplicationsApplicationDelegatedScopePredefinedScopesPredefinedScope) SetDescription(v string) *ListApplicationsResponseBodyApplicationsApplicationDelegatedScopePredefinedScopesPredefinedScope {
	s.Description = &v
	return s
}

func (s *ListApplicationsResponseBodyApplicationsApplicationDelegatedScopePredefinedScopesPredefinedScope) SetName(v string) *ListApplicationsResponseBodyApplicationsApplicationDelegatedScopePredefinedScopesPredefinedScope {
	s.Name = &v
	return s
}

func (s *ListApplicationsResponseBodyApplicationsApplicationDelegatedScopePredefinedScopesPredefinedScope) SetRequired(v bool) *ListApplicationsResponseBodyApplicationsApplicationDelegatedScopePredefinedScopesPredefinedScope {
	s.Required = &v
	return s
}

func (s *ListApplicationsResponseBodyApplicationsApplicationDelegatedScopePredefinedScopesPredefinedScope) Validate() error {
	return dara.Validate(s)
}

type ListApplicationsResponseBodyApplicationsApplicationRedirectUris struct {
	RedirectUri []*string `json:"RedirectUri,omitempty" xml:"RedirectUri,omitempty" type:"Repeated"`
}

func (s ListApplicationsResponseBodyApplicationsApplicationRedirectUris) String() string {
	return dara.Prettify(s)
}

func (s ListApplicationsResponseBodyApplicationsApplicationRedirectUris) GoString() string {
	return s.String()
}

func (s *ListApplicationsResponseBodyApplicationsApplicationRedirectUris) GetRedirectUri() []*string {
	return s.RedirectUri
}

func (s *ListApplicationsResponseBodyApplicationsApplicationRedirectUris) SetRedirectUri(v []*string) *ListApplicationsResponseBodyApplicationsApplicationRedirectUris {
	s.RedirectUri = v
	return s
}

func (s *ListApplicationsResponseBodyApplicationsApplicationRedirectUris) Validate() error {
	return dara.Validate(s)
}
