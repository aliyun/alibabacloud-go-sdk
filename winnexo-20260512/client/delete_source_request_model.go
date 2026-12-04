// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSourceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *DeleteSourceRequest
	GetAppToken() *string
	SetOpsUserCode(v string) *DeleteSourceRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *DeleteSourceRequest
	GetOpsUserId() *string
	SetSourceId(v string) *DeleteSourceRequest
	GetSourceId() *string
	SetTenantId(v string) *DeleteSourceRequest
	GetTenantId() *string
}

type DeleteSourceRequest struct {
	// The platform application token issued by the console. If specified, the operation is performed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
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
	// The unique identifier of the source in the business system, which is the business ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 781
	SourceId *string `json:"sourceId,omitempty" xml:"sourceId,omitempty"`
	// The tenant ID.
	//
	// example:
	//
	// 21577
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s DeleteSourceRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteSourceRequest) GoString() string {
	return s.String()
}

func (s *DeleteSourceRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *DeleteSourceRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *DeleteSourceRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *DeleteSourceRequest) GetSourceId() *string {
	return s.SourceId
}

func (s *DeleteSourceRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *DeleteSourceRequest) SetAppToken(v string) *DeleteSourceRequest {
	s.AppToken = &v
	return s
}

func (s *DeleteSourceRequest) SetOpsUserCode(v string) *DeleteSourceRequest {
	s.OpsUserCode = &v
	return s
}

func (s *DeleteSourceRequest) SetOpsUserId(v string) *DeleteSourceRequest {
	s.OpsUserId = &v
	return s
}

func (s *DeleteSourceRequest) SetSourceId(v string) *DeleteSourceRequest {
	s.SourceId = &v
	return s
}

func (s *DeleteSourceRequest) SetTenantId(v string) *DeleteSourceRequest {
	s.TenantId = &v
	return s
}

func (s *DeleteSourceRequest) Validate() error {
	return dara.Validate(s)
}
