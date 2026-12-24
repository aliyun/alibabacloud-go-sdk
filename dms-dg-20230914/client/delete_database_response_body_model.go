// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDatabaseResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v *DeleteDatabaseResponseBodyAccessDeniedDetail) *DeleteDatabaseResponseBody
	GetAccessDeniedDetail() *DeleteDatabaseResponseBodyAccessDeniedDetail
	SetCode(v string) *DeleteDatabaseResponseBody
	GetCode() *string
	SetData(v string) *DeleteDatabaseResponseBody
	GetData() *string
	SetErrorMsg(v string) *DeleteDatabaseResponseBody
	GetErrorMsg() *string
	SetRequestId(v string) *DeleteDatabaseResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteDatabaseResponseBody
	GetSuccess() *bool
}

type DeleteDatabaseResponseBody struct {
	// The details of the request failure.
	AccessDeniedDetail *DeleteDatabaseResponseBodyAccessDeniedDetail `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty" type:"Struct"`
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
	// B9FB545B-03E3-5AE3-9D9E-2FE26EE2C48F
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

func (s DeleteDatabaseResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteDatabaseResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteDatabaseResponseBody) GetAccessDeniedDetail() *DeleteDatabaseResponseBodyAccessDeniedDetail {
	return s.AccessDeniedDetail
}

func (s *DeleteDatabaseResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteDatabaseResponseBody) GetData() *string {
	return s.Data
}

func (s *DeleteDatabaseResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *DeleteDatabaseResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteDatabaseResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteDatabaseResponseBody) SetAccessDeniedDetail(v *DeleteDatabaseResponseBodyAccessDeniedDetail) *DeleteDatabaseResponseBody {
	s.AccessDeniedDetail = v
	return s
}

func (s *DeleteDatabaseResponseBody) SetCode(v string) *DeleteDatabaseResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteDatabaseResponseBody) SetData(v string) *DeleteDatabaseResponseBody {
	s.Data = &v
	return s
}

func (s *DeleteDatabaseResponseBody) SetErrorMsg(v string) *DeleteDatabaseResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *DeleteDatabaseResponseBody) SetRequestId(v string) *DeleteDatabaseResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteDatabaseResponseBody) SetSuccess(v bool) *DeleteDatabaseResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteDatabaseResponseBody) Validate() error {
	if s.AccessDeniedDetail != nil {
		if err := s.AccessDeniedDetail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DeleteDatabaseResponseBodyAccessDeniedDetail struct {
	// The API operation name.
	//
	// example:
	//
	// dms-dg:DeleteDatabase
	AuthAction *string `json:"AuthAction,omitempty" xml:"AuthAction,omitempty"`
	// The identity identifier used for authentication in the request.
	//
	// example:
	//
	// 23894333884425****
	AuthPrincipalDisplayName *string `json:"AuthPrincipalDisplayName,omitempty" xml:"AuthPrincipalDisplayName,omitempty"`
	// The ID of the authorized principal owner.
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

func (s DeleteDatabaseResponseBodyAccessDeniedDetail) String() string {
	return dara.Prettify(s)
}

func (s DeleteDatabaseResponseBodyAccessDeniedDetail) GoString() string {
	return s.String()
}

func (s *DeleteDatabaseResponseBodyAccessDeniedDetail) GetAuthAction() *string {
	return s.AuthAction
}

func (s *DeleteDatabaseResponseBodyAccessDeniedDetail) GetAuthPrincipalDisplayName() *string {
	return s.AuthPrincipalDisplayName
}

func (s *DeleteDatabaseResponseBodyAccessDeniedDetail) GetAuthPrincipalOwnerId() *string {
	return s.AuthPrincipalOwnerId
}

func (s *DeleteDatabaseResponseBodyAccessDeniedDetail) GetAuthPrincipalType() *string {
	return s.AuthPrincipalType
}

func (s *DeleteDatabaseResponseBodyAccessDeniedDetail) GetEncodedDiagnosticMessage() *string {
	return s.EncodedDiagnosticMessage
}

func (s *DeleteDatabaseResponseBodyAccessDeniedDetail) GetNoPermissionType() *string {
	return s.NoPermissionType
}

func (s *DeleteDatabaseResponseBodyAccessDeniedDetail) GetPolicyType() *string {
	return s.PolicyType
}

func (s *DeleteDatabaseResponseBodyAccessDeniedDetail) SetAuthAction(v string) *DeleteDatabaseResponseBodyAccessDeniedDetail {
	s.AuthAction = &v
	return s
}

func (s *DeleteDatabaseResponseBodyAccessDeniedDetail) SetAuthPrincipalDisplayName(v string) *DeleteDatabaseResponseBodyAccessDeniedDetail {
	s.AuthPrincipalDisplayName = &v
	return s
}

func (s *DeleteDatabaseResponseBodyAccessDeniedDetail) SetAuthPrincipalOwnerId(v string) *DeleteDatabaseResponseBodyAccessDeniedDetail {
	s.AuthPrincipalOwnerId = &v
	return s
}

func (s *DeleteDatabaseResponseBodyAccessDeniedDetail) SetAuthPrincipalType(v string) *DeleteDatabaseResponseBodyAccessDeniedDetail {
	s.AuthPrincipalType = &v
	return s
}

func (s *DeleteDatabaseResponseBodyAccessDeniedDetail) SetEncodedDiagnosticMessage(v string) *DeleteDatabaseResponseBodyAccessDeniedDetail {
	s.EncodedDiagnosticMessage = &v
	return s
}

func (s *DeleteDatabaseResponseBodyAccessDeniedDetail) SetNoPermissionType(v string) *DeleteDatabaseResponseBodyAccessDeniedDetail {
	s.NoPermissionType = &v
	return s
}

func (s *DeleteDatabaseResponseBodyAccessDeniedDetail) SetPolicyType(v string) *DeleteDatabaseResponseBodyAccessDeniedDetail {
	s.PolicyType = &v
	return s
}

func (s *DeleteDatabaseResponseBodyAccessDeniedDetail) Validate() error {
	return dara.Validate(s)
}
