// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSaveOutputFileToResourceShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *SaveOutputFileToResourceShrinkRequest
	GetAppToken() *string
	SetDirectoryId(v string) *SaveOutputFileToResourceShrinkRequest
	GetDirectoryId() *string
	SetItemIdsShrink(v string) *SaveOutputFileToResourceShrinkRequest
	GetItemIdsShrink() *string
	SetMode(v string) *SaveOutputFileToResourceShrinkRequest
	GetMode() *string
	SetOpsUserCode(v string) *SaveOutputFileToResourceShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *SaveOutputFileToResourceShrinkRequest
	GetOpsUserId() *string
	SetTenantId(v string) *SaveOutputFileToResourceShrinkRequest
	GetTenantId() *string
}

type SaveOutputFileToResourceShrinkRequest struct {
	// The platform application token issued by the console. If provided, the operation is executed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The ID of the target personal directory. If not provided, the default directory of the user is automatically resolved.
	//
	// example:
	//
	// exampleDirectoryId
	DirectoryId *string `json:"directoryId,omitempty" xml:"directoryId,omitempty"`
	// itemIds
	//
	// This parameter is required.
	//
	// example:
	//
	// ["string_value"]
	ItemIdsShrink *string `json:"itemIds,omitempty" xml:"itemIds,omitempty"`
	// The save mode. Valid values: link (1:1 idempotent, where edits to the output are synchronized to the resource) and copy (unlimited copies, which creates a snapshot).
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
	// The tenant ID. This is a common parameter. For winnexo-cli, pass it explicitly by using --tenant-id.
	//
	// example:
	//
	// string_value
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s SaveOutputFileToResourceShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SaveOutputFileToResourceShrinkRequest) GoString() string {
	return s.String()
}

func (s *SaveOutputFileToResourceShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *SaveOutputFileToResourceShrinkRequest) GetDirectoryId() *string {
	return s.DirectoryId
}

func (s *SaveOutputFileToResourceShrinkRequest) GetItemIdsShrink() *string {
	return s.ItemIdsShrink
}

func (s *SaveOutputFileToResourceShrinkRequest) GetMode() *string {
	return s.Mode
}

func (s *SaveOutputFileToResourceShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *SaveOutputFileToResourceShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *SaveOutputFileToResourceShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *SaveOutputFileToResourceShrinkRequest) SetAppToken(v string) *SaveOutputFileToResourceShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *SaveOutputFileToResourceShrinkRequest) SetDirectoryId(v string) *SaveOutputFileToResourceShrinkRequest {
	s.DirectoryId = &v
	return s
}

func (s *SaveOutputFileToResourceShrinkRequest) SetItemIdsShrink(v string) *SaveOutputFileToResourceShrinkRequest {
	s.ItemIdsShrink = &v
	return s
}

func (s *SaveOutputFileToResourceShrinkRequest) SetMode(v string) *SaveOutputFileToResourceShrinkRequest {
	s.Mode = &v
	return s
}

func (s *SaveOutputFileToResourceShrinkRequest) SetOpsUserCode(v string) *SaveOutputFileToResourceShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *SaveOutputFileToResourceShrinkRequest) SetOpsUserId(v string) *SaveOutputFileToResourceShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *SaveOutputFileToResourceShrinkRequest) SetTenantId(v string) *SaveOutputFileToResourceShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *SaveOutputFileToResourceShrinkRequest) Validate() error {
	return dara.Validate(s)
}
