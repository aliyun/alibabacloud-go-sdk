// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAppResourceUserPermissionsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ListAppResourceUserPermissionsShrinkRequest
	GetAppToken() *string
	SetOpsUserCode(v string) *ListAppResourceUserPermissionsShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ListAppResourceUserPermissionsShrinkRequest
	GetOpsUserId() *string
	SetPage(v int64) *ListAppResourceUserPermissionsShrinkRequest
	GetPage() *int64
	SetPageSize(v int64) *ListAppResourceUserPermissionsShrinkRequest
	GetPageSize() *int64
	SetPermissionsShrink(v string) *ListAppResourceUserPermissionsShrinkRequest
	GetPermissionsShrink() *string
	SetResourceKeyPrefix(v string) *ListAppResourceUserPermissionsShrinkRequest
	GetResourceKeyPrefix() *string
	SetResourceTenantId(v string) *ListAppResourceUserPermissionsShrinkRequest
	GetResourceTenantId() *string
	SetResourceType(v string) *ListAppResourceUserPermissionsShrinkRequest
	GetResourceType() *string
	SetTargetUserId(v int64) *ListAppResourceUserPermissionsShrinkRequest
	GetTargetUserId() *int64
	SetTargetUserTenantId(v string) *ListAppResourceUserPermissionsShrinkRequest
	GetTargetUserTenantId() *string
	SetTenantId(v string) *ListAppResourceUserPermissionsShrinkRequest
	GetTenantId() *string
}

type ListAppResourceUserPermissionsShrinkRequest struct {
	// The platform application token issued by the console. If specified, the operation is performed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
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
	// The number of entries per page.
	//
	// example:
	//
	// 1
	Page *int64 `json:"page,omitempty" xml:"page,omitempty"`
	// The permission point filter.
	//
	// example:
	//
	// 20
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The permission point filter.
	PermissionsShrink *string `json:"permissions,omitempty" xml:"permissions,omitempty"`
	// The page number.
	//
	// This parameter is required.
	//
	// example:
	//
	// app.demo
	ResourceKeyPrefix *string `json:"resourceKeyPrefix,omitempty" xml:"resourceKeyPrefix,omitempty"`
	// The ID of the target platform user.
	//
	// example:
	//
	// 10000
	ResourceTenantId *string `json:"resourceTenantId,omitempty" xml:"resourceTenantId,omitempty"`
	// The application key or its subpath.
	//
	// This parameter is required.
	//
	// example:
	//
	// APP_RESOURCE
	ResourceType *string `json:"resourceType,omitempty" xml:"resourceType,omitempty"`
	// The tenant to which the target user belongs. This parameter is required for cross-tenant targets.
	//
	// example:
	//
	// 10086
	TargetUserId *int64 `json:"targetUserId,omitempty" xml:"targetUserId,omitempty"`
	// The fixed value APP_RESOURCE.
	//
	// example:
	//
	// 10000
	TargetUserTenantId *string `json:"targetUserTenantId,omitempty" xml:"targetUserTenantId,omitempty"`
	// The ID of the tenant to which the resource belongs. If omitted, the current tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ListAppResourceUserPermissionsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAppResourceUserPermissionsShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListAppResourceUserPermissionsShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ListAppResourceUserPermissionsShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ListAppResourceUserPermissionsShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ListAppResourceUserPermissionsShrinkRequest) GetPage() *int64 {
	return s.Page
}

func (s *ListAppResourceUserPermissionsShrinkRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListAppResourceUserPermissionsShrinkRequest) GetPermissionsShrink() *string {
	return s.PermissionsShrink
}

func (s *ListAppResourceUserPermissionsShrinkRequest) GetResourceKeyPrefix() *string {
	return s.ResourceKeyPrefix
}

func (s *ListAppResourceUserPermissionsShrinkRequest) GetResourceTenantId() *string {
	return s.ResourceTenantId
}

func (s *ListAppResourceUserPermissionsShrinkRequest) GetResourceType() *string {
	return s.ResourceType
}

func (s *ListAppResourceUserPermissionsShrinkRequest) GetTargetUserId() *int64 {
	return s.TargetUserId
}

func (s *ListAppResourceUserPermissionsShrinkRequest) GetTargetUserTenantId() *string {
	return s.TargetUserTenantId
}

func (s *ListAppResourceUserPermissionsShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListAppResourceUserPermissionsShrinkRequest) SetAppToken(v string) *ListAppResourceUserPermissionsShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *ListAppResourceUserPermissionsShrinkRequest) SetOpsUserCode(v string) *ListAppResourceUserPermissionsShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ListAppResourceUserPermissionsShrinkRequest) SetOpsUserId(v string) *ListAppResourceUserPermissionsShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *ListAppResourceUserPermissionsShrinkRequest) SetPage(v int64) *ListAppResourceUserPermissionsShrinkRequest {
	s.Page = &v
	return s
}

func (s *ListAppResourceUserPermissionsShrinkRequest) SetPageSize(v int64) *ListAppResourceUserPermissionsShrinkRequest {
	s.PageSize = &v
	return s
}

func (s *ListAppResourceUserPermissionsShrinkRequest) SetPermissionsShrink(v string) *ListAppResourceUserPermissionsShrinkRequest {
	s.PermissionsShrink = &v
	return s
}

func (s *ListAppResourceUserPermissionsShrinkRequest) SetResourceKeyPrefix(v string) *ListAppResourceUserPermissionsShrinkRequest {
	s.ResourceKeyPrefix = &v
	return s
}

func (s *ListAppResourceUserPermissionsShrinkRequest) SetResourceTenantId(v string) *ListAppResourceUserPermissionsShrinkRequest {
	s.ResourceTenantId = &v
	return s
}

func (s *ListAppResourceUserPermissionsShrinkRequest) SetResourceType(v string) *ListAppResourceUserPermissionsShrinkRequest {
	s.ResourceType = &v
	return s
}

func (s *ListAppResourceUserPermissionsShrinkRequest) SetTargetUserId(v int64) *ListAppResourceUserPermissionsShrinkRequest {
	s.TargetUserId = &v
	return s
}

func (s *ListAppResourceUserPermissionsShrinkRequest) SetTargetUserTenantId(v string) *ListAppResourceUserPermissionsShrinkRequest {
	s.TargetUserTenantId = &v
	return s
}

func (s *ListAppResourceUserPermissionsShrinkRequest) SetTenantId(v string) *ListAppResourceUserPermissionsShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *ListAppResourceUserPermissionsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
