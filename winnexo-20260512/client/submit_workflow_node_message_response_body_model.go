// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitWorkflowNodeMessageResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *SubmitWorkflowNodeMessageResponseBody
	GetCode() *string
	SetConversationId(v string) *SubmitWorkflowNodeMessageResponseBody
	GetConversationId() *string
	SetInstanceId(v string) *SubmitWorkflowNodeMessageResponseBody
	GetInstanceId() *string
	SetMessage(v string) *SubmitWorkflowNodeMessageResponseBody
	GetMessage() *string
	SetNodeId(v string) *SubmitWorkflowNodeMessageResponseBody
	GetNodeId() *string
	SetQueued(v bool) *SubmitWorkflowNodeMessageResponseBody
	GetQueued() *bool
	SetRequestId(v string) *SubmitWorkflowNodeMessageResponseBody
	GetRequestId() *string
	SetUserMessageId(v string) *SubmitWorkflowNodeMessageResponseBody
	GetUserMessageId() *string
}

type SubmitWorkflowNodeMessageResponseBody struct {
	// The business status code. A value of 200 indicates success.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The existing session ID of the node.
	//
	// example:
	//
	// conv_123
	ConversationId *string `json:"conversationId,omitempty" xml:"conversationId,omitempty"`
	// The current physical plan ID.
	//
	// example:
	//
	// plan_v3
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The business status description.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The workflow node key.
	//
	// example:
	//
	// generate_report
	NodeId *string `json:"nodeId,omitempty" xml:"nodeId,omitempty"`
	// Indicates whether the message is queued. You can continue to query the node details.
	//
	// example:
	//
	// true
	Queued *bool `json:"queued,omitempty" xml:"queued,omitempty"`
	// The request tracking ID.
	//
	// example:
	//
	// 019fe406-1b10-0065-a97d-2d1920c2a03d
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The ID of the persisted user message.
	//
	// example:
	//
	// msg_123
	UserMessageId *string `json:"userMessageId,omitempty" xml:"userMessageId,omitempty"`
}

func (s SubmitWorkflowNodeMessageResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SubmitWorkflowNodeMessageResponseBody) GoString() string {
	return s.String()
}

func (s *SubmitWorkflowNodeMessageResponseBody) GetCode() *string {
	return s.Code
}

func (s *SubmitWorkflowNodeMessageResponseBody) GetConversationId() *string {
	return s.ConversationId
}

func (s *SubmitWorkflowNodeMessageResponseBody) GetInstanceId() *string {
	return s.InstanceId
}

func (s *SubmitWorkflowNodeMessageResponseBody) GetMessage() *string {
	return s.Message
}

func (s *SubmitWorkflowNodeMessageResponseBody) GetNodeId() *string {
	return s.NodeId
}

func (s *SubmitWorkflowNodeMessageResponseBody) GetQueued() *bool {
	return s.Queued
}

func (s *SubmitWorkflowNodeMessageResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SubmitWorkflowNodeMessageResponseBody) GetUserMessageId() *string {
	return s.UserMessageId
}

func (s *SubmitWorkflowNodeMessageResponseBody) SetCode(v string) *SubmitWorkflowNodeMessageResponseBody {
	s.Code = &v
	return s
}

func (s *SubmitWorkflowNodeMessageResponseBody) SetConversationId(v string) *SubmitWorkflowNodeMessageResponseBody {
	s.ConversationId = &v
	return s
}

func (s *SubmitWorkflowNodeMessageResponseBody) SetInstanceId(v string) *SubmitWorkflowNodeMessageResponseBody {
	s.InstanceId = &v
	return s
}

func (s *SubmitWorkflowNodeMessageResponseBody) SetMessage(v string) *SubmitWorkflowNodeMessageResponseBody {
	s.Message = &v
	return s
}

func (s *SubmitWorkflowNodeMessageResponseBody) SetNodeId(v string) *SubmitWorkflowNodeMessageResponseBody {
	s.NodeId = &v
	return s
}

func (s *SubmitWorkflowNodeMessageResponseBody) SetQueued(v bool) *SubmitWorkflowNodeMessageResponseBody {
	s.Queued = &v
	return s
}

func (s *SubmitWorkflowNodeMessageResponseBody) SetRequestId(v string) *SubmitWorkflowNodeMessageResponseBody {
	s.RequestId = &v
	return s
}

func (s *SubmitWorkflowNodeMessageResponseBody) SetUserMessageId(v string) *SubmitWorkflowNodeMessageResponseBody {
	s.UserMessageId = &v
	return s
}

func (s *SubmitWorkflowNodeMessageResponseBody) Validate() error {
	return dara.Validate(s)
}
