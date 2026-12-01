// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendAIAgentDataChannelMessageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *SendAIAgentDataChannelMessageRequest
	GetInstanceId() *string
	SetMessage(v string) *SendAIAgentDataChannelMessageRequest
	GetMessage() *string
}

type SendAIAgentDataChannelMessageRequest struct {
	// The instance ID of the agent that is currently in a call.
	//
	// > InstanceId is the unique ID returned after the agent instance is successfully started. For more information about the API operations used to start an agent, see [StartAIAgentInstance](https://help.aliyun.com/document_detail/2846201.html) and [GenerateAIAgentCall](https://help.aliyun.com/document_detail/2846209.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// 39f8e0bc005e4f309379701645f4****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The DataChannel message to send. The value must be a JSON string with a maximum length of 8,192 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"key":"value"}
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
}

func (s SendAIAgentDataChannelMessageRequest) String() string {
	return dara.Prettify(s)
}

func (s SendAIAgentDataChannelMessageRequest) GoString() string {
	return s.String()
}

func (s *SendAIAgentDataChannelMessageRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *SendAIAgentDataChannelMessageRequest) GetMessage() *string {
	return s.Message
}

func (s *SendAIAgentDataChannelMessageRequest) SetInstanceId(v string) *SendAIAgentDataChannelMessageRequest {
	s.InstanceId = &v
	return s
}

func (s *SendAIAgentDataChannelMessageRequest) SetMessage(v string) *SendAIAgentDataChannelMessageRequest {
	s.Message = &v
	return s
}

func (s *SendAIAgentDataChannelMessageRequest) Validate() error {
	return dara.Validate(s)
}
