// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdatePvtzGlobalAlertShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAcceptLanguage(v string) *UpdatePvtzGlobalAlertShrinkRequest
	GetAcceptLanguage() *string
	SetAlertConfigShrink(v string) *UpdatePvtzGlobalAlertShrinkRequest
	GetAlertConfigShrink() *string
	SetAlertGroupShrink(v string) *UpdatePvtzGlobalAlertShrinkRequest
	GetAlertGroupShrink() *string
	SetClientToken(v string) *UpdatePvtzGlobalAlertShrinkRequest
	GetClientToken() *string
}

type UpdatePvtzGlobalAlertShrinkRequest struct {
	// The supported language. Valid values:
	//
	// - zh-CN: Chinese.
	//
	// - en-US: English.
	//
	// - ja: Japanese.
	//
	// example:
	//
	// zh-CN
	AcceptLanguage *string `json:"AcceptLanguage,omitempty" xml:"AcceptLanguage,omitempty"`
	// The list of global alert notification configurations.
	AlertConfigShrink *string `json:"AlertConfig,omitempty" xml:"AlertConfig,omitempty"`
	// The list of contact groups that receive alert notifications.
	AlertGroupShrink *string `json:"AlertGroup,omitempty" xml:"AlertGroup,omitempty"`
	// The client token used for backend request tracking.
	//
	// example:
	//
	// 7b96f4c93d52450b8a6a19c720de4831
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
}

func (s UpdatePvtzGlobalAlertShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdatePvtzGlobalAlertShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdatePvtzGlobalAlertShrinkRequest) GetAcceptLanguage() *string {
	return s.AcceptLanguage
}

func (s *UpdatePvtzGlobalAlertShrinkRequest) GetAlertConfigShrink() *string {
	return s.AlertConfigShrink
}

func (s *UpdatePvtzGlobalAlertShrinkRequest) GetAlertGroupShrink() *string {
	return s.AlertGroupShrink
}

func (s *UpdatePvtzGlobalAlertShrinkRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdatePvtzGlobalAlertShrinkRequest) SetAcceptLanguage(v string) *UpdatePvtzGlobalAlertShrinkRequest {
	s.AcceptLanguage = &v
	return s
}

func (s *UpdatePvtzGlobalAlertShrinkRequest) SetAlertConfigShrink(v string) *UpdatePvtzGlobalAlertShrinkRequest {
	s.AlertConfigShrink = &v
	return s
}

func (s *UpdatePvtzGlobalAlertShrinkRequest) SetAlertGroupShrink(v string) *UpdatePvtzGlobalAlertShrinkRequest {
	s.AlertGroupShrink = &v
	return s
}

func (s *UpdatePvtzGlobalAlertShrinkRequest) SetClientToken(v string) *UpdatePvtzGlobalAlertShrinkRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdatePvtzGlobalAlertShrinkRequest) Validate() error {
	return dara.Validate(s)
}
