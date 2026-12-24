// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckDGEnabledResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v *CheckDGEnabledResponseBodyAccessDeniedDetail) *CheckDGEnabledResponseBody
	GetAccessDeniedDetail() *CheckDGEnabledResponseBodyAccessDeniedDetail
	SetCode(v string) *CheckDGEnabledResponseBody
	GetCode() *string
	SetData(v string) *CheckDGEnabledResponseBody
	GetData() *string
	SetErrorMsg(v string) *CheckDGEnabledResponseBody
	GetErrorMsg() *string
	SetRequestId(v string) *CheckDGEnabledResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CheckDGEnabledResponseBody
	GetSuccess() *bool
}

type CheckDGEnabledResponseBody struct {
	// The details of the access denial.
	AccessDeniedDetail *CheckDGEnabledResponseBodyAccessDeniedDetail `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty" type:"Struct"`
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
	// true
	Data *string `json:"Data,omitempty" xml:"Data,omitempty"`
	// The error message.
	//
	// example:
	//
	// Not activated
	ErrorMsg *string `json:"ErrorMsg,omitempty" xml:"ErrorMsg,omitempty"`
	// The request ID. You can use this ID to locate logs and troubleshoot issues.
	//
	// example:
	//
	// 8F29E3E9-2847-53BF-ADF0-130E3CEA5C63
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

func (s CheckDGEnabledResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CheckDGEnabledResponseBody) GoString() string {
	return s.String()
}

func (s *CheckDGEnabledResponseBody) GetAccessDeniedDetail() *CheckDGEnabledResponseBodyAccessDeniedDetail {
	return s.AccessDeniedDetail
}

func (s *CheckDGEnabledResponseBody) GetCode() *string {
	return s.Code
}

func (s *CheckDGEnabledResponseBody) GetData() *string {
	return s.Data
}

func (s *CheckDGEnabledResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *CheckDGEnabledResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CheckDGEnabledResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CheckDGEnabledResponseBody) SetAccessDeniedDetail(v *CheckDGEnabledResponseBodyAccessDeniedDetail) *CheckDGEnabledResponseBody {
	s.AccessDeniedDetail = v
	return s
}

func (s *CheckDGEnabledResponseBody) SetCode(v string) *CheckDGEnabledResponseBody {
	s.Code = &v
	return s
}

func (s *CheckDGEnabledResponseBody) SetData(v string) *CheckDGEnabledResponseBody {
	s.Data = &v
	return s
}

func (s *CheckDGEnabledResponseBody) SetErrorMsg(v string) *CheckDGEnabledResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *CheckDGEnabledResponseBody) SetRequestId(v string) *CheckDGEnabledResponseBody {
	s.RequestId = &v
	return s
}

func (s *CheckDGEnabledResponseBody) SetSuccess(v bool) *CheckDGEnabledResponseBody {
	s.Success = &v
	return s
}

func (s *CheckDGEnabledResponseBody) Validate() error {
	if s.AccessDeniedDetail != nil {
		if err := s.AccessDeniedDetail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CheckDGEnabledResponseBodyAccessDeniedDetail struct {
	// The name of the API operation.
	//
	// example:
	//
	// dms-dg:CheckDGEnabled
	AuthAction *string `json:"AuthAction,omitempty" xml:"AuthAction,omitempty"`
	// The identity used for authentication in the request.
	//
	// example:
	//
	// 23894333884425****
	AuthPrincipalDisplayName *string `json:"AuthPrincipalDisplayName,omitempty" xml:"AuthPrincipalDisplayName,omitempty"`
	// The ID of the Alibaba Cloud account to which the authentication principal belongs.
	//
	// example:
	//
	// 1218522260143***
	AuthPrincipalOwnerId *string `json:"AuthPrincipalOwnerId,omitempty" xml:"AuthPrincipalOwnerId,omitempty"`
	// The type of the authorized principal.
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

func (s CheckDGEnabledResponseBodyAccessDeniedDetail) String() string {
	return dara.Prettify(s)
}

func (s CheckDGEnabledResponseBodyAccessDeniedDetail) GoString() string {
	return s.String()
}

func (s *CheckDGEnabledResponseBodyAccessDeniedDetail) GetAuthAction() *string {
	return s.AuthAction
}

func (s *CheckDGEnabledResponseBodyAccessDeniedDetail) GetAuthPrincipalDisplayName() *string {
	return s.AuthPrincipalDisplayName
}

func (s *CheckDGEnabledResponseBodyAccessDeniedDetail) GetAuthPrincipalOwnerId() *string {
	return s.AuthPrincipalOwnerId
}

func (s *CheckDGEnabledResponseBodyAccessDeniedDetail) GetAuthPrincipalType() *string {
	return s.AuthPrincipalType
}

func (s *CheckDGEnabledResponseBodyAccessDeniedDetail) GetEncodedDiagnosticMessage() *string {
	return s.EncodedDiagnosticMessage
}

func (s *CheckDGEnabledResponseBodyAccessDeniedDetail) GetNoPermissionType() *string {
	return s.NoPermissionType
}

func (s *CheckDGEnabledResponseBodyAccessDeniedDetail) GetPolicyType() *string {
	return s.PolicyType
}

func (s *CheckDGEnabledResponseBodyAccessDeniedDetail) SetAuthAction(v string) *CheckDGEnabledResponseBodyAccessDeniedDetail {
	s.AuthAction = &v
	return s
}

func (s *CheckDGEnabledResponseBodyAccessDeniedDetail) SetAuthPrincipalDisplayName(v string) *CheckDGEnabledResponseBodyAccessDeniedDetail {
	s.AuthPrincipalDisplayName = &v
	return s
}

func (s *CheckDGEnabledResponseBodyAccessDeniedDetail) SetAuthPrincipalOwnerId(v string) *CheckDGEnabledResponseBodyAccessDeniedDetail {
	s.AuthPrincipalOwnerId = &v
	return s
}

func (s *CheckDGEnabledResponseBodyAccessDeniedDetail) SetAuthPrincipalType(v string) *CheckDGEnabledResponseBodyAccessDeniedDetail {
	s.AuthPrincipalType = &v
	return s
}

func (s *CheckDGEnabledResponseBodyAccessDeniedDetail) SetEncodedDiagnosticMessage(v string) *CheckDGEnabledResponseBodyAccessDeniedDetail {
	s.EncodedDiagnosticMessage = &v
	return s
}

func (s *CheckDGEnabledResponseBodyAccessDeniedDetail) SetNoPermissionType(v string) *CheckDGEnabledResponseBodyAccessDeniedDetail {
	s.NoPermissionType = &v
	return s
}

func (s *CheckDGEnabledResponseBodyAccessDeniedDetail) SetPolicyType(v string) *CheckDGEnabledResponseBodyAccessDeniedDetail {
	s.PolicyType = &v
	return s
}

func (s *CheckDGEnabledResponseBodyAccessDeniedDetail) Validate() error {
	return dara.Validate(s)
}
