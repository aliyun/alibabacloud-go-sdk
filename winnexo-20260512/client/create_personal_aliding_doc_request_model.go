// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreatePersonalAlidingDocRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *CreatePersonalAlidingDocRequest
	GetAppToken() *string
	SetDescription(v string) *CreatePersonalAlidingDocRequest
	GetDescription() *string
	SetDirectoryId(v string) *CreatePersonalAlidingDocRequest
	GetDirectoryId() *string
	SetFilePublicUrl(v string) *CreatePersonalAlidingDocRequest
	GetFilePublicUrl() *string
	SetName(v string) *CreatePersonalAlidingDocRequest
	GetName() *string
	SetOperatingObjectName(v string) *CreatePersonalAlidingDocRequest
	GetOperatingObjectName() *string
	SetOpsUserCode(v string) *CreatePersonalAlidingDocRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *CreatePersonalAlidingDocRequest
	GetOpsUserId() *string
	SetSourceTags(v string) *CreatePersonalAlidingDocRequest
	GetSourceTags() *string
	SetTenantId(v string) *CreatePersonalAlidingDocRequest
	GetTenantId() *string
}

type CreatePersonalAlidingDocRequest struct {
	// The platform application token issued by the console. If this parameter is passed, the operation is performed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The pipeline description.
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
	// The publicly accessible URL of the DingTalk online document.
	//
	// This parameter is required.
	//
	// example:
	//
	// https://example.com/winnexo/resource
	FilePublicUrl *string `json:"filePublicUrl,omitempty" xml:"filePublicUrl,omitempty"`
	// The customer group name.
	//
	// This parameter is required.
	//
	// example:
	//
	// issue_research
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The name of the digital employee. This is the name of the operating object and is optional.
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
	// The list of resource tag JSON strings.
	//
	// example:
	//
	// ["Important","Document"]
	SourceTags *string `json:"sourceTags,omitempty" xml:"sourceTags,omitempty"`
	// The tenant ID.
	//
	// example:
	//
	// 1729094555111072
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s CreatePersonalAlidingDocRequest) String() string {
	return dara.Prettify(s)
}

func (s CreatePersonalAlidingDocRequest) GoString() string {
	return s.String()
}

func (s *CreatePersonalAlidingDocRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *CreatePersonalAlidingDocRequest) GetDescription() *string {
	return s.Description
}

func (s *CreatePersonalAlidingDocRequest) GetDirectoryId() *string {
	return s.DirectoryId
}

func (s *CreatePersonalAlidingDocRequest) GetFilePublicUrl() *string {
	return s.FilePublicUrl
}

func (s *CreatePersonalAlidingDocRequest) GetName() *string {
	return s.Name
}

func (s *CreatePersonalAlidingDocRequest) GetOperatingObjectName() *string {
	return s.OperatingObjectName
}

func (s *CreatePersonalAlidingDocRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *CreatePersonalAlidingDocRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *CreatePersonalAlidingDocRequest) GetSourceTags() *string {
	return s.SourceTags
}

func (s *CreatePersonalAlidingDocRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *CreatePersonalAlidingDocRequest) SetAppToken(v string) *CreatePersonalAlidingDocRequest {
	s.AppToken = &v
	return s
}

func (s *CreatePersonalAlidingDocRequest) SetDescription(v string) *CreatePersonalAlidingDocRequest {
	s.Description = &v
	return s
}

func (s *CreatePersonalAlidingDocRequest) SetDirectoryId(v string) *CreatePersonalAlidingDocRequest {
	s.DirectoryId = &v
	return s
}

func (s *CreatePersonalAlidingDocRequest) SetFilePublicUrl(v string) *CreatePersonalAlidingDocRequest {
	s.FilePublicUrl = &v
	return s
}

func (s *CreatePersonalAlidingDocRequest) SetName(v string) *CreatePersonalAlidingDocRequest {
	s.Name = &v
	return s
}

func (s *CreatePersonalAlidingDocRequest) SetOperatingObjectName(v string) *CreatePersonalAlidingDocRequest {
	s.OperatingObjectName = &v
	return s
}

func (s *CreatePersonalAlidingDocRequest) SetOpsUserCode(v string) *CreatePersonalAlidingDocRequest {
	s.OpsUserCode = &v
	return s
}

func (s *CreatePersonalAlidingDocRequest) SetOpsUserId(v string) *CreatePersonalAlidingDocRequest {
	s.OpsUserId = &v
	return s
}

func (s *CreatePersonalAlidingDocRequest) SetSourceTags(v string) *CreatePersonalAlidingDocRequest {
	s.SourceTags = &v
	return s
}

func (s *CreatePersonalAlidingDocRequest) SetTenantId(v string) *CreatePersonalAlidingDocRequest {
	s.TenantId = &v
	return s
}

func (s *CreatePersonalAlidingDocRequest) Validate() error {
	return dara.Validate(s)
}
