// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyGatewayResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v *ModifyGatewayResponseBodyAccessDeniedDetail) *ModifyGatewayResponseBody
	GetAccessDeniedDetail() *ModifyGatewayResponseBodyAccessDeniedDetail
	SetCode(v string) *ModifyGatewayResponseBody
	GetCode() *string
	SetData(v string) *ModifyGatewayResponseBody
	GetData() *string
	SetErrorMsg(v string) *ModifyGatewayResponseBody
	GetErrorMsg() *string
	SetRequestId(v string) *ModifyGatewayResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ModifyGatewayResponseBody
	GetSuccess() *bool
}

type ModifyGatewayResponseBody struct {
	// Details of the request failure.
	AccessDeniedDetail *ModifyGatewayResponseBodyAccessDeniedDetail `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty" type:"Struct"`
	// The response code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The result of the operation.
	//
	// example:
	//
	// SUCCESS
	Data *string `json:"Data,omitempty" xml:"Data,omitempty"`
	// The error message.
	//
	// example:
	//
	// Gateway exception, please launch local dg first
	ErrorMsg *string `json:"ErrorMsg,omitempty" xml:"ErrorMsg,omitempty"`
	// The request ID. You can use this ID to trace logs and troubleshoot issues.
	//
	// example:
	//
	// 18071187-5EA1-5DD4-AAD9-F27C5713CD1C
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

func (s ModifyGatewayResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyGatewayResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyGatewayResponseBody) GetAccessDeniedDetail() *ModifyGatewayResponseBodyAccessDeniedDetail {
	return s.AccessDeniedDetail
}

func (s *ModifyGatewayResponseBody) GetCode() *string {
	return s.Code
}

func (s *ModifyGatewayResponseBody) GetData() *string {
	return s.Data
}

func (s *ModifyGatewayResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ModifyGatewayResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyGatewayResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ModifyGatewayResponseBody) SetAccessDeniedDetail(v *ModifyGatewayResponseBodyAccessDeniedDetail) *ModifyGatewayResponseBody {
	s.AccessDeniedDetail = v
	return s
}

func (s *ModifyGatewayResponseBody) SetCode(v string) *ModifyGatewayResponseBody {
	s.Code = &v
	return s
}

func (s *ModifyGatewayResponseBody) SetData(v string) *ModifyGatewayResponseBody {
	s.Data = &v
	return s
}

func (s *ModifyGatewayResponseBody) SetErrorMsg(v string) *ModifyGatewayResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ModifyGatewayResponseBody) SetRequestId(v string) *ModifyGatewayResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyGatewayResponseBody) SetSuccess(v bool) *ModifyGatewayResponseBody {
	s.Success = &v
	return s
}

func (s *ModifyGatewayResponseBody) Validate() error {
	if s.AccessDeniedDetail != nil {
		if err := s.AccessDeniedDetail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ModifyGatewayResponseBodyAccessDeniedDetail struct {
	// The API operation that was performed.
	//
	// example:
	//
	// dms-dg:ModifyGateway
	AuthAction *string `json:"AuthAction,omitempty" xml:"AuthAction,omitempty"`
	// The display name of the authentication principal.
	//
	// example:
	//
	// 23894333884425****
	AuthPrincipalDisplayName *string `json:"AuthPrincipalDisplayName,omitempty" xml:"AuthPrincipalDisplayName,omitempty"`
	// The owner ID of the authentication principal.
	//
	// example:
	//
	// 1218522260143***
	AuthPrincipalOwnerId *string `json:"AuthPrincipalOwnerId,omitempty" xml:"AuthPrincipalOwnerId,omitempty"`
	// The type of the authentication principal.
	//
	// example:
	//
	// SubUser
	AuthPrincipalType *string `json:"AuthPrincipalType,omitempty" xml:"AuthPrincipalType,omitempty"`
	// The complete encoded diagnostic message.
	//
	// example:
	//
	// AQEAAAAAaQQYWjRDMkY1NjE1LTQwRDMtNTIyOS1BQjg0LTg0NDE0OTVCNTIwOA==
	EncodedDiagnosticMessage *string `json:"EncodedDiagnosticMessage,omitempty" xml:"EncodedDiagnosticMessage,omitempty"`
	// The reason for the authentication failure.
	//
	// example:
	//
	// ExplicitDeny
	NoPermissionType *string `json:"NoPermissionType,omitempty" xml:"NoPermissionType,omitempty"`
	// The type of policy that caused the authentication failure.
	//
	// example:
	//
	// COST_OPTIMIZED
	PolicyType *string `json:"PolicyType,omitempty" xml:"PolicyType,omitempty"`
}

func (s ModifyGatewayResponseBodyAccessDeniedDetail) String() string {
	return dara.Prettify(s)
}

func (s ModifyGatewayResponseBodyAccessDeniedDetail) GoString() string {
	return s.String()
}

func (s *ModifyGatewayResponseBodyAccessDeniedDetail) GetAuthAction() *string {
	return s.AuthAction
}

func (s *ModifyGatewayResponseBodyAccessDeniedDetail) GetAuthPrincipalDisplayName() *string {
	return s.AuthPrincipalDisplayName
}

func (s *ModifyGatewayResponseBodyAccessDeniedDetail) GetAuthPrincipalOwnerId() *string {
	return s.AuthPrincipalOwnerId
}

func (s *ModifyGatewayResponseBodyAccessDeniedDetail) GetAuthPrincipalType() *string {
	return s.AuthPrincipalType
}

func (s *ModifyGatewayResponseBodyAccessDeniedDetail) GetEncodedDiagnosticMessage() *string {
	return s.EncodedDiagnosticMessage
}

func (s *ModifyGatewayResponseBodyAccessDeniedDetail) GetNoPermissionType() *string {
	return s.NoPermissionType
}

func (s *ModifyGatewayResponseBodyAccessDeniedDetail) GetPolicyType() *string {
	return s.PolicyType
}

func (s *ModifyGatewayResponseBodyAccessDeniedDetail) SetAuthAction(v string) *ModifyGatewayResponseBodyAccessDeniedDetail {
	s.AuthAction = &v
	return s
}

func (s *ModifyGatewayResponseBodyAccessDeniedDetail) SetAuthPrincipalDisplayName(v string) *ModifyGatewayResponseBodyAccessDeniedDetail {
	s.AuthPrincipalDisplayName = &v
	return s
}

func (s *ModifyGatewayResponseBodyAccessDeniedDetail) SetAuthPrincipalOwnerId(v string) *ModifyGatewayResponseBodyAccessDeniedDetail {
	s.AuthPrincipalOwnerId = &v
	return s
}

func (s *ModifyGatewayResponseBodyAccessDeniedDetail) SetAuthPrincipalType(v string) *ModifyGatewayResponseBodyAccessDeniedDetail {
	s.AuthPrincipalType = &v
	return s
}

func (s *ModifyGatewayResponseBodyAccessDeniedDetail) SetEncodedDiagnosticMessage(v string) *ModifyGatewayResponseBodyAccessDeniedDetail {
	s.EncodedDiagnosticMessage = &v
	return s
}

func (s *ModifyGatewayResponseBodyAccessDeniedDetail) SetNoPermissionType(v string) *ModifyGatewayResponseBodyAccessDeniedDetail {
	s.NoPermissionType = &v
	return s
}

func (s *ModifyGatewayResponseBodyAccessDeniedDetail) SetPolicyType(v string) *ModifyGatewayResponseBodyAccessDeniedDetail {
	s.PolicyType = &v
	return s
}

func (s *ModifyGatewayResponseBodyAccessDeniedDetail) Validate() error {
	return dara.Validate(s)
}
