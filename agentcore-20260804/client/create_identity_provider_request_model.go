// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateIdentityProviderRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *CreateIdentityProviderRequestBody) *CreateIdentityProviderRequest
	GetBody() *CreateIdentityProviderRequestBody
}

type CreateIdentityProviderRequest struct {
	// The request body for binding an external identity provider.
	Body *CreateIdentityProviderRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
}

func (s CreateIdentityProviderRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateIdentityProviderRequest) GoString() string {
	return s.String()
}

func (s *CreateIdentityProviderRequest) GetBody() *CreateIdentityProviderRequestBody {
	return s.Body
}

func (s *CreateIdentityProviderRequest) SetBody(v *CreateIdentityProviderRequestBody) *CreateIdentityProviderRequest {
	s.Body = v
	return s
}

func (s *CreateIdentityProviderRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateIdentityProviderRequestBody struct {
	// The type of the external identity provider. Valid values: DingTalk and Feishu.
	//
	// This parameter is required.
	//
	// example:
	//
	// DingTalk
	IdentityProviderType *string `json:"identityProviderType,omitempty" xml:"identityProviderType,omitempty"`
	// Specifies whether to allow workspace users to log on through the external identity provider.
	LoginEnabled *bool `json:"loginEnabled,omitempty" xml:"loginEnabled,omitempty"`
	// The application configuration of the external identity provider. When binding DingTalk, you must provide appKey, appSecret, and corpId. When binding Lark, you must provide appId and appSecret.
	Metadata *CreateIdentityProviderRequestBodyMetadata `json:"metadata,omitempty" xml:"metadata,omitempty" type:"Struct"`
	// Specifies whether to enable organization member synchronization. When enabled, organization members are synchronized as workspace users by the external identity provider.
	SyncEnabled *bool `json:"syncEnabled,omitempty" xml:"syncEnabled,omitempty"`
	// Controls the initial synchronization when DingTalk or Lark is bound. If omitted or set to null, the default value is true. If set to false, only the configuration is saved, and synchronization is explicitly triggered later. CustomSSO does not use the vendor pull channel.
	SyncOnBind *bool `json:"syncOnBind,omitempty" xml:"syncOnBind,omitempty"`
	// Follows the department-based synchronization scope definition. If omitted during creation, the default value is AllAuthorized. The initial vendor synchronization is determined by syncOnBind. If omitted or set to null during an update, the original value is retained. Updating and saving the scope does not automatically trigger a full synchronization.
	SyncScope *CreateIdentityProviderRequestBodySyncScope `json:"syncScope,omitempty" xml:"syncScope,omitempty" type:"Struct"`
}

func (s CreateIdentityProviderRequestBody) String() string {
	return dara.Prettify(s)
}

func (s CreateIdentityProviderRequestBody) GoString() string {
	return s.String()
}

func (s *CreateIdentityProviderRequestBody) GetIdentityProviderType() *string {
	return s.IdentityProviderType
}

func (s *CreateIdentityProviderRequestBody) GetLoginEnabled() *bool {
	return s.LoginEnabled
}

func (s *CreateIdentityProviderRequestBody) GetMetadata() *CreateIdentityProviderRequestBodyMetadata {
	return s.Metadata
}

func (s *CreateIdentityProviderRequestBody) GetSyncEnabled() *bool {
	return s.SyncEnabled
}

func (s *CreateIdentityProviderRequestBody) GetSyncOnBind() *bool {
	return s.SyncOnBind
}

func (s *CreateIdentityProviderRequestBody) GetSyncScope() *CreateIdentityProviderRequestBodySyncScope {
	return s.SyncScope
}

func (s *CreateIdentityProviderRequestBody) SetIdentityProviderType(v string) *CreateIdentityProviderRequestBody {
	s.IdentityProviderType = &v
	return s
}

func (s *CreateIdentityProviderRequestBody) SetLoginEnabled(v bool) *CreateIdentityProviderRequestBody {
	s.LoginEnabled = &v
	return s
}

func (s *CreateIdentityProviderRequestBody) SetMetadata(v *CreateIdentityProviderRequestBodyMetadata) *CreateIdentityProviderRequestBody {
	s.Metadata = v
	return s
}

func (s *CreateIdentityProviderRequestBody) SetSyncEnabled(v bool) *CreateIdentityProviderRequestBody {
	s.SyncEnabled = &v
	return s
}

func (s *CreateIdentityProviderRequestBody) SetSyncOnBind(v bool) *CreateIdentityProviderRequestBody {
	s.SyncOnBind = &v
	return s
}

func (s *CreateIdentityProviderRequestBody) SetSyncScope(v *CreateIdentityProviderRequestBodySyncScope) *CreateIdentityProviderRequestBody {
	s.SyncScope = v
	return s
}

func (s *CreateIdentityProviderRequestBody) Validate() error {
	if s.Metadata != nil {
		if err := s.Metadata.Validate(); err != nil {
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

type CreateIdentityProviderRequestBodyMetadata struct {
	// The identifier of the custom application used by WeCom. This parameter is required when creating a WeCom binding.
	//
	// example:
	//
	// 1000001
	AgentId *string `json:"agentId,omitempty" xml:"agentId,omitempty"`
	// The App ID of the Lark application. This parameter is required when the binding type is Feishu.
	//
	// example:
	//
	// cli_exampleappid01
	AppId *string `json:"appId,omitempty" xml:"appId,omitempty"`
	// The AppKey of the DingTalk application. This parameter is required when the binding type is DingTalk.
	//
	// example:
	//
	// dingexampleappkey01
	AppKey *string `json:"appKey,omitempty" xml:"appKey,omitempty"`
	// Required. The secret of the external identity provider application. This parameter is used only for writing and is not returned by query operations.
	//
	// example:
	//
	// example-app-secret
	AppSecret *string `json:"appSecret,omitempty" xml:"appSecret,omitempty"`
	// The signature verification token for the WeCom address book event server. This parameter is required when WeCom incremental synchronization is enabled. This is a sensitive input and is not echoed in the response.
	//
	// example:
	//
	// example-callback-token
	CallbackToken *string `json:"callbackToken,omitempty" xml:"callbackToken,omitempty"`
	// The secret for WeCom address book synchronization. This parameter is required when creating a WeCom binding. This is a sensitive input and is not echoed in the response.
	//
	// example:
	//
	// example-contact-sync-secret
	ContactSyncSecret *string `json:"contactSyncSecret,omitempty" xml:"contactSyncSecret,omitempty"`
	// The CorpId of the DingTalk enterprise. This parameter is required when the binding type is DingTalk.
	//
	// example:
	//
	// dingexamplecorpid01
	CorpId *string `json:"corpId,omitempty" xml:"corpId,omitempty"`
	// The 43-character message encryption key for the WeCom address book event server. This parameter is required when WeCom incremental synchronization is enabled. This is a sensitive input and is not echoed in the response.
	//
	// example:
	//
	// ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopq
	EncodingAesKey *string `json:"encodingAesKey,omitempty" xml:"encodingAesKey,omitempty"`
	// The data encryption key for event subscription. The value must be consistent with the configuration in the external identity provider application. This parameter is used only for writing and is not returned by query operations.
	//
	// example:
	//
	// example-encrypt-key
	EncryptKey *string `json:"encryptKey,omitempty" xml:"encryptKey,omitempty"`
	// The HTTP or HTTPS address of the customer-built proxy used to call the WeCom API. This parameter is required when creating a WeCom binding.
	//
	// example:
	//
	// https://proxy.example.com
	ProxyUrl *string `json:"proxyUrl,omitempty" xml:"proxyUrl,omitempty"`
	// The verification token for event subscription. The value must be consistent with the configuration in the external identity provider application. This parameter is used only for writing and is not returned by query operations.
	//
	// example:
	//
	// example-verification-token
	VerificationToken *string `json:"verificationToken,omitempty" xml:"verificationToken,omitempty"`
}

func (s CreateIdentityProviderRequestBodyMetadata) String() string {
	return dara.Prettify(s)
}

func (s CreateIdentityProviderRequestBodyMetadata) GoString() string {
	return s.String()
}

func (s *CreateIdentityProviderRequestBodyMetadata) GetAgentId() *string {
	return s.AgentId
}

func (s *CreateIdentityProviderRequestBodyMetadata) GetAppId() *string {
	return s.AppId
}

func (s *CreateIdentityProviderRequestBodyMetadata) GetAppKey() *string {
	return s.AppKey
}

func (s *CreateIdentityProviderRequestBodyMetadata) GetAppSecret() *string {
	return s.AppSecret
}

func (s *CreateIdentityProviderRequestBodyMetadata) GetCallbackToken() *string {
	return s.CallbackToken
}

func (s *CreateIdentityProviderRequestBodyMetadata) GetContactSyncSecret() *string {
	return s.ContactSyncSecret
}

func (s *CreateIdentityProviderRequestBodyMetadata) GetCorpId() *string {
	return s.CorpId
}

func (s *CreateIdentityProviderRequestBodyMetadata) GetEncodingAesKey() *string {
	return s.EncodingAesKey
}

func (s *CreateIdentityProviderRequestBodyMetadata) GetEncryptKey() *string {
	return s.EncryptKey
}

func (s *CreateIdentityProviderRequestBodyMetadata) GetProxyUrl() *string {
	return s.ProxyUrl
}

func (s *CreateIdentityProviderRequestBodyMetadata) GetVerificationToken() *string {
	return s.VerificationToken
}

func (s *CreateIdentityProviderRequestBodyMetadata) SetAgentId(v string) *CreateIdentityProviderRequestBodyMetadata {
	s.AgentId = &v
	return s
}

func (s *CreateIdentityProviderRequestBodyMetadata) SetAppId(v string) *CreateIdentityProviderRequestBodyMetadata {
	s.AppId = &v
	return s
}

func (s *CreateIdentityProviderRequestBodyMetadata) SetAppKey(v string) *CreateIdentityProviderRequestBodyMetadata {
	s.AppKey = &v
	return s
}

func (s *CreateIdentityProviderRequestBodyMetadata) SetAppSecret(v string) *CreateIdentityProviderRequestBodyMetadata {
	s.AppSecret = &v
	return s
}

func (s *CreateIdentityProviderRequestBodyMetadata) SetCallbackToken(v string) *CreateIdentityProviderRequestBodyMetadata {
	s.CallbackToken = &v
	return s
}

func (s *CreateIdentityProviderRequestBodyMetadata) SetContactSyncSecret(v string) *CreateIdentityProviderRequestBodyMetadata {
	s.ContactSyncSecret = &v
	return s
}

func (s *CreateIdentityProviderRequestBodyMetadata) SetCorpId(v string) *CreateIdentityProviderRequestBodyMetadata {
	s.CorpId = &v
	return s
}

func (s *CreateIdentityProviderRequestBodyMetadata) SetEncodingAesKey(v string) *CreateIdentityProviderRequestBodyMetadata {
	s.EncodingAesKey = &v
	return s
}

func (s *CreateIdentityProviderRequestBodyMetadata) SetEncryptKey(v string) *CreateIdentityProviderRequestBodyMetadata {
	s.EncryptKey = &v
	return s
}

func (s *CreateIdentityProviderRequestBodyMetadata) SetProxyUrl(v string) *CreateIdentityProviderRequestBodyMetadata {
	s.ProxyUrl = &v
	return s
}

func (s *CreateIdentityProviderRequestBodyMetadata) SetVerificationToken(v string) *CreateIdentityProviderRequestBodyMetadata {
	s.VerificationToken = &v
	return s
}

func (s *CreateIdentityProviderRequestBodyMetadata) Validate() error {
	return dara.Validate(s)
}

type CreateIdentityProviderRequestBodySyncScope struct {
	// When the mode is SelectedDepartments, the list must contain at least one non-empty department ID, which should be obtained from ListIdentityProviderDepartments. When the mode is AllAuthorized, pass an empty array or omit this parameter.
	//
	// example:
	//
	// ["10001"]
	DepartmentIds []*string `json:"departmentIds,omitempty" xml:"departmentIds,omitempty" type:"Repeated"`
	// AllAuthorized: the full authorized scope, which is limited by the application address book authorization. SelectedDepartments: the selected departments and all their sub-departments. When explicitly submitting syncScope, you must provide a valid mode, which is verified by the backend.
	//
	// example:
	//
	// SelectedDepartments
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
}

func (s CreateIdentityProviderRequestBodySyncScope) String() string {
	return dara.Prettify(s)
}

func (s CreateIdentityProviderRequestBodySyncScope) GoString() string {
	return s.String()
}

func (s *CreateIdentityProviderRequestBodySyncScope) GetDepartmentIds() []*string {
	return s.DepartmentIds
}

func (s *CreateIdentityProviderRequestBodySyncScope) GetMode() *string {
	return s.Mode
}

func (s *CreateIdentityProviderRequestBodySyncScope) SetDepartmentIds(v []*string) *CreateIdentityProviderRequestBodySyncScope {
	s.DepartmentIds = v
	return s
}

func (s *CreateIdentityProviderRequestBodySyncScope) SetMode(v string) *CreateIdentityProviderRequestBodySyncScope {
	s.Mode = &v
	return s
}

func (s *CreateIdentityProviderRequestBodySyncScope) Validate() error {
	return dara.Validate(s)
}
