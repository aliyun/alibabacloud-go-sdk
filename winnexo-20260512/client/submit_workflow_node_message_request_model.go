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
	// The optional platform application token used with a proxy user identity.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The collaboration workspace ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cg_9401
	CollaborationGroupId *string `json:"collaborationGroupId,omitempty" xml:"collaborationGroupId,omitempty"`
	// The text content sent to the node. The content cannot be entirely blank.
	//
	// This parameter is required.
	//
	// example:
	//
	// Summarize by region
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// The current physical plan ID of the work item.
	//
	// This parameter is required.
	//
	// example:
	//
	// plan_v3
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The key of the workflow node. You can obtain this value from ListInstanceNodes.
	//
	// This parameter is required.
	//
	// example:
	//
	// generate_report
	NodeId *string `json:"nodeId,omitempty" xml:"nodeId,omitempty"`
	// The proxy user code. This parameter is used when the application is configured with source_uid.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy platform user ID. This parameter is used when the application is configured with winnexo_uid.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The optional business tenant ID. The value must be within the access scope of the caller identity.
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
