// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSaveGroupOutputFileToPersonalResourceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *SaveGroupOutputFileToPersonalResourceRequest
	GetAppToken() *string
	SetDirectoryId(v string) *SaveGroupOutputFileToPersonalResourceRequest
	GetDirectoryId() *string
	SetGroupId(v string) *SaveGroupOutputFileToPersonalResourceRequest
	GetGroupId() *string
	SetItemIds(v []*string) *SaveGroupOutputFileToPersonalResourceRequest
	GetItemIds() []*string
	SetMode(v string) *SaveGroupOutputFileToPersonalResourceRequest
	GetMode() *string
	SetOpsUserCode(v string) *SaveGroupOutputFileToPersonalResourceRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *SaveGroupOutputFileToPersonalResourceRequest
	GetOpsUserId() *string
	SetTenantId(v string) *SaveGroupOutputFileToPersonalResourceRequest
	GetTenantId() *string
}

type SaveGroupOutputFileToPersonalResourceRequest struct {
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
	ItemIds []*string `json:"itemIds,omitempty" xml:"itemIds,omitempty" type:"Repeated"`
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

func (s SaveGroupOutputFileToPersonalResourceRequest) String() string {
	return dara.Prettify(s)
}

func (s SaveGroupOutputFileToPersonalResourceRequest) GoString() string {
	return s.String()
}

func (s *SaveGroupOutputFileToPersonalResourceRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *SaveGroupOutputFileToPersonalResourceRequest) GetDirectoryId() *string {
	return s.DirectoryId
}

func (s *SaveGroupOutputFileToPersonalResourceRequest) GetGroupId() *string {
	return s.GroupId
}

func (s *SaveGroupOutputFileToPersonalResourceRequest) GetItemIds() []*string {
	return s.ItemIds
}

func (s *SaveGroupOutputFileToPersonalResourceRequest) GetMode() *string {
	return s.Mode
}

func (s *SaveGroupOutputFileToPersonalResourceRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *SaveGroupOutputFileToPersonalResourceRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *SaveGroupOutputFileToPersonalResourceRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *SaveGroupOutputFileToPersonalResourceRequest) SetAppToken(v string) *SaveGroupOutputFileToPersonalResourceRequest {
	s.AppToken = &v
	return s
}

func (s *SaveGroupOutputFileToPersonalResourceRequest) SetDirectoryId(v string) *SaveGroupOutputFileToPersonalResourceRequest {
	s.DirectoryId = &v
	return s
}

func (s *SaveGroupOutputFileToPersonalResourceRequest) SetGroupId(v string) *SaveGroupOutputFileToPersonalResourceRequest {
	s.GroupId = &v
	return s
}

func (s *SaveGroupOutputFileToPersonalResourceRequest) SetItemIds(v []*string) *SaveGroupOutputFileToPersonalResourceRequest {
	s.ItemIds = v
	return s
}

func (s *SaveGroupOutputFileToPersonalResourceRequest) SetMode(v string) *SaveGroupOutputFileToPersonalResourceRequest {
	s.Mode = &v
	return s
}

func (s *SaveGroupOutputFileToPersonalResourceRequest) SetOpsUserCode(v string) *SaveGroupOutputFileToPersonalResourceRequest {
	s.OpsUserCode = &v
	return s
}

func (s *SaveGroupOutputFileToPersonalResourceRequest) SetOpsUserId(v string) *SaveGroupOutputFileToPersonalResourceRequest {
	s.OpsUserId = &v
	return s
}

func (s *SaveGroupOutputFileToPersonalResourceRequest) SetTenantId(v string) *SaveGroupOutputFileToPersonalResourceRequest {
	s.TenantId = &v
	return s
}

func (s *SaveGroupOutputFileToPersonalResourceRequest) Validate() error {
	return dara.Validate(s)
}
