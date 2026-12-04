// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSaveGroupOutputFileToPersonalResourceShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *SaveGroupOutputFileToPersonalResourceShrinkRequest
	GetAppToken() *string
	SetDirectoryId(v string) *SaveGroupOutputFileToPersonalResourceShrinkRequest
	GetDirectoryId() *string
	SetGroupId(v string) *SaveGroupOutputFileToPersonalResourceShrinkRequest
	GetGroupId() *string
	SetItemIdsShrink(v string) *SaveGroupOutputFileToPersonalResourceShrinkRequest
	GetItemIdsShrink() *string
	SetMode(v string) *SaveGroupOutputFileToPersonalResourceShrinkRequest
	GetMode() *string
	SetOpsUserCode(v string) *SaveGroupOutputFileToPersonalResourceShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *SaveGroupOutputFileToPersonalResourceShrinkRequest
	GetOpsUserId() *string
	SetTenantId(v string) *SaveGroupOutputFileToPersonalResourceShrinkRequest
	GetTenantId() *string
}

type SaveGroupOutputFileToPersonalResourceShrinkRequest struct {
	// The platform application token issued by the console. If provided, the operation is executed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The enterprise knowledge base directory ID.
	//
	// example:
	//
	// exampleDirectoryId
	DirectoryId *string `json:"directoryId,omitempty" xml:"directoryId,omitempty"`
	// The project group ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// exampleGroupId
	GroupId *string `json:"groupId,omitempty" xml:"groupId,omitempty"`
	// itemIds
	//
	// This parameter is required.
	//
	// example:
	//
	// ["item-1","item-2"]
	ItemIdsShrink *string `json:"itemIds,omitempty" xml:"itemIds,omitempty"`
	// The save mode. Valid values:
	//
	// - link: Link mode. This mode is 1:1 idempotent, and editing the deliverable synchronizes the resource.
	//
	// - copy: Copy mode. This mode allows unlimited copies and creates a snapshot.
	//
	// This parameter is required.
	//
	// example:
	//
	// copy
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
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
	// The tenant ID.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s SaveGroupOutputFileToPersonalResourceShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SaveGroupOutputFileToPersonalResourceShrinkRequest) GoString() string {
	return s.String()
}

func (s *SaveGroupOutputFileToPersonalResourceShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *SaveGroupOutputFileToPersonalResourceShrinkRequest) GetDirectoryId() *string {
	return s.DirectoryId
}

func (s *SaveGroupOutputFileToPersonalResourceShrinkRequest) GetGroupId() *string {
	return s.GroupId
}

func (s *SaveGroupOutputFileToPersonalResourceShrinkRequest) GetItemIdsShrink() *string {
	return s.ItemIdsShrink
}

func (s *SaveGroupOutputFileToPersonalResourceShrinkRequest) GetMode() *string {
	return s.Mode
}

func (s *SaveGroupOutputFileToPersonalResourceShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *SaveGroupOutputFileToPersonalResourceShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *SaveGroupOutputFileToPersonalResourceShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *SaveGroupOutputFileToPersonalResourceShrinkRequest) SetAppToken(v string) *SaveGroupOutputFileToPersonalResourceShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *SaveGroupOutputFileToPersonalResourceShrinkRequest) SetDirectoryId(v string) *SaveGroupOutputFileToPersonalResourceShrinkRequest {
	s.DirectoryId = &v
	return s
}

func (s *SaveGroupOutputFileToPersonalResourceShrinkRequest) SetGroupId(v string) *SaveGroupOutputFileToPersonalResourceShrinkRequest {
	s.GroupId = &v
	return s
}

func (s *SaveGroupOutputFileToPersonalResourceShrinkRequest) SetItemIdsShrink(v string) *SaveGroupOutputFileToPersonalResourceShrinkRequest {
	s.ItemIdsShrink = &v
	return s
}

func (s *SaveGroupOutputFileToPersonalResourceShrinkRequest) SetMode(v string) *SaveGroupOutputFileToPersonalResourceShrinkRequest {
	s.Mode = &v
	return s
}

func (s *SaveGroupOutputFileToPersonalResourceShrinkRequest) SetOpsUserCode(v string) *SaveGroupOutputFileToPersonalResourceShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *SaveGroupOutputFileToPersonalResourceShrinkRequest) SetOpsUserId(v string) *SaveGroupOutputFileToPersonalResourceShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *SaveGroupOutputFileToPersonalResourceShrinkRequest) SetTenantId(v string) *SaveGroupOutputFileToPersonalResourceShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *SaveGroupOutputFileToPersonalResourceShrinkRequest) Validate() error {
	return dara.Validate(s)
}
