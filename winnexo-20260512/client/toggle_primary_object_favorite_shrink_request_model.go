// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTogglePrimaryObjectFavoriteShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAction(v string) *TogglePrimaryObjectFavoriteShrinkRequest
	GetAction() *string
	SetAppToken(v string) *TogglePrimaryObjectFavoriteShrinkRequest
	GetAppToken() *string
	SetObjectIdsShrink(v string) *TogglePrimaryObjectFavoriteShrinkRequest
	GetObjectIdsShrink() *string
	SetObjectType(v string) *TogglePrimaryObjectFavoriteShrinkRequest
	GetObjectType() *string
	SetOperatingObjectName(v string) *TogglePrimaryObjectFavoriteShrinkRequest
	GetOperatingObjectName() *string
	SetOpsUserCode(v string) *TogglePrimaryObjectFavoriteShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *TogglePrimaryObjectFavoriteShrinkRequest
	GetOpsUserId() *string
	SetTenantId(v string) *TogglePrimaryObjectFavoriteShrinkRequest
	GetTenantId() *string
}

type TogglePrimaryObjectFavoriteShrinkRequest struct {
	// The operation type. Valid values:
	//
	// - **1**: Adds the object to the whitelist.
	//
	// - **2**: Removes the object from the whitelist.
	//
	// This parameter is required.
	//
	// example:
	//
	// add
	Action *string `json:"action,omitempty" xml:"action,omitempty"`
	// The platform application token issued by the console. If specified, the operation is performed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The list of business IDs for the primary objects.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["string_value"]
	ObjectIdsShrink *string `json:"objectIds,omitempty" xml:"objectIds,omitempty"`
	// The object type, such as customer. This parameter has a value when type is set to mention.
	//
	// This parameter is required.
	//
	// example:
	//
	// string_value
	ObjectType *string `json:"objectType,omitempty" xml:"objectType,omitempty"`
	// The name of the digital employee, which is the name of the operating object. This parameter is optional.
	//
	// This parameter is required.
	//
	// example:
	//
	// string_value
	OperatingObjectName *string `json:"operatingObjectName,omitempty" xml:"operatingObjectName,omitempty"`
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
	// The effective tenant ID.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s TogglePrimaryObjectFavoriteShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s TogglePrimaryObjectFavoriteShrinkRequest) GoString() string {
	return s.String()
}

func (s *TogglePrimaryObjectFavoriteShrinkRequest) GetAction() *string {
	return s.Action
}

func (s *TogglePrimaryObjectFavoriteShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *TogglePrimaryObjectFavoriteShrinkRequest) GetObjectIdsShrink() *string {
	return s.ObjectIdsShrink
}

func (s *TogglePrimaryObjectFavoriteShrinkRequest) GetObjectType() *string {
	return s.ObjectType
}

func (s *TogglePrimaryObjectFavoriteShrinkRequest) GetOperatingObjectName() *string {
	return s.OperatingObjectName
}

func (s *TogglePrimaryObjectFavoriteShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *TogglePrimaryObjectFavoriteShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *TogglePrimaryObjectFavoriteShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *TogglePrimaryObjectFavoriteShrinkRequest) SetAction(v string) *TogglePrimaryObjectFavoriteShrinkRequest {
	s.Action = &v
	return s
}

func (s *TogglePrimaryObjectFavoriteShrinkRequest) SetAppToken(v string) *TogglePrimaryObjectFavoriteShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *TogglePrimaryObjectFavoriteShrinkRequest) SetObjectIdsShrink(v string) *TogglePrimaryObjectFavoriteShrinkRequest {
	s.ObjectIdsShrink = &v
	return s
}

func (s *TogglePrimaryObjectFavoriteShrinkRequest) SetObjectType(v string) *TogglePrimaryObjectFavoriteShrinkRequest {
	s.ObjectType = &v
	return s
}

func (s *TogglePrimaryObjectFavoriteShrinkRequest) SetOperatingObjectName(v string) *TogglePrimaryObjectFavoriteShrinkRequest {
	s.OperatingObjectName = &v
	return s
}

func (s *TogglePrimaryObjectFavoriteShrinkRequest) SetOpsUserCode(v string) *TogglePrimaryObjectFavoriteShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *TogglePrimaryObjectFavoriteShrinkRequest) SetOpsUserId(v string) *TogglePrimaryObjectFavoriteShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *TogglePrimaryObjectFavoriteShrinkRequest) SetTenantId(v string) *TogglePrimaryObjectFavoriteShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *TogglePrimaryObjectFavoriteShrinkRequest) Validate() error {
	return dara.Validate(s)
}
