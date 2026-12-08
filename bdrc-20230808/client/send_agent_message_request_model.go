// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendAgentMessageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMessage(v string) *SendAgentMessageRequest
	GetMessage() *string
}

type SendAgentMessageRequest struct {
	// The content of the message sent to the agent.
	//
	// This parameter is required.
	//
	// example:
	//
	// Help me query the backup protection status of ECS instances in the China (Hangzhou) region
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
}

func (s SendAgentMessageRequest) String() string {
	return dara.Prettify(s)
}

func (s SendAgentMessageRequest) GoString() string {
	return s.String()
}

func (s *SendAgentMessageRequest) GetMessage() *string {
	return s.Message
}

func (s *SendAgentMessageRequest) SetMessage(v string) *SendAgentMessageRequest {
	s.Message = &v
	return s
}

func (s *SendAgentMessageRequest) Validate() error {
	return dara.Validate(s)
}
