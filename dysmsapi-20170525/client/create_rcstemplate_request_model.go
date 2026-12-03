// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateRCSTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRelatedSignNames(v string) *CreateRCSTemplateRequest
	GetRelatedSignNames() *string
	SetTemplateContent(v string) *CreateRCSTemplateRequest
	GetTemplateContent() *string
	SetTemplateFormat(v string) *CreateRCSTemplateRequest
	GetTemplateFormat() *string
	SetTemplateMenu(v string) *CreateRCSTemplateRequest
	GetTemplateMenu() *string
	SetTemplateName(v string) *CreateRCSTemplateRequest
	GetTemplateName() *string
	SetTemplateRule(v string) *CreateRCSTemplateRequest
	GetTemplateRule() *string
	SetTemplateType(v int64) *CreateRCSTemplateRequest
	GetTemplateType() *int64
}

type CreateRCSTemplateRequest struct {
	// The message signature name.
	//
	// - Text template: You can specify multiple signatures. Separate multiple signatures with commas (,).
	//
	// - Rich media template: You can specify only one signature.
	//
	// This parameter is required.
	//
	// example:
	//
	// Alibaba Cloud 1,Alibaba Cloud 2
	RelatedSignNames *string `json:"RelatedSignNames,omitempty" xml:"RelatedSignNames,omitempty"`
	// The template content.
	//
	// - For a plain text template, the value is a string.
	//
	// - For a rich media template, the value is in JSON format or the full variable mode ${Content}. The rich media JSON structure includes a Cards array and a Layout object. For more information, see the TemplateContent rich media template JSON structure below.
	//
	// This parameter is required.
	//
	// example:
	//
	// Dear user ${username}, your account ${account} has reached the daily sending limit today
	TemplateContent *string `json:"TemplateContent,omitempty" xml:"TemplateContent,omitempty"`
	// The templatetype. Valid values:
	//
	// - **PLAIN_TEXT**: plain text template.
	//
	// - **RICH_MEDIA**: rich media template.
	//
	// This parameter is required.
	//
	// example:
	//
	// RICH_MEDIA
	TemplateFormat *string `json:"TemplateFormat,omitempty" xml:"TemplateFormat,omitempty"`
	// The floating menu in JSON format. You must pass the complete floating menu JSON with suggestions as the root field, such as {"suggestions":[...]}. For the specific structure and field constraints, see the TemplateMenu floating menu syntax description in the supplementary description of request parameters.
	//
	// - The full variable mode is supported. That is, TemplateMenu is set to ${param_key}. The variable type must be MENU_ANY, and the variable must exclusively occupy the entire value of TemplateMenu. Concatenation is not allowed.
	//
	// - The embedded menu Cards[].CardMenu within a card also supports the MENU_ANY full variable.
	//
	// example:
	//
	// {"suggestions":[{"action":{"dialerAction":{"dialPhoneNumber":{"phoneNumber":"+8617928222350"}},"displayText":"Call a phone number","postback":{"data":"set_by_chatbot_open_dialer"}}}]}
	TemplateMenu *string `json:"TemplateMenu,omitempty" xml:"TemplateMenu,omitempty"`
	// The template name.
	//
	// This parameter is required.
	//
	// example:
	//
	// SMS threshold alert template
	TemplateName *string `json:"TemplateName,omitempty" xml:"TemplateName,omitempty"`
	// The template variable rules in JSON format. The rules must correspond one-to-one with the variables in the template content. The format is {"Variable name 1":"Variable type 1","Variable name 2":"Variable type 2"}. Valid values for the variable type:
	//
	// - **ANY**: any text variable. Used for Card.Title, Card.Description, or plain text template content. It can be concatenated with constants or other variables.
	//
	// - **MEDIA**: asset code variable. It must exclusively occupy the entire value of the MediaCode field and cannot be concatenated. The value is the asset code (assetCode).
	//
	// - **MENU_ANY**: floating menu full variable. It must exclusively occupy the entire value of TemplateMenu or CardMenu within a card. For example, if TemplateMenu is set to ${menu}, it cannot be concatenated. You must pass the complete menu JSON when sending the message.
	//
	// - **RCS_ANY**: rich media full variable. It must exclusively occupy the entire TemplateContent. That is, TemplateContent is set to ${Content} and cannot be concatenated.
	//
	// example:
	//
	// {"title":"ANY","mediaCode":"MEDIA","menu":"MENU_ANY"}
	TemplateRule *string `json:"TemplateRule,omitempty" xml:"TemplateRule,omitempty"`
	// The message type. Valid values:
	//
	// - **0**: verification code.
	//
	// - **1**: notification message.
	//
	// - **2**: promotional message.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	TemplateType *int64 `json:"TemplateType,omitempty" xml:"TemplateType,omitempty"`
}

func (s CreateRCSTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateRCSTemplateRequest) GoString() string {
	return s.String()
}

func (s *CreateRCSTemplateRequest) GetRelatedSignNames() *string {
	return s.RelatedSignNames
}

func (s *CreateRCSTemplateRequest) GetTemplateContent() *string {
	return s.TemplateContent
}

func (s *CreateRCSTemplateRequest) GetTemplateFormat() *string {
	return s.TemplateFormat
}

func (s *CreateRCSTemplateRequest) GetTemplateMenu() *string {
	return s.TemplateMenu
}

func (s *CreateRCSTemplateRequest) GetTemplateName() *string {
	return s.TemplateName
}

func (s *CreateRCSTemplateRequest) GetTemplateRule() *string {
	return s.TemplateRule
}

func (s *CreateRCSTemplateRequest) GetTemplateType() *int64 {
	return s.TemplateType
}

func (s *CreateRCSTemplateRequest) SetRelatedSignNames(v string) *CreateRCSTemplateRequest {
	s.RelatedSignNames = &v
	return s
}

func (s *CreateRCSTemplateRequest) SetTemplateContent(v string) *CreateRCSTemplateRequest {
	s.TemplateContent = &v
	return s
}

func (s *CreateRCSTemplateRequest) SetTemplateFormat(v string) *CreateRCSTemplateRequest {
	s.TemplateFormat = &v
	return s
}

func (s *CreateRCSTemplateRequest) SetTemplateMenu(v string) *CreateRCSTemplateRequest {
	s.TemplateMenu = &v
	return s
}

func (s *CreateRCSTemplateRequest) SetTemplateName(v string) *CreateRCSTemplateRequest {
	s.TemplateName = &v
	return s
}

func (s *CreateRCSTemplateRequest) SetTemplateRule(v string) *CreateRCSTemplateRequest {
	s.TemplateRule = &v
	return s
}

func (s *CreateRCSTemplateRequest) SetTemplateType(v int64) *CreateRCSTemplateRequest {
	s.TemplateType = &v
	return s
}

func (s *CreateRCSTemplateRequest) Validate() error {
	return dara.Validate(s)
}
