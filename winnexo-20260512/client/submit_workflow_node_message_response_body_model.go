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
	// 业务状态码，成功为200
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// 节点已有会话ID
	//
	// example:
	//
	// conv_123
	ConversationId *string `json:"conversationId,omitempty" xml:"conversationId,omitempty"`
	// 当前物理计划ID
	//
	// example:
	//
	// plan_v3
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// 业务状态说明
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// 工作流节点key
	//
	// example:
	//
	// generate_report
	NodeId *string `json:"nodeId,omitempty" xml:"nodeId,omitempty"`
	// 消息已入队，可继续查询节点详情
	//
	// example:
	//
	// true
	Queued *bool `json:"queued,omitempty" xml:"queued,omitempty"`
	// 请求追踪ID
	//
	// example:
	//
	// 019fe406-1b10-0065-a97d-2d1920c2a03d
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// 已持久化的用户消息ID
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
