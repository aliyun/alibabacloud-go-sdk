// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRetryDatabaseResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v *RetryDatabaseResponseBodyAccessDeniedDetail) *RetryDatabaseResponseBody
	GetAccessDeniedDetail() *RetryDatabaseResponseBodyAccessDeniedDetail
	SetCode(v string) *RetryDatabaseResponseBody
	GetCode() *string
	SetData(v string) *RetryDatabaseResponseBody
	GetData() *string
	SetErrorMsg(v string) *RetryDatabaseResponseBody
	GetErrorMsg() *string
	SetRequestId(v string) *RetryDatabaseResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *RetryDatabaseResponseBody
	GetSuccess() *bool
}

type RetryDatabaseResponseBody struct {
	// The details of the request failure.
	AccessDeniedDetail *RetryDatabaseResponseBodyAccessDeniedDetail `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty" type:"Struct"`
	// The response code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The result of the request.
	//
	// example:
	//
	// SUCCESS
	Data *string `json:"Data,omitempty" xml:"Data,omitempty"`
	// The error message that is returned if the request fails.
	//
	// example:
	//
	// Gateway exception, please launch local dg first
	ErrorMsg *string `json:"ErrorMsg,omitempty" xml:"ErrorMsg,omitempty"`
	// The request ID. You can use this ID to locate logs and troubleshoot issues.
	//
	// example:
	//
	// 19EDB8E2-FCE6-5797-91F4-80F832C90371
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

func (s RetryDatabaseResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RetryDatabaseResponseBody) GoString() string {
	return s.String()
}

func (s *RetryDatabaseResponseBody) GetAccessDeniedDetail() *RetryDatabaseResponseBodyAccessDeniedDetail {
	return s.AccessDeniedDetail
}

func (s *RetryDatabaseResponseBody) GetCode() *string {
	return s.Code
}

func (s *RetryDatabaseResponseBody) GetData() *string {
	return s.Data
}

func (s *RetryDatabaseResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *RetryDatabaseResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RetryDatabaseResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *RetryDatabaseResponseBody) SetAccessDeniedDetail(v *RetryDatabaseResponseBodyAccessDeniedDetail) *RetryDatabaseResponseBody {
	s.AccessDeniedDetail = v
	return s
}

func (s *RetryDatabaseResponseBody) SetCode(v string) *RetryDatabaseResponseBody {
	s.Code = &v
	return s
}

func (s *RetryDatabaseResponseBody) SetData(v string) *RetryDatabaseResponseBody {
	s.Data = &v
	return s
}

func (s *RetryDatabaseResponseBody) SetErrorMsg(v string) *RetryDatabaseResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *RetryDatabaseResponseBody) SetRequestId(v string) *RetryDatabaseResponseBody {
	s.RequestId = &v
	return s
}

func (s *RetryDatabaseResponseBody) SetSuccess(v bool) *RetryDatabaseResponseBody {
	s.Success = &v
	return s
}

func (s *RetryDatabaseResponseBody) Validate() error {
	if s.AccessDeniedDetail != nil {
		if err := s.AccessDeniedDetail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type RetryDatabaseResponseBodyAccessDeniedDetail struct {
	// The name of the API operation.
	//
	// example:
	//
	// dms-dg:RetryDatabase
	AuthAction *string `json:"AuthAction,omitempty" xml:"AuthAction,omitempty"`
	// The display name of the authorization principal.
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
	// The complete, encoded diagnostic information.
	//
	// example:
	//
	// AQFpaFA9aWhQPUVGNTY4MDU3LTE1OEQtMzYwMi05RkM5LUM0MEJGRjA4RkExOQ==
	EncodedDiagnosticMessage *string `json:"EncodedDiagnosticMessage,omitempty" xml:"EncodedDiagnosticMessage,omitempty"`
	// The reason why the authorization failed.
	//
	// example:
	//
	// ExplicitDeny
	NoPermissionType *string `json:"NoPermissionType,omitempty" xml:"NoPermissionType,omitempty"`
	// The type of the policy that caused the authorization to fail.
	//
	// example:
	//
	// COST_OPTIMIZED
	PolicyType *string `json:"PolicyType,omitempty" xml:"PolicyType,omitempty"`
}

func (s RetryDatabaseResponseBodyAccessDeniedDetail) String() string {
	return dara.Prettify(s)
}

func (s RetryDatabaseResponseBodyAccessDeniedDetail) GoString() string {
	return s.String()
}

func (s *RetryDatabaseResponseBodyAccessDeniedDetail) GetAuthAction() *string {
	return s.AuthAction
}

func (s *RetryDatabaseResponseBodyAccessDeniedDetail) GetAuthPrincipalDisplayName() *string {
	return s.AuthPrincipalDisplayName
}

func (s *RetryDatabaseResponseBodyAccessDeniedDetail) GetAuthPrincipalOwnerId() *string {
	return s.AuthPrincipalOwnerId
}

func (s *RetryDatabaseResponseBodyAccessDeniedDetail) GetAuthPrincipalType() *string {
	return s.AuthPrincipalType
}

func (s *RetryDatabaseResponseBodyAccessDeniedDetail) GetEncodedDiagnosticMessage() *string {
	return s.EncodedDiagnosticMessage
}

func (s *RetryDatabaseResponseBodyAccessDeniedDetail) GetNoPermissionType() *string {
	return s.NoPermissionType
}

func (s *RetryDatabaseResponseBodyAccessDeniedDetail) GetPolicyType() *string {
	return s.PolicyType
}

func (s *RetryDatabaseResponseBodyAccessDeniedDetail) SetAuthAction(v string) *RetryDatabaseResponseBodyAccessDeniedDetail {
	s.AuthAction = &v
	return s
}

func (s *RetryDatabaseResponseBodyAccessDeniedDetail) SetAuthPrincipalDisplayName(v string) *RetryDatabaseResponseBodyAccessDeniedDetail {
	s.AuthPrincipalDisplayName = &v
	return s
}

func (s *RetryDatabaseResponseBodyAccessDeniedDetail) SetAuthPrincipalOwnerId(v string) *RetryDatabaseResponseBodyAccessDeniedDetail {
	s.AuthPrincipalOwnerId = &v
	return s
}

func (s *RetryDatabaseResponseBodyAccessDeniedDetail) SetAuthPrincipalType(v string) *RetryDatabaseResponseBodyAccessDeniedDetail {
	s.AuthPrincipalType = &v
	return s
}

func (s *RetryDatabaseResponseBodyAccessDeniedDetail) SetEncodedDiagnosticMessage(v string) *RetryDatabaseResponseBodyAccessDeniedDetail {
	s.EncodedDiagnosticMessage = &v
	return s
}

func (s *RetryDatabaseResponseBodyAccessDeniedDetail) SetNoPermissionType(v string) *RetryDatabaseResponseBodyAccessDeniedDetail {
	s.NoPermissionType = &v
	return s
}

func (s *RetryDatabaseResponseBodyAccessDeniedDetail) SetPolicyType(v string) *RetryDatabaseResponseBodyAccessDeniedDetail {
	s.PolicyType = &v
	return s
}

func (s *RetryDatabaseResponseBodyAccessDeniedDetail) Validate() error {
	return dara.Validate(s)
}
