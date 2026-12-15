// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAlertDestinationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppId(v string) *CreateAlertDestinationRequest
	GetAppId() *string
	SetAppSecret(v string) *CreateAlertDestinationRequest
	GetAppSecret() *string
	SetGroupId(v []*string) *CreateAlertDestinationRequest
	GetGroupId() []*string
	SetImbot(v bool) *CreateAlertDestinationRequest
	GetImbot() *bool
	SetName(v string) *CreateAlertDestinationRequest
	GetName() *string
	SetParams(v *CreateAlertDestinationRequestParams) *CreateAlertDestinationRequest
	GetParams() *CreateAlertDestinationRequestParams
	SetSource(v string) *CreateAlertDestinationRequest
	GetSource() *string
	SetTarget(v string) *CreateAlertDestinationRequest
	GetTarget() *string
}

type CreateAlertDestinationRequest struct {
	// The ID of the IM chatbot.
	//
	// example:
	//
	// 0ab724ba952448eab4b5ed7ebe1d51ab
	AppId *string `json:"app_id,omitempty" xml:"app_id,omitempty"`
	// The secret key of the IM chatbot.
	//
	// example:
	//
	// cmxjamd2a2MwbzAweHgqZ2U4TH55RjNOP0RUOy8tVVo
	AppSecret *string `json:"app_secret,omitempty" xml:"app_secret,omitempty"`
	// The group ID.
	GroupId []*string `json:"group_id,omitempty" xml:"group_id,omitempty" type:"Repeated"`
	// Specifies whether the IM chatbot is enabled.
	//
	// example:
	//
	// true
	Imbot *bool `json:"imbot,omitempty" xml:"imbot,omitempty"`
	// The name of the alert contact.
	//
	// example:
	//
	// test_name
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The configuration parameters of the alert contact.
	Params *CreateAlertDestinationRequestParams `json:"params,omitempty" xml:"params,omitempty" type:"Struct"`
	// The configuration source.
	//
	// example:
	//
	// console
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
	// The push target. Currently, only DingTalk chatbots are supported.
	//
	// example:
	//
	// dingtalk
	Target *string `json:"target,omitempty" xml:"target,omitempty"`
}

func (s CreateAlertDestinationRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAlertDestinationRequest) GoString() string {
	return s.String()
}

func (s *CreateAlertDestinationRequest) GetAppId() *string {
	return s.AppId
}

func (s *CreateAlertDestinationRequest) GetAppSecret() *string {
	return s.AppSecret
}

func (s *CreateAlertDestinationRequest) GetGroupId() []*string {
	return s.GroupId
}

func (s *CreateAlertDestinationRequest) GetImbot() *bool {
	return s.Imbot
}

func (s *CreateAlertDestinationRequest) GetName() *string {
	return s.Name
}

func (s *CreateAlertDestinationRequest) GetParams() *CreateAlertDestinationRequestParams {
	return s.Params
}

func (s *CreateAlertDestinationRequest) GetSource() *string {
	return s.Source
}

func (s *CreateAlertDestinationRequest) GetTarget() *string {
	return s.Target
}

func (s *CreateAlertDestinationRequest) SetAppId(v string) *CreateAlertDestinationRequest {
	s.AppId = &v
	return s
}

func (s *CreateAlertDestinationRequest) SetAppSecret(v string) *CreateAlertDestinationRequest {
	s.AppSecret = &v
	return s
}

func (s *CreateAlertDestinationRequest) SetGroupId(v []*string) *CreateAlertDestinationRequest {
	s.GroupId = v
	return s
}

func (s *CreateAlertDestinationRequest) SetImbot(v bool) *CreateAlertDestinationRequest {
	s.Imbot = &v
	return s
}

func (s *CreateAlertDestinationRequest) SetName(v string) *CreateAlertDestinationRequest {
	s.Name = &v
	return s
}

func (s *CreateAlertDestinationRequest) SetParams(v *CreateAlertDestinationRequestParams) *CreateAlertDestinationRequest {
	s.Params = v
	return s
}

func (s *CreateAlertDestinationRequest) SetSource(v string) *CreateAlertDestinationRequest {
	s.Source = &v
	return s
}

func (s *CreateAlertDestinationRequest) SetTarget(v string) *CreateAlertDestinationRequest {
	s.Target = &v
	return s
}

func (s *CreateAlertDestinationRequest) Validate() error {
	if s.Params != nil {
		if err := s.Params.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateAlertDestinationRequestParams struct {
	// The email address.
	//
	// example:
	//
	// xxx@email.com
	Email *string `json:"email,omitempty" xml:"email,omitempty"`
	// The phone number.
	//
	// example:
	//
	// 1xxx
	Phone *string `json:"phone,omitempty" xml:"phone,omitempty"`
	// The secret key of the chatbot.
	//
	// example:
	//
	// SECxxx
	Sec *string `json:"sec,omitempty" xml:"sec,omitempty"`
	// The webhook URL of the chatbot.
	//
	// example:
	//
	// https://oapi.dingtalk.com/robot/send?access_token=xxx
	Webhook *string `json:"webhook,omitempty" xml:"webhook,omitempty"`
}

func (s CreateAlertDestinationRequestParams) String() string {
	return dara.Prettify(s)
}

func (s CreateAlertDestinationRequestParams) GoString() string {
	return s.String()
}

func (s *CreateAlertDestinationRequestParams) GetEmail() *string {
	return s.Email
}

func (s *CreateAlertDestinationRequestParams) GetPhone() *string {
	return s.Phone
}

func (s *CreateAlertDestinationRequestParams) GetSec() *string {
	return s.Sec
}

func (s *CreateAlertDestinationRequestParams) GetWebhook() *string {
	return s.Webhook
}

func (s *CreateAlertDestinationRequestParams) SetEmail(v string) *CreateAlertDestinationRequestParams {
	s.Email = &v
	return s
}

func (s *CreateAlertDestinationRequestParams) SetPhone(v string) *CreateAlertDestinationRequestParams {
	s.Phone = &v
	return s
}

func (s *CreateAlertDestinationRequestParams) SetSec(v string) *CreateAlertDestinationRequestParams {
	s.Sec = &v
	return s
}

func (s *CreateAlertDestinationRequestParams) SetWebhook(v string) *CreateAlertDestinationRequestParams {
	s.Webhook = &v
	return s
}

func (s *CreateAlertDestinationRequestParams) Validate() error {
	return dara.Validate(s)
}
