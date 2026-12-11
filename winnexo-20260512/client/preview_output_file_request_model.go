// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPreviewOutputFileRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *PreviewOutputFileRequest
	GetAppToken() *string
	SetOpsUserCode(v string) *PreviewOutputFileRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *PreviewOutputFileRequest
	GetOpsUserId() *string
	SetOutputItemId(v string) *PreviewOutputFileRequest
	GetOutputItemId() *string
	SetTenantId(v string) *PreviewOutputFileRequest
	GetTenantId() *string
	SetVersionId(v string) *PreviewOutputFileRequest
	GetVersionId() *string
}

type PreviewOutputFileRequest struct {
	// The platform application token issued by the console. If this parameter is passed, the operation is executed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credentials, such as winnexo_uid, source_uid, or user attribute code. You can pass either this parameter or opsUserId. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credentials, such as winnexo_uid, source_uid, or user attribute code. You can pass either this parameter or opsUserCode. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The output item ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// exampleOutputItemId
	OutputItemId *string `json:"outputItemId,omitempty" xml:"outputItemId,omitempty"`
	// The tenant ID.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The version pointed to by the alias.
	//
	// example:
	//
	// exampleVersionId
	VersionId *string `json:"versionId,omitempty" xml:"versionId,omitempty"`
}

func (s PreviewOutputFileRequest) String() string {
	return dara.Prettify(s)
}

func (s PreviewOutputFileRequest) GoString() string {
	return s.String()
}

func (s *PreviewOutputFileRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *PreviewOutputFileRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *PreviewOutputFileRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *PreviewOutputFileRequest) GetOutputItemId() *string {
	return s.OutputItemId
}

func (s *PreviewOutputFileRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *PreviewOutputFileRequest) GetVersionId() *string {
	return s.VersionId
}

func (s *PreviewOutputFileRequest) SetAppToken(v string) *PreviewOutputFileRequest {
	s.AppToken = &v
	return s
}

func (s *PreviewOutputFileRequest) SetOpsUserCode(v string) *PreviewOutputFileRequest {
	s.OpsUserCode = &v
	return s
}

func (s *PreviewOutputFileRequest) SetOpsUserId(v string) *PreviewOutputFileRequest {
	s.OpsUserId = &v
	return s
}

func (s *PreviewOutputFileRequest) SetOutputItemId(v string) *PreviewOutputFileRequest {
	s.OutputItemId = &v
	return s
}

func (s *PreviewOutputFileRequest) SetTenantId(v string) *PreviewOutputFileRequest {
	s.TenantId = &v
	return s
}

func (s *PreviewOutputFileRequest) SetVersionId(v string) *PreviewOutputFileRequest {
	s.VersionId = &v
	return s
}

func (s *PreviewOutputFileRequest) Validate() error {
	return dara.Validate(s)
}
