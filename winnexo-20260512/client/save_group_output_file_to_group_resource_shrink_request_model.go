// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSaveGroupOutputFileToGroupResourceShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *SaveGroupOutputFileToGroupResourceShrinkRequest
	GetAppToken() *string
	SetDirectoryId(v string) *SaveGroupOutputFileToGroupResourceShrinkRequest
	GetDirectoryId() *string
	SetGroupId(v string) *SaveGroupOutputFileToGroupResourceShrinkRequest
	GetGroupId() *string
	SetItemIdsShrink(v string) *SaveGroupOutputFileToGroupResourceShrinkRequest
	GetItemIdsShrink() *string
	SetMode(v string) *SaveGroupOutputFileToGroupResourceShrinkRequest
	GetMode() *string
	SetOpsUserCode(v string) *SaveGroupOutputFileToGroupResourceShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *SaveGroupOutputFileToGroupResourceShrinkRequest
	GetOpsUserId() *string
	SetTenantId(v string) *SaveGroupOutputFileToGroupResourceShrinkRequest
	GetTenantId() *string
}

type SaveGroupOutputFileToGroupResourceShrinkRequest struct {
	// The platform application token issued by the console. If specified, the operation is performed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The ID of the target personal directory. If not specified, the default directory of the user is automatically resolved.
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
	// The save mode. Valid values: link (creates a link with 1:1 idempotence, and editing the deliverable synchronizes the resource) and copy (creates a copy with no limit on the number of times, and creates a snapshot).
	//
	// This parameter is required.
	//
	// example:
	//
	// link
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
	// The tenant ID. This is a common parameter. For winnexo-cli, this parameter is explicitly passed by using the --tenant-id option.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s SaveGroupOutputFileToGroupResourceShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SaveGroupOutputFileToGroupResourceShrinkRequest) GoString() string {
	return s.String()
}

func (s *SaveGroupOutputFileToGroupResourceShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *SaveGroupOutputFileToGroupResourceShrinkRequest) GetDirectoryId() *string {
	return s.DirectoryId
}

func (s *SaveGroupOutputFileToGroupResourceShrinkRequest) GetGroupId() *string {
	return s.GroupId
}

func (s *SaveGroupOutputFileToGroupResourceShrinkRequest) GetItemIdsShrink() *string {
	return s.ItemIdsShrink
}

func (s *SaveGroupOutputFileToGroupResourceShrinkRequest) GetMode() *string {
	return s.Mode
}

func (s *SaveGroupOutputFileToGroupResourceShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *SaveGroupOutputFileToGroupResourceShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *SaveGroupOutputFileToGroupResourceShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *SaveGroupOutputFileToGroupResourceShrinkRequest) SetAppToken(v string) *SaveGroupOutputFileToGroupResourceShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *SaveGroupOutputFileToGroupResourceShrinkRequest) SetDirectoryId(v string) *SaveGroupOutputFileToGroupResourceShrinkRequest {
	s.DirectoryId = &v
	return s
}

func (s *SaveGroupOutputFileToGroupResourceShrinkRequest) SetGroupId(v string) *SaveGroupOutputFileToGroupResourceShrinkRequest {
	s.GroupId = &v
	return s
}

func (s *SaveGroupOutputFileToGroupResourceShrinkRequest) SetItemIdsShrink(v string) *SaveGroupOutputFileToGroupResourceShrinkRequest {
	s.ItemIdsShrink = &v
	return s
}

func (s *SaveGroupOutputFileToGroupResourceShrinkRequest) SetMode(v string) *SaveGroupOutputFileToGroupResourceShrinkRequest {
	s.Mode = &v
	return s
}

func (s *SaveGroupOutputFileToGroupResourceShrinkRequest) SetOpsUserCode(v string) *SaveGroupOutputFileToGroupResourceShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *SaveGroupOutputFileToGroupResourceShrinkRequest) SetOpsUserId(v string) *SaveGroupOutputFileToGroupResourceShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *SaveGroupOutputFileToGroupResourceShrinkRequest) SetTenantId(v string) *SaveGroupOutputFileToGroupResourceShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *SaveGroupOutputFileToGroupResourceShrinkRequest) Validate() error {
	return dara.Validate(s)
}
