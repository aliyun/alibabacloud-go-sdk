// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPreviewGroupSourceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *PreviewGroupSourceRequest
	GetAppToken() *string
	SetGroupId(v string) *PreviewGroupSourceRequest
	GetGroupId() *string
	SetOpsUserCode(v string) *PreviewGroupSourceRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *PreviewGroupSourceRequest
	GetOpsUserId() *string
	SetSourceId(v string) *PreviewGroupSourceRequest
	GetSourceId() *string
	SetTenantId(v string) *PreviewGroupSourceRequest
	GetTenantId() *string
}

type PreviewGroupSourceRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The project group ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// exampleGroupId
	GroupId *string `json:"groupId,omitempty" xml:"groupId,omitempty"`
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
	// The data source ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// src_feishu_doc_1
	SourceId *string `json:"sourceId,omitempty" xml:"sourceId,omitempty"`
	// The tenant ID. This is a common parameter. For winnexo-cli, explicitly pass this parameter by using --tenant-id.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s PreviewGroupSourceRequest) String() string {
	return dara.Prettify(s)
}

func (s PreviewGroupSourceRequest) GoString() string {
	return s.String()
}

func (s *PreviewGroupSourceRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *PreviewGroupSourceRequest) GetGroupId() *string {
	return s.GroupId
}

func (s *PreviewGroupSourceRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *PreviewGroupSourceRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *PreviewGroupSourceRequest) GetSourceId() *string {
	return s.SourceId
}

func (s *PreviewGroupSourceRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *PreviewGroupSourceRequest) SetAppToken(v string) *PreviewGroupSourceRequest {
	s.AppToken = &v
	return s
}

func (s *PreviewGroupSourceRequest) SetGroupId(v string) *PreviewGroupSourceRequest {
	s.GroupId = &v
	return s
}

func (s *PreviewGroupSourceRequest) SetOpsUserCode(v string) *PreviewGroupSourceRequest {
	s.OpsUserCode = &v
	return s
}

func (s *PreviewGroupSourceRequest) SetOpsUserId(v string) *PreviewGroupSourceRequest {
	s.OpsUserId = &v
	return s
}

func (s *PreviewGroupSourceRequest) SetSourceId(v string) *PreviewGroupSourceRequest {
	s.SourceId = &v
	return s
}

func (s *PreviewGroupSourceRequest) SetTenantId(v string) *PreviewGroupSourceRequest {
	s.TenantId = &v
	return s
}

func (s *PreviewGroupSourceRequest) Validate() error {
	return dara.Validate(s)
}
