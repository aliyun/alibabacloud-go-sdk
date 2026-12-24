// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteGatewayInstanceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v *DeleteGatewayInstanceResponseBodyAccessDeniedDetail) *DeleteGatewayInstanceResponseBody
	GetAccessDeniedDetail() *DeleteGatewayInstanceResponseBodyAccessDeniedDetail
	SetCode(v string) *DeleteGatewayInstanceResponseBody
	GetCode() *string
	SetData(v string) *DeleteGatewayInstanceResponseBody
	GetData() *string
	SetErrorMsg(v string) *DeleteGatewayInstanceResponseBody
	GetErrorMsg() *string
	SetRequestId(v string) *DeleteGatewayInstanceResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteGatewayInstanceResponseBody
	GetSuccess() *bool
}

type DeleteGatewayInstanceResponseBody struct {
	// The details of the access denial.
	AccessDeniedDetail *DeleteGatewayInstanceResponseBodyAccessDeniedDetail `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty" type:"Struct"`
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

func (s DeleteGatewayInstanceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteGatewayInstanceResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteGatewayInstanceResponseBody) GetAccessDeniedDetail() *DeleteGatewayInstanceResponseBodyAccessDeniedDetail {
	return s.AccessDeniedDetail
}

func (s *DeleteGatewayInstanceResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteGatewayInstanceResponseBody) GetData() *string {
	return s.Data
}

func (s *DeleteGatewayInstanceResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *DeleteGatewayInstanceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteGatewayInstanceResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteGatewayInstanceResponseBody) SetAccessDeniedDetail(v *DeleteGatewayInstanceResponseBodyAccessDeniedDetail) *DeleteGatewayInstanceResponseBody {
	s.AccessDeniedDetail = v
	return s
}

func (s *DeleteGatewayInstanceResponseBody) SetCode(v string) *DeleteGatewayInstanceResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteGatewayInstanceResponseBody) SetData(v string) *DeleteGatewayInstanceResponseBody {
	s.Data = &v
	return s
}

func (s *DeleteGatewayInstanceResponseBody) SetErrorMsg(v string) *DeleteGatewayInstanceResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *DeleteGatewayInstanceResponseBody) SetRequestId(v string) *DeleteGatewayInstanceResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteGatewayInstanceResponseBody) SetSuccess(v bool) *DeleteGatewayInstanceResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteGatewayInstanceResponseBody) Validate() error {
	if s.AccessDeniedDetail != nil {
		if err := s.AccessDeniedDetail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DeleteGatewayInstanceResponseBodyAccessDeniedDetail struct {
	// The name of the API operation.
	//
	// example:
	//
	// dms-dg:DeleteGatewayInstance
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
	// AQEAAAAAaKvGBjQwQzQ3OUI0LUVDNjQtNTIwQi1CRENDLTY5MDVDQ0Y3N0MxRA==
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

func (s DeleteGatewayInstanceResponseBodyAccessDeniedDetail) String() string {
	return dara.Prettify(s)
}

func (s DeleteGatewayInstanceResponseBodyAccessDeniedDetail) GoString() string {
	return s.String()
}

func (s *DeleteGatewayInstanceResponseBodyAccessDeniedDetail) GetAuthAction() *string {
	return s.AuthAction
}

func (s *DeleteGatewayInstanceResponseBodyAccessDeniedDetail) GetAuthPrincipalDisplayName() *string {
	return s.AuthPrincipalDisplayName
}

func (s *DeleteGatewayInstanceResponseBodyAccessDeniedDetail) GetAuthPrincipalOwnerId() *string {
	return s.AuthPrincipalOwnerId
}

func (s *DeleteGatewayInstanceResponseBodyAccessDeniedDetail) GetAuthPrincipalType() *string {
	return s.AuthPrincipalType
}

func (s *DeleteGatewayInstanceResponseBodyAccessDeniedDetail) GetEncodedDiagnosticMessage() *string {
	return s.EncodedDiagnosticMessage
}

func (s *DeleteGatewayInstanceResponseBodyAccessDeniedDetail) GetNoPermissionType() *string {
	return s.NoPermissionType
}

func (s *DeleteGatewayInstanceResponseBodyAccessDeniedDetail) GetPolicyType() *string {
	return s.PolicyType
}

func (s *DeleteGatewayInstanceResponseBodyAccessDeniedDetail) SetAuthAction(v string) *DeleteGatewayInstanceResponseBodyAccessDeniedDetail {
	s.AuthAction = &v
	return s
}

func (s *DeleteGatewayInstanceResponseBodyAccessDeniedDetail) SetAuthPrincipalDisplayName(v string) *DeleteGatewayInstanceResponseBodyAccessDeniedDetail {
	s.AuthPrincipalDisplayName = &v
	return s
}

func (s *DeleteGatewayInstanceResponseBodyAccessDeniedDetail) SetAuthPrincipalOwnerId(v string) *DeleteGatewayInstanceResponseBodyAccessDeniedDetail {
	s.AuthPrincipalOwnerId = &v
	return s
}

func (s *DeleteGatewayInstanceResponseBodyAccessDeniedDetail) SetAuthPrincipalType(v string) *DeleteGatewayInstanceResponseBodyAccessDeniedDetail {
	s.AuthPrincipalType = &v
	return s
}

func (s *DeleteGatewayInstanceResponseBodyAccessDeniedDetail) SetEncodedDiagnosticMessage(v string) *DeleteGatewayInstanceResponseBodyAccessDeniedDetail {
	s.EncodedDiagnosticMessage = &v
	return s
}

func (s *DeleteGatewayInstanceResponseBodyAccessDeniedDetail) SetNoPermissionType(v string) *DeleteGatewayInstanceResponseBodyAccessDeniedDetail {
	s.NoPermissionType = &v
	return s
}

func (s *DeleteGatewayInstanceResponseBodyAccessDeniedDetail) SetPolicyType(v string) *DeleteGatewayInstanceResponseBodyAccessDeniedDetail {
	s.PolicyType = &v
	return s
}

func (s *DeleteGatewayInstanceResponseBodyAccessDeniedDetail) Validate() error {
	return dara.Validate(s)
}
