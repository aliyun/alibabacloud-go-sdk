// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSingleSendMailShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccountName(v string) *SingleSendMailShrinkRequest
	GetAccountName() *string
	SetAddressType(v int32) *SingleSendMailShrinkRequest
	GetAddressType() *int32
	SetAttachments(v []*SingleSendMailShrinkRequestAttachments) *SingleSendMailShrinkRequest
	GetAttachments() []*SingleSendMailShrinkRequestAttachments
	SetBccAddress(v string) *SingleSendMailShrinkRequest
	GetBccAddress() *string
	SetClickTrace(v string) *SingleSendMailShrinkRequest
	GetClickTrace() *string
	SetDomainAuth(v bool) *SingleSendMailShrinkRequest
	GetDomainAuth() *bool
	SetFromAlias(v string) *SingleSendMailShrinkRequest
	GetFromAlias() *string
	SetHeaders(v string) *SingleSendMailShrinkRequest
	GetHeaders() *string
	SetHtmlBody(v string) *SingleSendMailShrinkRequest
	GetHtmlBody() *string
	SetIpPoolId(v string) *SingleSendMailShrinkRequest
	GetIpPoolId() *string
	SetOwnerId(v int64) *SingleSendMailShrinkRequest
	GetOwnerId() *int64
	SetReplyAddress(v string) *SingleSendMailShrinkRequest
	GetReplyAddress() *string
	SetReplyAddressAlias(v string) *SingleSendMailShrinkRequest
	GetReplyAddressAlias() *string
	SetReplyToAddress(v bool) *SingleSendMailShrinkRequest
	GetReplyToAddress() *bool
	SetResourceOwnerAccount(v string) *SingleSendMailShrinkRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *SingleSendMailShrinkRequest
	GetResourceOwnerId() *int64
	SetSubject(v string) *SingleSendMailShrinkRequest
	GetSubject() *string
	SetTagName(v string) *SingleSendMailShrinkRequest
	GetTagName() *string
	SetTemplateShrink(v string) *SingleSendMailShrinkRequest
	GetTemplateShrink() *string
	SetTextBody(v string) *SingleSendMailShrinkRequest
	GetTextBody() *string
	SetToAddress(v string) *SingleSendMailShrinkRequest
	GetToAddress() *string
	SetUnSubscribeFilterLevel(v string) *SingleSendMailShrinkRequest
	GetUnSubscribeFilterLevel() *string
	SetUnSubscribeLinkType(v string) *SingleSendMailShrinkRequest
	GetUnSubscribeLinkType() *string
}

type SingleSendMailShrinkRequest struct {
	// The sender address configured in the console.
	//
	// This parameter is required.
	//
	// example:
	//
	// test***@example.net
	AccountName *string `json:"AccountName,omitempty" xml:"AccountName,omitempty"`
	// The address type. Valid values:
	//
	// - 0: random account
	//
	// - 1: sender address
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	AddressType *int32 `json:"AddressType,omitempty" xml:"AddressType,omitempty"`
	// Supported only by the new SDK version. OpenAPI and signature mechanisms are not supported. For more information, see [How do I send emails with attachments by using the SDK?](https://help.aliyun.com/document_detail/2937843.html).
	Attachments []*SingleSendMailShrinkRequestAttachments `json:"Attachments,omitempty" xml:"Attachments,omitempty" type:"Repeated"`
	// - The list of blind carbon copy (BCC) recipients for the email.
	//
	// - The system sends a copy with the same content as the main email to each BCC address. The BCC information is invisible to all recipients, including ToAddress and BccAddress.
	//
	// - To protect the privacy of BCC recipients, email tracking features are disabled by default for emails sent to BCC recipients. This means that the system does not record behavioral data such as open rates and click-through rates for BCC emails. However, the billing for the sending volume, sending details, and sending status statistics are the same as those for normal emails.
	//
	// - You can specify up to two BCC recipients for each sending task.
	//
	// Note: The SingleSendMail operation does not have a Cc field. If you need to use CC, use the SMTP sending method.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 1@example.com,2@example.com
	BccAddress *string `json:"BccAddress,omitempty" xml:"BccAddress,omitempty"`
	// Specifies whether to enable the data tracking feature. Valid values:
	//
	// - 1: Enables the data tracking feature.
	//
	// - 0: Disables the data tracking feature. This is the default value.
	//
	// example:
	//
	// 0
	ClickTrace *string `json:"ClickTrace,omitempty" xml:"ClickTrace,omitempty"`
	// Specifies whether to enable domain-level authentication. Valid values:
	//
	// - true
	//
	// - false
	//
	// This parameter is used only for domain-level authentication. Ignore this parameter for sender address-level authentication.
	//
	// 1. Create the domain-auth-created-by-system@example.com address in the console. Keep the prefix before @ fixed and use your own domain name as the suffix.
	//
	// 2.
	//
	// **API scenario**
	//
	// Set AccountName to the custom sender address of the domain name. The recipient sees the custom sender address as the sender.
	//
	// **SMTP scenario**
	//
	// a. Call the ModifyPWByDomain operation to set the domain name password.
	//
	// b. Use the domain name and the set password for authentication. Pass the custom address, such as user@example.com, as the actual sender mailfrom. The recipient sees user@example.com as the sender.
	//
	// example:
	//
	// true
	DomainAuth *bool `json:"DomainAuth,omitempty" xml:"DomainAuth,omitempty"`
	// The sender alias. The alias must be less than 15 characters in length.
	//
	// For example, if the sender alias is set to "Jane" and the sender address is test***@example.net, the recipient sees the sender address as "Jane" test***@example.net.
	//
	// example:
	//
	// Jane
	FromAlias *string `json:"FromAlias,omitempty" xml:"FromAlias,omitempty"`
	// The email header settings.
	//
	// Both standard and non-standard fields must comply with the syntax requirements for headers in the standard. You can pass up to 10 headers through the headers field when sending emails by calling API operations. Headers that exceed the limit are ignored. SMTP has no limit.
	//
	// 1. Standard fields: Message-ID, List-Unsubscribe, and List-Unsubscribe-Post. Standard fields overwrite the original values in the email header.
	//
	// 2. Non-standard fields: case-insensitive.
	//
	// a. Fields that start with X-User-: not pushed to EventBridge (EB) or Message Service (MNS). This is required only for API operations. SMTP allows any custom fields.
	//
	// b. Fields that start with X-User-Notify-: pushed to EB and MNS. Supported by both API operations and SMTP.
	//
	// When pushed to EB or MNS, the header field contains these fields.
	//
	// example:
	//
	// {
	//
	//       "Message-ID": "<d52ce63e-a0d5-4f95-b6a9-e1256a44f5fb@example.net>",
	//
	//       "X-User-UID1": "UID-1-000001",
	//
	//       "X-User-UID2": "UID-2-000001",
	//
	//       "X-User-Notify-UID1": "UID-3-000001",
	//
	//       "X-User-Notify-UID2": "UID-4-000001"
	//
	//
	//
	// }
	Headers *string `json:"Headers,omitempty" xml:"Headers,omitempty"`
	// The HTML body of the email.
	//
	// Note:
	//
	// 1. If TemplateId is specified, this parameter is optional. If both are specified, the template body is used.
	//
	// 2. If TemplateId is not specified, you must specify either HtmlBody or TextBody based on the email content type.
	//
	// - The size limit for URL parameters is approximately 80 KB.
	//
	// - The size limit for body parameters in the new SDK version is approximately 8 MB. This applies to Java SDK 1.4.0 and later, Python 3 SDK 1.4.0 and later, and PHP SDK 1.4.0 and later.
	//
	// example:
	//
	// body
	HtmlBody *string `json:"HtmlBody,omitempty" xml:"HtmlBody,omitempty"`
	// The ID of the independent IP address pool. Users who have purchased independent IP addresses can use this parameter to specify the outbound IP address for the current email sending task. For more information, see [Independent IP addresses](https://help.aliyun.com/document_detail/2932088.html).
	//
	// example:
	//
	// e4xxxxxe-4xx0-4xx3-8xxa-74cxxxxx1cef
	IpPoolId *string `json:"IpPoolId,omitempty" xml:"IpPoolId,omitempty"`
	OwnerId  *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The reply-to address.
	//
	// example:
	//
	// test2***@example.net
	ReplyAddress *string `json:"ReplyAddress,omitempty" xml:"ReplyAddress,omitempty"`
	// The alias of the reply-to address.
	//
	// example:
	//
	// Jane
	ReplyAddressAlias *string `json:"ReplyAddressAlias,omitempty" xml:"ReplyAddressAlias,omitempty"`
	// Specifies whether to enable the reply-to address configured in the console. The reply-to address must be verified. Valid values: true and false.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	ReplyToAddress       *bool   `json:"ReplyToAddress,omitempty" xml:"ReplyToAddress,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The subject of the email. The subject can be up to 256 characters in length.
	//
	// example:
	//
	// Subject
	Subject *string `json:"Subject,omitempty" xml:"Subject,omitempty"`
	// The tag created in the DirectMail console to classify sent email batches. You can use tags to query the sending status of each email batch. If the email tracking feature is enabled, a tag is required for sending emails. The tag must be 1 to 128 characters in length and can contain letters, digits, underscores (_), and hyphens (-).
	//
	// example:
	//
	// test
	TagName *string `json:"TagName,omitempty" xml:"TagName,omitempty"`
	// The template information for sending emails.
	//
	// When a template is used for sending, the values of Subject, HtmlBody, and TextBody are ignored.
	TemplateShrink *string `json:"Template,omitempty" xml:"Template,omitempty"`
	// The text body of the email.
	//
	// Note:
	//
	// 1. If TemplateId is specified, this parameter is optional. If both are specified, the template body is used.
	//
	// 2. If TemplateId is not specified, you must specify either HtmlBody or TextBody based on the email content type.
	//
	// - The size limit for URL parameters is approximately 80 KB.
	//
	// - The size limit for body parameters in the new SDK version is approximately 8 MB. This applies to Java SDK 1.4.0 and later, Python 3 SDK 1.4.0 and later, and PHP SDK 1.4.0 and later.
	//
	// example:
	//
	// body
	TextBody *string `json:"TextBody,omitempty" xml:"TextBody,omitempty"`
	// The recipient addresses. You can separate multiple email addresses with commas (,). A maximum of 100 addresses are supported, including email groups.
	//
	// This parameter is required.
	//
	// example:
	//
	// test1***@example.net
	ToAddress *string `json:"ToAddress,omitempty" xml:"ToAddress,omitempty"`
	// The filtering level. For more information, see [Unsubscribe link generation and filtering mechanism](https://help.aliyun.com/document_detail/2689048.html). Valid values:
	//
	// - disabled: no filtering
	//
	// - default: uses the default policy. Batch addresses are filtered at the sender address level.
	//
	// - mailfrom: filtered at the sender address level
	//
	// - mailfrom_domain: filtered at the sender domain name level
	//
	// - edm_id: filtered at the account level
	//
	// example:
	//
	// mailfrom_domain
	UnSubscribeFilterLevel *string `json:"UnSubscribeFilterLevel,omitempty" xml:"UnSubscribeFilterLevel,omitempty"`
	// The type of the unsubscribe link. Valid values:
	//
	// - disabled: does not generate an unsubscribe link
	//
	// - default: uses the default policy. An unsubscribe link is generated when a batch sender address sends emails to specific domain names, such as those containing the keywords "gmail", "yahoo", "google", "aol.com", "hotmail", "outlook", and "ymail.com". For more information, see [Unsubscribe link generation and filtering mechanism](https://help.aliyun.com/document_detail/2689048.html). The display language is automatically identified based on the recipient\"s browser settings.
	//
	// example:
	//
	// default
	UnSubscribeLinkType *string `json:"UnSubscribeLinkType,omitempty" xml:"UnSubscribeLinkType,omitempty"`
}

func (s SingleSendMailShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SingleSendMailShrinkRequest) GoString() string {
	return s.String()
}

func (s *SingleSendMailShrinkRequest) GetAccountName() *string {
	return s.AccountName
}

func (s *SingleSendMailShrinkRequest) GetAddressType() *int32 {
	return s.AddressType
}

func (s *SingleSendMailShrinkRequest) GetAttachments() []*SingleSendMailShrinkRequestAttachments {
	return s.Attachments
}

func (s *SingleSendMailShrinkRequest) GetBccAddress() *string {
	return s.BccAddress
}

func (s *SingleSendMailShrinkRequest) GetClickTrace() *string {
	return s.ClickTrace
}

func (s *SingleSendMailShrinkRequest) GetDomainAuth() *bool {
	return s.DomainAuth
}

func (s *SingleSendMailShrinkRequest) GetFromAlias() *string {
	return s.FromAlias
}

func (s *SingleSendMailShrinkRequest) GetHeaders() *string {
	return s.Headers
}

func (s *SingleSendMailShrinkRequest) GetHtmlBody() *string {
	return s.HtmlBody
}

func (s *SingleSendMailShrinkRequest) GetIpPoolId() *string {
	return s.IpPoolId
}

func (s *SingleSendMailShrinkRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *SingleSendMailShrinkRequest) GetReplyAddress() *string {
	return s.ReplyAddress
}

func (s *SingleSendMailShrinkRequest) GetReplyAddressAlias() *string {
	return s.ReplyAddressAlias
}

func (s *SingleSendMailShrinkRequest) GetReplyToAddress() *bool {
	return s.ReplyToAddress
}

func (s *SingleSendMailShrinkRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *SingleSendMailShrinkRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *SingleSendMailShrinkRequest) GetSubject() *string {
	return s.Subject
}

func (s *SingleSendMailShrinkRequest) GetTagName() *string {
	return s.TagName
}

func (s *SingleSendMailShrinkRequest) GetTemplateShrink() *string {
	return s.TemplateShrink
}

func (s *SingleSendMailShrinkRequest) GetTextBody() *string {
	return s.TextBody
}

func (s *SingleSendMailShrinkRequest) GetToAddress() *string {
	return s.ToAddress
}

func (s *SingleSendMailShrinkRequest) GetUnSubscribeFilterLevel() *string {
	return s.UnSubscribeFilterLevel
}

func (s *SingleSendMailShrinkRequest) GetUnSubscribeLinkType() *string {
	return s.UnSubscribeLinkType
}

func (s *SingleSendMailShrinkRequest) SetAccountName(v string) *SingleSendMailShrinkRequest {
	s.AccountName = &v
	return s
}

func (s *SingleSendMailShrinkRequest) SetAddressType(v int32) *SingleSendMailShrinkRequest {
	s.AddressType = &v
	return s
}

func (s *SingleSendMailShrinkRequest) SetAttachments(v []*SingleSendMailShrinkRequestAttachments) *SingleSendMailShrinkRequest {
	s.Attachments = v
	return s
}

func (s *SingleSendMailShrinkRequest) SetBccAddress(v string) *SingleSendMailShrinkRequest {
	s.BccAddress = &v
	return s
}

func (s *SingleSendMailShrinkRequest) SetClickTrace(v string) *SingleSendMailShrinkRequest {
	s.ClickTrace = &v
	return s
}

func (s *SingleSendMailShrinkRequest) SetDomainAuth(v bool) *SingleSendMailShrinkRequest {
	s.DomainAuth = &v
	return s
}

func (s *SingleSendMailShrinkRequest) SetFromAlias(v string) *SingleSendMailShrinkRequest {
	s.FromAlias = &v
	return s
}

func (s *SingleSendMailShrinkRequest) SetHeaders(v string) *SingleSendMailShrinkRequest {
	s.Headers = &v
	return s
}

func (s *SingleSendMailShrinkRequest) SetHtmlBody(v string) *SingleSendMailShrinkRequest {
	s.HtmlBody = &v
	return s
}

func (s *SingleSendMailShrinkRequest) SetIpPoolId(v string) *SingleSendMailShrinkRequest {
	s.IpPoolId = &v
	return s
}

func (s *SingleSendMailShrinkRequest) SetOwnerId(v int64) *SingleSendMailShrinkRequest {
	s.OwnerId = &v
	return s
}

func (s *SingleSendMailShrinkRequest) SetReplyAddress(v string) *SingleSendMailShrinkRequest {
	s.ReplyAddress = &v
	return s
}

func (s *SingleSendMailShrinkRequest) SetReplyAddressAlias(v string) *SingleSendMailShrinkRequest {
	s.ReplyAddressAlias = &v
	return s
}

func (s *SingleSendMailShrinkRequest) SetReplyToAddress(v bool) *SingleSendMailShrinkRequest {
	s.ReplyToAddress = &v
	return s
}

func (s *SingleSendMailShrinkRequest) SetResourceOwnerAccount(v string) *SingleSendMailShrinkRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *SingleSendMailShrinkRequest) SetResourceOwnerId(v int64) *SingleSendMailShrinkRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *SingleSendMailShrinkRequest) SetSubject(v string) *SingleSendMailShrinkRequest {
	s.Subject = &v
	return s
}

func (s *SingleSendMailShrinkRequest) SetTagName(v string) *SingleSendMailShrinkRequest {
	s.TagName = &v
	return s
}

func (s *SingleSendMailShrinkRequest) SetTemplateShrink(v string) *SingleSendMailShrinkRequest {
	s.TemplateShrink = &v
	return s
}

func (s *SingleSendMailShrinkRequest) SetTextBody(v string) *SingleSendMailShrinkRequest {
	s.TextBody = &v
	return s
}

func (s *SingleSendMailShrinkRequest) SetToAddress(v string) *SingleSendMailShrinkRequest {
	s.ToAddress = &v
	return s
}

func (s *SingleSendMailShrinkRequest) SetUnSubscribeFilterLevel(v string) *SingleSendMailShrinkRequest {
	s.UnSubscribeFilterLevel = &v
	return s
}

func (s *SingleSendMailShrinkRequest) SetUnSubscribeLinkType(v string) *SingleSendMailShrinkRequest {
	s.UnSubscribeLinkType = &v
	return s
}

func (s *SingleSendMailShrinkRequest) Validate() error {
	if s.Attachments != nil {
		for _, item := range s.Attachments {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SingleSendMailShrinkRequestAttachments struct {
	// Supported only by the new SDK version. OpenAPI and signature mechanisms are not supported.
	//
	// example:
	//
	// test.txt
	AttachmentName *string `json:"AttachmentName,omitempty" xml:"AttachmentName,omitempty"`
	// Supported only by the new SDK version. OpenAPI and signature mechanisms are not supported.
	//
	// example:
	//
	// C:\Users\Downloads\test.txt
	AttachmentUrl *string `json:"AttachmentUrl,omitempty" xml:"AttachmentUrl,omitempty"`
}

func (s SingleSendMailShrinkRequestAttachments) String() string {
	return dara.Prettify(s)
}

func (s SingleSendMailShrinkRequestAttachments) GoString() string {
	return s.String()
}

func (s *SingleSendMailShrinkRequestAttachments) GetAttachmentName() *string {
	return s.AttachmentName
}

func (s *SingleSendMailShrinkRequestAttachments) GetAttachmentUrl() *string {
	return s.AttachmentUrl
}

func (s *SingleSendMailShrinkRequestAttachments) SetAttachmentName(v string) *SingleSendMailShrinkRequestAttachments {
	s.AttachmentName = &v
	return s
}

func (s *SingleSendMailShrinkRequestAttachments) SetAttachmentUrl(v string) *SingleSendMailShrinkRequestAttachments {
	s.AttachmentUrl = &v
	return s
}

func (s *SingleSendMailShrinkRequestAttachments) Validate() error {
	return dara.Validate(s)
}
