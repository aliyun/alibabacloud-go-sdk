// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreatePersonalAliDingMeetingRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *CreatePersonalAliDingMeetingRequest
	GetAppToken() *string
	SetDescription(v string) *CreatePersonalAliDingMeetingRequest
	GetDescription() *string
	SetDirectoryId(v string) *CreatePersonalAliDingMeetingRequest
	GetDirectoryId() *string
	SetName(v string) *CreatePersonalAliDingMeetingRequest
	GetName() *string
	SetNotes(v string) *CreatePersonalAliDingMeetingRequest
	GetNotes() *string
	SetOperatingObjectName(v string) *CreatePersonalAliDingMeetingRequest
	GetOperatingObjectName() *string
	SetOpsUserCode(v string) *CreatePersonalAliDingMeetingRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *CreatePersonalAliDingMeetingRequest
	GetOpsUserId() *string
	SetShanjiUrl(v string) *CreatePersonalAliDingMeetingRequest
	GetShanjiUrl() *string
	SetSourceTags(v string) *CreatePersonalAliDingMeetingRequest
	GetSourceTags() *string
	SetTenantId(v string) *CreatePersonalAliDingMeetingRequest
	GetTenantId() *string
}

type CreatePersonalAliDingMeetingRequest struct {
	// The platform application token issued by the console. If this parameter is passed, the operation is performed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The description of the AI assistant.
	//
	// example:
	//
	// controll service user
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The directory ID.
	//
	// example:
	//
	// exampleDirectoryId
	DirectoryId *string `json:"directoryId,omitempty" xml:"directoryId,omitempty"`
	// The name of the digital human trained with images.
	//
	// This parameter is required.
	//
	// example:
	//
	// p-toolset-3dcef7ca-31b9-4d1c-8692-1ef03099cad3
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The content of the meeting notes. This parameter is optional and is used for auxiliary analysis.
	//
	// example:
	//
	// string_value
	Notes *string `json:"notes,omitempty" xml:"notes,omitempty"`
	// The name of the digital employee (the name of the operating object, optional).
	//
	// example:
	//
	// string_value
	OperatingObjectName *string `json:"operatingObjectName,omitempty" xml:"operatingObjectName,omitempty"`
	// The proxy user identifier, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Pass either this parameter or opsUserId. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Pass either this parameter or opsUserCode. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The original Shanji link. This parameter is required.
	//
	// This parameter is required.
	//
	// example:
	//
	// https://example.com/winnexo/resource
	ShanjiUrl *string `json:"shanjiUrl,omitempty" xml:"shanjiUrl,omitempty"`
	// The list of resource tags in JSON string format.
	//
	// example:
	//
	// ["Key points","Meeting"]
	SourceTags *string `json:"sourceTags,omitempty" xml:"sourceTags,omitempty"`
	// The tenant ID.
	//
	// example:
	//
	// 549003315603714
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s CreatePersonalAliDingMeetingRequest) String() string {
	return dara.Prettify(s)
}

func (s CreatePersonalAliDingMeetingRequest) GoString() string {
	return s.String()
}

func (s *CreatePersonalAliDingMeetingRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *CreatePersonalAliDingMeetingRequest) GetDescription() *string {
	return s.Description
}

func (s *CreatePersonalAliDingMeetingRequest) GetDirectoryId() *string {
	return s.DirectoryId
}

func (s *CreatePersonalAliDingMeetingRequest) GetName() *string {
	return s.Name
}

func (s *CreatePersonalAliDingMeetingRequest) GetNotes() *string {
	return s.Notes
}

func (s *CreatePersonalAliDingMeetingRequest) GetOperatingObjectName() *string {
	return s.OperatingObjectName
}

func (s *CreatePersonalAliDingMeetingRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *CreatePersonalAliDingMeetingRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *CreatePersonalAliDingMeetingRequest) GetShanjiUrl() *string {
	return s.ShanjiUrl
}

func (s *CreatePersonalAliDingMeetingRequest) GetSourceTags() *string {
	return s.SourceTags
}

func (s *CreatePersonalAliDingMeetingRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *CreatePersonalAliDingMeetingRequest) SetAppToken(v string) *CreatePersonalAliDingMeetingRequest {
	s.AppToken = &v
	return s
}

func (s *CreatePersonalAliDingMeetingRequest) SetDescription(v string) *CreatePersonalAliDingMeetingRequest {
	s.Description = &v
	return s
}

func (s *CreatePersonalAliDingMeetingRequest) SetDirectoryId(v string) *CreatePersonalAliDingMeetingRequest {
	s.DirectoryId = &v
	return s
}

func (s *CreatePersonalAliDingMeetingRequest) SetName(v string) *CreatePersonalAliDingMeetingRequest {
	s.Name = &v
	return s
}

func (s *CreatePersonalAliDingMeetingRequest) SetNotes(v string) *CreatePersonalAliDingMeetingRequest {
	s.Notes = &v
	return s
}

func (s *CreatePersonalAliDingMeetingRequest) SetOperatingObjectName(v string) *CreatePersonalAliDingMeetingRequest {
	s.OperatingObjectName = &v
	return s
}

func (s *CreatePersonalAliDingMeetingRequest) SetOpsUserCode(v string) *CreatePersonalAliDingMeetingRequest {
	s.OpsUserCode = &v
	return s
}

func (s *CreatePersonalAliDingMeetingRequest) SetOpsUserId(v string) *CreatePersonalAliDingMeetingRequest {
	s.OpsUserId = &v
	return s
}

func (s *CreatePersonalAliDingMeetingRequest) SetShanjiUrl(v string) *CreatePersonalAliDingMeetingRequest {
	s.ShanjiUrl = &v
	return s
}

func (s *CreatePersonalAliDingMeetingRequest) SetSourceTags(v string) *CreatePersonalAliDingMeetingRequest {
	s.SourceTags = &v
	return s
}

func (s *CreatePersonalAliDingMeetingRequest) SetTenantId(v string) *CreatePersonalAliDingMeetingRequest {
	s.TenantId = &v
	return s
}

func (s *CreatePersonalAliDingMeetingRequest) Validate() error {
	return dara.Validate(s)
}
