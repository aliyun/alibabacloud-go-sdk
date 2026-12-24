// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddDatabaseListResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v *AddDatabaseListResponseBodyAccessDeniedDetail) *AddDatabaseListResponseBody
	GetAccessDeniedDetail() *AddDatabaseListResponseBodyAccessDeniedDetail
	SetCode(v string) *AddDatabaseListResponseBody
	GetCode() *string
	SetData(v string) *AddDatabaseListResponseBody
	GetData() *string
	SetErrorMsg(v string) *AddDatabaseListResponseBody
	GetErrorMsg() *string
	SetRequestId(v string) *AddDatabaseListResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *AddDatabaseListResponseBody
	GetSuccess() *bool
}

type AddDatabaseListResponseBody struct {
	// The details of the access denial.
	AccessDeniedDetail *AddDatabaseListResponseBodyAccessDeniedDetail `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty" type:"Struct"`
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
	// ERROR
	ErrorMsg *string `json:"ErrorMsg,omitempty" xml:"ErrorMsg,omitempty"`
	// The ID of the request. You can use the request ID to locate logs and troubleshoot issues.
	//
	// example:
	//
	// 514F794F-7E30-5DAA-97C0-0B0D75DA0259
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

func (s AddDatabaseListResponseBody) String() string {
	return dara.Prettify(s)
}

func (s AddDatabaseListResponseBody) GoString() string {
	return s.String()
}

func (s *AddDatabaseListResponseBody) GetAccessDeniedDetail() *AddDatabaseListResponseBodyAccessDeniedDetail {
	return s.AccessDeniedDetail
}

func (s *AddDatabaseListResponseBody) GetCode() *string {
	return s.Code
}

func (s *AddDatabaseListResponseBody) GetData() *string {
	return s.Data
}

func (s *AddDatabaseListResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *AddDatabaseListResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *AddDatabaseListResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *AddDatabaseListResponseBody) SetAccessDeniedDetail(v *AddDatabaseListResponseBodyAccessDeniedDetail) *AddDatabaseListResponseBody {
	s.AccessDeniedDetail = v
	return s
}

func (s *AddDatabaseListResponseBody) SetCode(v string) *AddDatabaseListResponseBody {
	s.Code = &v
	return s
}

func (s *AddDatabaseListResponseBody) SetData(v string) *AddDatabaseListResponseBody {
	s.Data = &v
	return s
}

func (s *AddDatabaseListResponseBody) SetErrorMsg(v string) *AddDatabaseListResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *AddDatabaseListResponseBody) SetRequestId(v string) *AddDatabaseListResponseBody {
	s.RequestId = &v
	return s
}

func (s *AddDatabaseListResponseBody) SetSuccess(v bool) *AddDatabaseListResponseBody {
	s.Success = &v
	return s
}

func (s *AddDatabaseListResponseBody) Validate() error {
	if s.AccessDeniedDetail != nil {
		if err := s.AccessDeniedDetail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type AddDatabaseListResponseBodyAccessDeniedDetail struct {
	// The name of the API operation.
	//
	// example:
	//
	// dms-dg:AddDatabaseList
	AuthAction *string `json:"AuthAction,omitempty" xml:"AuthAction,omitempty"`
	// The identity identifier used for authentication in the request.
	//
	// example:
	//
	// 23894333884425****
	AuthPrincipalDisplayName *string `json:"AuthPrincipalDisplayName,omitempty" xml:"AuthPrincipalDisplayName,omitempty"`
	// The ID of the Alibaba Cloud account to which the authenticated principal belongs.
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

func (s AddDatabaseListResponseBodyAccessDeniedDetail) String() string {
	return dara.Prettify(s)
}

func (s AddDatabaseListResponseBodyAccessDeniedDetail) GoString() string {
	return s.String()
}

func (s *AddDatabaseListResponseBodyAccessDeniedDetail) GetAuthAction() *string {
	return s.AuthAction
}

func (s *AddDatabaseListResponseBodyAccessDeniedDetail) GetAuthPrincipalDisplayName() *string {
	return s.AuthPrincipalDisplayName
}

func (s *AddDatabaseListResponseBodyAccessDeniedDetail) GetAuthPrincipalOwnerId() *string {
	return s.AuthPrincipalOwnerId
}

func (s *AddDatabaseListResponseBodyAccessDeniedDetail) GetAuthPrincipalType() *string {
	return s.AuthPrincipalType
}

func (s *AddDatabaseListResponseBodyAccessDeniedDetail) GetEncodedDiagnosticMessage() *string {
	return s.EncodedDiagnosticMessage
}

func (s *AddDatabaseListResponseBodyAccessDeniedDetail) GetNoPermissionType() *string {
	return s.NoPermissionType
}

func (s *AddDatabaseListResponseBodyAccessDeniedDetail) GetPolicyType() *string {
	return s.PolicyType
}

func (s *AddDatabaseListResponseBodyAccessDeniedDetail) SetAuthAction(v string) *AddDatabaseListResponseBodyAccessDeniedDetail {
	s.AuthAction = &v
	return s
}

func (s *AddDatabaseListResponseBodyAccessDeniedDetail) SetAuthPrincipalDisplayName(v string) *AddDatabaseListResponseBodyAccessDeniedDetail {
	s.AuthPrincipalDisplayName = &v
	return s
}

func (s *AddDatabaseListResponseBodyAccessDeniedDetail) SetAuthPrincipalOwnerId(v string) *AddDatabaseListResponseBodyAccessDeniedDetail {
	s.AuthPrincipalOwnerId = &v
	return s
}

func (s *AddDatabaseListResponseBodyAccessDeniedDetail) SetAuthPrincipalType(v string) *AddDatabaseListResponseBodyAccessDeniedDetail {
	s.AuthPrincipalType = &v
	return s
}

func (s *AddDatabaseListResponseBodyAccessDeniedDetail) SetEncodedDiagnosticMessage(v string) *AddDatabaseListResponseBodyAccessDeniedDetail {
	s.EncodedDiagnosticMessage = &v
	return s
}

func (s *AddDatabaseListResponseBodyAccessDeniedDetail) SetNoPermissionType(v string) *AddDatabaseListResponseBodyAccessDeniedDetail {
	s.NoPermissionType = &v
	return s
}

func (s *AddDatabaseListResponseBodyAccessDeniedDetail) SetPolicyType(v string) *AddDatabaseListResponseBodyAccessDeniedDetail {
	s.PolicyType = &v
	return s
}

func (s *AddDatabaseListResponseBodyAccessDeniedDetail) Validate() error {
	return dara.Validate(s)
}
