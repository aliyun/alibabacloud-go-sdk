// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateIdentityProviderRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *UpdateIdentityProviderRequestBody) *UpdateIdentityProviderRequest
	GetBody() *UpdateIdentityProviderRequestBody
}

type UpdateIdentityProviderRequest struct {
	// Submit business parameters as described in this operation. The body parameters of public APIs are mapped to backend wrappers by the gateway. Do not mix them with backend direct connection body wrappers.
	Body *UpdateIdentityProviderRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
}

func (s UpdateIdentityProviderRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateIdentityProviderRequest) GoString() string {
	return s.String()
}

func (s *UpdateIdentityProviderRequest) GetBody() *UpdateIdentityProviderRequestBody {
	return s.Body
}

func (s *UpdateIdentityProviderRequest) SetBody(v *UpdateIdentityProviderRequestBody) *UpdateIdentityProviderRequest {
	s.Body = v
	return s
}

func (s *UpdateIdentityProviderRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateIdentityProviderRequestBody struct {
	// Specifies whether to allow members to log on through the configured identity provider. Before you enable CustomSSO, you must save a valid SAML or OIDC configuration. Disabling logon retains the existing configuration and does not disable SCIM synchronization. If an asynchronous failure occurs, this expected value does not indicate that the change has taken effect on the upstream side.
	LoginEnabled *bool `json:"loginEnabled,omitempty" xml:"loginEnabled,omitempty"`
	// The vendor configurations for DingTalk, Lark, and WeCom support partial updates. Omitted fields retain the saved values. The submitted values must not be null, empty strings, or blank strings. The complete configuration is verified after merging. CustomSSO updates use the protocol and the corresponding saml or oidc configuration and do not accept this field. The response does not contain vendor keys.
	//
	// example:
	//
	// {"appSecret":"example-app-secret"}
	Metadata *UpdateIdentityProviderRequestBodyMetadata `json:"metadata,omitempty" xml:"metadata,omitempty" type:"Struct"`
	// The OIDC logon configuration for CustomSSO, which is mutually exclusive with the saml configuration. It is used to configure an external IdP and does not carry SCIM user synchronization. The client secret and private key are used only as sensitive input and are not echoed in the response.
	Oidc *UpdateIdentityProviderRequestBodyOidc `json:"oidc,omitempty" xml:"oidc,omitempty" type:"Struct"`
	// The logon protocol for CustomSSO. Valid values: SAML and OIDC. When you submit the protocol configuration, use the protocol value corresponding to saml or oidc. You can omit this parameter if you only modify loginEnabled. DingTalk and Lark do not accept this field.
	//
	// example:
	//
	// SAML
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
	// The SAML configuration for CustomSSO. Choose either metadataXml or the four manually entered fields: entityId, loginUrl, bindingType, and x509Certificates. If not submitted, the existing configuration is retained. DingTalk and Feishu do not accept this field.
	Saml *UpdateIdentityProviderRequestBodySaml `json:"saml,omitempty" xml:"saml,omitempty" type:"Struct"`
	// Specifies whether to enable address book synchronization. If you omit this parameter, the original value is retained. For DingTalk and Lark, this switch controls the incremental synchronization of subsequent address book change events. For WeCom, enabling this switch for the first time triggers a full synchronization. To receive subsequent incremental events, you must configure address book callbacks. CustomSSO does not accept this field. You must use UpdateIdentityProviderSCIM.
	SyncEnabled *bool `json:"syncEnabled,omitempty" xml:"syncEnabled,omitempty"`
	// Only DingTalk and Lark support setting the synchronization scope. Omit this field for WeCom. If you omit this parameter or pass null during an update, the original scope is retained. Saving the scope does not automatically perform a full synchronization.
	SyncScope *UpdateIdentityProviderRequestBodySyncScope `json:"syncScope,omitempty" xml:"syncScope,omitempty" type:"Struct"`
}

func (s UpdateIdentityProviderRequestBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateIdentityProviderRequestBody) GoString() string {
	return s.String()
}

func (s *UpdateIdentityProviderRequestBody) GetLoginEnabled() *bool {
	return s.LoginEnabled
}

func (s *UpdateIdentityProviderRequestBody) GetMetadata() *UpdateIdentityProviderRequestBodyMetadata {
	return s.Metadata
}

func (s *UpdateIdentityProviderRequestBody) GetOidc() *UpdateIdentityProviderRequestBodyOidc {
	return s.Oidc
}

func (s *UpdateIdentityProviderRequestBody) GetProtocol() *string {
	return s.Protocol
}

func (s *UpdateIdentityProviderRequestBody) GetSaml() *UpdateIdentityProviderRequestBodySaml {
	return s.Saml
}

func (s *UpdateIdentityProviderRequestBody) GetSyncEnabled() *bool {
	return s.SyncEnabled
}

func (s *UpdateIdentityProviderRequestBody) GetSyncScope() *UpdateIdentityProviderRequestBodySyncScope {
	return s.SyncScope
}

func (s *UpdateIdentityProviderRequestBody) SetLoginEnabled(v bool) *UpdateIdentityProviderRequestBody {
	s.LoginEnabled = &v
	return s
}

func (s *UpdateIdentityProviderRequestBody) SetMetadata(v *UpdateIdentityProviderRequestBodyMetadata) *UpdateIdentityProviderRequestBody {
	s.Metadata = v
	return s
}

func (s *UpdateIdentityProviderRequestBody) SetOidc(v *UpdateIdentityProviderRequestBodyOidc) *UpdateIdentityProviderRequestBody {
	s.Oidc = v
	return s
}

func (s *UpdateIdentityProviderRequestBody) SetProtocol(v string) *UpdateIdentityProviderRequestBody {
	s.Protocol = &v
	return s
}

func (s *UpdateIdentityProviderRequestBody) SetSaml(v *UpdateIdentityProviderRequestBodySaml) *UpdateIdentityProviderRequestBody {
	s.Saml = v
	return s
}

func (s *UpdateIdentityProviderRequestBody) SetSyncEnabled(v bool) *UpdateIdentityProviderRequestBody {
	s.SyncEnabled = &v
	return s
}

func (s *UpdateIdentityProviderRequestBody) SetSyncScope(v *UpdateIdentityProviderRequestBodySyncScope) *UpdateIdentityProviderRequestBody {
	s.SyncScope = v
	return s
}

func (s *UpdateIdentityProviderRequestBody) Validate() error {
	if s.Metadata != nil {
		if err := s.Metadata.Validate(); err != nil {
			return err
		}
	}
	if s.Oidc != nil {
		if err := s.Oidc.Validate(); err != nil {
			return err
		}
	}
	if s.Saml != nil {
		if err := s.Saml.Validate(); err != nil {
			return err
		}
	}
	if s.SyncScope != nil {
		if err := s.SyncScope.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateIdentityProviderRequestBodyMetadata struct {
	// The AgentId on the details page of the WeCom self-built application. Pass it as a string. If you omit this parameter, the saved value is used.
	//
	// example:
	//
	// 1000001
	AgentId *string `json:"agentId,omitempty" xml:"agentId,omitempty"`
	// The Feishu App ID. It can be omitted during an update to retain the saved value. The merged Feishu configuration of the old and new values must contain this item.
	//
	// example:
	//
	// cli_exampleappid01
	AppId *string `json:"appId,omitempty" xml:"appId,omitempty"`
	// The DingTalk AppKey. It can be omitted during an update to retain the saved value. The merged DingTalk configuration of the old and new values must contain this item.
	//
	// example:
	//
	// dingexampleappkey01
	AppKey *string `json:"appKey,omitempty" xml:"appKey,omitempty"`
	// The vendor application secret. If omitted during an update, the saved value is retained. You can submit this field separately to update the secret. The explicit value cannot be empty. It is sensitive input and is not echoed in the response.
	//
	// example:
	//
	// example-app-secret
	AppSecret *string `json:"appSecret,omitempty" xml:"appSecret,omitempty"`
	// When you configure incremental synchronization, enter the token of the WeCom address book event receiving server to verify the callback signature. If you omit this parameter, the saved value is used. The response does not echo this value.
	//
	// example:
	//
	// example-callback-token
	CallbackToken *string `json:"callbackToken,omitempty" xml:"callbackToken,omitempty"`
	// The secret in "Management Tools > Address Book Synchronization" of WeCom. Configure it separately from the secret of the self-built application. If you omit this parameter, the saved value is used. The response does not echo this value.
	//
	// example:
	//
	// example-contact-sync-secret
	ContactSyncSecret *string `json:"contactSyncSecret,omitempty" xml:"contactSyncSecret,omitempty"`
	// The enterprise ID of DingTalk or WeCom. If you omit this parameter, the saved value is used. The merged configuration must include this field.
	//
	// example:
	//
	// dingexamplecorpid01
	CorpId *string `json:"corpId,omitempty" xml:"corpId,omitempty"`
	// When you configure incremental synchronization, enter the 43-character EncodingAESKey in the same server configuration to decrypt callback messages. If you omit this parameter, the saved value is used. The response does not echo this value.
	//
	// example:
	//
	// ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopq
	EncodingAesKey *string `json:"encodingAesKey,omitempty" xml:"encodingAesKey,omitempty"`
	// Required when synchronization is enabled for DingTalk and Feishu. It is sensitive input and is unrelated to the SCIM token.
	//
	// example:
	//
	// example-encrypt-key
	EncryptKey *string `json:"encryptKey,omitempty" xml:"encryptKey,omitempty"`
	// The HTTP or HTTPS base URL used to proxy WeCom API requests. Use HTTPS, such as https://proxy.example.com. Do not enter the address book callback path. If you omit this parameter, the saved value is used.
	//
	// example:
	//
	// https://proxy.example.com
	ProxyUrl *string `json:"proxyUrl,omitempty" xml:"proxyUrl,omitempty"`
	// Required when synchronization is enabled for DingTalk and Feishu. It is sensitive input and is unrelated to the SCIM token.
	//
	// example:
	//
	// example-verification-token
	VerificationToken *string `json:"verificationToken,omitempty" xml:"verificationToken,omitempty"`
}

func (s UpdateIdentityProviderRequestBodyMetadata) String() string {
	return dara.Prettify(s)
}

func (s UpdateIdentityProviderRequestBodyMetadata) GoString() string {
	return s.String()
}

func (s *UpdateIdentityProviderRequestBodyMetadata) GetAgentId() *string {
	return s.AgentId
}

func (s *UpdateIdentityProviderRequestBodyMetadata) GetAppId() *string {
	return s.AppId
}

func (s *UpdateIdentityProviderRequestBodyMetadata) GetAppKey() *string {
	return s.AppKey
}

func (s *UpdateIdentityProviderRequestBodyMetadata) GetAppSecret() *string {
	return s.AppSecret
}

func (s *UpdateIdentityProviderRequestBodyMetadata) GetCallbackToken() *string {
	return s.CallbackToken
}

func (s *UpdateIdentityProviderRequestBodyMetadata) GetContactSyncSecret() *string {
	return s.ContactSyncSecret
}

func (s *UpdateIdentityProviderRequestBodyMetadata) GetCorpId() *string {
	return s.CorpId
}

func (s *UpdateIdentityProviderRequestBodyMetadata) GetEncodingAesKey() *string {
	return s.EncodingAesKey
}

func (s *UpdateIdentityProviderRequestBodyMetadata) GetEncryptKey() *string {
	return s.EncryptKey
}

func (s *UpdateIdentityProviderRequestBodyMetadata) GetProxyUrl() *string {
	return s.ProxyUrl
}

func (s *UpdateIdentityProviderRequestBodyMetadata) GetVerificationToken() *string {
	return s.VerificationToken
}

func (s *UpdateIdentityProviderRequestBodyMetadata) SetAgentId(v string) *UpdateIdentityProviderRequestBodyMetadata {
	s.AgentId = &v
	return s
}

func (s *UpdateIdentityProviderRequestBodyMetadata) SetAppId(v string) *UpdateIdentityProviderRequestBodyMetadata {
	s.AppId = &v
	return s
}

func (s *UpdateIdentityProviderRequestBodyMetadata) SetAppKey(v string) *UpdateIdentityProviderRequestBodyMetadata {
	s.AppKey = &v
	return s
}

func (s *UpdateIdentityProviderRequestBodyMetadata) SetAppSecret(v string) *UpdateIdentityProviderRequestBodyMetadata {
	s.AppSecret = &v
	return s
}

func (s *UpdateIdentityProviderRequestBodyMetadata) SetCallbackToken(v string) *UpdateIdentityProviderRequestBodyMetadata {
	s.CallbackToken = &v
	return s
}

func (s *UpdateIdentityProviderRequestBodyMetadata) SetContactSyncSecret(v string) *UpdateIdentityProviderRequestBodyMetadata {
	s.ContactSyncSecret = &v
	return s
}

func (s *UpdateIdentityProviderRequestBodyMetadata) SetCorpId(v string) *UpdateIdentityProviderRequestBodyMetadata {
	s.CorpId = &v
	return s
}

func (s *UpdateIdentityProviderRequestBodyMetadata) SetEncodingAesKey(v string) *UpdateIdentityProviderRequestBodyMetadata {
	s.EncodingAesKey = &v
	return s
}

func (s *UpdateIdentityProviderRequestBodyMetadata) SetEncryptKey(v string) *UpdateIdentityProviderRequestBodyMetadata {
	s.EncryptKey = &v
	return s
}

func (s *UpdateIdentityProviderRequestBodyMetadata) SetProxyUrl(v string) *UpdateIdentityProviderRequestBodyMetadata {
	s.ProxyUrl = &v
	return s
}

func (s *UpdateIdentityProviderRequestBodyMetadata) SetVerificationToken(v string) *UpdateIdentityProviderRequestBodyMetadata {
	s.VerificationToken = &v
	return s
}

func (s *UpdateIdentityProviderRequestBodyMetadata) Validate() error {
	return dara.Validate(s)
}

type UpdateIdentityProviderRequestBodyOidc struct {
	// The authorization endpoint.
	//
	// example:
	//
	// https://idp.example.com/authorize
	AuthorizationEndpoint *string `json:"authorizationEndpoint,omitempty" xml:"authorizationEndpoint,omitempty"`
	// The client authentication method.
	//
	// example:
	//
	// client_secret_post
	ClientAuthMethod *string `json:"clientAuthMethod,omitempty" xml:"clientAuthMethod,omitempty"`
	// The client ID of the external IdP.
	//
	// example:
	//
	// example-client
	ClientId *string `json:"clientId,omitempty" xml:"clientId,omitempty"`
	// The external client private key.
	//
	// example:
	//
	// -----BEGIN PRIVATE KEY-----\nEXAMPLE_ONLY_REPLACE_WITH_YOUR_PKCS8_PRIVATE_KEY\n-----END PRIVATE KEY-----
	ClientPrivateKey *string `json:"clientPrivateKey,omitempty" xml:"clientPrivateKey,omitempty"`
	// The external client secret.
	//
	// example:
	//
	// example-client-secret-not-for-production
	ClientSecret *string `json:"clientSecret,omitempty" xml:"clientSecret,omitempty"`
	// The OIDC Discovery URL.
	//
	// example:
	//
	// https://idp.example.com/.well-known/openid-configuration
	DiscoveryEndpoint *string `json:"discoveryEndpoint,omitempty" xml:"discoveryEndpoint,omitempty"`
	// OIDC Issuer
	//
	// example:
	//
	// https://idp.example.com
	Issuer *string `json:"issuer,omitempty" xml:"issuer,omitempty"`
	// The JWKS URL.
	//
	// example:
	//
	// https://idp.example.com/jwks
	JwksUri *string `json:"jwksUri,omitempty" xml:"jwksUri,omitempty"`
	// Specifies whether to enable PKCE.
	//
	// example:
	//
	// true
	PkceRequired *bool `json:"pkceRequired,omitempty" xml:"pkceRequired,omitempty"`
	// OIDC Scopes
	//
	// example:
	//
	// ["openid","profile","email"]
	Scopes []*string `json:"scopes,omitempty" xml:"scopes,omitempty" type:"Repeated"`
	// The name of the ID token claim used to associate an OIDC logon user with an existing synchronized user. The value of this claim should be consistent with the externalId of the SCIM user. For example, Microsoft Entra ID can use oid and map the SCIM externalId to the objectId of the user.
	//
	// example:
	//
	// oid
	SsoMappingClaim *string `json:"ssoMappingClaim,omitempty" xml:"ssoMappingClaim,omitempty"`
	// The token endpoint.
	//
	// example:
	//
	// https://idp.example.com/token
	TokenEndpoint *string `json:"tokenEndpoint,omitempty" xml:"tokenEndpoint,omitempty"`
	// The UserInfo endpoint.
	//
	// example:
	//
	// https://idp.example.com/userinfo
	UserinfoEndpoint *string `json:"userinfoEndpoint,omitempty" xml:"userinfoEndpoint,omitempty"`
}

func (s UpdateIdentityProviderRequestBodyOidc) String() string {
	return dara.Prettify(s)
}

func (s UpdateIdentityProviderRequestBodyOidc) GoString() string {
	return s.String()
}

func (s *UpdateIdentityProviderRequestBodyOidc) GetAuthorizationEndpoint() *string {
	return s.AuthorizationEndpoint
}

func (s *UpdateIdentityProviderRequestBodyOidc) GetClientAuthMethod() *string {
	return s.ClientAuthMethod
}

func (s *UpdateIdentityProviderRequestBodyOidc) GetClientId() *string {
	return s.ClientId
}

func (s *UpdateIdentityProviderRequestBodyOidc) GetClientPrivateKey() *string {
	return s.ClientPrivateKey
}

func (s *UpdateIdentityProviderRequestBodyOidc) GetClientSecret() *string {
	return s.ClientSecret
}

func (s *UpdateIdentityProviderRequestBodyOidc) GetDiscoveryEndpoint() *string {
	return s.DiscoveryEndpoint
}

func (s *UpdateIdentityProviderRequestBodyOidc) GetIssuer() *string {
	return s.Issuer
}

func (s *UpdateIdentityProviderRequestBodyOidc) GetJwksUri() *string {
	return s.JwksUri
}

func (s *UpdateIdentityProviderRequestBodyOidc) GetPkceRequired() *bool {
	return s.PkceRequired
}

func (s *UpdateIdentityProviderRequestBodyOidc) GetScopes() []*string {
	return s.Scopes
}

func (s *UpdateIdentityProviderRequestBodyOidc) GetSsoMappingClaim() *string {
	return s.SsoMappingClaim
}

func (s *UpdateIdentityProviderRequestBodyOidc) GetTokenEndpoint() *string {
	return s.TokenEndpoint
}

func (s *UpdateIdentityProviderRequestBodyOidc) GetUserinfoEndpoint() *string {
	return s.UserinfoEndpoint
}

func (s *UpdateIdentityProviderRequestBodyOidc) SetAuthorizationEndpoint(v string) *UpdateIdentityProviderRequestBodyOidc {
	s.AuthorizationEndpoint = &v
	return s
}

func (s *UpdateIdentityProviderRequestBodyOidc) SetClientAuthMethod(v string) *UpdateIdentityProviderRequestBodyOidc {
	s.ClientAuthMethod = &v
	return s
}

func (s *UpdateIdentityProviderRequestBodyOidc) SetClientId(v string) *UpdateIdentityProviderRequestBodyOidc {
	s.ClientId = &v
	return s
}

func (s *UpdateIdentityProviderRequestBodyOidc) SetClientPrivateKey(v string) *UpdateIdentityProviderRequestBodyOidc {
	s.ClientPrivateKey = &v
	return s
}

func (s *UpdateIdentityProviderRequestBodyOidc) SetClientSecret(v string) *UpdateIdentityProviderRequestBodyOidc {
	s.ClientSecret = &v
	return s
}

func (s *UpdateIdentityProviderRequestBodyOidc) SetDiscoveryEndpoint(v string) *UpdateIdentityProviderRequestBodyOidc {
	s.DiscoveryEndpoint = &v
	return s
}

func (s *UpdateIdentityProviderRequestBodyOidc) SetIssuer(v string) *UpdateIdentityProviderRequestBodyOidc {
	s.Issuer = &v
	return s
}

func (s *UpdateIdentityProviderRequestBodyOidc) SetJwksUri(v string) *UpdateIdentityProviderRequestBodyOidc {
	s.JwksUri = &v
	return s
}

func (s *UpdateIdentityProviderRequestBodyOidc) SetPkceRequired(v bool) *UpdateIdentityProviderRequestBodyOidc {
	s.PkceRequired = &v
	return s
}

func (s *UpdateIdentityProviderRequestBodyOidc) SetScopes(v []*string) *UpdateIdentityProviderRequestBodyOidc {
	s.Scopes = v
	return s
}

func (s *UpdateIdentityProviderRequestBodyOidc) SetSsoMappingClaim(v string) *UpdateIdentityProviderRequestBodyOidc {
	s.SsoMappingClaim = &v
	return s
}

func (s *UpdateIdentityProviderRequestBodyOidc) SetTokenEndpoint(v string) *UpdateIdentityProviderRequestBodyOidc {
	s.TokenEndpoint = &v
	return s
}

func (s *UpdateIdentityProviderRequestBodyOidc) SetUserinfoEndpoint(v string) *UpdateIdentityProviderRequestBodyOidc {
	s.UserinfoEndpoint = &v
	return s
}

func (s *UpdateIdentityProviderRequestBodyOidc) Validate() error {
	return dara.Validate(s)
}

type UpdateIdentityProviderRequestBodySaml struct {
	// HTTP-Redirect or HTTP-POST. Required for manual entry. The query returns the short name.
	//
	// example:
	//
	// HTTP-Redirect
	BindingType *string `json:"bindingType,omitempty" xml:"bindingType,omitempty"`
	// Required for manual entry. It must be non-empty and contain up to 2,048 characters. The existing configuration does not support replacement. It is different from our entity ID queried by the SP.
	//
	// example:
	//
	// https://idp.example.com/entity
	EntityId *string `json:"entityId,omitempty" xml:"entityId,omitempty"`
	// Required for manual entry. It must be an absolute HTTPS URL and cannot contain user credentials or fragments.
	//
	// example:
	//
	// https://idp.example.com/sso
	LoginUrl *string `json:"loginUrl,omitempty" xml:"loginUrl,omitempty"`
	// The input is the XML text of a single IdP EntityDescriptor, with a maximum size of 1 MiB. It is not a URL or file path. It is mutually exclusive with the four manually entered fields. DTD and external entities are prohibited. If two SSO bindings are declared at the same time, HTTP-POST takes precedence.
	//
	// example:
	//
	// <EntityDescriptor xmlns="urn:oasis:names:tc:SAML:2.0:metadata" entityID="https://idp.example.com/entity"><IDPSSODescriptor protocolSupportEnumeration="urn:oasis:names:tc:SAML:2.0:protocol"><KeyDescriptor use="signing"><KeyInfo xmlns="http://www.w3.org/2000/09/xmldsig#"><X509Data><X509Certificate>MIICwDCCAaigAwIBAgIULlsHLfcADyBax5ZtFlj+YGzZVo0wDQYJKoZIhvcNAQELBQAwGjEYMBYGA1UEAwwPaWRwLmV4YW1wbGUuY29tMB4XDTI2MDEwMTAwMDAwMFoXDTM2MDEwMTAwMDAwMFowGjEYMBYGA1UEAwwPaWRwLmV4YW1wbGUuY29tMIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAto0DN0W1CrPRzK9QZ9A1aApb4Lg8oGlp2c0PbN3LokXe/HzwxCMXx65IDnrenttxzTwp9BgUnUN/3LRzWaOL2UQ/vNYNW9LFLkI1T64UPyI7eyi28YlALhb41xkYhEp7rz+MjqifBzVZeTDUxBYtbK2hAhbYEL1+udwsXEx0KB7xuQ/rbI2OKeqAEAD1tfYg7T/SM2wrXNYhx+o1HtchM4/0I8Okkk27JQ4y3ofzC5sTySmFF1Y7XcpSd+5WSyazedhkAieo8AB01DkJV6nnKfH8sH0EBsnH3FP8FhqCLrIeEkjX9B9OcIRLGjiZqx4u/ryW1QhMldnv+pFfNjWy/wIDAQABMA0GCSqGSIb3DQEBCwUAA4IBAQC1hSQG8AwtGOoX2gKBK4Hi5XBrBreij8WlLTUWld0FINQ0Rg84f/27CjDthywj6wgxCesCuOVFhpxQa1UacsP/Gcai1aKABtLWImcaWECRYK5gDkwhTMFKM9mXA26hH1l4v/UR2iTpEK9H78egC4W7bs2LDTpPryuaNKTqP2O0tMbNkAHB8yecz5LxHXnxadL9Egow25g2RClvpifWqDnuS9TSbKkIWLcPLjocJj2K9ILpBwhXiXi/BiSgyYTLiYvVvih9vX4s+hKGZNJc0j92YLiOHDF0XH1oxgdVjfTmRiedeb2VZJZElptD92z0AqFR7z2d5B+OqpPA2gjuMLV5</X509Certificate></X509Data></KeyInfo></KeyDescriptor><SingleSignOnService Binding="urn:oasis:names:tc:SAML:2.0:bindings:HTTP-Redirect" Location="https://idp.example.com/sso"/></IDPSSODescriptor></EntityDescriptor>
	MetadataXml *string `json:"metadataXml,omitempty" xml:"metadataXml,omitempty"`
	// Required for manual entry. It must be a non-empty array and use PEM X.509 certificate text. The current validity period is verified. Up to two certificates are allowed after deduplication.
	//
	// example:
	//
	// ["-----BEGIN CERTIFICATE-----\\nMIICwDCCAaigAwIBAgIULlsHLfcADyBax5ZtFlj+YGzZVo0wDQYJKoZIhvcNAQEL\\nBQAwGjEYMBYGA1UEAwwPaWRwLmV4YW1wbGUuY29tMB4XDTI2MDEwMTAwMDAwMFoX\\nDTM2MDEwMTAwMDAwMFowGjEYMBYGA1UEAwwPaWRwLmV4YW1wbGUuY29tMIIBIjAN\\nBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAto0DN0W1CrPRzK9QZ9A1aApb4Lg8\\noGlp2c0PbN3LokXe/HzwxCMXx65IDnrenttxzTwp9BgUnUN/3LRzWaOL2UQ/vNYN\\nW9LFLkI1T64UPyI7eyi28YlALhb41xkYhEp7rz+MjqifBzVZeTDUxBYtbK2hAhbY\\nEL1+udwsXEx0KB7xuQ/rbI2OKeqAEAD1tfYg7T/SM2wrXNYhx+o1HtchM4/0I8Ok\\nkk27JQ4y3ofzC5sTySmFF1Y7XcpSd+5WSyazedhkAieo8AB01DkJV6nnKfH8sH0E\\nBsnH3FP8FhqCLrIeEkjX9B9OcIRLGjiZqx4u/ryW1QhMldnv+pFfNjWy/wIDAQAB\\nMA0GCSqGSIb3DQEBCwUAA4IBAQC1hSQG8AwtGOoX2gKBK4Hi5XBrBreij8WlLTUW\\nld0FINQ0Rg84f/27CjDthywj6wgxCesCuOVFhpxQa1UacsP/Gcai1aKABtLWImca\\nWECRYK5gDkwhTMFKM9mXA26hH1l4v/UR2iTpEK9H78egC4W7bs2LDTpPryuaNKTq\\nP2O0tMbNkAHB8yecz5LxHXnxadL9Egow25g2RClvpifWqDnuS9TSbKkIWLcPLjoc\\nJj2K9ILpBwhXiXi/BiSgyYTLiYvVvih9vX4s+hKGZNJc0j92YLiOHDF0XH1oxgdV\\njfTmRiedeb2VZJZElptD92z0AqFR7z2d5B+OqpPA2gjuMLV5\\n-----END CERTIFICATE-----"]
	X509Certificates []*string `json:"x509Certificates,omitempty" xml:"x509Certificates,omitempty" type:"Repeated"`
}

func (s UpdateIdentityProviderRequestBodySaml) String() string {
	return dara.Prettify(s)
}

func (s UpdateIdentityProviderRequestBodySaml) GoString() string {
	return s.String()
}

func (s *UpdateIdentityProviderRequestBodySaml) GetBindingType() *string {
	return s.BindingType
}

func (s *UpdateIdentityProviderRequestBodySaml) GetEntityId() *string {
	return s.EntityId
}

func (s *UpdateIdentityProviderRequestBodySaml) GetLoginUrl() *string {
	return s.LoginUrl
}

func (s *UpdateIdentityProviderRequestBodySaml) GetMetadataXml() *string {
	return s.MetadataXml
}

func (s *UpdateIdentityProviderRequestBodySaml) GetX509Certificates() []*string {
	return s.X509Certificates
}

func (s *UpdateIdentityProviderRequestBodySaml) SetBindingType(v string) *UpdateIdentityProviderRequestBodySaml {
	s.BindingType = &v
	return s
}

func (s *UpdateIdentityProviderRequestBodySaml) SetEntityId(v string) *UpdateIdentityProviderRequestBodySaml {
	s.EntityId = &v
	return s
}

func (s *UpdateIdentityProviderRequestBodySaml) SetLoginUrl(v string) *UpdateIdentityProviderRequestBodySaml {
	s.LoginUrl = &v
	return s
}

func (s *UpdateIdentityProviderRequestBodySaml) SetMetadataXml(v string) *UpdateIdentityProviderRequestBodySaml {
	s.MetadataXml = &v
	return s
}

func (s *UpdateIdentityProviderRequestBodySaml) SetX509Certificates(v []*string) *UpdateIdentityProviderRequestBodySaml {
	s.X509Certificates = v
	return s
}

func (s *UpdateIdentityProviderRequestBodySaml) Validate() error {
	return dara.Validate(s)
}

type UpdateIdentityProviderRequestBodySyncScope struct {
	// For SelectedDepartments, it must contain at least one non-empty department ID, which should be obtained from ListIdentityProviderDepartments. For AllAuthorized, pass an empty array or omit it.
	//
	// example:
	//
	// ["10001"]
	DepartmentIds []*string `json:"departmentIds,omitempty" xml:"departmentIds,omitempty" type:"Repeated"`
	// AllAuthorized: the full authorization scope, which is limited by the application address book authorization. SelectedDepartments: the selected departments and all their sub-departments. When explicitly submitting syncScope, you must provide a valid mode, which is verified by the backend.
	//
	// example:
	//
	// SelectedDepartments
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
}

func (s UpdateIdentityProviderRequestBodySyncScope) String() string {
	return dara.Prettify(s)
}

func (s UpdateIdentityProviderRequestBodySyncScope) GoString() string {
	return s.String()
}

func (s *UpdateIdentityProviderRequestBodySyncScope) GetDepartmentIds() []*string {
	return s.DepartmentIds
}

func (s *UpdateIdentityProviderRequestBodySyncScope) GetMode() *string {
	return s.Mode
}

func (s *UpdateIdentityProviderRequestBodySyncScope) SetDepartmentIds(v []*string) *UpdateIdentityProviderRequestBodySyncScope {
	s.DepartmentIds = v
	return s
}

func (s *UpdateIdentityProviderRequestBodySyncScope) SetMode(v string) *UpdateIdentityProviderRequestBodySyncScope {
	s.Mode = &v
	return s
}

func (s *UpdateIdentityProviderRequestBodySyncScope) Validate() error {
	return dara.Validate(s)
}
