// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListInstanceNodesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ListInstanceNodesRequest
	GetAppToken() *string
	SetCollaborationGroupId(v string) *ListInstanceNodesRequest
	GetCollaborationGroupId() *string
	SetInstanceId(v string) *ListInstanceNodesRequest
	GetInstanceId() *string
	SetOpsUserCode(v string) *ListInstanceNodesRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ListInstanceNodesRequest
	GetOpsUserId() *string
	SetTenantId(v string) *ListInstanceNodesRequest
	GetTenantId() *string
}

type ListInstanceNodesRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The collaboration space ID.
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
	// The identifier value of the proxy user, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The identifier value of the proxy user, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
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

func (s ListInstanceNodesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListInstanceNodesRequest) GoString() string {
	return s.String()
}

func (s *ListInstanceNodesRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ListInstanceNodesRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *ListInstanceNodesRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListInstanceNodesRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ListInstanceNodesRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ListInstanceNodesRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListInstanceNodesRequest) SetAppToken(v string) *ListInstanceNodesRequest {
	s.AppToken = &v
	return s
}

func (s *ListInstanceNodesRequest) SetCollaborationGroupId(v string) *ListInstanceNodesRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *ListInstanceNodesRequest) SetInstanceId(v string) *ListInstanceNodesRequest {
	s.InstanceId = &v
	return s
}

func (s *ListInstanceNodesRequest) SetOpsUserCode(v string) *ListInstanceNodesRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ListInstanceNodesRequest) SetOpsUserId(v string) *ListInstanceNodesRequest {
	s.OpsUserId = &v
	return s
}

func (s *ListInstanceNodesRequest) SetTenantId(v string) *ListInstanceNodesRequest {
	s.TenantId = &v
	return s
}

func (s *ListInstanceNodesRequest) Validate() error {
	return dara.Validate(s)
}
