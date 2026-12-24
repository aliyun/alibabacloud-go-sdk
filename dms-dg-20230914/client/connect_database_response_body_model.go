// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iConnectDatabaseResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v *ConnectDatabaseResponseBodyAccessDeniedDetail) *ConnectDatabaseResponseBody
	GetAccessDeniedDetail() *ConnectDatabaseResponseBodyAccessDeniedDetail
	SetCode(v string) *ConnectDatabaseResponseBody
	GetCode() *string
	SetData(v string) *ConnectDatabaseResponseBody
	GetData() *string
	SetErrorMsg(v string) *ConnectDatabaseResponseBody
	GetErrorMsg() *string
	SetRequestId(v string) *ConnectDatabaseResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ConnectDatabaseResponseBody
	GetSuccess() *bool
}

type ConnectDatabaseResponseBody struct {
	// The details of the access denial.
	AccessDeniedDetail *ConnectDatabaseResponseBodyAccessDeniedDetail `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty" type:"Struct"`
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
	// OK
	Data *string `json:"Data,omitempty" xml:"Data,omitempty"`
	// The error message.
	//
	// example:
	//
	// Gateway exception, please launch local dg first
	ErrorMsg *string `json:"ErrorMsg,omitempty" xml:"ErrorMsg,omitempty"`
	// The ID of the request. You can use the ID to locate logs and troubleshoot issues.
	//
	// example:
	//
	// F4EFCDC5-E69C-5A6F-B170-C5379D9D6811
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. Valid values:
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

func (s ConnectDatabaseResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ConnectDatabaseResponseBody) GoString() string {
	return s.String()
}

func (s *ConnectDatabaseResponseBody) GetAccessDeniedDetail() *ConnectDatabaseResponseBodyAccessDeniedDetail {
	return s.AccessDeniedDetail
}

func (s *ConnectDatabaseResponseBody) GetCode() *string {
	return s.Code
}

func (s *ConnectDatabaseResponseBody) GetData() *string {
	return s.Data
}

func (s *ConnectDatabaseResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ConnectDatabaseResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ConnectDatabaseResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ConnectDatabaseResponseBody) SetAccessDeniedDetail(v *ConnectDatabaseResponseBodyAccessDeniedDetail) *ConnectDatabaseResponseBody {
	s.AccessDeniedDetail = v
	return s
}

func (s *ConnectDatabaseResponseBody) SetCode(v string) *ConnectDatabaseResponseBody {
	s.Code = &v
	return s
}

func (s *ConnectDatabaseResponseBody) SetData(v string) *ConnectDatabaseResponseBody {
	s.Data = &v
	return s
}

func (s *ConnectDatabaseResponseBody) SetErrorMsg(v string) *ConnectDatabaseResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ConnectDatabaseResponseBody) SetRequestId(v string) *ConnectDatabaseResponseBody {
	s.RequestId = &v
	return s
}

func (s *ConnectDatabaseResponseBody) SetSuccess(v bool) *ConnectDatabaseResponseBody {
	s.Success = &v
	return s
}

func (s *ConnectDatabaseResponseBody) Validate() error {
	if s.AccessDeniedDetail != nil {
		if err := s.AccessDeniedDetail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ConnectDatabaseResponseBodyAccessDeniedDetail struct {
	// The name of the API operation.
	//
	// example:
	//
	// dms-dg:ConnectDatabase
	AuthAction *string `json:"AuthAction,omitempty" xml:"AuthAction,omitempty"`
	// The identity used for authentication in the request.
	//
	// example:
	//
	// 23894333884425****
	AuthPrincipalDisplayName *string `json:"AuthPrincipalDisplayName,omitempty" xml:"AuthPrincipalDisplayName,omitempty"`
	// The ID of the principal owner.
	//
	// example:
	//
	// 1218522260143***
	AuthPrincipalOwnerId *string `json:"AuthPrincipalOwnerId,omitempty" xml:"AuthPrincipalOwnerId,omitempty"`
	// The type of the principal.
	//
	// example:
	//
	// SubUser
	AuthPrincipalType *string `json:"AuthPrincipalType,omitempty" xml:"AuthPrincipalType,omitempty"`
	// The encoded full diagnostic message.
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

func (s ConnectDatabaseResponseBodyAccessDeniedDetail) String() string {
	return dara.Prettify(s)
}

func (s ConnectDatabaseResponseBodyAccessDeniedDetail) GoString() string {
	return s.String()
}

func (s *ConnectDatabaseResponseBodyAccessDeniedDetail) GetAuthAction() *string {
	return s.AuthAction
}

func (s *ConnectDatabaseResponseBodyAccessDeniedDetail) GetAuthPrincipalDisplayName() *string {
	return s.AuthPrincipalDisplayName
}

func (s *ConnectDatabaseResponseBodyAccessDeniedDetail) GetAuthPrincipalOwnerId() *string {
	return s.AuthPrincipalOwnerId
}

func (s *ConnectDatabaseResponseBodyAccessDeniedDetail) GetAuthPrincipalType() *string {
	return s.AuthPrincipalType
}

func (s *ConnectDatabaseResponseBodyAccessDeniedDetail) GetEncodedDiagnosticMessage() *string {
	return s.EncodedDiagnosticMessage
}

func (s *ConnectDatabaseResponseBodyAccessDeniedDetail) GetNoPermissionType() *string {
	return s.NoPermissionType
}

func (s *ConnectDatabaseResponseBodyAccessDeniedDetail) GetPolicyType() *string {
	return s.PolicyType
}

func (s *ConnectDatabaseResponseBodyAccessDeniedDetail) SetAuthAction(v string) *ConnectDatabaseResponseBodyAccessDeniedDetail {
	s.AuthAction = &v
	return s
}

func (s *ConnectDatabaseResponseBodyAccessDeniedDetail) SetAuthPrincipalDisplayName(v string) *ConnectDatabaseResponseBodyAccessDeniedDetail {
	s.AuthPrincipalDisplayName = &v
	return s
}

func (s *ConnectDatabaseResponseBodyAccessDeniedDetail) SetAuthPrincipalOwnerId(v string) *ConnectDatabaseResponseBodyAccessDeniedDetail {
	s.AuthPrincipalOwnerId = &v
	return s
}

func (s *ConnectDatabaseResponseBodyAccessDeniedDetail) SetAuthPrincipalType(v string) *ConnectDatabaseResponseBodyAccessDeniedDetail {
	s.AuthPrincipalType = &v
	return s
}

func (s *ConnectDatabaseResponseBodyAccessDeniedDetail) SetEncodedDiagnosticMessage(v string) *ConnectDatabaseResponseBodyAccessDeniedDetail {
	s.EncodedDiagnosticMessage = &v
	return s
}

func (s *ConnectDatabaseResponseBodyAccessDeniedDetail) SetNoPermissionType(v string) *ConnectDatabaseResponseBodyAccessDeniedDetail {
	s.NoPermissionType = &v
	return s
}

func (s *ConnectDatabaseResponseBodyAccessDeniedDetail) SetPolicyType(v string) *ConnectDatabaseResponseBodyAccessDeniedDetail {
	s.PolicyType = &v
	return s
}

func (s *ConnectDatabaseResponseBodyAccessDeniedDetail) Validate() error {
	return dara.Validate(s)
}
