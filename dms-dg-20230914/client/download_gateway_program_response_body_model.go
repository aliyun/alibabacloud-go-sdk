// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDownloadGatewayProgramResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v *DownloadGatewayProgramResponseBodyAccessDeniedDetail) *DownloadGatewayProgramResponseBody
	GetAccessDeniedDetail() *DownloadGatewayProgramResponseBodyAccessDeniedDetail
	SetCode(v string) *DownloadGatewayProgramResponseBody
	GetCode() *string
	SetData(v string) *DownloadGatewayProgramResponseBody
	GetData() *string
	SetErrorMsg(v string) *DownloadGatewayProgramResponseBody
	GetErrorMsg() *string
	SetRequestId(v string) *DownloadGatewayProgramResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DownloadGatewayProgramResponseBody
	GetSuccess() *bool
}

type DownloadGatewayProgramResponseBody struct {
	// The details of the request failure.
	AccessDeniedDetail *DownloadGatewayProgramResponseBodyAccessDeniedDetail `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty" type:"Struct"`
	// The response code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned result.
	//
	// example:
	//
	// https://dg-prod-cn-hangzhou.oss-cn-hangzhou.aliyuncs.com/dg3-pkgs/DBGateway_linux?Expires=170833****&OSSAccessKeyId=*************&Signature=****************
	Data *string `json:"Data,omitempty" xml:"Data,omitempty"`
	// The error message.
	//
	// example:
	//
	// Gateway exception, please launch local dg first
	ErrorMsg *string `json:"ErrorMsg,omitempty" xml:"ErrorMsg,omitempty"`
	// The request ID, which is used to locate logs and troubleshoot issues.
	//
	// example:
	//
	// 15D856B8-A95C-5DA5-B0FC-67246286EA7F
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Specifies whether the request is successful. Valid values:
	//
	// - **true**: The request is successful.
	//
	// - **false**: The request fails.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DownloadGatewayProgramResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DownloadGatewayProgramResponseBody) GoString() string {
	return s.String()
}

func (s *DownloadGatewayProgramResponseBody) GetAccessDeniedDetail() *DownloadGatewayProgramResponseBodyAccessDeniedDetail {
	return s.AccessDeniedDetail
}

func (s *DownloadGatewayProgramResponseBody) GetCode() *string {
	return s.Code
}

func (s *DownloadGatewayProgramResponseBody) GetData() *string {
	return s.Data
}

func (s *DownloadGatewayProgramResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *DownloadGatewayProgramResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DownloadGatewayProgramResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DownloadGatewayProgramResponseBody) SetAccessDeniedDetail(v *DownloadGatewayProgramResponseBodyAccessDeniedDetail) *DownloadGatewayProgramResponseBody {
	s.AccessDeniedDetail = v
	return s
}

func (s *DownloadGatewayProgramResponseBody) SetCode(v string) *DownloadGatewayProgramResponseBody {
	s.Code = &v
	return s
}

func (s *DownloadGatewayProgramResponseBody) SetData(v string) *DownloadGatewayProgramResponseBody {
	s.Data = &v
	return s
}

func (s *DownloadGatewayProgramResponseBody) SetErrorMsg(v string) *DownloadGatewayProgramResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *DownloadGatewayProgramResponseBody) SetRequestId(v string) *DownloadGatewayProgramResponseBody {
	s.RequestId = &v
	return s
}

func (s *DownloadGatewayProgramResponseBody) SetSuccess(v bool) *DownloadGatewayProgramResponseBody {
	s.Success = &v
	return s
}

func (s *DownloadGatewayProgramResponseBody) Validate() error {
	if s.AccessDeniedDetail != nil {
		if err := s.AccessDeniedDetail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DownloadGatewayProgramResponseBodyAccessDeniedDetail struct {
	// The name of the API operation.
	//
	// example:
	//
	// dms-dg:DownloadGatewayProgram
	AuthAction *string `json:"AuthAction,omitempty" xml:"AuthAction,omitempty"`
	// The identity used for authentication in the request.
	//
	// example:
	//
	// 23894333884425****
	AuthPrincipalDisplayName *string `json:"AuthPrincipalDisplayName,omitempty" xml:"AuthPrincipalDisplayName,omitempty"`
	// The ID of the owner of the authorization principal.
	//
	// example:
	//
	// 1218522260143***
	AuthPrincipalOwnerId *string `json:"AuthPrincipalOwnerId,omitempty" xml:"AuthPrincipalOwnerId,omitempty"`
	// The type of the authorization principal.
	//
	// example:
	//
	// SubUser
	AuthPrincipalType *string `json:"AuthPrincipalType,omitempty" xml:"AuthPrincipalType,omitempty"`
	// The encoded complete diagnostic message.
	//
	// example:
	//
	// AQEAAAAAaGXktUZBOTgwNkQwLTY5ODYtNTlGNC1CQTlELTk1NjlEMjA2NDAyRA==
	EncodedDiagnosticMessage *string `json:"EncodedDiagnosticMessage,omitempty" xml:"EncodedDiagnosticMessage,omitempty"`
	// The cause of the authentication failure.
	//
	// example:
	//
	// ExplicitDeny
	NoPermissionType *string `json:"NoPermissionType,omitempty" xml:"NoPermissionType,omitempty"`
	// The type of the policy that caused the authentication failure.
	//
	// example:
	//
	// COST_OPTIMIZED
	PolicyType *string `json:"PolicyType,omitempty" xml:"PolicyType,omitempty"`
}

func (s DownloadGatewayProgramResponseBodyAccessDeniedDetail) String() string {
	return dara.Prettify(s)
}

func (s DownloadGatewayProgramResponseBodyAccessDeniedDetail) GoString() string {
	return s.String()
}

func (s *DownloadGatewayProgramResponseBodyAccessDeniedDetail) GetAuthAction() *string {
	return s.AuthAction
}

func (s *DownloadGatewayProgramResponseBodyAccessDeniedDetail) GetAuthPrincipalDisplayName() *string {
	return s.AuthPrincipalDisplayName
}

func (s *DownloadGatewayProgramResponseBodyAccessDeniedDetail) GetAuthPrincipalOwnerId() *string {
	return s.AuthPrincipalOwnerId
}

func (s *DownloadGatewayProgramResponseBodyAccessDeniedDetail) GetAuthPrincipalType() *string {
	return s.AuthPrincipalType
}

func (s *DownloadGatewayProgramResponseBodyAccessDeniedDetail) GetEncodedDiagnosticMessage() *string {
	return s.EncodedDiagnosticMessage
}

func (s *DownloadGatewayProgramResponseBodyAccessDeniedDetail) GetNoPermissionType() *string {
	return s.NoPermissionType
}

func (s *DownloadGatewayProgramResponseBodyAccessDeniedDetail) GetPolicyType() *string {
	return s.PolicyType
}

func (s *DownloadGatewayProgramResponseBodyAccessDeniedDetail) SetAuthAction(v string) *DownloadGatewayProgramResponseBodyAccessDeniedDetail {
	s.AuthAction = &v
	return s
}

func (s *DownloadGatewayProgramResponseBodyAccessDeniedDetail) SetAuthPrincipalDisplayName(v string) *DownloadGatewayProgramResponseBodyAccessDeniedDetail {
	s.AuthPrincipalDisplayName = &v
	return s
}

func (s *DownloadGatewayProgramResponseBodyAccessDeniedDetail) SetAuthPrincipalOwnerId(v string) *DownloadGatewayProgramResponseBodyAccessDeniedDetail {
	s.AuthPrincipalOwnerId = &v
	return s
}

func (s *DownloadGatewayProgramResponseBodyAccessDeniedDetail) SetAuthPrincipalType(v string) *DownloadGatewayProgramResponseBodyAccessDeniedDetail {
	s.AuthPrincipalType = &v
	return s
}

func (s *DownloadGatewayProgramResponseBodyAccessDeniedDetail) SetEncodedDiagnosticMessage(v string) *DownloadGatewayProgramResponseBodyAccessDeniedDetail {
	s.EncodedDiagnosticMessage = &v
	return s
}

func (s *DownloadGatewayProgramResponseBodyAccessDeniedDetail) SetNoPermissionType(v string) *DownloadGatewayProgramResponseBodyAccessDeniedDetail {
	s.NoPermissionType = &v
	return s
}

func (s *DownloadGatewayProgramResponseBodyAccessDeniedDetail) SetPolicyType(v string) *DownloadGatewayProgramResponseBodyAccessDeniedDetail {
	s.PolicyType = &v
	return s
}

func (s *DownloadGatewayProgramResponseBodyAccessDeniedDetail) Validate() error {
	return dara.Validate(s)
}
