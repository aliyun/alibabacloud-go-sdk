// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAiBasicGuardrailConfig interface {
	dara.Model
	String() string
	GoString() string
	SetDisplay(v bool) *AiBasicGuardrailConfig
	GetDisplay() *bool
	SetResponseEnabled(v bool) *AiBasicGuardrailConfig
	GetResponseEnabled() *bool
	SetResponseMode(v string) *AiBasicGuardrailConfig
	GetResponseMode() *string
}

type AiBasicGuardrailConfig struct {
	// The read-only display eligibility, which is calculated by the server based on instance capabilities, regional canary releases, and existing configurations. A value of true indicates that the entry can be displayed, and false indicates that it is not displayed. This value does not indicate that the protection is enabled or published successfully. The client does not need to set this value. It is ignored and not saved when passed back.
	//
	// example:
	//
	// true
	Display *bool `json:"display,omitempty" xml:"display,omitempty"`
	// Specifies whether to enable basic security detection for model responses. A value of true indicates that the detection is enabled, and false indicates that it is disabled. The field is updated only when a Boolean value is explicitly submitted. If the field is omitted or null is passed, the saved value is retained. If this field has not been saved, response detection is enabled by default at runtime. The overall policy is still controlled by the outer enable field.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// true
	ResponseEnabled *bool `json:"responseEnabled,omitempty" xml:"responseEnabled,omitempty"`
	// The response detection mode, which only processes the exact string async. The mode is updated only when async is explicitly submitted. Other values, empty strings, null, or omissions do not modify the saved mode. If no mode is saved, x-ai-guard-response-mode is not delivered. async is an example of an optional configuration, not a default value.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// async
	ResponseMode *string `json:"responseMode,omitempty" xml:"responseMode,omitempty"`
}

func (s AiBasicGuardrailConfig) String() string {
	return dara.Prettify(s)
}

func (s AiBasicGuardrailConfig) GoString() string {
	return s.String()
}

func (s *AiBasicGuardrailConfig) GetDisplay() *bool {
	return s.Display
}

func (s *AiBasicGuardrailConfig) GetResponseEnabled() *bool {
	return s.ResponseEnabled
}

func (s *AiBasicGuardrailConfig) GetResponseMode() *string {
	return s.ResponseMode
}

func (s *AiBasicGuardrailConfig) SetDisplay(v bool) *AiBasicGuardrailConfig {
	s.Display = &v
	return s
}

func (s *AiBasicGuardrailConfig) SetResponseEnabled(v bool) *AiBasicGuardrailConfig {
	s.ResponseEnabled = &v
	return s
}

func (s *AiBasicGuardrailConfig) SetResponseMode(v string) *AiBasicGuardrailConfig {
	s.ResponseMode = &v
	return s
}

func (s *AiBasicGuardrailConfig) Validate() error {
	return dara.Validate(s)
}
