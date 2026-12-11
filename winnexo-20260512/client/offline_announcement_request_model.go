// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOfflineAnnouncementRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAnnouncementId(v int64) *OfflineAnnouncementRequest
	GetAnnouncementId() *int64
	SetAppToken(v string) *OfflineAnnouncementRequest
	GetAppToken() *string
	SetOpsUserCode(v string) *OfflineAnnouncementRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *OfflineAnnouncementRequest
	GetOpsUserId() *string
	SetTenantId(v string) *OfflineAnnouncementRequest
	GetTenantId() *string
}

type OfflineAnnouncementRequest struct {
	// The business ID of the announcement.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1001
	AnnouncementId *int64 `json:"announcementId,omitempty" xml:"announcementId,omitempty"`
	// The platform application token issued by the console. If specified, the operation is executed as the user identity specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credential (winnexo_uid, source_uid, or user attribute code). Specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credential (winnexo_uid, source_uid, or user attribute code). Specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The tenant ID. This is a common parameter. For winnexo-cli, explicitly pass this parameter by using --tenant-id.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s OfflineAnnouncementRequest) String() string {
	return dara.Prettify(s)
}

func (s OfflineAnnouncementRequest) GoString() string {
	return s.String()
}

func (s *OfflineAnnouncementRequest) GetAnnouncementId() *int64 {
	return s.AnnouncementId
}

func (s *OfflineAnnouncementRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *OfflineAnnouncementRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *OfflineAnnouncementRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *OfflineAnnouncementRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *OfflineAnnouncementRequest) SetAnnouncementId(v int64) *OfflineAnnouncementRequest {
	s.AnnouncementId = &v
	return s
}

func (s *OfflineAnnouncementRequest) SetAppToken(v string) *OfflineAnnouncementRequest {
	s.AppToken = &v
	return s
}

func (s *OfflineAnnouncementRequest) SetOpsUserCode(v string) *OfflineAnnouncementRequest {
	s.OpsUserCode = &v
	return s
}

func (s *OfflineAnnouncementRequest) SetOpsUserId(v string) *OfflineAnnouncementRequest {
	s.OpsUserId = &v
	return s
}

func (s *OfflineAnnouncementRequest) SetTenantId(v string) *OfflineAnnouncementRequest {
	s.TenantId = &v
	return s
}

func (s *OfflineAnnouncementRequest) Validate() error {
	return dara.Validate(s)
}
