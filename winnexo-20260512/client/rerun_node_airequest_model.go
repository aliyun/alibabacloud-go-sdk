// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRerunNodeAIRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *RerunNodeAIRequest
	GetAppToken() *string
	SetCollaborationGroupId(v string) *RerunNodeAIRequest
	GetCollaborationGroupId() *string
	SetInstanceId(v string) *RerunNodeAIRequest
	GetInstanceId() *string
	SetNodeId(v string) *RerunNodeAIRequest
	GetNodeId() *string
	SetOpsUserCode(v string) *RerunNodeAIRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *RerunNodeAIRequest
	GetOpsUserId() *string
	SetTenantId(v string) *RerunNodeAIRequest
	GetTenantId() *string
}

type RerunNodeAIRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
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
	// group_example
	CollaborationGroupId *string `json:"collaborationGroupId,omitempty" xml:"collaborationGroupId,omitempty"`
	// The physical workflow instance ID (planId).
	//
	// This parameter is required.
	//
	// example:
	//
	// plan_example
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The key of the failed node (nodeKey).
	//
	// This parameter is required.
	//
	// example:
	//
	// query.amount
	NodeId *string `json:"nodeId,omitempty" xml:"nodeId,omitempty"`
	// The identifier value of the proxy user, which corresponds to the identifier configured in the application credentials, such as winnexo_uid, source_uid, or user attribute code. Specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The identifier value of the proxy user, which corresponds to the identifier configured in the application credentials, such as winnexo_uid, source_uid, or user attribute code. Specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The tenant ID. If not specified, the default tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s RerunNodeAIRequest) String() string {
	return dara.Prettify(s)
}

func (s RerunNodeAIRequest) GoString() string {
	return s.String()
}

func (s *RerunNodeAIRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *RerunNodeAIRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *RerunNodeAIRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *RerunNodeAIRequest) GetNodeId() *string {
	return s.NodeId
}

func (s *RerunNodeAIRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *RerunNodeAIRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *RerunNodeAIRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *RerunNodeAIRequest) SetAppToken(v string) *RerunNodeAIRequest {
	s.AppToken = &v
	return s
}

func (s *RerunNodeAIRequest) SetCollaborationGroupId(v string) *RerunNodeAIRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *RerunNodeAIRequest) SetInstanceId(v string) *RerunNodeAIRequest {
	s.InstanceId = &v
	return s
}

func (s *RerunNodeAIRequest) SetNodeId(v string) *RerunNodeAIRequest {
	s.NodeId = &v
	return s
}

func (s *RerunNodeAIRequest) SetOpsUserCode(v string) *RerunNodeAIRequest {
	s.OpsUserCode = &v
	return s
}

func (s *RerunNodeAIRequest) SetOpsUserId(v string) *RerunNodeAIRequest {
	s.OpsUserId = &v
	return s
}

func (s *RerunNodeAIRequest) SetTenantId(v string) *RerunNodeAIRequest {
	s.TenantId = &v
	return s
}

func (s *RerunNodeAIRequest) Validate() error {
	return dara.Validate(s)
}
