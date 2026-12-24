// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteGatewayResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v *DeleteGatewayResponseBodyAccessDeniedDetail) *DeleteGatewayResponseBody
	GetAccessDeniedDetail() *DeleteGatewayResponseBodyAccessDeniedDetail
	SetCode(v string) *DeleteGatewayResponseBody
	GetCode() *string
	SetData(v string) *DeleteGatewayResponseBody
	GetData() *string
	SetErrorMsg(v string) *DeleteGatewayResponseBody
	GetErrorMsg() *string
	SetRequestId(v string) *DeleteGatewayResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteGatewayResponseBody
	GetSuccess() *bool
}

type DeleteGatewayResponseBody struct {
	// The access denial details.
	AccessDeniedDetail *DeleteGatewayResponseBodyAccessDeniedDetail `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty" type:"Struct"`
	// The response code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned data.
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
	// - **false**: The request failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DeleteGatewayResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteGatewayResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteGatewayResponseBody) GetAccessDeniedDetail() *DeleteGatewayResponseBodyAccessDeniedDetail {
	return s.AccessDeniedDetail
}

func (s *DeleteGatewayResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteGatewayResponseBody) GetData() *string {
	return s.Data
}

func (s *DeleteGatewayResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *DeleteGatewayResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteGatewayResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteGatewayResponseBody) SetAccessDeniedDetail(v *DeleteGatewayResponseBodyAccessDeniedDetail) *DeleteGatewayResponseBody {
	s.AccessDeniedDetail = v
	return s
}

func (s *DeleteGatewayResponseBody) SetCode(v string) *DeleteGatewayResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteGatewayResponseBody) SetData(v string) *DeleteGatewayResponseBody {
	s.Data = &v
	return s
}

func (s *DeleteGatewayResponseBody) SetErrorMsg(v string) *DeleteGatewayResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *DeleteGatewayResponseBody) SetRequestId(v string) *DeleteGatewayResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteGatewayResponseBody) SetSuccess(v bool) *DeleteGatewayResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteGatewayResponseBody) Validate() error {
	if s.AccessDeniedDetail != nil {
		if err := s.AccessDeniedDetail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DeleteGatewayResponseBodyAccessDeniedDetail struct {
	// The name of the API operation.
	//
	// example:
	//
	// dms-dg:DeleteGateway
	AuthAction *string `json:"AuthAction,omitempty" xml:"AuthAction,omitempty"`
	// The display name of the authenticated principal.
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
	// The encoded diagnostic message.
	//
	// example:
	//
	// AQEAAAAAaYFcQjgzQThBRTMyLUE0RTItNUVDNy1BNkI3LTZFMjVCMUEyQUEzRQ==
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

func (s DeleteGatewayResponseBodyAccessDeniedDetail) String() string {
	return dara.Prettify(s)
}

func (s DeleteGatewayResponseBodyAccessDeniedDetail) GoString() string {
	return s.String()
}

func (s *DeleteGatewayResponseBodyAccessDeniedDetail) GetAuthAction() *string {
	return s.AuthAction
}

func (s *DeleteGatewayResponseBodyAccessDeniedDetail) GetAuthPrincipalDisplayName() *string {
	return s.AuthPrincipalDisplayName
}

func (s *DeleteGatewayResponseBodyAccessDeniedDetail) GetAuthPrincipalOwnerId() *string {
	return s.AuthPrincipalOwnerId
}

func (s *DeleteGatewayResponseBodyAccessDeniedDetail) GetAuthPrincipalType() *string {
	return s.AuthPrincipalType
}

func (s *DeleteGatewayResponseBodyAccessDeniedDetail) GetEncodedDiagnosticMessage() *string {
	return s.EncodedDiagnosticMessage
}

func (s *DeleteGatewayResponseBodyAccessDeniedDetail) GetNoPermissionType() *string {
	return s.NoPermissionType
}

func (s *DeleteGatewayResponseBodyAccessDeniedDetail) GetPolicyType() *string {
	return s.PolicyType
}

func (s *DeleteGatewayResponseBodyAccessDeniedDetail) SetAuthAction(v string) *DeleteGatewayResponseBodyAccessDeniedDetail {
	s.AuthAction = &v
	return s
}

func (s *DeleteGatewayResponseBodyAccessDeniedDetail) SetAuthPrincipalDisplayName(v string) *DeleteGatewayResponseBodyAccessDeniedDetail {
	s.AuthPrincipalDisplayName = &v
	return s
}

func (s *DeleteGatewayResponseBodyAccessDeniedDetail) SetAuthPrincipalOwnerId(v string) *DeleteGatewayResponseBodyAccessDeniedDetail {
	s.AuthPrincipalOwnerId = &v
	return s
}

func (s *DeleteGatewayResponseBodyAccessDeniedDetail) SetAuthPrincipalType(v string) *DeleteGatewayResponseBodyAccessDeniedDetail {
	s.AuthPrincipalType = &v
	return s
}

func (s *DeleteGatewayResponseBodyAccessDeniedDetail) SetEncodedDiagnosticMessage(v string) *DeleteGatewayResponseBodyAccessDeniedDetail {
	s.EncodedDiagnosticMessage = &v
	return s
}

func (s *DeleteGatewayResponseBodyAccessDeniedDetail) SetNoPermissionType(v string) *DeleteGatewayResponseBodyAccessDeniedDetail {
	s.NoPermissionType = &v
	return s
}

func (s *DeleteGatewayResponseBodyAccessDeniedDetail) SetPolicyType(v string) *DeleteGatewayResponseBodyAccessDeniedDetail {
	s.PolicyType = &v
	return s
}

func (s *DeleteGatewayResponseBodyAccessDeniedDetail) Validate() error {
	return dara.Validate(s)
}
