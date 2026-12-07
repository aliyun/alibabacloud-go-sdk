// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitWorkflowNodeMessageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *SubmitWorkflowNodeMessageRequest
	GetAppToken() *string
	SetCollaborationGroupId(v string) *SubmitWorkflowNodeMessageRequest
	GetCollaborationGroupId() *string
	SetContent(v string) *SubmitWorkflowNodeMessageRequest
	GetContent() *string
	SetInstanceId(v string) *SubmitWorkflowNodeMessageRequest
	GetInstanceId() *string
	SetNodeId(v string) *SubmitWorkflowNodeMessageRequest
	GetNodeId() *string
	SetOpsUserCode(v string) *SubmitWorkflowNodeMessageRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *SubmitWorkflowNodeMessageRequest
	GetOpsUserId() *string
	SetTenantId(v string) *SubmitWorkflowNodeMessageRequest
	GetTenantId() *string
}

type SubmitWorkflowNodeMessageRequest struct {
	// 可选平台应用令牌，配合代理用户身份使用
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// 协作空间ID
	//
	// This parameter is required.
	//
	// example:
	//
	// cg_9401
	CollaborationGroupId *string `json:"collaborationGroupId,omitempty" xml:"collaborationGroupId,omitempty"`
	// 发给节点的文本正文，不可全为空白
	//
	// This parameter is required.
	//
	// example:
	//
	// 请按地区汇总。
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// 工作项当前物理计划ID
	//
	// This parameter is required.
	//
	// example:
	//
	// plan_v3
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// 工作流节点key，取自ListInstanceNodes
	//
	// This parameter is required.
	//
	// example:
	//
	// generate_report
	NodeId *string `json:"nodeId,omitempty" xml:"nodeId,omitempty"`
	// 代理用户编码，应用配置为 source_uid 时使用
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// 代理平台用户ID，应用配置为 winnexo_uid 时使用
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// 可选业务租户ID，取值须在调用身份可访问范围内
	//
	// example:
	//
	// 10001
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s SubmitWorkflowNodeMessageRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitWorkflowNodeMessageRequest) GoString() string {
	return s.String()
}

func (s *SubmitWorkflowNodeMessageRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *SubmitWorkflowNodeMessageRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *SubmitWorkflowNodeMessageRequest) GetContent() *string {
	return s.Content
}

func (s *SubmitWorkflowNodeMessageRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *SubmitWorkflowNodeMessageRequest) GetNodeId() *string {
	return s.NodeId
}

func (s *SubmitWorkflowNodeMessageRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *SubmitWorkflowNodeMessageRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *SubmitWorkflowNodeMessageRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *SubmitWorkflowNodeMessageRequest) SetAppToken(v string) *SubmitWorkflowNodeMessageRequest {
	s.AppToken = &v
	return s
}

func (s *SubmitWorkflowNodeMessageRequest) SetCollaborationGroupId(v string) *SubmitWorkflowNodeMessageRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *SubmitWorkflowNodeMessageRequest) SetContent(v string) *SubmitWorkflowNodeMessageRequest {
	s.Content = &v
	return s
}

func (s *SubmitWorkflowNodeMessageRequest) SetInstanceId(v string) *SubmitWorkflowNodeMessageRequest {
	s.InstanceId = &v
	return s
}

func (s *SubmitWorkflowNodeMessageRequest) SetNodeId(v string) *SubmitWorkflowNodeMessageRequest {
	s.NodeId = &v
	return s
}

func (s *SubmitWorkflowNodeMessageRequest) SetOpsUserCode(v string) *SubmitWorkflowNodeMessageRequest {
	s.OpsUserCode = &v
	return s
}

func (s *SubmitWorkflowNodeMessageRequest) SetOpsUserId(v string) *SubmitWorkflowNodeMessageRequest {
	s.OpsUserId = &v
	return s
}

func (s *SubmitWorkflowNodeMessageRequest) SetTenantId(v string) *SubmitWorkflowNodeMessageRequest {
	s.TenantId = &v
	return s
}

func (s *SubmitWorkflowNodeMessageRequest) Validate() error {
	return dara.Validate(s)
}
