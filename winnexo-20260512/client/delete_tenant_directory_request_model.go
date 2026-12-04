// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteTenantDirectoryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *DeleteTenantDirectoryRequest
	GetAppToken() *string
	SetDeleteMode(v string) *DeleteTenantDirectoryRequest
	GetDeleteMode() *string
	SetDirectoryId(v string) *DeleteTenantDirectoryRequest
	GetDirectoryId() *string
	SetOpsUserCode(v string) *DeleteTenantDirectoryRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *DeleteTenantDirectoryRequest
	GetOpsUserId() *string
	SetTenantId(v string) *DeleteTenantDirectoryRequest
	GetTenantId() *string
}

type DeleteTenantDirectoryRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The deletion mode. Valid values: reject, recursive, and move_to_root.
	//
	// example:
	//
	// reject
	DeleteMode *string `json:"deleteMode,omitempty" xml:"deleteMode,omitempty"`
	// The directory ID.
	//
	// example:
	//
	// exampleDirectoryId
	DirectoryId *string `json:"directoryId,omitempty" xml:"directoryId,omitempty"`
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
	// The ID of the tenant.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s DeleteTenantDirectoryRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteTenantDirectoryRequest) GoString() string {
	return s.String()
}

func (s *DeleteTenantDirectoryRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *DeleteTenantDirectoryRequest) GetDeleteMode() *string {
	return s.DeleteMode
}

func (s *DeleteTenantDirectoryRequest) GetDirectoryId() *string {
	return s.DirectoryId
}

func (s *DeleteTenantDirectoryRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *DeleteTenantDirectoryRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *DeleteTenantDirectoryRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *DeleteTenantDirectoryRequest) SetAppToken(v string) *DeleteTenantDirectoryRequest {
	s.AppToken = &v
	return s
}

func (s *DeleteTenantDirectoryRequest) SetDeleteMode(v string) *DeleteTenantDirectoryRequest {
	s.DeleteMode = &v
	return s
}

func (s *DeleteTenantDirectoryRequest) SetDirectoryId(v string) *DeleteTenantDirectoryRequest {
	s.DirectoryId = &v
	return s
}

func (s *DeleteTenantDirectoryRequest) SetOpsUserCode(v string) *DeleteTenantDirectoryRequest {
	s.OpsUserCode = &v
	return s
}

func (s *DeleteTenantDirectoryRequest) SetOpsUserId(v string) *DeleteTenantDirectoryRequest {
	s.OpsUserId = &v
	return s
}

func (s *DeleteTenantDirectoryRequest) SetTenantId(v string) *DeleteTenantDirectoryRequest {
	s.TenantId = &v
	return s
}

func (s *DeleteTenantDirectoryRequest) Validate() error {
	return dara.Validate(s)
}
