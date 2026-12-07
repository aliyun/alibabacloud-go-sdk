// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRenameSourceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *RenameSourceRequest
	GetAppToken() *string
	SetNewName(v string) *RenameSourceRequest
	GetNewName() *string
	SetOpsUserCode(v string) *RenameSourceRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *RenameSourceRequest
	GetOpsUserId() *string
	SetSourceId(v string) *RenameSourceRequest
	GetSourceId() *string
	SetTenantId(v string) *RenameSourceRequest
	GetTenantId() *string
}

type RenameSourceRequest struct {
	// The platform application token issued by the console. If provided, the operation is executed with the identity of the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The new name of the data source.
	//
	// example:
	//
	// string_value
	NewName *string `json:"newName,omitempty" xml:"newName,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Pass either this parameter or opsUserId. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Pass either this parameter or opsUserCode. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The ID of the data source. The ID is unique within the tenant.
	//
	// example:
	//
	// exampleSourceId
	SourceId *string `json:"sourceId,omitempty" xml:"sourceId,omitempty"`
	// The tenant ID. This is a common parameter. For winnexo-cli, pass it explicitly by using --tenant-id.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s RenameSourceRequest) String() string {
	return dara.Prettify(s)
}

func (s RenameSourceRequest) GoString() string {
	return s.String()
}

func (s *RenameSourceRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *RenameSourceRequest) GetNewName() *string {
	return s.NewName
}

func (s *RenameSourceRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *RenameSourceRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *RenameSourceRequest) GetSourceId() *string {
	return s.SourceId
}

func (s *RenameSourceRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *RenameSourceRequest) SetAppToken(v string) *RenameSourceRequest {
	s.AppToken = &v
	return s
}

func (s *RenameSourceRequest) SetNewName(v string) *RenameSourceRequest {
	s.NewName = &v
	return s
}

func (s *RenameSourceRequest) SetOpsUserCode(v string) *RenameSourceRequest {
	s.OpsUserCode = &v
	return s
}

func (s *RenameSourceRequest) SetOpsUserId(v string) *RenameSourceRequest {
	s.OpsUserId = &v
	return s
}

func (s *RenameSourceRequest) SetSourceId(v string) *RenameSourceRequest {
	s.SourceId = &v
	return s
}

func (s *RenameSourceRequest) SetTenantId(v string) *RenameSourceRequest {
	s.TenantId = &v
	return s
}

func (s *RenameSourceRequest) Validate() error {
	return dara.Validate(s)
}
