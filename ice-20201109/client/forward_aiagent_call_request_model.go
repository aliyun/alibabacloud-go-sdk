// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iForwardAIAgentCallRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCalledNumber(v string) *ForwardAIAgentCallRequest
	GetCalledNumber() *string
	SetCallerNumber(v string) *ForwardAIAgentCallRequest
	GetCallerNumber() *string
	SetErrorPrompt(v string) *ForwardAIAgentCallRequest
	GetErrorPrompt() *string
	SetInstanceId(v string) *ForwardAIAgentCallRequest
	GetInstanceId() *string
	SetTransferPrompt(v string) *ForwardAIAgentCallRequest
	GetTransferPrompt() *string
}

type ForwardAIAgentCallRequest struct {
	// The destination phone number to which the call is transferred.
	//
	// example:
	//
	// 13**********
	CalledNumber *string `json:"CalledNumber,omitempty" xml:"CalledNumber,omitempty"`
	// The caller phone number for the transferred call. This parameter is optional.
	//
	//
	// <notice>
	//
	// By default, CallerNumber is the phone number of the agent after the call is started: 1. For inbound lines, the agent number is the agent seat number. 2. For outbound lines, the agent number is the caller number.</notice>
	//
	// <warning>Alibaba Cloud lines do not support this parameter.</warning>
	//
	// example:
	//
	// 13**********
	CallerNumber *string `json:"CallerNumber,omitempty" xml:"CallerNumber,omitempty"`
	// The error prompt text to play when the transfer fails. Default value: empty.
	//
	// example:
	//
	// We’re sorry, we’re unable to transfer your call at the moment. Please try again later.
	ErrorPrompt *string `json:"ErrorPrompt,omitempty" xml:"ErrorPrompt,omitempty"`
	// The current call instance ID. This parameter is used only in inbound call transfer scenarios.
	//
	// example:
	//
	// call_instance_202******
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The prompt text to play before the transfer begins. If this parameter is left empty, the prompt is skipped and the ringtone is played directly. Default value: empty.
	//
	// example:
	//
	// Please hold while I transfer your call.
	TransferPrompt *string `json:"TransferPrompt,omitempty" xml:"TransferPrompt,omitempty"`
}

func (s ForwardAIAgentCallRequest) String() string {
	return dara.Prettify(s)
}

func (s ForwardAIAgentCallRequest) GoString() string {
	return s.String()
}

func (s *ForwardAIAgentCallRequest) GetCalledNumber() *string {
	return s.CalledNumber
}

func (s *ForwardAIAgentCallRequest) GetCallerNumber() *string {
	return s.CallerNumber
}

func (s *ForwardAIAgentCallRequest) GetErrorPrompt() *string {
	return s.ErrorPrompt
}

func (s *ForwardAIAgentCallRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ForwardAIAgentCallRequest) GetTransferPrompt() *string {
	return s.TransferPrompt
}

func (s *ForwardAIAgentCallRequest) SetCalledNumber(v string) *ForwardAIAgentCallRequest {
	s.CalledNumber = &v
	return s
}

func (s *ForwardAIAgentCallRequest) SetCallerNumber(v string) *ForwardAIAgentCallRequest {
	s.CallerNumber = &v
	return s
}

func (s *ForwardAIAgentCallRequest) SetErrorPrompt(v string) *ForwardAIAgentCallRequest {
	s.ErrorPrompt = &v
	return s
}

func (s *ForwardAIAgentCallRequest) SetInstanceId(v string) *ForwardAIAgentCallRequest {
	s.InstanceId = &v
	return s
}

func (s *ForwardAIAgentCallRequest) SetTransferPrompt(v string) *ForwardAIAgentCallRequest {
	s.TransferPrompt = &v
	return s
}

func (s *ForwardAIAgentCallRequest) Validate() error {
	return dara.Validate(s)
}
