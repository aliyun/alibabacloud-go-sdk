// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckAppResourcePermissionsBatchRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *CheckAppResourcePermissionsBatchRequest
	GetAppToken() *string
	SetChecks(v []*CheckAppResourcePermissionsBatchRequestChecks) *CheckAppResourcePermissionsBatchRequest
	GetChecks() []*CheckAppResourcePermissionsBatchRequestChecks
	SetOpsUserCode(v string) *CheckAppResourcePermissionsBatchRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *CheckAppResourcePermissionsBatchRequest
	GetOpsUserId() *string
	SetResourceTenantId(v string) *CheckAppResourcePermissionsBatchRequest
	GetResourceTenantId() *string
	SetTargetUserId(v int64) *CheckAppResourcePermissionsBatchRequest
	GetTargetUserId() *int64
	SetTargetUserTenantId(v string) *CheckAppResourcePermissionsBatchRequest
	GetTargetUserTenantId() *string
	SetTenantId(v string) *CheckAppResourcePermissionsBatchRequest
	GetTenantId() *string
}

type CheckAppResourcePermissionsBatchRequest struct {
	// The platform application token issued by the console. If specified, the operation is performed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The check item.
	//
	// This parameter is required.
	Checks []*CheckAppResourcePermissionsBatchRequestChecks `json:"checks,omitempty" xml:"checks,omitempty" type:"Repeated"`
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
	// The ID of the target platform user.
	//
	// example:
	//
	// 10000
	ResourceTenantId *string `json:"resourceTenantId,omitempty" xml:"resourceTenantId,omitempty"`
	// The tenant to which the target user belongs. Required for cross-tenant targets.
	//
	// example:
	//
	// 10086
	TargetUserId *int64 `json:"targetUserId,omitempty" xml:"targetUserId,omitempty"`
	// The check item.
	//
	// example:
	//
	// 10000
	TargetUserTenantId *string `json:"targetUserTenantId,omitempty" xml:"targetUserTenantId,omitempty"`
	// The ID of the tenant to which the resource belongs. If not specified, the current tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s CheckAppResourcePermissionsBatchRequest) String() string {
	return dara.Prettify(s)
}

func (s CheckAppResourcePermissionsBatchRequest) GoString() string {
	return s.String()
}

func (s *CheckAppResourcePermissionsBatchRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *CheckAppResourcePermissionsBatchRequest) GetChecks() []*CheckAppResourcePermissionsBatchRequestChecks {
	return s.Checks
}

func (s *CheckAppResourcePermissionsBatchRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *CheckAppResourcePermissionsBatchRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *CheckAppResourcePermissionsBatchRequest) GetResourceTenantId() *string {
	return s.ResourceTenantId
}

func (s *CheckAppResourcePermissionsBatchRequest) GetTargetUserId() *int64 {
	return s.TargetUserId
}

func (s *CheckAppResourcePermissionsBatchRequest) GetTargetUserTenantId() *string {
	return s.TargetUserTenantId
}

func (s *CheckAppResourcePermissionsBatchRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *CheckAppResourcePermissionsBatchRequest) SetAppToken(v string) *CheckAppResourcePermissionsBatchRequest {
	s.AppToken = &v
	return s
}

func (s *CheckAppResourcePermissionsBatchRequest) SetChecks(v []*CheckAppResourcePermissionsBatchRequestChecks) *CheckAppResourcePermissionsBatchRequest {
	s.Checks = v
	return s
}

func (s *CheckAppResourcePermissionsBatchRequest) SetOpsUserCode(v string) *CheckAppResourcePermissionsBatchRequest {
	s.OpsUserCode = &v
	return s
}

func (s *CheckAppResourcePermissionsBatchRequest) SetOpsUserId(v string) *CheckAppResourcePermissionsBatchRequest {
	s.OpsUserId = &v
	return s
}

func (s *CheckAppResourcePermissionsBatchRequest) SetResourceTenantId(v string) *CheckAppResourcePermissionsBatchRequest {
	s.ResourceTenantId = &v
	return s
}

func (s *CheckAppResourcePermissionsBatchRequest) SetTargetUserId(v int64) *CheckAppResourcePermissionsBatchRequest {
	s.TargetUserId = &v
	return s
}

func (s *CheckAppResourcePermissionsBatchRequest) SetTargetUserTenantId(v string) *CheckAppResourcePermissionsBatchRequest {
	s.TargetUserTenantId = &v
	return s
}

func (s *CheckAppResourcePermissionsBatchRequest) SetTenantId(v string) *CheckAppResourcePermissionsBatchRequest {
	s.TenantId = &v
	return s
}

func (s *CheckAppResourcePermissionsBatchRequest) Validate() error {
	if s.Checks != nil {
		for _, item := range s.Checks {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CheckAppResourcePermissionsBatchRequestChecks struct {
	// The target permission.
	//
	// This parameter is required.
	//
	// example:
	//
	// VIEW
	Permission *string `json:"permission,omitempty" xml:"permission,omitempty"`
	// The dot-separated resource key with the APP application key as the first segment.
	//
	// This parameter is required.
	//
	// example:
	//
	// app.demo.resource_1
	ResourceKey *string `json:"resourceKey,omitempty" xml:"resourceKey,omitempty"`
	// The resource type. Set the value to APP_RESOURCE.
	//
	// This parameter is required.
	//
	// example:
	//
	// APP_RESOURCE
	ResourceType *string `json:"resourceType,omitempty" xml:"resourceType,omitempty"`
}

func (s CheckAppResourcePermissionsBatchRequestChecks) String() string {
	return dara.Prettify(s)
}

func (s CheckAppResourcePermissionsBatchRequestChecks) GoString() string {
	return s.String()
}

func (s *CheckAppResourcePermissionsBatchRequestChecks) GetPermission() *string {
	return s.Permission
}

func (s *CheckAppResourcePermissionsBatchRequestChecks) GetResourceKey() *string {
	return s.ResourceKey
}

func (s *CheckAppResourcePermissionsBatchRequestChecks) GetResourceType() *string {
	return s.ResourceType
}

func (s *CheckAppResourcePermissionsBatchRequestChecks) SetPermission(v string) *CheckAppResourcePermissionsBatchRequestChecks {
	s.Permission = &v
	return s
}

func (s *CheckAppResourcePermissionsBatchRequestChecks) SetResourceKey(v string) *CheckAppResourcePermissionsBatchRequestChecks {
	s.ResourceKey = &v
	return s
}

func (s *CheckAppResourcePermissionsBatchRequestChecks) SetResourceType(v string) *CheckAppResourcePermissionsBatchRequestChecks {
	s.ResourceType = &v
	return s
}

func (s *CheckAppResourcePermissionsBatchRequestChecks) Validate() error {
	return dara.Validate(s)
}
