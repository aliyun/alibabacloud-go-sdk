// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSaveOutputFileToResourceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *SaveOutputFileToResourceRequest
	GetAppToken() *string
	SetDirectoryId(v string) *SaveOutputFileToResourceRequest
	GetDirectoryId() *string
	SetItemIds(v []*string) *SaveOutputFileToResourceRequest
	GetItemIds() []*string
	SetMode(v string) *SaveOutputFileToResourceRequest
	GetMode() *string
	SetOpsUserCode(v string) *SaveOutputFileToResourceRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *SaveOutputFileToResourceRequest
	GetOpsUserId() *string
	SetTenantId(v string) *SaveOutputFileToResourceRequest
	GetTenantId() *string
}

type SaveOutputFileToResourceRequest struct {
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
	ItemIds []*string `json:"itemIds,omitempty" xml:"itemIds,omitempty" type:"Repeated"`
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

func (s SaveOutputFileToResourceRequest) String() string {
	return dara.Prettify(s)
}

func (s SaveOutputFileToResourceRequest) GoString() string {
	return s.String()
}

func (s *SaveOutputFileToResourceRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *SaveOutputFileToResourceRequest) GetDirectoryId() *string {
	return s.DirectoryId
}

func (s *SaveOutputFileToResourceRequest) GetItemIds() []*string {
	return s.ItemIds
}

func (s *SaveOutputFileToResourceRequest) GetMode() *string {
	return s.Mode
}

func (s *SaveOutputFileToResourceRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *SaveOutputFileToResourceRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *SaveOutputFileToResourceRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *SaveOutputFileToResourceRequest) SetAppToken(v string) *SaveOutputFileToResourceRequest {
	s.AppToken = &v
	return s
}

func (s *SaveOutputFileToResourceRequest) SetDirectoryId(v string) *SaveOutputFileToResourceRequest {
	s.DirectoryId = &v
	return s
}

func (s *SaveOutputFileToResourceRequest) SetItemIds(v []*string) *SaveOutputFileToResourceRequest {
	s.ItemIds = v
	return s
}

func (s *SaveOutputFileToResourceRequest) SetMode(v string) *SaveOutputFileToResourceRequest {
	s.Mode = &v
	return s
}

func (s *SaveOutputFileToResourceRequest) SetOpsUserCode(v string) *SaveOutputFileToResourceRequest {
	s.OpsUserCode = &v
	return s
}

func (s *SaveOutputFileToResourceRequest) SetOpsUserId(v string) *SaveOutputFileToResourceRequest {
	s.OpsUserId = &v
	return s
}

func (s *SaveOutputFileToResourceRequest) SetTenantId(v string) *SaveOutputFileToResourceRequest {
	s.TenantId = &v
	return s
}

func (s *SaveOutputFileToResourceRequest) Validate() error {
	return dara.Validate(s)
}
