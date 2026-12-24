// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyDatabaseResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v *ModifyDatabaseResponseBodyAccessDeniedDetail) *ModifyDatabaseResponseBody
	GetAccessDeniedDetail() *ModifyDatabaseResponseBodyAccessDeniedDetail
	SetCode(v string) *ModifyDatabaseResponseBody
	GetCode() *string
	SetData(v string) *ModifyDatabaseResponseBody
	GetData() *string
	SetErrorMsg(v string) *ModifyDatabaseResponseBody
	GetErrorMsg() *string
	SetRequestId(v string) *ModifyDatabaseResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ModifyDatabaseResponseBody
	GetSuccess() *bool
}

type ModifyDatabaseResponseBody struct {
	// The details of the access denial.
	AccessDeniedDetail *ModifyDatabaseResponseBodyAccessDeniedDetail `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty" type:"Struct"`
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
	// SUCCESS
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
	// 8F29E3E9-2847-53BF-ADF0-130E3CEA5C63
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

func (s ModifyDatabaseResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyDatabaseResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyDatabaseResponseBody) GetAccessDeniedDetail() *ModifyDatabaseResponseBodyAccessDeniedDetail {
	return s.AccessDeniedDetail
}

func (s *ModifyDatabaseResponseBody) GetCode() *string {
	return s.Code
}

func (s *ModifyDatabaseResponseBody) GetData() *string {
	return s.Data
}

func (s *ModifyDatabaseResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ModifyDatabaseResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyDatabaseResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ModifyDatabaseResponseBody) SetAccessDeniedDetail(v *ModifyDatabaseResponseBodyAccessDeniedDetail) *ModifyDatabaseResponseBody {
	s.AccessDeniedDetail = v
	return s
}

func (s *ModifyDatabaseResponseBody) SetCode(v string) *ModifyDatabaseResponseBody {
	s.Code = &v
	return s
}

func (s *ModifyDatabaseResponseBody) SetData(v string) *ModifyDatabaseResponseBody {
	s.Data = &v
	return s
}

func (s *ModifyDatabaseResponseBody) SetErrorMsg(v string) *ModifyDatabaseResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ModifyDatabaseResponseBody) SetRequestId(v string) *ModifyDatabaseResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyDatabaseResponseBody) SetSuccess(v bool) *ModifyDatabaseResponseBody {
	s.Success = &v
	return s
}

func (s *ModifyDatabaseResponseBody) Validate() error {
	if s.AccessDeniedDetail != nil {
		if err := s.AccessDeniedDetail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ModifyDatabaseResponseBodyAccessDeniedDetail struct {
	// The API operation name.
	//
	// example:
	//
	// dms-dg:ModifyDatabase
	AuthAction *string `json:"AuthAction,omitempty" xml:"AuthAction,omitempty"`
	// The identity identifier used for authentication in the request.
	//
	// example:
	//
	// 23894333884425****
	AuthPrincipalDisplayName *string `json:"AuthPrincipalDisplayName,omitempty" xml:"AuthPrincipalDisplayName,omitempty"`
	// The owner ID of the authorization principal.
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
	// AQEAAAAAaQQYWjRDMkY1NjE1LTQwRDMtNTIyOS1BQjg0LTg0NDE0OTVCNTIwOA==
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

func (s ModifyDatabaseResponseBodyAccessDeniedDetail) String() string {
	return dara.Prettify(s)
}

func (s ModifyDatabaseResponseBodyAccessDeniedDetail) GoString() string {
	return s.String()
}

func (s *ModifyDatabaseResponseBodyAccessDeniedDetail) GetAuthAction() *string {
	return s.AuthAction
}

func (s *ModifyDatabaseResponseBodyAccessDeniedDetail) GetAuthPrincipalDisplayName() *string {
	return s.AuthPrincipalDisplayName
}

func (s *ModifyDatabaseResponseBodyAccessDeniedDetail) GetAuthPrincipalOwnerId() *string {
	return s.AuthPrincipalOwnerId
}

func (s *ModifyDatabaseResponseBodyAccessDeniedDetail) GetAuthPrincipalType() *string {
	return s.AuthPrincipalType
}

func (s *ModifyDatabaseResponseBodyAccessDeniedDetail) GetEncodedDiagnosticMessage() *string {
	return s.EncodedDiagnosticMessage
}

func (s *ModifyDatabaseResponseBodyAccessDeniedDetail) GetNoPermissionType() *string {
	return s.NoPermissionType
}

func (s *ModifyDatabaseResponseBodyAccessDeniedDetail) GetPolicyType() *string {
	return s.PolicyType
}

func (s *ModifyDatabaseResponseBodyAccessDeniedDetail) SetAuthAction(v string) *ModifyDatabaseResponseBodyAccessDeniedDetail {
	s.AuthAction = &v
	return s
}

func (s *ModifyDatabaseResponseBodyAccessDeniedDetail) SetAuthPrincipalDisplayName(v string) *ModifyDatabaseResponseBodyAccessDeniedDetail {
	s.AuthPrincipalDisplayName = &v
	return s
}

func (s *ModifyDatabaseResponseBodyAccessDeniedDetail) SetAuthPrincipalOwnerId(v string) *ModifyDatabaseResponseBodyAccessDeniedDetail {
	s.AuthPrincipalOwnerId = &v
	return s
}

func (s *ModifyDatabaseResponseBodyAccessDeniedDetail) SetAuthPrincipalType(v string) *ModifyDatabaseResponseBodyAccessDeniedDetail {
	s.AuthPrincipalType = &v
	return s
}

func (s *ModifyDatabaseResponseBodyAccessDeniedDetail) SetEncodedDiagnosticMessage(v string) *ModifyDatabaseResponseBodyAccessDeniedDetail {
	s.EncodedDiagnosticMessage = &v
	return s
}

func (s *ModifyDatabaseResponseBodyAccessDeniedDetail) SetNoPermissionType(v string) *ModifyDatabaseResponseBodyAccessDeniedDetail {
	s.NoPermissionType = &v
	return s
}

func (s *ModifyDatabaseResponseBodyAccessDeniedDetail) SetPolicyType(v string) *ModifyDatabaseResponseBodyAccessDeniedDetail {
	s.PolicyType = &v
	return s
}

func (s *ModifyDatabaseResponseBodyAccessDeniedDetail) Validate() error {
	return dara.Validate(s)
}
