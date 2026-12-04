// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetWorkflowInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GetWorkflowInstanceRequest
	GetAppToken() *string
	SetInstanceId(v string) *GetWorkflowInstanceRequest
	GetInstanceId() *string
	SetOpsUserCode(v string) *GetWorkflowInstanceRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GetWorkflowInstanceRequest
	GetOpsUserId() *string
	SetTenantId(v string) *GetWorkflowInstanceRequest
	GetTenantId() *string
}

type GetWorkflowInstanceRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The stable logical instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// wfi_20261016_abc123
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The proxy user code, which is unique within the tenant. This parameter is used only when the application credential is configured as source_uid.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user ID, which is the WINNEXO platform user ID. This parameter is used only when the application credential is configured as winnexo_uid.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The tenant ID. This is a common parameter. For winnexo-cli, this parameter is explicitly passed by using --tenant-id.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetWorkflowInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s GetWorkflowInstanceRequest) GoString() string {
	return s.String()
}

func (s *GetWorkflowInstanceRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GetWorkflowInstanceRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetWorkflowInstanceRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GetWorkflowInstanceRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GetWorkflowInstanceRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetWorkflowInstanceRequest) SetAppToken(v string) *GetWorkflowInstanceRequest {
	s.AppToken = &v
	return s
}

func (s *GetWorkflowInstanceRequest) SetInstanceId(v string) *GetWorkflowInstanceRequest {
	s.InstanceId = &v
	return s
}

func (s *GetWorkflowInstanceRequest) SetOpsUserCode(v string) *GetWorkflowInstanceRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GetWorkflowInstanceRequest) SetOpsUserId(v string) *GetWorkflowInstanceRequest {
	s.OpsUserId = &v
	return s
}

func (s *GetWorkflowInstanceRequest) SetTenantId(v string) *GetWorkflowInstanceRequest {
	s.TenantId = &v
	return s
}

func (s *GetWorkflowInstanceRequest) Validate() error {
	return dara.Validate(s)
}
