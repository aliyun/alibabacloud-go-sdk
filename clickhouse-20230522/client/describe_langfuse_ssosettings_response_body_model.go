// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeLangfuseSSOSettingsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *DescribeLangfuseSSOSettingsResponseBodyData) *DescribeLangfuseSSOSettingsResponseBody
	GetData() *DescribeLangfuseSSOSettingsResponseBodyData
	SetRequestId(v string) *DescribeLangfuseSSOSettingsResponseBody
	GetRequestId() *string
}

type DescribeLangfuseSSOSettingsResponseBody struct {
	// The returned data.
	Data *DescribeLangfuseSSOSettingsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// F5178C10-1407-4987-9133-DE4DC9119F75
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeLangfuseSSOSettingsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeLangfuseSSOSettingsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeLangfuseSSOSettingsResponseBody) GetData() *DescribeLangfuseSSOSettingsResponseBodyData {
	return s.Data
}

func (s *DescribeLangfuseSSOSettingsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeLangfuseSSOSettingsResponseBody) SetData(v *DescribeLangfuseSSOSettingsResponseBodyData) *DescribeLangfuseSSOSettingsResponseBody {
	s.Data = v
	return s
}

func (s *DescribeLangfuseSSOSettingsResponseBody) SetRequestId(v string) *DescribeLangfuseSSOSettingsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeLangfuseSSOSettingsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeLangfuseSSOSettingsResponseBodyData struct {
	// The list of SSO configurations.
	SsoConfigs []*DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs `json:"SsoConfigs,omitempty" xml:"SsoConfigs,omitempty" type:"Repeated"`
}

func (s DescribeLangfuseSSOSettingsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DescribeLangfuseSSOSettingsResponseBodyData) GoString() string {
	return s.String()
}

func (s *DescribeLangfuseSSOSettingsResponseBodyData) GetSsoConfigs() []*DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs {
	return s.SsoConfigs
}

func (s *DescribeLangfuseSSOSettingsResponseBodyData) SetSsoConfigs(v []*DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) *DescribeLangfuseSSOSettingsResponseBodyData {
	s.SsoConfigs = v
	return s
}

func (s *DescribeLangfuseSSOSettingsResponseBodyData) Validate() error {
	if s.SsoConfigs != nil {
		for _, item := range s.SsoConfigs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs struct {
	// Indicates whether accounts registered with the same email address through different methods can be merged into a single account.
	//
	// example:
	//
	// true
	AuthAllowAccountLinking *string `json:"AuthAllowAccountLinking,omitempty" xml:"AuthAllowAccountLinking,omitempty"`
	// The authentication check parameter of the SSO configuration. Valid values: pkce, state, nonce, and none. Separate multiple values with commas (,).
	//
	// example:
	//
	// pkce,state
	AuthChecks *string `json:"AuthChecks,omitempty" xml:"AuthChecks,omitempty"`
	// The email address domains that require SSO logon. Separate multiple domains with commas (,).
	//
	// example:
	//
	// company1.com,company2.com
	AuthDomainsWithSSOEnforcement *string `json:"AuthDomainsWithSSOEnforcement,omitempty" xml:"AuthDomainsWithSSOEnforcement,omitempty"`
	// The SSO authentication type. Valid values:
	//
	// - **OIDC**
	//
	// - **OAUTH**
	//
	// example:
	//
	// OIDC
	AuthType *string `json:"AuthType,omitempty" xml:"AuthType,omitempty"`
	// The Auth URL parameter of the SSO configuration.
	//
	// example:
	//
	// https://0pmkjn****.com/authorize
	AuthUrl *string `json:"AuthUrl,omitempty" xml:"AuthUrl,omitempty"`
	// The client authentication method parameter of the SSO configuration. Valid values: client_secret_basic and client_secret_post.
	//
	// example:
	//
	// client_secret_basic
	ClientAuthMethod *string `json:"ClientAuthMethod,omitempty" xml:"ClientAuthMethod,omitempty"`
	// The Client ID parameter of the SSO configuration.
	//
	// example:
	//
	// 24cf6d23*****
	ClientID *string `json:"ClientID,omitempty" xml:"ClientID,omitempty"`
	// The parameter in the response from the SSO endpoint used to retrieve the user\"s email address.
	//
	// example:
	//
	// email
	EmailClaim *string `json:"EmailClaim,omitempty" xml:"EmailClaim,omitempty"`
	// Indicates whether logon through this SSO configuration is enabled.
	//
	// example:
	//
	// true
	EnableSSOAuth *string `json:"EnableSSOAuth,omitempty" xml:"EnableSSOAuth,omitempty"`
	// Indicates whether the ID token is used. This parameter must be set to true for OIDC SSO logon.
	//
	// example:
	//
	// true
	IdToken *string `json:"IdToken,omitempty" xml:"IdToken,omitempty"`
	// The Issuer URL parameter of the SSO configuration.
	//
	// example:
	//
	// https://0pmkjn****.com
	Issuer *string `json:"Issuer,omitempty" xml:"Issuer,omitempty"`
	// The parameter in the response from the SSO endpoint used to retrieve the username.
	//
	// example:
	//
	// name
	NameClaim *string `json:"NameClaim,omitempty" xml:"NameClaim,omitempty"`
	// The scope parameter of the SSO configuration. Separate multiple values with spaces.
	//
	// example:
	//
	// openid email profile
	Scope *string `json:"Scope,omitempty" xml:"Scope,omitempty"`
	// The ID of the SSO configuration.
	//
	// example:
	//
	// sso_id
	SsoConfigId *string `json:"SsoConfigId,omitempty" xml:"SsoConfigId,omitempty"`
	// The name of the SSO configuration. This name is displayed on the Langfuse UI logon page.
	//
	// example:
	//
	// SSO_Config_name
	SsoConfigName *string `json:"SsoConfigName,omitempty" xml:"SsoConfigName,omitempty"`
	// The parameter in the response from the SSO endpoint used to retrieve the unique ID of the user.
	//
	// example:
	//
	// sub
	SubClaim *string `json:"SubClaim,omitempty" xml:"SubClaim,omitempty"`
	// The Token URL parameter of the SSO configuration.
	//
	// example:
	//
	// https://0pmkjn****.com/token
	TokenUrl *string `json:"TokenUrl,omitempty" xml:"TokenUrl,omitempty"`
	// The User Info URL parameter of the SSO configuration.
	//
	// example:
	//
	// https://0pmkjn****.com/userinfo
	UserInfoUrl *string `json:"UserInfoUrl,omitempty" xml:"UserInfoUrl,omitempty"`
}

func (s DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) String() string {
	return dara.Prettify(s)
}

func (s DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) GoString() string {
	return s.String()
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) GetAuthAllowAccountLinking() *string {
	return s.AuthAllowAccountLinking
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) GetAuthChecks() *string {
	return s.AuthChecks
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) GetAuthDomainsWithSSOEnforcement() *string {
	return s.AuthDomainsWithSSOEnforcement
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) GetAuthType() *string {
	return s.AuthType
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) GetAuthUrl() *string {
	return s.AuthUrl
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) GetClientAuthMethod() *string {
	return s.ClientAuthMethod
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) GetClientID() *string {
	return s.ClientID
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) GetEmailClaim() *string {
	return s.EmailClaim
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) GetEnableSSOAuth() *string {
	return s.EnableSSOAuth
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) GetIdToken() *string {
	return s.IdToken
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) GetIssuer() *string {
	return s.Issuer
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) GetNameClaim() *string {
	return s.NameClaim
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) GetScope() *string {
	return s.Scope
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) GetSsoConfigId() *string {
	return s.SsoConfigId
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) GetSsoConfigName() *string {
	return s.SsoConfigName
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) GetSubClaim() *string {
	return s.SubClaim
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) GetTokenUrl() *string {
	return s.TokenUrl
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) GetUserInfoUrl() *string {
	return s.UserInfoUrl
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) SetAuthAllowAccountLinking(v string) *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs {
	s.AuthAllowAccountLinking = &v
	return s
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) SetAuthChecks(v string) *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs {
	s.AuthChecks = &v
	return s
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) SetAuthDomainsWithSSOEnforcement(v string) *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs {
	s.AuthDomainsWithSSOEnforcement = &v
	return s
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) SetAuthType(v string) *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs {
	s.AuthType = &v
	return s
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) SetAuthUrl(v string) *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs {
	s.AuthUrl = &v
	return s
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) SetClientAuthMethod(v string) *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs {
	s.ClientAuthMethod = &v
	return s
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) SetClientID(v string) *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs {
	s.ClientID = &v
	return s
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) SetEmailClaim(v string) *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs {
	s.EmailClaim = &v
	return s
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) SetEnableSSOAuth(v string) *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs {
	s.EnableSSOAuth = &v
	return s
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) SetIdToken(v string) *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs {
	s.IdToken = &v
	return s
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) SetIssuer(v string) *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs {
	s.Issuer = &v
	return s
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) SetNameClaim(v string) *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs {
	s.NameClaim = &v
	return s
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) SetScope(v string) *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs {
	s.Scope = &v
	return s
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) SetSsoConfigId(v string) *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs {
	s.SsoConfigId = &v
	return s
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) SetSsoConfigName(v string) *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs {
	s.SsoConfigName = &v
	return s
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) SetSubClaim(v string) *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs {
	s.SubClaim = &v
	return s
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) SetTokenUrl(v string) *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs {
	s.TokenUrl = &v
	return s
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) SetUserInfoUrl(v string) *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs {
	s.UserInfoUrl = &v
	return s
}

func (s *DescribeLangfuseSSOSettingsResponseBodyDataSsoConfigs) Validate() error {
	return dara.Validate(s)
}
