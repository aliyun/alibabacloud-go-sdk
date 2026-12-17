// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdatePvtzGlobalAlertRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAcceptLanguage(v string) *UpdatePvtzGlobalAlertRequest
	GetAcceptLanguage() *string
	SetAlertConfig(v []*UpdatePvtzGlobalAlertRequestAlertConfig) *UpdatePvtzGlobalAlertRequest
	GetAlertConfig() []*UpdatePvtzGlobalAlertRequestAlertConfig
	SetAlertGroup(v []*string) *UpdatePvtzGlobalAlertRequest
	GetAlertGroup() []*string
	SetClientToken(v string) *UpdatePvtzGlobalAlertRequest
	GetClientToken() *string
}

type UpdatePvtzGlobalAlertRequest struct {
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
	AlertConfig []*UpdatePvtzGlobalAlertRequestAlertConfig `json:"AlertConfig,omitempty" xml:"AlertConfig,omitempty" type:"Repeated"`
	// The list of contact groups that receive alert notifications.
	AlertGroup []*string `json:"AlertGroup,omitempty" xml:"AlertGroup,omitempty" type:"Repeated"`
	// The client token used for backend request tracking.
	//
	// example:
	//
	// 7b96f4c93d52450b8a6a19c720de4831
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
}

func (s UpdatePvtzGlobalAlertRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdatePvtzGlobalAlertRequest) GoString() string {
	return s.String()
}

func (s *UpdatePvtzGlobalAlertRequest) GetAcceptLanguage() *string {
	return s.AcceptLanguage
}

func (s *UpdatePvtzGlobalAlertRequest) GetAlertConfig() []*UpdatePvtzGlobalAlertRequestAlertConfig {
	return s.AlertConfig
}

func (s *UpdatePvtzGlobalAlertRequest) GetAlertGroup() []*string {
	return s.AlertGroup
}

func (s *UpdatePvtzGlobalAlertRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdatePvtzGlobalAlertRequest) SetAcceptLanguage(v string) *UpdatePvtzGlobalAlertRequest {
	s.AcceptLanguage = &v
	return s
}

func (s *UpdatePvtzGlobalAlertRequest) SetAlertConfig(v []*UpdatePvtzGlobalAlertRequestAlertConfig) *UpdatePvtzGlobalAlertRequest {
	s.AlertConfig = v
	return s
}

func (s *UpdatePvtzGlobalAlertRequest) SetAlertGroup(v []*string) *UpdatePvtzGlobalAlertRequest {
	s.AlertGroup = v
	return s
}

func (s *UpdatePvtzGlobalAlertRequest) SetClientToken(v string) *UpdatePvtzGlobalAlertRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdatePvtzGlobalAlertRequest) Validate() error {
	if s.AlertConfig != nil {
		for _, item := range s.AlertConfig {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdatePvtzGlobalAlertRequestAlertConfig struct {
	// Specifies whether to enable DingTalk notifications. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	//
	// example:
	//
	// true
	DingtalkNotice *bool `json:"DingtalkNotice,omitempty" xml:"DingtalkNotice,omitempty"`
	// Specifies whether to enable email notifications. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	EmailNotice *bool `json:"EmailNotice,omitempty" xml:"EmailNotice,omitempty"`
	// The alert event type. Valid values:
	//
	// - resolve_success_decrease_ratio: A sudden drop in the DNS resolution success rate.
	//
	// - resolve_qps_increase_ratio: A sudden increase in queries per second (QPS).
	//
	// - resolve_qps_decrease_ratio: A sudden drop in QPS.
	//
	// - resolve_rt_avg: The average DNS resolution latency exceeds the threshold.
	//
	// example:
	//
	// resolve_rt_avg
	NoticeType *string `json:"NoticeType,omitempty" xml:"NoticeType,omitempty"`
	// The QPS threshold.
	//
	// example:
	//
	// 10
	QpsThreshold *int64 `json:"QpsThreshold,omitempty" xml:"QpsThreshold,omitempty"`
	// Specifies whether to enable SMS notifications. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	//
	// SMS notifications are disabled for users on the Alibaba Cloud International site.
	//
	// example:
	//
	// true
	SmsNotice *bool `json:"SmsNotice,omitempty" xml:"SmsNotice,omitempty"`
	// The alert threshold. For a sudden drop in the DNS resolution success rate or a sudden increase or drop in QPS, enter a percentage value. For the average DNS resolution latency, enter a latency value in milliseconds.
	//
	// example:
	//
	// 150
	Threshold *int32 `json:"Threshold,omitempty" xml:"Threshold,omitempty"`
}

func (s UpdatePvtzGlobalAlertRequestAlertConfig) String() string {
	return dara.Prettify(s)
}

func (s UpdatePvtzGlobalAlertRequestAlertConfig) GoString() string {
	return s.String()
}

func (s *UpdatePvtzGlobalAlertRequestAlertConfig) GetDingtalkNotice() *bool {
	return s.DingtalkNotice
}

func (s *UpdatePvtzGlobalAlertRequestAlertConfig) GetEmailNotice() *bool {
	return s.EmailNotice
}

func (s *UpdatePvtzGlobalAlertRequestAlertConfig) GetNoticeType() *string {
	return s.NoticeType
}

func (s *UpdatePvtzGlobalAlertRequestAlertConfig) GetQpsThreshold() *int64 {
	return s.QpsThreshold
}

func (s *UpdatePvtzGlobalAlertRequestAlertConfig) GetSmsNotice() *bool {
	return s.SmsNotice
}

func (s *UpdatePvtzGlobalAlertRequestAlertConfig) GetThreshold() *int32 {
	return s.Threshold
}

func (s *UpdatePvtzGlobalAlertRequestAlertConfig) SetDingtalkNotice(v bool) *UpdatePvtzGlobalAlertRequestAlertConfig {
	s.DingtalkNotice = &v
	return s
}

func (s *UpdatePvtzGlobalAlertRequestAlertConfig) SetEmailNotice(v bool) *UpdatePvtzGlobalAlertRequestAlertConfig {
	s.EmailNotice = &v
	return s
}

func (s *UpdatePvtzGlobalAlertRequestAlertConfig) SetNoticeType(v string) *UpdatePvtzGlobalAlertRequestAlertConfig {
	s.NoticeType = &v
	return s
}

func (s *UpdatePvtzGlobalAlertRequestAlertConfig) SetQpsThreshold(v int64) *UpdatePvtzGlobalAlertRequestAlertConfig {
	s.QpsThreshold = &v
	return s
}

func (s *UpdatePvtzGlobalAlertRequestAlertConfig) SetSmsNotice(v bool) *UpdatePvtzGlobalAlertRequestAlertConfig {
	s.SmsNotice = &v
	return s
}

func (s *UpdatePvtzGlobalAlertRequestAlertConfig) SetThreshold(v int32) *UpdatePvtzGlobalAlertRequestAlertConfig {
	s.Threshold = &v
	return s
}

func (s *UpdatePvtzGlobalAlertRequestAlertConfig) Validate() error {
	return dara.Validate(s)
}
