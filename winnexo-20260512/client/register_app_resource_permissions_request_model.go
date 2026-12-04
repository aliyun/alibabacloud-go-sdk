// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRegisterAppResourcePermissionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *RegisterAppResourcePermissionsRequest
	GetAppToken() *string
	SetItems(v []*RegisterAppResourcePermissionsRequestItems) *RegisterAppResourcePermissionsRequest
	GetItems() []*RegisterAppResourcePermissionsRequestItems
	SetOpsUserCode(v string) *RegisterAppResourcePermissionsRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *RegisterAppResourcePermissionsRequest
	GetOpsUserId() *string
	SetResourceTenantId(v string) *RegisterAppResourcePermissionsRequest
	GetResourceTenantId() *string
	SetTenantId(v string) *RegisterAppResourcePermissionsRequest
	GetTenantId() *string
}

type RegisterAppResourcePermissionsRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The batch authorization item.
	//
	// This parameter is required.
	Items []*RegisterAppResourcePermissionsRequestItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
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
	// The batch authorization item.
	//
	// example:
	//
	// 10000
	ResourceTenantId *string `json:"resourceTenantId,omitempty" xml:"resourceTenantId,omitempty"`
	// The ID of the tenant to which the resource belongs. If omitted, the current tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s RegisterAppResourcePermissionsRequest) String() string {
	return dara.Prettify(s)
}

func (s RegisterAppResourcePermissionsRequest) GoString() string {
	return s.String()
}

func (s *RegisterAppResourcePermissionsRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *RegisterAppResourcePermissionsRequest) GetItems() []*RegisterAppResourcePermissionsRequestItems {
	return s.Items
}

func (s *RegisterAppResourcePermissionsRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *RegisterAppResourcePermissionsRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *RegisterAppResourcePermissionsRequest) GetResourceTenantId() *string {
	return s.ResourceTenantId
}

func (s *RegisterAppResourcePermissionsRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *RegisterAppResourcePermissionsRequest) SetAppToken(v string) *RegisterAppResourcePermissionsRequest {
	s.AppToken = &v
	return s
}

func (s *RegisterAppResourcePermissionsRequest) SetItems(v []*RegisterAppResourcePermissionsRequestItems) *RegisterAppResourcePermissionsRequest {
	s.Items = v
	return s
}

func (s *RegisterAppResourcePermissionsRequest) SetOpsUserCode(v string) *RegisterAppResourcePermissionsRequest {
	s.OpsUserCode = &v
	return s
}

func (s *RegisterAppResourcePermissionsRequest) SetOpsUserId(v string) *RegisterAppResourcePermissionsRequest {
	s.OpsUserId = &v
	return s
}

func (s *RegisterAppResourcePermissionsRequest) SetResourceTenantId(v string) *RegisterAppResourcePermissionsRequest {
	s.ResourceTenantId = &v
	return s
}

func (s *RegisterAppResourcePermissionsRequest) SetTenantId(v string) *RegisterAppResourcePermissionsRequest {
	s.TenantId = &v
	return s
}

func (s *RegisterAppResourcePermissionsRequest) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type RegisterAppResourcePermissionsRequestItems struct {
	// The expiration time with time zone. If omitted, the permissions never expire.
	//
	// example:
	//
	// 2026-12-31T23:59:59+08:00
	ExpireAt *string `json:"expireAt,omitempty" xml:"expireAt,omitempty"`
	// The authorized principals.
	//
	// This parameter is required.
	Grantees []*RegisterAppResourcePermissionsRequestItemsGrantees `json:"grantees,omitempty" xml:"grantees,omitempty" type:"Repeated"`
	// The granted permissions.
	//
	// This parameter is required.
	Permissions []*string `json:"permissions,omitempty" xml:"permissions,omitempty" type:"Repeated"`
	// The dot-separated resource key with the application key as the first segment.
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

func (s RegisterAppResourcePermissionsRequestItems) String() string {
	return dara.Prettify(s)
}

func (s RegisterAppResourcePermissionsRequestItems) GoString() string {
	return s.String()
}

func (s *RegisterAppResourcePermissionsRequestItems) GetExpireAt() *string {
	return s.ExpireAt
}

func (s *RegisterAppResourcePermissionsRequestItems) GetGrantees() []*RegisterAppResourcePermissionsRequestItemsGrantees {
	return s.Grantees
}

func (s *RegisterAppResourcePermissionsRequestItems) GetPermissions() []*string {
	return s.Permissions
}

func (s *RegisterAppResourcePermissionsRequestItems) GetResourceKey() *string {
	return s.ResourceKey
}

func (s *RegisterAppResourcePermissionsRequestItems) GetResourceType() *string {
	return s.ResourceType
}

func (s *RegisterAppResourcePermissionsRequestItems) SetExpireAt(v string) *RegisterAppResourcePermissionsRequestItems {
	s.ExpireAt = &v
	return s
}

func (s *RegisterAppResourcePermissionsRequestItems) SetGrantees(v []*RegisterAppResourcePermissionsRequestItemsGrantees) *RegisterAppResourcePermissionsRequestItems {
	s.Grantees = v
	return s
}

func (s *RegisterAppResourcePermissionsRequestItems) SetPermissions(v []*string) *RegisterAppResourcePermissionsRequestItems {
	s.Permissions = v
	return s
}

func (s *RegisterAppResourcePermissionsRequestItems) SetResourceKey(v string) *RegisterAppResourcePermissionsRequestItems {
	s.ResourceKey = &v
	return s
}

func (s *RegisterAppResourcePermissionsRequestItems) SetResourceType(v string) *RegisterAppResourcePermissionsRequestItems {
	s.ResourceType = &v
	return s
}

func (s *RegisterAppResourcePermissionsRequestItems) Validate() error {
	if s.Grantees != nil {
		for _, item := range s.Grantees {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type RegisterAppResourcePermissionsRequestItemsGrantees struct {
	// The principal ID. This parameter is omitted for ALL_USERS.
	//
	// example:
	//
	// 10086
	GranteeId *string `json:"granteeId,omitempty" xml:"granteeId,omitempty"`
	// The tenant to which the cross-tenant user belongs.
	//
	// example:
	//
	// 10000
	GranteeTenantId *string `json:"granteeTenantId,omitempty" xml:"granteeTenantId,omitempty"`
	// The principal type.
	//
	// This parameter is required.
	//
	// example:
	//
	// USER
	GranteeType *string `json:"granteeType,omitempty" xml:"granteeType,omitempty"`
}

func (s RegisterAppResourcePermissionsRequestItemsGrantees) String() string {
	return dara.Prettify(s)
}

func (s RegisterAppResourcePermissionsRequestItemsGrantees) GoString() string {
	return s.String()
}

func (s *RegisterAppResourcePermissionsRequestItemsGrantees) GetGranteeId() *string {
	return s.GranteeId
}

func (s *RegisterAppResourcePermissionsRequestItemsGrantees) GetGranteeTenantId() *string {
	return s.GranteeTenantId
}

func (s *RegisterAppResourcePermissionsRequestItemsGrantees) GetGranteeType() *string {
	return s.GranteeType
}

func (s *RegisterAppResourcePermissionsRequestItemsGrantees) SetGranteeId(v string) *RegisterAppResourcePermissionsRequestItemsGrantees {
	s.GranteeId = &v
	return s
}

func (s *RegisterAppResourcePermissionsRequestItemsGrantees) SetGranteeTenantId(v string) *RegisterAppResourcePermissionsRequestItemsGrantees {
	s.GranteeTenantId = &v
	return s
}

func (s *RegisterAppResourcePermissionsRequestItemsGrantees) SetGranteeType(v string) *RegisterAppResourcePermissionsRequestItemsGrantees {
	s.GranteeType = &v
	return s
}

func (s *RegisterAppResourcePermissionsRequestItemsGrantees) Validate() error {
	return dara.Validate(s)
}
