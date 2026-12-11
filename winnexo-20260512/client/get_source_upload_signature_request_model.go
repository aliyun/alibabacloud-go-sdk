// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSourceUploadSignatureRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GetSourceUploadSignatureRequest
	GetAppToken() *string
	SetContentType(v string) *GetSourceUploadSignatureRequest
	GetContentType() *string
	SetExpires(v int64) *GetSourceUploadSignatureRequest
	GetExpires() *int64
	SetFilename(v string) *GetSourceUploadSignatureRequest
	GetFilename() *string
	SetGroupId(v string) *GetSourceUploadSignatureRequest
	GetGroupId() *string
	SetOperatingObjectName(v string) *GetSourceUploadSignatureRequest
	GetOperatingObjectName() *string
	SetOpsUserCode(v string) *GetSourceUploadSignatureRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GetSourceUploadSignatureRequest
	GetOpsUserId() *string
	SetScope(v string) *GetSourceUploadSignatureRequest
	GetScope() *string
	SetTenantId(v string) *GetSourceUploadSignatureRequest
	GetTenantId() *string
}

type GetSourceUploadSignatureRequest struct {
	// The platform application token issued by the console. If provided, the operation is executed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The message type. Valid values: Text and Markdown.
	//
	// example:
	//
	// string_value
	ContentType *string `json:"contentType,omitempty" xml:"contentType,omitempty"`
	// The expiration time of the signed URL in seconds. Default value: 3600.
	//
	// example:
	//
	// 3600
	Expires *int64 `json:"expires,omitempty" xml:"expires,omitempty"`
	// The name of the file.
	//
	// This parameter is required.
	//
	// example:
	//
	// example.pdf
	Filename *string `json:"filename,omitempty" xml:"filename,omitempty"`
	// The ID of the collaboration space passed from the frontend. This parameter is required when scope is set to group. The space must be accessible to the current user and is used to locate the OSS write path. The value must be 1 to 64 characters in length and can contain only letters, digits, underscores, and hyphens. This parameter is not used for other scope values.
	//
	// example:
	//
	// group_example
	GroupId *string `json:"groupId,omitempty" xml:"groupId,omitempty"`
	// The name of the digital employee (operating object name, optional).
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
	// The permission scope.
	//
	// example:
	//
	// source
	Scope *string `json:"scope,omitempty" xml:"scope,omitempty"`
	// The ID of the tenant to which the task belongs.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetSourceUploadSignatureRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSourceUploadSignatureRequest) GoString() string {
	return s.String()
}

func (s *GetSourceUploadSignatureRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GetSourceUploadSignatureRequest) GetContentType() *string {
	return s.ContentType
}

func (s *GetSourceUploadSignatureRequest) GetExpires() *int64 {
	return s.Expires
}

func (s *GetSourceUploadSignatureRequest) GetFilename() *string {
	return s.Filename
}

func (s *GetSourceUploadSignatureRequest) GetGroupId() *string {
	return s.GroupId
}

func (s *GetSourceUploadSignatureRequest) GetOperatingObjectName() *string {
	return s.OperatingObjectName
}

func (s *GetSourceUploadSignatureRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GetSourceUploadSignatureRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GetSourceUploadSignatureRequest) GetScope() *string {
	return s.Scope
}

func (s *GetSourceUploadSignatureRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetSourceUploadSignatureRequest) SetAppToken(v string) *GetSourceUploadSignatureRequest {
	s.AppToken = &v
	return s
}

func (s *GetSourceUploadSignatureRequest) SetContentType(v string) *GetSourceUploadSignatureRequest {
	s.ContentType = &v
	return s
}

func (s *GetSourceUploadSignatureRequest) SetExpires(v int64) *GetSourceUploadSignatureRequest {
	s.Expires = &v
	return s
}

func (s *GetSourceUploadSignatureRequest) SetFilename(v string) *GetSourceUploadSignatureRequest {
	s.Filename = &v
	return s
}

func (s *GetSourceUploadSignatureRequest) SetGroupId(v string) *GetSourceUploadSignatureRequest {
	s.GroupId = &v
	return s
}

func (s *GetSourceUploadSignatureRequest) SetOperatingObjectName(v string) *GetSourceUploadSignatureRequest {
	s.OperatingObjectName = &v
	return s
}

func (s *GetSourceUploadSignatureRequest) SetOpsUserCode(v string) *GetSourceUploadSignatureRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GetSourceUploadSignatureRequest) SetOpsUserId(v string) *GetSourceUploadSignatureRequest {
	s.OpsUserId = &v
	return s
}

func (s *GetSourceUploadSignatureRequest) SetScope(v string) *GetSourceUploadSignatureRequest {
	s.Scope = &v
	return s
}

func (s *GetSourceUploadSignatureRequest) SetTenantId(v string) *GetSourceUploadSignatureRequest {
	s.TenantId = &v
	return s
}

func (s *GetSourceUploadSignatureRequest) Validate() error {
	return dara.Validate(s)
}
