// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGatewayVerifyCodeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v *CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail) *CreateGatewayVerifyCodeResponseBody
	GetAccessDeniedDetail() *CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail
	SetCode(v string) *CreateGatewayVerifyCodeResponseBody
	GetCode() *string
	SetData(v string) *CreateGatewayVerifyCodeResponseBody
	GetData() *string
	SetErrorMsg(v string) *CreateGatewayVerifyCodeResponseBody
	GetErrorMsg() *string
	SetRequestId(v string) *CreateGatewayVerifyCodeResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateGatewayVerifyCodeResponseBody
	GetSuccess() *bool
}

type CreateGatewayVerifyCodeResponseBody struct {
	// The details of the access denial.
	AccessDeniedDetail *CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty" type:"Struct"`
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
	// 0N3ufVIG43RRAs7diEoep6WHVOHPKj3a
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
	// C9ADD2AA-27E3-5D62-A676-092EDC5303C1
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful. Valid values:
	//
	// - **true**: The request was successful.
	//
	// - **false**: The request failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CreateGatewayVerifyCodeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewayVerifyCodeResponseBody) GoString() string {
	return s.String()
}

func (s *CreateGatewayVerifyCodeResponseBody) GetAccessDeniedDetail() *CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail {
	return s.AccessDeniedDetail
}

func (s *CreateGatewayVerifyCodeResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateGatewayVerifyCodeResponseBody) GetData() *string {
	return s.Data
}

func (s *CreateGatewayVerifyCodeResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *CreateGatewayVerifyCodeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateGatewayVerifyCodeResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateGatewayVerifyCodeResponseBody) SetAccessDeniedDetail(v *CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail) *CreateGatewayVerifyCodeResponseBody {
	s.AccessDeniedDetail = v
	return s
}

func (s *CreateGatewayVerifyCodeResponseBody) SetCode(v string) *CreateGatewayVerifyCodeResponseBody {
	s.Code = &v
	return s
}

func (s *CreateGatewayVerifyCodeResponseBody) SetData(v string) *CreateGatewayVerifyCodeResponseBody {
	s.Data = &v
	return s
}

func (s *CreateGatewayVerifyCodeResponseBody) SetErrorMsg(v string) *CreateGatewayVerifyCodeResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *CreateGatewayVerifyCodeResponseBody) SetRequestId(v string) *CreateGatewayVerifyCodeResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateGatewayVerifyCodeResponseBody) SetSuccess(v bool) *CreateGatewayVerifyCodeResponseBody {
	s.Success = &v
	return s
}

func (s *CreateGatewayVerifyCodeResponseBody) Validate() error {
	if s.AccessDeniedDetail != nil {
		if err := s.AccessDeniedDetail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail struct {
	// The name of the API operation.
	//
	// example:
	//
	// dms-dg:CreateGatewayVerifyCode
	AuthAction *string `json:"AuthAction,omitempty" xml:"AuthAction,omitempty"`
	// The identity used for authentication in the request.
	//
	// example:
	//
	// 23894333884425****
	AuthPrincipalDisplayName *string `json:"AuthPrincipalDisplayName,omitempty" xml:"AuthPrincipalDisplayName,omitempty"`
	// The ID of the authorization principal owner.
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
	// AQFpaFA9aWhQPUVGNTY4MDU3LTE1OEQtMzYwMi05RkM5LUM0MEJGRjA4RkExOQ==
	EncodedDiagnosticMessage *string `json:"EncodedDiagnosticMessage,omitempty" xml:"EncodedDiagnosticMessage,omitempty"`
	// The reason for the authentication failure.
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

func (s CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail) GoString() string {
	return s.String()
}

func (s *CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail) GetAuthAction() *string {
	return s.AuthAction
}

func (s *CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail) GetAuthPrincipalDisplayName() *string {
	return s.AuthPrincipalDisplayName
}

func (s *CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail) GetAuthPrincipalOwnerId() *string {
	return s.AuthPrincipalOwnerId
}

func (s *CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail) GetAuthPrincipalType() *string {
	return s.AuthPrincipalType
}

func (s *CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail) GetEncodedDiagnosticMessage() *string {
	return s.EncodedDiagnosticMessage
}

func (s *CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail) GetNoPermissionType() *string {
	return s.NoPermissionType
}

func (s *CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail) GetPolicyType() *string {
	return s.PolicyType
}

func (s *CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail) SetAuthAction(v string) *CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail {
	s.AuthAction = &v
	return s
}

func (s *CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail) SetAuthPrincipalDisplayName(v string) *CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail {
	s.AuthPrincipalDisplayName = &v
	return s
}

func (s *CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail) SetAuthPrincipalOwnerId(v string) *CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail {
	s.AuthPrincipalOwnerId = &v
	return s
}

func (s *CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail) SetAuthPrincipalType(v string) *CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail {
	s.AuthPrincipalType = &v
	return s
}

func (s *CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail) SetEncodedDiagnosticMessage(v string) *CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail {
	s.EncodedDiagnosticMessage = &v
	return s
}

func (s *CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail) SetNoPermissionType(v string) *CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail {
	s.NoPermissionType = &v
	return s
}

func (s *CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail) SetPolicyType(v string) *CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail {
	s.PolicyType = &v
	return s
}

func (s *CreateGatewayVerifyCodeResponseBodyAccessDeniedDetail) Validate() error {
	return dara.Validate(s)
}
