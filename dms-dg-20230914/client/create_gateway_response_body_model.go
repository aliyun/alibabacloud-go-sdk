// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGatewayResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v *CreateGatewayResponseBodyAccessDeniedDetail) *CreateGatewayResponseBody
	GetAccessDeniedDetail() *CreateGatewayResponseBodyAccessDeniedDetail
	SetCode(v string) *CreateGatewayResponseBody
	GetCode() *string
	SetData(v string) *CreateGatewayResponseBody
	GetData() *string
	SetErrorMsg(v string) *CreateGatewayResponseBody
	GetErrorMsg() *string
	SetRequestId(v string) *CreateGatewayResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateGatewayResponseBody
	GetSuccess() *bool
}

type CreateGatewayResponseBody struct {
	// The details of the access denial.
	AccessDeniedDetail *CreateGatewayResponseBodyAccessDeniedDetail `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty" type:"Struct"`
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
	// dg-nmz841r7b681****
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
	// A9A8885B-3626-592E-9149-8D2971A545AD
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. Valid values:
	//
	// - **true**: The request is successful.
	//
	// - **false**: The request failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CreateGatewayResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewayResponseBody) GoString() string {
	return s.String()
}

func (s *CreateGatewayResponseBody) GetAccessDeniedDetail() *CreateGatewayResponseBodyAccessDeniedDetail {
	return s.AccessDeniedDetail
}

func (s *CreateGatewayResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateGatewayResponseBody) GetData() *string {
	return s.Data
}

func (s *CreateGatewayResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *CreateGatewayResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateGatewayResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateGatewayResponseBody) SetAccessDeniedDetail(v *CreateGatewayResponseBodyAccessDeniedDetail) *CreateGatewayResponseBody {
	s.AccessDeniedDetail = v
	return s
}

func (s *CreateGatewayResponseBody) SetCode(v string) *CreateGatewayResponseBody {
	s.Code = &v
	return s
}

func (s *CreateGatewayResponseBody) SetData(v string) *CreateGatewayResponseBody {
	s.Data = &v
	return s
}

func (s *CreateGatewayResponseBody) SetErrorMsg(v string) *CreateGatewayResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *CreateGatewayResponseBody) SetRequestId(v string) *CreateGatewayResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateGatewayResponseBody) SetSuccess(v bool) *CreateGatewayResponseBody {
	s.Success = &v
	return s
}

func (s *CreateGatewayResponseBody) Validate() error {
	if s.AccessDeniedDetail != nil {
		if err := s.AccessDeniedDetail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateGatewayResponseBodyAccessDeniedDetail struct {
	// The name of the API operation.
	//
	// example:
	//
	// dms-dg:CreateGateway
	AuthAction *string `json:"AuthAction,omitempty" xml:"AuthAction,omitempty"`
	// The identity used for authentication in the request.
	//
	// example:
	//
	// 23894333884425****
	AuthPrincipalDisplayName *string `json:"AuthPrincipalDisplayName,omitempty" xml:"AuthPrincipalDisplayName,omitempty"`
	// The ID of the owner of the authenticated principal.
	//
	// example:
	//
	// 1218522260143***
	AuthPrincipalOwnerId *string `json:"AuthPrincipalOwnerId,omitempty" xml:"AuthPrincipalOwnerId,omitempty"`
	// The type of the authenticated principal.
	//
	// example:
	//
	// SubUser
	AuthPrincipalType *string `json:"AuthPrincipalType,omitempty" xml:"AuthPrincipalType,omitempty"`
	// The encoded diagnostic message.
	//
	// example:
	//
	// AQEAAAAAaaZEZjJGOTRFMjY0LUZCREUtNTY0MS04N0MzLTAzMkZEMzBBMzE3RQ==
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

func (s CreateGatewayResponseBodyAccessDeniedDetail) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewayResponseBodyAccessDeniedDetail) GoString() string {
	return s.String()
}

func (s *CreateGatewayResponseBodyAccessDeniedDetail) GetAuthAction() *string {
	return s.AuthAction
}

func (s *CreateGatewayResponseBodyAccessDeniedDetail) GetAuthPrincipalDisplayName() *string {
	return s.AuthPrincipalDisplayName
}

func (s *CreateGatewayResponseBodyAccessDeniedDetail) GetAuthPrincipalOwnerId() *string {
	return s.AuthPrincipalOwnerId
}

func (s *CreateGatewayResponseBodyAccessDeniedDetail) GetAuthPrincipalType() *string {
	return s.AuthPrincipalType
}

func (s *CreateGatewayResponseBodyAccessDeniedDetail) GetEncodedDiagnosticMessage() *string {
	return s.EncodedDiagnosticMessage
}

func (s *CreateGatewayResponseBodyAccessDeniedDetail) GetNoPermissionType() *string {
	return s.NoPermissionType
}

func (s *CreateGatewayResponseBodyAccessDeniedDetail) GetPolicyType() *string {
	return s.PolicyType
}

func (s *CreateGatewayResponseBodyAccessDeniedDetail) SetAuthAction(v string) *CreateGatewayResponseBodyAccessDeniedDetail {
	s.AuthAction = &v
	return s
}

func (s *CreateGatewayResponseBodyAccessDeniedDetail) SetAuthPrincipalDisplayName(v string) *CreateGatewayResponseBodyAccessDeniedDetail {
	s.AuthPrincipalDisplayName = &v
	return s
}

func (s *CreateGatewayResponseBodyAccessDeniedDetail) SetAuthPrincipalOwnerId(v string) *CreateGatewayResponseBodyAccessDeniedDetail {
	s.AuthPrincipalOwnerId = &v
	return s
}

func (s *CreateGatewayResponseBodyAccessDeniedDetail) SetAuthPrincipalType(v string) *CreateGatewayResponseBodyAccessDeniedDetail {
	s.AuthPrincipalType = &v
	return s
}

func (s *CreateGatewayResponseBodyAccessDeniedDetail) SetEncodedDiagnosticMessage(v string) *CreateGatewayResponseBodyAccessDeniedDetail {
	s.EncodedDiagnosticMessage = &v
	return s
}

func (s *CreateGatewayResponseBodyAccessDeniedDetail) SetNoPermissionType(v string) *CreateGatewayResponseBodyAccessDeniedDetail {
	s.NoPermissionType = &v
	return s
}

func (s *CreateGatewayResponseBodyAccessDeniedDetail) SetPolicyType(v string) *CreateGatewayResponseBodyAccessDeniedDetail {
	s.PolicyType = &v
	return s
}

func (s *CreateGatewayResponseBodyAccessDeniedDetail) Validate() error {
	return dara.Validate(s)
}
