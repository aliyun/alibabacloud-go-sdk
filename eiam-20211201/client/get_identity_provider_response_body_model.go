// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetIdentityProviderResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetIdentityProviderDetail(v *GetIdentityProviderResponseBodyIdentityProviderDetail) *GetIdentityProviderResponseBody
	GetIdentityProviderDetail() *GetIdentityProviderResponseBodyIdentityProviderDetail
	SetRequestId(v string) *GetIdentityProviderResponseBody
	GetRequestId() *string
}

type GetIdentityProviderResponseBody struct {
	// The identity provider information.
	IdentityProviderDetail *GetIdentityProviderResponseBodyIdentityProviderDetail `json:"IdentityProviderDetail,omitempty" xml:"IdentityProviderDetail,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 0441BD79-92F3-53AA-8657-F8CE4A2B912A
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetIdentityProviderResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetIdentityProviderResponseBody) GoString() string {
	return s.String()
}

func (s *GetIdentityProviderResponseBody) GetIdentityProviderDetail() *GetIdentityProviderResponseBodyIdentityProviderDetail {
	return s.IdentityProviderDetail
}

func (s *GetIdentityProviderResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetIdentityProviderResponseBody) SetIdentityProviderDetail(v *GetIdentityProviderResponseBodyIdentityProviderDetail) *GetIdentityProviderResponseBody {
	s.IdentityProviderDetail = v
	return s
}

func (s *GetIdentityProviderResponseBody) SetRequestId(v string) *GetIdentityProviderResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetIdentityProviderResponseBody) Validate() error {
	if s.IdentityProviderDetail != nil {
		if err := s.IdentityProviderDetail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetIdentityProviderResponseBodyIdentityProviderDetail struct {
	// The advanced configuration capabilities. Valid values:
	//
	// - disabled: Disabled.
	//
	// - enabled: Enabled.
	//
	// example:
	//
	// disabled
	AdvancedStatus *string `json:"AdvancedStatus,omitempty" xml:"AdvancedStatus,omitempty"`
	// The authentication source product, such as Okta, Google, or Azure AD. Valid values:
	//
	// - urn:alibaba:idaas:idp:alibaba:dingtalk: DingTalk.
	//
	// - urn:alibaba:idaas:idp:unknown:ldap: LDAP.
	//
	// - urn:alibaba:idaas:idp:alibaba:idaas: Alibaba Cloud IDaaS.
	//
	// - urn:alibaba:idaas:idp:tencent:wecom: WeCom.
	//
	// - urn:alibaba:idaas:idp:bytedance:lark: Lark.
	//
	// - urn:alibaba:idaas:idp:microsoft:ad: Active Directory.
	//
	// - urn:alibaba:idaas:idp:microsoft:aad: Azure Active Directory.
	//
	// - urn:alibaba:idaas:idp:alibaba:sase: Alibaba Cloud SASE.
	//
	// example:
	//
	// urn:alibaba:idaas:idp:bytedance:lark
	AuthnSourceSupplier *string `json:"AuthnSourceSupplier,omitempty" xml:"AuthnSourceSupplier,omitempty"`
	// The authentication method type, such as OIDC or SAML. Valid values:
	//
	// - urn:alibaba:idaas:authntype:oidc: OIDC.
	//
	// - urn:alibaba:idaas:authntype:saml2: SAML.
	//
	// example:
	//
	// urn:alibaba:idaas:authntype:oidc
	AuthnSourceType *string `json:"AuthnSourceType,omitempty" xml:"AuthnSourceType,omitempty"`
	// Specifies whether the corresponding IdP supports authentication. Valid values:
	//
	// - disabled: Disabled.
	//
	// - enabled: Enabled.
	//
	// example:
	//
	// disabled
	AuthnStatus *string `json:"AuthnStatus,omitempty" xml:"AuthnStatus,omitempty"`
	// The creation time. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1726021079000
	CreateTime *int64 `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The description of the identity provider.
	//
	// example:
	//
	// for poc test
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The basic configuration of DingTalk.
	DingtalkAppConfig *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig `json:"DingtalkAppConfig,omitempty" xml:"DingtalkAppConfig,omitempty" type:"Struct"`
	// The DingTalk synchronization configuration. This parameter is returned only when the identity provider type is DingTalk.
	DingtalkProvisioningConfig *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfig `json:"DingtalkProvisioningConfig,omitempty" xml:"DingtalkProvisioningConfig,omitempty" type:"Struct"`
	// The endpoint metadata.
	EndpointMetadata *GetIdentityProviderResponseBodyIdentityProviderDetailEndpointMetadata `json:"EndpointMetadata,omitempty" xml:"EndpointMetadata,omitempty" type:"Struct"`
	// The external ID of the identity provider.
	//
	// example:
	//
	// idp_xxxx
	IdentityProviderExternalId *string `json:"IdentityProviderExternalId,omitempty" xml:"IdentityProviderExternalId,omitempty"`
	// The identity provider ID.
	//
	// example:
	//
	// idp_mwpcwnhrimlr2horx7xgg7pp7y
	IdentityProviderId *string `json:"IdentityProviderId,omitempty" xml:"IdentityProviderId,omitempty"`
	// The name of the identity provider.
	//
	// example:
	//
	// test
	IdentityProviderName *string `json:"IdentityProviderName,omitempty" xml:"IdentityProviderName,omitempty"`
	// The synchronization type of the identity provider. Valid values:
	//
	// - urn:alibaba:idaas:idp:alibaba:dingtalk:pull: Inbound DingTalk.
	//
	// - urn:alibaba:idaas:idp:alibaba:dingtalk:push: Outbound DingTalk.
	//
	// - urn:alibaba:idaas:idp:tencent:wecom:pull: Inbound WeCom.
	//
	// - urn:alibaba:idaas:idp:bytedance:lark:pull: Inbound Lark.
	//
	// - urn:alibaba:idaas:idp:microsoft:ad:pull: Inbound AD.
	//
	// - urn:alibaba:idaas:idp:unknown:ldap:pull: Inbound LDAP.
	//
	// - urn:alibaba:idaas:idp:standard:oidc: Standard OIDC.
	//
	// - urn:alibaba:idaas:idp:alibaba:sase: SASE custom OIDC.
	//
	// example:
	//
	// urn:alibaba:idaas:idp:alibaba:dingtalk:push
	IdentityProviderType *string `json:"IdentityProviderType,omitempty" xml:"IdentityProviderType,omitempty"`
	// The instance ID.
	//
	// example:
	//
	// idaas_x2df3bak3uwnapqm6xxxx
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The Lark configuration.
	LarkConfig *GetIdentityProviderResponseBodyIdentityProviderDetailLarkConfig `json:"LarkConfig,omitempty" xml:"LarkConfig,omitempty" type:"Struct"`
	// The result of the last status check.
	//
	// example:
	//
	// success
	LastStatusCheckJobResult *string `json:"LastStatusCheckJobResult,omitempty" xml:"LastStatusCheckJobResult,omitempty"`
	// The information about the AD/LDAP identity provider.
	LdapConfig *GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig `json:"LdapConfig,omitempty" xml:"LdapConfig,omitempty" type:"Struct"`
	// The reason for the lock.
	//
	// example:
	//
	// financial
	LockReason *string `json:"LockReason,omitempty" xml:"LockReason,omitempty"`
	// The custom logo URL of the identity provider.
	//
	// example:
	//
	// https://img.alicdn.com/imgextra/i4/O1CN01lvYwpv1aGowQXDML9_!!6000000003303-0-tps-580-580.jpg
	LogoUrl *string `json:"LogoUrl,omitempty" xml:"LogoUrl,omitempty"`
	// The ID of the network endpoint.
	//
	// example:
	//
	// nae_mx4vsadfe6govkqkwckxxxx
	NetworkAccessEndpointId *string `json:"NetworkAccessEndpointId,omitempty" xml:"NetworkAccessEndpointId,omitempty"`
	// The OIDC IdP configuration.
	OidcConfig *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfig `json:"OidcConfig,omitempty" xml:"OidcConfig,omitempty" type:"Struct"`
	// The SAML IdP configuration.
	SamlConfig *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig `json:"SamlConfig,omitempty" xml:"SamlConfig,omitempty" type:"Struct"`
	// The inbound synchronization configuration.
	UdPullConfig *GetIdentityProviderResponseBodyIdentityProviderDetailUdPullConfig `json:"UdPullConfig,omitempty" xml:"UdPullConfig,omitempty" type:"Struct"`
	// Specifies whether the inbound synchronization feature is supported. Valid values:
	//
	// - disabled: Disabled.
	//
	// - enabled: Enabled.
	//
	// example:
	//
	// disabled
	UdPullStatus *string `json:"UdPullStatus,omitempty" xml:"UdPullStatus,omitempty"`
	// The outbound synchronization configuration.
	UdPushConfig *GetIdentityProviderResponseBodyIdentityProviderDetailUdPushConfig `json:"UdPushConfig,omitempty" xml:"UdPushConfig,omitempty" type:"Struct"`
	// Specifies whether the outbound synchronization capability is enabled. Valid values:
	//
	// - disabled: Disabled.
	//
	// - enabled: Enabled.
	//
	// example:
	//
	// disabled
	UdPushStatus *string `json:"UdPushStatus,omitempty" xml:"UdPushStatus,omitempty"`
	// The update time. It is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1726021079000
	UpdateTime *int64 `json:"UpdateTime,omitempty" xml:"UpdateTime,omitempty"`
	// The WeCom configuration information.
	WeComConfig *GetIdentityProviderResponseBodyIdentityProviderDetailWeComConfig `json:"WeComConfig,omitempty" xml:"WeComConfig,omitempty" type:"Struct"`
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetail) String() string {
	return dara.Prettify(s)
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetail) GoString() string {
	return s.String()
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) GetAdvancedStatus() *string {
	return s.AdvancedStatus
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) GetAuthnSourceSupplier() *string {
	return s.AuthnSourceSupplier
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) GetAuthnSourceType() *string {
	return s.AuthnSourceType
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) GetAuthnStatus() *string {
	return s.AuthnStatus
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) GetDescription() *string {
	return s.Description
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) GetDingtalkAppConfig() *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig {
	return s.DingtalkAppConfig
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) GetDingtalkProvisioningConfig() *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfig {
	return s.DingtalkProvisioningConfig
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) GetEndpointMetadata() *GetIdentityProviderResponseBodyIdentityProviderDetailEndpointMetadata {
	return s.EndpointMetadata
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) GetIdentityProviderExternalId() *string {
	return s.IdentityProviderExternalId
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) GetIdentityProviderId() *string {
	return s.IdentityProviderId
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) GetIdentityProviderName() *string {
	return s.IdentityProviderName
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) GetIdentityProviderType() *string {
	return s.IdentityProviderType
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) GetLarkConfig() *GetIdentityProviderResponseBodyIdentityProviderDetailLarkConfig {
	return s.LarkConfig
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) GetLastStatusCheckJobResult() *string {
	return s.LastStatusCheckJobResult
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) GetLdapConfig() *GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig {
	return s.LdapConfig
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) GetLockReason() *string {
	return s.LockReason
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) GetLogoUrl() *string {
	return s.LogoUrl
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) GetNetworkAccessEndpointId() *string {
	return s.NetworkAccessEndpointId
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) GetOidcConfig() *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfig {
	return s.OidcConfig
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) GetSamlConfig() *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig {
	return s.SamlConfig
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) GetUdPullConfig() *GetIdentityProviderResponseBodyIdentityProviderDetailUdPullConfig {
	return s.UdPullConfig
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) GetUdPullStatus() *string {
	return s.UdPullStatus
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) GetUdPushConfig() *GetIdentityProviderResponseBodyIdentityProviderDetailUdPushConfig {
	return s.UdPushConfig
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) GetUdPushStatus() *string {
	return s.UdPushStatus
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) GetUpdateTime() *int64 {
	return s.UpdateTime
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) GetWeComConfig() *GetIdentityProviderResponseBodyIdentityProviderDetailWeComConfig {
	return s.WeComConfig
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) SetAdvancedStatus(v string) *GetIdentityProviderResponseBodyIdentityProviderDetail {
	s.AdvancedStatus = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) SetAuthnSourceSupplier(v string) *GetIdentityProviderResponseBodyIdentityProviderDetail {
	s.AuthnSourceSupplier = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) SetAuthnSourceType(v string) *GetIdentityProviderResponseBodyIdentityProviderDetail {
	s.AuthnSourceType = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) SetAuthnStatus(v string) *GetIdentityProviderResponseBodyIdentityProviderDetail {
	s.AuthnStatus = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) SetCreateTime(v int64) *GetIdentityProviderResponseBodyIdentityProviderDetail {
	s.CreateTime = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) SetDescription(v string) *GetIdentityProviderResponseBodyIdentityProviderDetail {
	s.Description = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) SetDingtalkAppConfig(v *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig) *GetIdentityProviderResponseBodyIdentityProviderDetail {
	s.DingtalkAppConfig = v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) SetDingtalkProvisioningConfig(v *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfig) *GetIdentityProviderResponseBodyIdentityProviderDetail {
	s.DingtalkProvisioningConfig = v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) SetEndpointMetadata(v *GetIdentityProviderResponseBodyIdentityProviderDetailEndpointMetadata) *GetIdentityProviderResponseBodyIdentityProviderDetail {
	s.EndpointMetadata = v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) SetIdentityProviderExternalId(v string) *GetIdentityProviderResponseBodyIdentityProviderDetail {
	s.IdentityProviderExternalId = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) SetIdentityProviderId(v string) *GetIdentityProviderResponseBodyIdentityProviderDetail {
	s.IdentityProviderId = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) SetIdentityProviderName(v string) *GetIdentityProviderResponseBodyIdentityProviderDetail {
	s.IdentityProviderName = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) SetIdentityProviderType(v string) *GetIdentityProviderResponseBodyIdentityProviderDetail {
	s.IdentityProviderType = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) SetInstanceId(v string) *GetIdentityProviderResponseBodyIdentityProviderDetail {
	s.InstanceId = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) SetLarkConfig(v *GetIdentityProviderResponseBodyIdentityProviderDetailLarkConfig) *GetIdentityProviderResponseBodyIdentityProviderDetail {
	s.LarkConfig = v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) SetLastStatusCheckJobResult(v string) *GetIdentityProviderResponseBodyIdentityProviderDetail {
	s.LastStatusCheckJobResult = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) SetLdapConfig(v *GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig) *GetIdentityProviderResponseBodyIdentityProviderDetail {
	s.LdapConfig = v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) SetLockReason(v string) *GetIdentityProviderResponseBodyIdentityProviderDetail {
	s.LockReason = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) SetLogoUrl(v string) *GetIdentityProviderResponseBodyIdentityProviderDetail {
	s.LogoUrl = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) SetNetworkAccessEndpointId(v string) *GetIdentityProviderResponseBodyIdentityProviderDetail {
	s.NetworkAccessEndpointId = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) SetOidcConfig(v *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfig) *GetIdentityProviderResponseBodyIdentityProviderDetail {
	s.OidcConfig = v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) SetSamlConfig(v *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig) *GetIdentityProviderResponseBodyIdentityProviderDetail {
	s.SamlConfig = v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) SetUdPullConfig(v *GetIdentityProviderResponseBodyIdentityProviderDetailUdPullConfig) *GetIdentityProviderResponseBodyIdentityProviderDetail {
	s.UdPullConfig = v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) SetUdPullStatus(v string) *GetIdentityProviderResponseBodyIdentityProviderDetail {
	s.UdPullStatus = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) SetUdPushConfig(v *GetIdentityProviderResponseBodyIdentityProviderDetailUdPushConfig) *GetIdentityProviderResponseBodyIdentityProviderDetail {
	s.UdPushConfig = v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) SetUdPushStatus(v string) *GetIdentityProviderResponseBodyIdentityProviderDetail {
	s.UdPushStatus = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) SetUpdateTime(v int64) *GetIdentityProviderResponseBodyIdentityProviderDetail {
	s.UpdateTime = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) SetWeComConfig(v *GetIdentityProviderResponseBodyIdentityProviderDetailWeComConfig) *GetIdentityProviderResponseBodyIdentityProviderDetail {
	s.WeComConfig = v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetail) Validate() error {
	if s.DingtalkAppConfig != nil {
		if err := s.DingtalkAppConfig.Validate(); err != nil {
			return err
		}
	}
	if s.DingtalkProvisioningConfig != nil {
		if err := s.DingtalkProvisioningConfig.Validate(); err != nil {
			return err
		}
	}
	if s.EndpointMetadata != nil {
		if err := s.EndpointMetadata.Validate(); err != nil {
			return err
		}
	}
	if s.LarkConfig != nil {
		if err := s.LarkConfig.Validate(); err != nil {
			return err
		}
	}
	if s.LdapConfig != nil {
		if err := s.LdapConfig.Validate(); err != nil {
			return err
		}
	}
	if s.OidcConfig != nil {
		if err := s.OidcConfig.Validate(); err != nil {
			return err
		}
	}
	if s.SamlConfig != nil {
		if err := s.SamlConfig.Validate(); err != nil {
			return err
		}
	}
	if s.UdPullConfig != nil {
		if err := s.UdPullConfig.Validate(); err != nil {
			return err
		}
	}
	if s.UdPushConfig != nil {
		if err := s.UdPushConfig.Validate(); err != nil {
			return err
		}
	}
	if s.WeComConfig != nil {
		if err := s.WeComConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig struct {
	// The AgentId of the DingTalk first-party inbound application.
	//
	// example:
	//
	// 1289xxxxx
	AgentId *string `json:"AgentId,omitempty" xml:"AgentId,omitempty"`
	// The AppKey of the DingTalk first-party application.
	//
	// example:
	//
	// 41reopmwoy9s
	AppKey *string `json:"AppKey,omitempty" xml:"AppKey,omitempty"`
	// The AppSecret of the DingTalk first-party application.
	//
	// example:
	//
	// REOQ6Cl55kriOd8NOBeqWYLKpHR4p6fdZxxxx
	AppSecret *string `json:"AppSecret,omitempty" xml:"AppSecret,omitempty"`
	// The CorpId of the DingTalk first-party application.
	//
	// example:
	//
	// 3756043633237690761
	CorpId *string `json:"CorpId,omitempty" xml:"CorpId,omitempty"`
	// The DingTalk QR code logon version.
	//
	// example:
	//
	// old_version
	DingtalkLoginVersion *string `json:"DingtalkLoginVersion,omitempty" xml:"DingtalkLoginVersion,omitempty"`
	// The DingTalk version. Valid values:
	//
	// - public_dingtalk: Standard DingTalk.
	//
	// - private_dingtalk: Exclusive DingTalk.
	//
	// example:
	//
	// public_dingtalk
	DingtalkVersion *string `json:"DingtalkVersion,omitempty" xml:"DingtalkVersion,omitempty"`
	// The EncryptKey of the DingTalk application.
	//
	// example:
	//
	// 29003eb11d0a28b4802a6f02fb8aa25dff730e2ac26ffd200d
	EncryptKey *string `json:"EncryptKey,omitempty" xml:"EncryptKey,omitempty"`
	// The VerificationToken of the DingTalk application.
	//
	// example:
	//
	// 5ba9c127a7abe029003eb11d0a28b4802a6f02fb8aa25dff730e2ac26ffd200d
	VerificationToken *string `json:"VerificationToken,omitempty" xml:"VerificationToken,omitempty"`
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig) String() string {
	return dara.Prettify(s)
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig) GoString() string {
	return s.String()
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig) GetAgentId() *string {
	return s.AgentId
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig) GetAppKey() *string {
	return s.AppKey
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig) GetAppSecret() *string {
	return s.AppSecret
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig) GetCorpId() *string {
	return s.CorpId
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig) GetDingtalkLoginVersion() *string {
	return s.DingtalkLoginVersion
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig) GetDingtalkVersion() *string {
	return s.DingtalkVersion
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig) GetEncryptKey() *string {
	return s.EncryptKey
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig) GetVerificationToken() *string {
	return s.VerificationToken
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig) SetAgentId(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig {
	s.AgentId = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig) SetAppKey(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig {
	s.AppKey = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig) SetAppSecret(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig {
	s.AppSecret = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig) SetCorpId(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig {
	s.CorpId = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig) SetDingtalkLoginVersion(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig {
	s.DingtalkLoginVersion = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig) SetDingtalkVersion(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig {
	s.DingtalkVersion = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig) SetEncryptKey(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig {
	s.EncryptKey = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig) SetVerificationToken(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig {
	s.VerificationToken = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkAppConfig) Validate() error {
	return dara.Validate(s)
}

type GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfig struct {
	// The authorized DingTalk departments.
	AuthedDepartmentIds []*GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfigAuthedDepartmentIds `json:"AuthedDepartmentIds,omitempty" xml:"AuthedDepartmentIds,omitempty" type:"Repeated"`
	// The list of authorized DingTalk accounts.
	AuthedUsers []*GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfigAuthedUsers `json:"AuthedUsers,omitempty" xml:"AuthedUsers,omitempty" type:"Repeated"`
	// The CorpId of the DingTalk enterprise.
	//
	// example:
	//
	// ding_xxxxx
	CorpId *string `json:"CorpId,omitempty" xml:"CorpId,omitempty"`
	// The name of the DingTalk enterprise.
	//
	// example:
	//
	// test_enterprise
	CorpName *string `json:"CorpName,omitempty" xml:"CorpName,omitempty"`
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfig) String() string {
	return dara.Prettify(s)
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfig) GoString() string {
	return s.String()
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfig) GetAuthedDepartmentIds() []*GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfigAuthedDepartmentIds {
	return s.AuthedDepartmentIds
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfig) GetAuthedUsers() []*GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfigAuthedUsers {
	return s.AuthedUsers
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfig) GetCorpId() *string {
	return s.CorpId
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfig) GetCorpName() *string {
	return s.CorpName
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfig) SetAuthedDepartmentIds(v []*GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfigAuthedDepartmentIds) *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfig {
	s.AuthedDepartmentIds = v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfig) SetAuthedUsers(v []*GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfigAuthedUsers) *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfig {
	s.AuthedUsers = v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfig) SetCorpId(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfig {
	s.CorpId = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfig) SetCorpName(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfig {
	s.CorpName = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfig) Validate() error {
	if s.AuthedDepartmentIds != nil {
		for _, item := range s.AuthedDepartmentIds {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.AuthedUsers != nil {
		for _, item := range s.AuthedUsers {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfigAuthedDepartmentIds struct {
	// The ID of the DingTalk department.
	//
	// example:
	//
	// 123xxx444
	DeptId *string `json:"DeptId,omitempty" xml:"DeptId,omitempty"`
	// The name of the DingTalk department.
	//
	// example:
	//
	// test_department
	DeptName *string `json:"DeptName,omitempty" xml:"DeptName,omitempty"`
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfigAuthedDepartmentIds) String() string {
	return dara.Prettify(s)
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfigAuthedDepartmentIds) GoString() string {
	return s.String()
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfigAuthedDepartmentIds) GetDeptId() *string {
	return s.DeptId
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfigAuthedDepartmentIds) GetDeptName() *string {
	return s.DeptName
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfigAuthedDepartmentIds) SetDeptId(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfigAuthedDepartmentIds {
	s.DeptId = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfigAuthedDepartmentIds) SetDeptName(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfigAuthedDepartmentIds {
	s.DeptName = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfigAuthedDepartmentIds) Validate() error {
	return dara.Validate(s)
}

type GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfigAuthedUsers struct {
	// The name of the DingTalk user.
	//
	// example:
	//
	// zhangsan
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The user ID of the DingTalk user.
	//
	// example:
	//
	// 130308333929200479
	UserId *string `json:"UserId,omitempty" xml:"UserId,omitempty"`
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfigAuthedUsers) String() string {
	return dara.Prettify(s)
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfigAuthedUsers) GoString() string {
	return s.String()
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfigAuthedUsers) GetName() *string {
	return s.Name
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfigAuthedUsers) GetUserId() *string {
	return s.UserId
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfigAuthedUsers) SetName(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfigAuthedUsers {
	s.Name = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfigAuthedUsers) SetUserId(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfigAuthedUsers {
	s.UserId = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailDingtalkProvisioningConfigAuthedUsers) Validate() error {
	return dara.Validate(s)
}

type GetIdentityProviderResponseBodyIdentityProviderDetailEndpointMetadata struct {
	// The SAML ACS endpoint.
	//
	// example:
	//
	// https://9test.aliyunidaas.com/login/saml2/idp_nhlraxfiwsx7w7zp26qzyoxxxx/acs
	SamlAcsEndpoint *string `json:"SamlAcsEndpoint,omitempty" xml:"SamlAcsEndpoint,omitempty"`
	// The SAML entity ID.
	//
	// example:
	//
	// https://9test.aliyunidaas.com/login/saml2/idp_nhlraxfiwsx7w7zp26qzyoxxxx/meta
	SamlEntityId *string `json:"SamlEntityId,omitempty" xml:"SamlEntityId,omitempty"`
	// The SAML metadata endpoint.
	//
	// example:
	//
	// https://9test.aliyunidaas.com/login/saml2/idp_nhlraxfiwsx7w7zp26qzyoxxxx/meta
	SamlMetaEndpoint *string `json:"SamlMetaEndpoint,omitempty" xml:"SamlMetaEndpoint,omitempty"`
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailEndpointMetadata) String() string {
	return dara.Prettify(s)
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailEndpointMetadata) GoString() string {
	return s.String()
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailEndpointMetadata) GetSamlAcsEndpoint() *string {
	return s.SamlAcsEndpoint
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailEndpointMetadata) GetSamlEntityId() *string {
	return s.SamlEntityId
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailEndpointMetadata) GetSamlMetaEndpoint() *string {
	return s.SamlMetaEndpoint
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailEndpointMetadata) SetSamlAcsEndpoint(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailEndpointMetadata {
	s.SamlAcsEndpoint = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailEndpointMetadata) SetSamlEntityId(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailEndpointMetadata {
	s.SamlEntityId = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailEndpointMetadata) SetSamlMetaEndpoint(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailEndpointMetadata {
	s.SamlMetaEndpoint = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailEndpointMetadata) Validate() error {
	return dara.Validate(s)
}

type GetIdentityProviderResponseBodyIdentityProviderDetailLarkConfig struct {
	// The CorpId of the Lark custom application.
	//
	// example:
	//
	// cli_a7a99f53a317100c
	AppId *string `json:"AppId,omitempty" xml:"AppId,omitempty"`
	// The AppSecret of the Lark custom application.
	//
	// example:
	//
	// REOQ6Cl55kriOd8NOBeqWYLKpHR4p6fdZxxxx
	AppSecret *string `json:"AppSecret,omitempty" xml:"AppSecret,omitempty"`
	// The EncryptKey of the Lark custom application.
	//
	// example:
	//
	// VkdWw91mdkrjVFr3ObNwefap21dfbZbK
	EncryptKey *string `json:"EncryptKey,omitempty" xml:"EncryptKey,omitempty"`
	// The enterprise code of Lark.
	//
	// example:
	//
	// FX1231xxxx
	EnterpriseNumber *string `json:"EnterpriseNumber,omitempty" xml:"EnterpriseNumber,omitempty"`
	// The VerificationToken of the Lark custom application.
	//
	// example:
	//
	// VkdWw91mdkrjVFr3ObNwefap21dfbZbK
	VerificationToken *string `json:"VerificationToken,omitempty" xml:"VerificationToken,omitempty"`
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailLarkConfig) String() string {
	return dara.Prettify(s)
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailLarkConfig) GoString() string {
	return s.String()
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailLarkConfig) GetAppId() *string {
	return s.AppId
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailLarkConfig) GetAppSecret() *string {
	return s.AppSecret
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailLarkConfig) GetEncryptKey() *string {
	return s.EncryptKey
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailLarkConfig) GetEnterpriseNumber() *string {
	return s.EnterpriseNumber
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailLarkConfig) GetVerificationToken() *string {
	return s.VerificationToken
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailLarkConfig) SetAppId(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailLarkConfig {
	s.AppId = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailLarkConfig) SetAppSecret(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailLarkConfig {
	s.AppSecret = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailLarkConfig) SetEncryptKey(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailLarkConfig {
	s.EncryptKey = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailLarkConfig) SetEnterpriseNumber(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailLarkConfig {
	s.EnterpriseNumber = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailLarkConfig) SetVerificationToken(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailLarkConfig {
	s.VerificationToken = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailLarkConfig) Validate() error {
	return dara.Validate(s)
}

type GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig struct {
	// The password of the AD/LDAP administrator.
	//
	// example:
	//
	// 123456
	AdministratorPassword *string `json:"AdministratorPassword,omitempty" xml:"AdministratorPassword,omitempty"`
	// The username of the AD/LDAP administrator.
	//
	// example:
	//
	// example.com
	AdministratorUsername *string `json:"AdministratorUsername,omitempty" xml:"AdministratorUsername,omitempty"`
	// Specifies whether the certificate fingerprint is verified. Valid values:
	//
	// - disabled: Disabled.
	//
	// - enabled: Enabled.
	//
	// example:
	//
	// enabled
	CertificateFingerprintStatus *string `json:"CertificateFingerprintStatus,omitempty" xml:"CertificateFingerprintStatus,omitempty"`
	// The list of certificate fingerprints.
	CertificateFingerprints []*string `json:"CertificateFingerprints,omitempty" xml:"CertificateFingerprints,omitempty" type:"Repeated"`
	// The communication protocol for AD/LDAP.
	//
	// example:
	//
	// ldap
	LdapProtocol *string `json:"LdapProtocol,omitempty" xml:"LdapProtocol,omitempty"`
	// The address of the AD/LDAP server.
	//
	// example:
	//
	// 127.xx.xx.100
	LdapServerHost *string `json:"LdapServerHost,omitempty" xml:"LdapServerHost,omitempty"`
	// The address of the AD/LDAP server.
	//
	// example:
	//
	// 389
	LdapServerPort *int32 `json:"LdapServerPort,omitempty" xml:"LdapServerPort,omitempty"`
	// Specifies whether StartTLS is enabled. Valid values:
	//
	// - disabled: Disabled.
	//
	// - enabled: Enabled.
	//
	// example:
	//
	// enabled
	StartTlsStatus *string `json:"StartTlsStatus,omitempty" xml:"StartTlsStatus,omitempty"`
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig) String() string {
	return dara.Prettify(s)
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig) GoString() string {
	return s.String()
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig) GetAdministratorPassword() *string {
	return s.AdministratorPassword
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig) GetAdministratorUsername() *string {
	return s.AdministratorUsername
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig) GetCertificateFingerprintStatus() *string {
	return s.CertificateFingerprintStatus
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig) GetCertificateFingerprints() []*string {
	return s.CertificateFingerprints
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig) GetLdapProtocol() *string {
	return s.LdapProtocol
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig) GetLdapServerHost() *string {
	return s.LdapServerHost
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig) GetLdapServerPort() *int32 {
	return s.LdapServerPort
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig) GetStartTlsStatus() *string {
	return s.StartTlsStatus
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig) SetAdministratorPassword(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig {
	s.AdministratorPassword = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig) SetAdministratorUsername(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig {
	s.AdministratorUsername = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig) SetCertificateFingerprintStatus(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig {
	s.CertificateFingerprintStatus = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig) SetCertificateFingerprints(v []*string) *GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig {
	s.CertificateFingerprints = v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig) SetLdapProtocol(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig {
	s.LdapProtocol = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig) SetLdapServerHost(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig {
	s.LdapServerHost = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig) SetLdapServerPort(v int32) *GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig {
	s.LdapServerPort = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig) SetStartTlsStatus(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig {
	s.StartTlsStatus = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailLdapConfig) Validate() error {
	return dara.Validate(s)
}

type GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfig struct {
	// The authentication configuration for the OIDC client.
	AuthnParam *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigAuthnParam `json:"AuthnParam,omitempty" xml:"AuthnParam,omitempty" type:"Struct"`
	// The endpoint configuration for OIDC.
	EndpointConfig *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigEndpointConfig `json:"EndpointConfig,omitempty" xml:"EndpointConfig,omitempty" type:"Struct"`
	// The list of OIDC grant scopes.
	//
	// example:
	//
	// ["openid"]
	GrantScopes []*string `json:"GrantScopes,omitempty" xml:"GrantScopes,omitempty" type:"Repeated"`
	// The OIDC grant type.
	//
	// example:
	//
	// authorization_code
	GrantType *string `json:"GrantType,omitempty" xml:"GrantType,omitempty"`
	// The PKCE algorithm. Valid values:
	//
	// - SHA256: S256.
	//
	// - plain: Plaintext.
	//
	// example:
	//
	// S256
	PkceChallengeMethod *string `json:"PkceChallengeMethod,omitempty" xml:"PkceChallengeMethod,omitempty"`
	// Specifies whether PKCE is used in the Authorization Code grant mode.
	//
	// example:
	//
	// true
	PkceRequired *bool `json:"PkceRequired,omitempty" xml:"PkceRequired,omitempty"`
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfig) String() string {
	return dara.Prettify(s)
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfig) GoString() string {
	return s.String()
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfig) GetAuthnParam() *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigAuthnParam {
	return s.AuthnParam
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfig) GetEndpointConfig() *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigEndpointConfig {
	return s.EndpointConfig
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfig) GetGrantScopes() []*string {
	return s.GrantScopes
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfig) GetGrantType() *string {
	return s.GrantType
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfig) GetPkceChallengeMethod() *string {
	return s.PkceChallengeMethod
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfig) GetPkceRequired() *bool {
	return s.PkceRequired
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfig) SetAuthnParam(v *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigAuthnParam) *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfig {
	s.AuthnParam = v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfig) SetEndpointConfig(v *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigEndpointConfig) *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfig {
	s.EndpointConfig = v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfig) SetGrantScopes(v []*string) *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfig {
	s.GrantScopes = v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfig) SetGrantType(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfig {
	s.GrantType = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfig) SetPkceChallengeMethod(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfig {
	s.PkceChallengeMethod = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfig) SetPkceRequired(v bool) *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfig {
	s.PkceRequired = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfig) Validate() error {
	if s.AuthnParam != nil {
		if err := s.AuthnParam.Validate(); err != nil {
			return err
		}
	}
	if s.EndpointConfig != nil {
		if err := s.EndpointConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigAuthnParam struct {
	// The OIDC authentication method.
	//
	// example:
	//
	// client_secret_post
	AuthnMethod *string `json:"AuthnMethod,omitempty" xml:"AuthnMethod,omitempty"`
	// The ID of the OIDC client.
	//
	// example:
	//
	// mkv7rgt4d7i4u7zqtzev2mxxxx
	ClientId *string `json:"ClientId,omitempty" xml:"ClientId,omitempty"`
	// The secret of the OIDC client.
	//
	// example:
	//
	// CSEHDddddddxxxxuxkJEHPveWRXBGqVqRsxxxx
	ClientSecret *string `json:"ClientSecret,omitempty" xml:"ClientSecret,omitempty"`
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigAuthnParam) String() string {
	return dara.Prettify(s)
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigAuthnParam) GoString() string {
	return s.String()
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigAuthnParam) GetAuthnMethod() *string {
	return s.AuthnMethod
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigAuthnParam) GetClientId() *string {
	return s.ClientId
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigAuthnParam) GetClientSecret() *string {
	return s.ClientSecret
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigAuthnParam) SetAuthnMethod(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigAuthnParam {
	s.AuthnMethod = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigAuthnParam) SetClientId(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigAuthnParam {
	s.ClientId = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigAuthnParam) SetClientSecret(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigAuthnParam {
	s.ClientSecret = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigAuthnParam) Validate() error {
	return dara.Validate(s)
}

type GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigEndpointConfig struct {
	// The OIDC authorization endpoint.
	//
	// example:
	//
	// https://example.com/oauth/authorize
	AuthorizationEndpoint *string `json:"AuthorizationEndpoint,omitempty" xml:"AuthorizationEndpoint,omitempty"`
	// The OIDC issuer information.
	//
	// example:
	//
	// https://example.com/oauth
	Issuer *string `json:"Issuer,omitempty" xml:"Issuer,omitempty"`
	// The URI of the OIDC JWKS.
	//
	// example:
	//
	// https://example.com/oauth/jwks
	JwksUri *string `json:"JwksUri,omitempty" xml:"JwksUri,omitempty"`
	// The OIDC token endpoint.
	//
	// example:
	//
	// https://example.com/oauth/token
	TokenEndpoint *string `json:"TokenEndpoint,omitempty" xml:"TokenEndpoint,omitempty"`
	// The OIDC user information endpoint.
	//
	// example:
	//
	// https://example.com/oauth/userinfo
	UserinfoEndpoint *string `json:"UserinfoEndpoint,omitempty" xml:"UserinfoEndpoint,omitempty"`
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigEndpointConfig) String() string {
	return dara.Prettify(s)
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigEndpointConfig) GoString() string {
	return s.String()
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigEndpointConfig) GetAuthorizationEndpoint() *string {
	return s.AuthorizationEndpoint
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigEndpointConfig) GetIssuer() *string {
	return s.Issuer
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigEndpointConfig) GetJwksUri() *string {
	return s.JwksUri
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigEndpointConfig) GetTokenEndpoint() *string {
	return s.TokenEndpoint
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigEndpointConfig) GetUserinfoEndpoint() *string {
	return s.UserinfoEndpoint
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigEndpointConfig) SetAuthorizationEndpoint(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigEndpointConfig {
	s.AuthorizationEndpoint = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigEndpointConfig) SetIssuer(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigEndpointConfig {
	s.Issuer = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigEndpointConfig) SetJwksUri(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigEndpointConfig {
	s.JwksUri = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigEndpointConfig) SetTokenEndpoint(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigEndpointConfig {
	s.TokenEndpoint = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigEndpointConfig) SetUserinfoEndpoint(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigEndpointConfig {
	s.UserinfoEndpoint = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailOidcConfigEndpointConfig) Validate() error {
	return dara.Validate(s)
}

type GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig struct {
	// The binding method.
	//
	// example:
	//
	// HTTP-REDIRECT
	BindingMethod *string `json:"BindingMethod,omitempty" xml:"BindingMethod,omitempty"`
	// The list of IdP signing certificates.
	Certificates []*GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfigCertificates `json:"Certificates,omitempty" xml:"Certificates,omitempty" type:"Repeated"`
	// The entity ID of the IdP.
	//
	// example:
	//
	// http://dc.test.com/adfs/services/trust
	IdPEntityId *string `json:"IdPEntityId,omitempty" xml:"IdPEntityId,omitempty"`
	// The logon URL of the IdP.
	//
	// example:
	//
	// https://dc.test.com/adfs/ls/
	IdPSsoUrl *string `json:"IdPSsoUrl,omitempty" xml:"IdPSsoUrl,omitempty"`
	// The maximum clock skew.
	//
	// example:
	//
	// 180
	MaxClockSkew *int64 `json:"MaxClockSkew,omitempty" xml:"MaxClockSkew,omitempty"`
	// Specifies whether requests must be signed.
	//
	// example:
	//
	// true
	RequireRequestSigned *bool `json:"RequireRequestSigned,omitempty" xml:"RequireRequestSigned,omitempty"`
	// Specifies whether the external IdP must sign assertions.
	//
	// example:
	//
	// true
	WantAssertionsSigned *bool `json:"WantAssertionsSigned,omitempty" xml:"WantAssertionsSigned,omitempty"`
	// Specifies whether the external IdP must sign responses.
	//
	// example:
	//
	// true
	WantResponseSigned *bool `json:"WantResponseSigned,omitempty" xml:"WantResponseSigned,omitempty"`
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig) String() string {
	return dara.Prettify(s)
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig) GoString() string {
	return s.String()
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig) GetBindingMethod() *string {
	return s.BindingMethod
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig) GetCertificates() []*GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfigCertificates {
	return s.Certificates
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig) GetIdPEntityId() *string {
	return s.IdPEntityId
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig) GetIdPSsoUrl() *string {
	return s.IdPSsoUrl
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig) GetMaxClockSkew() *int64 {
	return s.MaxClockSkew
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig) GetRequireRequestSigned() *bool {
	return s.RequireRequestSigned
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig) GetWantAssertionsSigned() *bool {
	return s.WantAssertionsSigned
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig) GetWantResponseSigned() *bool {
	return s.WantResponseSigned
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig) SetBindingMethod(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig {
	s.BindingMethod = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig) SetCertificates(v []*GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfigCertificates) *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig {
	s.Certificates = v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig) SetIdPEntityId(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig {
	s.IdPEntityId = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig) SetIdPSsoUrl(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig {
	s.IdPSsoUrl = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig) SetMaxClockSkew(v int64) *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig {
	s.MaxClockSkew = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig) SetRequireRequestSigned(v bool) *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig {
	s.RequireRequestSigned = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig) SetWantAssertionsSigned(v bool) *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig {
	s.WantAssertionsSigned = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig) SetWantResponseSigned(v bool) *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig {
	s.WantResponseSigned = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfig) Validate() error {
	if s.Certificates != nil {
		for _, item := range s.Certificates {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfigCertificates struct {
	// The certificate metadata.
	CertificateMetadata *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfigCertificatesCertificateMetadata `json:"CertificateMetadata,omitempty" xml:"CertificateMetadata,omitempty" type:"Struct"`
	// The certificate content.
	//
	// example:
	//
	// -----BEGIN CERTIFICATE----- MIIC0jCCAbqgAwIBAgIQXXXXX -----END CERTIFICATE-----
	Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfigCertificates) String() string {
	return dara.Prettify(s)
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfigCertificates) GoString() string {
	return s.String()
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfigCertificates) GetCertificateMetadata() *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfigCertificatesCertificateMetadata {
	return s.CertificateMetadata
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfigCertificates) GetContent() *string {
	return s.Content
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfigCertificates) SetCertificateMetadata(v *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfigCertificatesCertificateMetadata) *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfigCertificates {
	s.CertificateMetadata = v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfigCertificates) SetContent(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfigCertificates {
	s.Content = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfigCertificates) Validate() error {
	if s.CertificateMetadata != nil {
		if err := s.CertificateMetadata.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfigCertificatesCertificateMetadata struct {
	// The time after which the certificate is not valid.
	//
	// example:
	//
	// 1704067200000
	NotAfter *int64 `json:"NotAfter,omitempty" xml:"NotAfter,omitempty"`
	// The time before which the certificate is not valid.
	//
	// example:
	//
	// 1672531200000
	NotBefore *int64 `json:"NotBefore,omitempty" xml:"NotBefore,omitempty"`
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfigCertificatesCertificateMetadata) String() string {
	return dara.Prettify(s)
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfigCertificatesCertificateMetadata) GoString() string {
	return s.String()
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfigCertificatesCertificateMetadata) GetNotAfter() *int64 {
	return s.NotAfter
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfigCertificatesCertificateMetadata) GetNotBefore() *int64 {
	return s.NotBefore
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfigCertificatesCertificateMetadata) SetNotAfter(v int64) *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfigCertificatesCertificateMetadata {
	s.NotAfter = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfigCertificatesCertificateMetadata) SetNotBefore(v int64) *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfigCertificatesCertificateMetadata {
	s.NotBefore = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailSamlConfigCertificatesCertificateMetadata) Validate() error {
	return dara.Validate(s)
}

type GetIdentityProviderResponseBodyIdentityProviderDetailUdPullConfig struct {
	// Specifies whether group synchronization is enabled. Valid values:
	//
	// - disabled: Disabled.
	//
	// - enabled: Enabled.
	//
	// example:
	//
	// disabled
	GroupSyncStatus *string `json:"GroupSyncStatus,omitempty" xml:"GroupSyncStatus,omitempty"`
	// The incremental callback status, which specifies whether to process incremental callback data from the IdP. Valid values:
	//
	// - disabled: Disabled.
	//
	// - enabled: Enabled.
	//
	// example:
	//
	// disabled
	IncrementalCallbackStatus *string `json:"IncrementalCallbackStatus,omitempty" xml:"IncrementalCallbackStatus,omitempty"`
	// The synchronization scope configuration.
	UdSyncScopeConfig *GetIdentityProviderResponseBodyIdentityProviderDetailUdPullConfigUdSyncScopeConfig `json:"UdSyncScopeConfig,omitempty" xml:"UdSyncScopeConfig,omitempty" type:"Struct"`
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailUdPullConfig) String() string {
	return dara.Prettify(s)
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailUdPullConfig) GoString() string {
	return s.String()
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailUdPullConfig) GetGroupSyncStatus() *string {
	return s.GroupSyncStatus
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailUdPullConfig) GetIncrementalCallbackStatus() *string {
	return s.IncrementalCallbackStatus
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailUdPullConfig) GetUdSyncScopeConfig() *GetIdentityProviderResponseBodyIdentityProviderDetailUdPullConfigUdSyncScopeConfig {
	return s.UdSyncScopeConfig
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailUdPullConfig) SetGroupSyncStatus(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailUdPullConfig {
	s.GroupSyncStatus = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailUdPullConfig) SetIncrementalCallbackStatus(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailUdPullConfig {
	s.IncrementalCallbackStatus = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailUdPullConfig) SetUdSyncScopeConfig(v *GetIdentityProviderResponseBodyIdentityProviderDetailUdPullConfigUdSyncScopeConfig) *GetIdentityProviderResponseBodyIdentityProviderDetailUdPullConfig {
	s.UdSyncScopeConfig = v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailUdPullConfig) Validate() error {
	if s.UdSyncScopeConfig != nil {
		if err := s.UdSyncScopeConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetIdentityProviderResponseBodyIdentityProviderDetailUdPullConfigUdSyncScopeConfig struct {
	// The list of synchronization source nodes.
	SourceScopes []*string `json:"SourceScopes,omitempty" xml:"SourceScopes,omitempty" type:"Repeated"`
	// The synchronization target node.
	//
	// example:
	//
	// ou_123xxxx
	TargetScope *string `json:"TargetScope,omitempty" xml:"TargetScope,omitempty"`
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailUdPullConfigUdSyncScopeConfig) String() string {
	return dara.Prettify(s)
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailUdPullConfigUdSyncScopeConfig) GoString() string {
	return s.String()
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailUdPullConfigUdSyncScopeConfig) GetSourceScopes() []*string {
	return s.SourceScopes
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailUdPullConfigUdSyncScopeConfig) GetTargetScope() *string {
	return s.TargetScope
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailUdPullConfigUdSyncScopeConfig) SetSourceScopes(v []*string) *GetIdentityProviderResponseBodyIdentityProviderDetailUdPullConfigUdSyncScopeConfig {
	s.SourceScopes = v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailUdPullConfigUdSyncScopeConfig) SetTargetScope(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailUdPullConfigUdSyncScopeConfig {
	s.TargetScope = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailUdPullConfigUdSyncScopeConfig) Validate() error {
	return dara.Validate(s)
}

type GetIdentityProviderResponseBodyIdentityProviderDetailUdPushConfig struct {
	// This field is not enabled. Ignore this field.
	//
	// example:
	//
	// disabled
	IncrementalCallbackStatus *string `json:"IncrementalCallbackStatus,omitempty" xml:"IncrementalCallbackStatus,omitempty"`
	// The list of synchronization scope configurations.
	UdSyncScopeConfigs []*GetIdentityProviderResponseBodyIdentityProviderDetailUdPushConfigUdSyncScopeConfigs `json:"UdSyncScopeConfigs,omitempty" xml:"UdSyncScopeConfigs,omitempty" type:"Repeated"`
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailUdPushConfig) String() string {
	return dara.Prettify(s)
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailUdPushConfig) GoString() string {
	return s.String()
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailUdPushConfig) GetIncrementalCallbackStatus() *string {
	return s.IncrementalCallbackStatus
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailUdPushConfig) GetUdSyncScopeConfigs() []*GetIdentityProviderResponseBodyIdentityProviderDetailUdPushConfigUdSyncScopeConfigs {
	return s.UdSyncScopeConfigs
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailUdPushConfig) SetIncrementalCallbackStatus(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailUdPushConfig {
	s.IncrementalCallbackStatus = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailUdPushConfig) SetUdSyncScopeConfigs(v []*GetIdentityProviderResponseBodyIdentityProviderDetailUdPushConfigUdSyncScopeConfigs) *GetIdentityProviderResponseBodyIdentityProviderDetailUdPushConfig {
	s.UdSyncScopeConfigs = v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailUdPushConfig) Validate() error {
	if s.UdSyncScopeConfigs != nil {
		for _, item := range s.UdSyncScopeConfigs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetIdentityProviderResponseBodyIdentityProviderDetailUdPushConfigUdSyncScopeConfigs struct {
	// The list of synchronization source nodes.
	SourceScopes []*string `json:"SourceScopes,omitempty" xml:"SourceScopes,omitempty" type:"Repeated"`
	// The synchronization target node.
	//
	// example:
	//
	// ou_123xxxx
	TargetScope *string `json:"TargetScope,omitempty" xml:"TargetScope,omitempty"`
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailUdPushConfigUdSyncScopeConfigs) String() string {
	return dara.Prettify(s)
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailUdPushConfigUdSyncScopeConfigs) GoString() string {
	return s.String()
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailUdPushConfigUdSyncScopeConfigs) GetSourceScopes() []*string {
	return s.SourceScopes
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailUdPushConfigUdSyncScopeConfigs) GetTargetScope() *string {
	return s.TargetScope
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailUdPushConfigUdSyncScopeConfigs) SetSourceScopes(v []*string) *GetIdentityProviderResponseBodyIdentityProviderDetailUdPushConfigUdSyncScopeConfigs {
	s.SourceScopes = v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailUdPushConfigUdSyncScopeConfigs) SetTargetScope(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailUdPushConfigUdSyncScopeConfigs {
	s.TargetScope = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailUdPushConfigUdSyncScopeConfigs) Validate() error {
	return dara.Validate(s)
}

type GetIdentityProviderResponseBodyIdentityProviderDetailWeComConfig struct {
	// The ID of the WeCom self-built application.
	//
	// example:
	//
	// 1242350
	AgentId *string `json:"AgentId,omitempty" xml:"AgentId,omitempty"`
	// The authorization callback domain.
	//
	// example:
	//
	// https://example.com/xxxx
	AuthorizeCallbackDomain *string `json:"AuthorizeCallbackDomain,omitempty" xml:"AuthorizeCallbackDomain,omitempty"`
	// The secret of the WeCom address book.
	//
	// example:
	//
	// mPLLiWv-_9witxxxEJCpk1xkF5hOgBzpRt4kBkxxxx
	ContactSecret *string `json:"ContactSecret,omitempty" xml:"ContactSecret,omitempty"`
	// The corpId of the WeCom self-built application.
	//
	// example:
	//
	// 3562012953454577801
	CorpId *string `json:"CorpId,omitempty" xml:"CorpId,omitempty"`
	// The corpSecret of the WeCom self-built application.
	//
	// example:
	//
	// weaseiszjskejskaj12sjeszojxxxx
	CorpSecret *string `json:"CorpSecret,omitempty" xml:"CorpSecret,omitempty"`
	// The trusted domain.
	//
	// example:
	//
	// https://example.com
	TrustableDomain *string `json:"TrustableDomain,omitempty" xml:"TrustableDomain,omitempty"`
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailWeComConfig) String() string {
	return dara.Prettify(s)
}

func (s GetIdentityProviderResponseBodyIdentityProviderDetailWeComConfig) GoString() string {
	return s.String()
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailWeComConfig) GetAgentId() *string {
	return s.AgentId
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailWeComConfig) GetAuthorizeCallbackDomain() *string {
	return s.AuthorizeCallbackDomain
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailWeComConfig) GetContactSecret() *string {
	return s.ContactSecret
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailWeComConfig) GetCorpId() *string {
	return s.CorpId
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailWeComConfig) GetCorpSecret() *string {
	return s.CorpSecret
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailWeComConfig) GetTrustableDomain() *string {
	return s.TrustableDomain
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailWeComConfig) SetAgentId(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailWeComConfig {
	s.AgentId = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailWeComConfig) SetAuthorizeCallbackDomain(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailWeComConfig {
	s.AuthorizeCallbackDomain = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailWeComConfig) SetContactSecret(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailWeComConfig {
	s.ContactSecret = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailWeComConfig) SetCorpId(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailWeComConfig {
	s.CorpId = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailWeComConfig) SetCorpSecret(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailWeComConfig {
	s.CorpSecret = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailWeComConfig) SetTrustableDomain(v string) *GetIdentityProviderResponseBodyIdentityProviderDetailWeComConfig {
	s.TrustableDomain = &v
	return s
}

func (s *GetIdentityProviderResponseBodyIdentityProviderDetailWeComConfig) Validate() error {
	return dara.Validate(s)
}
