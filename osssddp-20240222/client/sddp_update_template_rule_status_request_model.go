// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpUpdateTemplateRuleStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int64) *SddpUpdateTemplateRuleStatusRequest
	GetId() *int64
	SetLang(v string) *SddpUpdateTemplateRuleStatusRequest
	GetLang() *string
	SetLlmStatus(v int32) *SddpUpdateTemplateRuleStatusRequest
	GetLlmStatus() *int32
	SetStatus(v int32) *SddpUpdateTemplateRuleStatusRequest
	GetStatus() *int32
}

type SddpUpdateTemplateRuleStatusRequest struct {
	// The ID of the recognition model. You can obtain the ID by calling SddpGetTemplate.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2601
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The language of the localizable text in the response. Common values are zh_cn (Simplified Chinese) and en_us (English).
	//
	// example:
	//
	// zh_cn
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The AI recognition switch. A value of `1` indicates that AI recognition is enabled for the model, and a value of `0` indicates that AI recognition is disabled. The model switch is managed separately by Status. If you only want to modify the model switch, you can omit this parameter to retain the existing setting.
	//
	// example:
	//
	// 1
	LlmStatus *int32 `json:"LlmStatus,omitempty" xml:"LlmStatus,omitempty"`
	// The model switch. A value of `1` indicates that the model is enabled for recognition, and a value of `0` indicates that the model is disabled. This parameter can be used to adjust the data categories covered by the fixed recognition template for OSS. If you only want to modify the AI recognition switch, you can omit this parameter to retain the existing setting.
	//
	// example:
	//
	// 1
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s SddpUpdateTemplateRuleStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s SddpUpdateTemplateRuleStatusRequest) GoString() string {
	return s.String()
}

func (s *SddpUpdateTemplateRuleStatusRequest) GetId() *int64 {
	return s.Id
}

func (s *SddpUpdateTemplateRuleStatusRequest) GetLang() *string {
	return s.Lang
}

func (s *SddpUpdateTemplateRuleStatusRequest) GetLlmStatus() *int32 {
	return s.LlmStatus
}

func (s *SddpUpdateTemplateRuleStatusRequest) GetStatus() *int32 {
	return s.Status
}

func (s *SddpUpdateTemplateRuleStatusRequest) SetId(v int64) *SddpUpdateTemplateRuleStatusRequest {
	s.Id = &v
	return s
}

func (s *SddpUpdateTemplateRuleStatusRequest) SetLang(v string) *SddpUpdateTemplateRuleStatusRequest {
	s.Lang = &v
	return s
}

func (s *SddpUpdateTemplateRuleStatusRequest) SetLlmStatus(v int32) *SddpUpdateTemplateRuleStatusRequest {
	s.LlmStatus = &v
	return s
}

func (s *SddpUpdateTemplateRuleStatusRequest) SetStatus(v int32) *SddpUpdateTemplateRuleStatusRequest {
	s.Status = &v
	return s
}

func (s *SddpUpdateTemplateRuleStatusRequest) Validate() error {
	return dara.Validate(s)
}
