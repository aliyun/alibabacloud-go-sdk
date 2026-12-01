// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitAIAgentVideoAuditTaskShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAIAgentId(v string) *SubmitAIAgentVideoAuditTaskShrinkRequest
	GetAIAgentId() *string
	SetAuditInterval(v int32) *SubmitAIAgentVideoAuditTaskShrinkRequest
	GetAuditInterval() *int32
	SetCallbackConfigShrink(v string) *SubmitAIAgentVideoAuditTaskShrinkRequest
	GetCallbackConfigShrink() *string
	SetCapturePoliciesShrink(v string) *SubmitAIAgentVideoAuditTaskShrinkRequest
	GetCapturePoliciesShrink() *string
	SetInputShrink(v string) *SubmitAIAgentVideoAuditTaskShrinkRequest
	GetInputShrink() *string
	SetUserData(v string) *SubmitAIAgentVideoAuditTaskShrinkRequest
	GetUserData() *string
}

type SubmitAIAgentVideoAuditTaskShrinkRequest struct {
	// The ID of the AI agent.
	//
	// This parameter is required.
	//
	// example:
	//
	// *******3b3d94abda22******
	AIAgentId *string `json:"AIAgentId,omitempty" xml:"AIAgentId,omitempty"`
	// The moderation interval, in milliseconds. Valid values: 0 to 5000. Default value: 3000. If you set this parameter to 0, all captured frame data specified in CapturePolicies is sent to the large model in the corresponding agent at a time. If you set this parameter to a non-zero value, such as 3000, all captured frame data is sent to the large model in sequence at an interval of 3,000 milliseconds.
	//
	// example:
	//
	// 3000
	AuditInterval *int32 `json:"AuditInterval,omitempty" xml:"AuditInterval,omitempty"`
	// The callback configuration.
	//
	// example:
	//
	// {"Url":"https://yourcallback","Token":"yourtoken"}
	CallbackConfigShrink *string `json:"CallbackConfig,omitempty" xml:"CallbackConfig,omitempty"`
	// The array of moderation policies. Each policy generates a model result.
	//
	// This parameter is required.
	CapturePoliciesShrink *string `json:"CapturePolicies,omitempty" xml:"CapturePolicies,omitempty"`
	// The input file.
	//
	// This parameter is required.
	InputShrink *string `json:"Input,omitempty" xml:"Input,omitempty"`
	// The custom user data.
	//
	// example:
	//
	// {"Custom":"hello"}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s SubmitAIAgentVideoAuditTaskShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitAIAgentVideoAuditTaskShrinkRequest) GoString() string {
	return s.String()
}

func (s *SubmitAIAgentVideoAuditTaskShrinkRequest) GetAIAgentId() *string {
	return s.AIAgentId
}

func (s *SubmitAIAgentVideoAuditTaskShrinkRequest) GetAuditInterval() *int32 {
	return s.AuditInterval
}

func (s *SubmitAIAgentVideoAuditTaskShrinkRequest) GetCallbackConfigShrink() *string {
	return s.CallbackConfigShrink
}

func (s *SubmitAIAgentVideoAuditTaskShrinkRequest) GetCapturePoliciesShrink() *string {
	return s.CapturePoliciesShrink
}

func (s *SubmitAIAgentVideoAuditTaskShrinkRequest) GetInputShrink() *string {
	return s.InputShrink
}

func (s *SubmitAIAgentVideoAuditTaskShrinkRequest) GetUserData() *string {
	return s.UserData
}

func (s *SubmitAIAgentVideoAuditTaskShrinkRequest) SetAIAgentId(v string) *SubmitAIAgentVideoAuditTaskShrinkRequest {
	s.AIAgentId = &v
	return s
}

func (s *SubmitAIAgentVideoAuditTaskShrinkRequest) SetAuditInterval(v int32) *SubmitAIAgentVideoAuditTaskShrinkRequest {
	s.AuditInterval = &v
	return s
}

func (s *SubmitAIAgentVideoAuditTaskShrinkRequest) SetCallbackConfigShrink(v string) *SubmitAIAgentVideoAuditTaskShrinkRequest {
	s.CallbackConfigShrink = &v
	return s
}

func (s *SubmitAIAgentVideoAuditTaskShrinkRequest) SetCapturePoliciesShrink(v string) *SubmitAIAgentVideoAuditTaskShrinkRequest {
	s.CapturePoliciesShrink = &v
	return s
}

func (s *SubmitAIAgentVideoAuditTaskShrinkRequest) SetInputShrink(v string) *SubmitAIAgentVideoAuditTaskShrinkRequest {
	s.InputShrink = &v
	return s
}

func (s *SubmitAIAgentVideoAuditTaskShrinkRequest) SetUserData(v string) *SubmitAIAgentVideoAuditTaskShrinkRequest {
	s.UserData = &v
	return s
}

func (s *SubmitAIAgentVideoAuditTaskShrinkRequest) Validate() error {
	return dara.Validate(s)
}
