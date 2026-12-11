// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSyncOrgStructureShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *SyncOrgStructureShrinkRequest
	GetAppToken() *string
	SetCorpId(v string) *SyncOrgStructureShrinkRequest
	GetCorpId() *string
	SetDepartmentsShrink(v string) *SyncOrgStructureShrinkRequest
	GetDepartmentsShrink() *string
	SetMembersShrink(v string) *SyncOrgStructureShrinkRequest
	GetMembersShrink() *string
	SetOpsUserCode(v string) *SyncOrgStructureShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *SyncOrgStructureShrinkRequest
	GetOpsUserId() *string
	SetPlatformType(v string) *SyncOrgStructureShrinkRequest
	GetPlatformType() *string
	SetSsoSettingsId(v string) *SyncOrgStructureShrinkRequest
	GetSsoSettingsId() *string
	SetSyncMembers(v bool) *SyncOrgStructureShrinkRequest
	GetSyncMembers() *bool
	SetTenantId(v string) *SyncOrgStructureShrinkRequest
	GetTenantId() *string
}

type SyncOrgStructureShrinkRequest struct {
	// The platform application token issued by the console. If specified, the operation is performed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The enterprise identifier. The value must be the same as the corpId returned by listAvailableConfigs.
	//
	// This parameter is required.
	//
	// example:
	//
	// exampleCorpId
	CorpId *string `json:"corpId,omitempty" xml:"corpId,omitempty"`
	// The list of departments. The list must contain at least one root department.
	//
	// This parameter is required.
	DepartmentsShrink *string `json:"departments,omitempty" xml:"departments,omitempty"`
	// The list of members. This parameter is required when syncMembers is set to true.
	MembersShrink *string `json:"members,omitempty" xml:"members,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). You must specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). You must specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The platform type. Valid values: saml, oauth2, and custom.
	//
	// This parameter is required.
	//
	// example:
	//
	// saml
	PlatformType *string `json:"platformType,omitempty" xml:"platformType,omitempty"`
	// The SSO configuration ID. This parameter is optional for SAML and OAuth2. If not specified, it is automatically derived based on corpId. If multiple IdPs use the same corpId, you must explicitly specify this parameter. Otherwise, an AMBIGUOUS error is returned. This parameter is not required for custom.
	//
	// example:
	//
	// exampleSsoSettingsId
	SsoSettingsId *string `json:"ssoSettingsId,omitempty" xml:"ssoSettingsId,omitempty"`
	// Specifies whether to synchronize member relationships. This parameter is forcibly set to false in custom mode.
	//
	// example:
	//
	// false
	SyncMembers *bool `json:"syncMembers,omitempty" xml:"syncMembers,omitempty"`
	// The tenant ID. This is a common parameter. If not specified, the default tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s SyncOrgStructureShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SyncOrgStructureShrinkRequest) GoString() string {
	return s.String()
}

func (s *SyncOrgStructureShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *SyncOrgStructureShrinkRequest) GetCorpId() *string {
	return s.CorpId
}

func (s *SyncOrgStructureShrinkRequest) GetDepartmentsShrink() *string {
	return s.DepartmentsShrink
}

func (s *SyncOrgStructureShrinkRequest) GetMembersShrink() *string {
	return s.MembersShrink
}

func (s *SyncOrgStructureShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *SyncOrgStructureShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *SyncOrgStructureShrinkRequest) GetPlatformType() *string {
	return s.PlatformType
}

func (s *SyncOrgStructureShrinkRequest) GetSsoSettingsId() *string {
	return s.SsoSettingsId
}

func (s *SyncOrgStructureShrinkRequest) GetSyncMembers() *bool {
	return s.SyncMembers
}

func (s *SyncOrgStructureShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *SyncOrgStructureShrinkRequest) SetAppToken(v string) *SyncOrgStructureShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *SyncOrgStructureShrinkRequest) SetCorpId(v string) *SyncOrgStructureShrinkRequest {
	s.CorpId = &v
	return s
}

func (s *SyncOrgStructureShrinkRequest) SetDepartmentsShrink(v string) *SyncOrgStructureShrinkRequest {
	s.DepartmentsShrink = &v
	return s
}

func (s *SyncOrgStructureShrinkRequest) SetMembersShrink(v string) *SyncOrgStructureShrinkRequest {
	s.MembersShrink = &v
	return s
}

func (s *SyncOrgStructureShrinkRequest) SetOpsUserCode(v string) *SyncOrgStructureShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *SyncOrgStructureShrinkRequest) SetOpsUserId(v string) *SyncOrgStructureShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *SyncOrgStructureShrinkRequest) SetPlatformType(v string) *SyncOrgStructureShrinkRequest {
	s.PlatformType = &v
	return s
}

func (s *SyncOrgStructureShrinkRequest) SetSsoSettingsId(v string) *SyncOrgStructureShrinkRequest {
	s.SsoSettingsId = &v
	return s
}

func (s *SyncOrgStructureShrinkRequest) SetSyncMembers(v bool) *SyncOrgStructureShrinkRequest {
	s.SyncMembers = &v
	return s
}

func (s *SyncOrgStructureShrinkRequest) SetTenantId(v string) *SyncOrgStructureShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *SyncOrgStructureShrinkRequest) Validate() error {
	return dara.Validate(s)
}
