// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStopGatewayResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v *StopGatewayResponseBodyAccessDeniedDetail) *StopGatewayResponseBody
	GetAccessDeniedDetail() *StopGatewayResponseBodyAccessDeniedDetail
	SetCode(v string) *StopGatewayResponseBody
	GetCode() *string
	SetData(v string) *StopGatewayResponseBody
	GetData() *string
	SetErrorMsg(v string) *StopGatewayResponseBody
	GetErrorMsg() *string
	SetRequestId(v string) *StopGatewayResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *StopGatewayResponseBody
	GetSuccess() *bool
}

type StopGatewayResponseBody struct {
	// Details about the request failure.
	AccessDeniedDetail *StopGatewayResponseBodyAccessDeniedDetail `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty" type:"Struct"`
	// The response code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The result of the operation. A value of SUCCESS indicates that the operation is successful.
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
	// The request ID. You can use the ID to locate logs and troubleshoot issues.
	//
	// example:
	//
	// DE3CC21B-E317-5ED7-A212-A62517EA0022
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

func (s StopGatewayResponseBody) String() string {
	return dara.Prettify(s)
}

func (s StopGatewayResponseBody) GoString() string {
	return s.String()
}

func (s *StopGatewayResponseBody) GetAccessDeniedDetail() *StopGatewayResponseBodyAccessDeniedDetail {
	return s.AccessDeniedDetail
}

func (s *StopGatewayResponseBody) GetCode() *string {
	return s.Code
}

func (s *StopGatewayResponseBody) GetData() *string {
	return s.Data
}

func (s *StopGatewayResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *StopGatewayResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *StopGatewayResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *StopGatewayResponseBody) SetAccessDeniedDetail(v *StopGatewayResponseBodyAccessDeniedDetail) *StopGatewayResponseBody {
	s.AccessDeniedDetail = v
	return s
}

func (s *StopGatewayResponseBody) SetCode(v string) *StopGatewayResponseBody {
	s.Code = &v
	return s
}

func (s *StopGatewayResponseBody) SetData(v string) *StopGatewayResponseBody {
	s.Data = &v
	return s
}

func (s *StopGatewayResponseBody) SetErrorMsg(v string) *StopGatewayResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *StopGatewayResponseBody) SetRequestId(v string) *StopGatewayResponseBody {
	s.RequestId = &v
	return s
}

func (s *StopGatewayResponseBody) SetSuccess(v bool) *StopGatewayResponseBody {
	s.Success = &v
	return s
}

func (s *StopGatewayResponseBody) Validate() error {
	if s.AccessDeniedDetail != nil {
		if err := s.AccessDeniedDetail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type StopGatewayResponseBodyAccessDeniedDetail struct {
	// The API operation name.
	//
	// example:
	//
	// dms-dg:StopGateway
	AuthAction *string `json:"AuthAction,omitempty" xml:"AuthAction,omitempty"`
	// The identifier of the principal that made the request.
	//
	// example:
	//
	// 23894333884425****
	AuthPrincipalDisplayName *string `json:"AuthPrincipalDisplayName,omitempty" xml:"AuthPrincipalDisplayName,omitempty"`
	// The principal owner ID.
	//
	// example:
	//
	// 1218522260143***
	AuthPrincipalOwnerId *string `json:"AuthPrincipalOwnerId,omitempty" xml:"AuthPrincipalOwnerId,omitempty"`
	// The principal type.
	//
	// example:
	//
	// SubUser
	AuthPrincipalType *string `json:"AuthPrincipalType,omitempty" xml:"AuthPrincipalType,omitempty"`
	// An encoded message that contains detailed diagnostic information.
	//
	// example:
	//
	// AQEAAAAAaGXktUZBOTgwNkQwLTY5ODYtNTlGNC1CQTlELTk1NjlEMjA2NDAyRA==
	EncodedDiagnosticMessage *string `json:"EncodedDiagnosticMessage,omitempty" xml:"EncodedDiagnosticMessage,omitempty"`
	// The reason the authorization check failed.
	//
	// example:
	//
	// ExplicitDeny
	NoPermissionType *string `json:"NoPermissionType,omitempty" xml:"NoPermissionType,omitempty"`
	// The type of policy that caused the authorization check to fail.
	//
	// example:
	//
	// COST_OPTIMIZED
	PolicyType *string `json:"PolicyType,omitempty" xml:"PolicyType,omitempty"`
}

func (s StopGatewayResponseBodyAccessDeniedDetail) String() string {
	return dara.Prettify(s)
}

func (s StopGatewayResponseBodyAccessDeniedDetail) GoString() string {
	return s.String()
}

func (s *StopGatewayResponseBodyAccessDeniedDetail) GetAuthAction() *string {
	return s.AuthAction
}

func (s *StopGatewayResponseBodyAccessDeniedDetail) GetAuthPrincipalDisplayName() *string {
	return s.AuthPrincipalDisplayName
}

func (s *StopGatewayResponseBodyAccessDeniedDetail) GetAuthPrincipalOwnerId() *string {
	return s.AuthPrincipalOwnerId
}

func (s *StopGatewayResponseBodyAccessDeniedDetail) GetAuthPrincipalType() *string {
	return s.AuthPrincipalType
}

func (s *StopGatewayResponseBodyAccessDeniedDetail) GetEncodedDiagnosticMessage() *string {
	return s.EncodedDiagnosticMessage
}

func (s *StopGatewayResponseBodyAccessDeniedDetail) GetNoPermissionType() *string {
	return s.NoPermissionType
}

func (s *StopGatewayResponseBodyAccessDeniedDetail) GetPolicyType() *string {
	return s.PolicyType
}

func (s *StopGatewayResponseBodyAccessDeniedDetail) SetAuthAction(v string) *StopGatewayResponseBodyAccessDeniedDetail {
	s.AuthAction = &v
	return s
}

func (s *StopGatewayResponseBodyAccessDeniedDetail) SetAuthPrincipalDisplayName(v string) *StopGatewayResponseBodyAccessDeniedDetail {
	s.AuthPrincipalDisplayName = &v
	return s
}

func (s *StopGatewayResponseBodyAccessDeniedDetail) SetAuthPrincipalOwnerId(v string) *StopGatewayResponseBodyAccessDeniedDetail {
	s.AuthPrincipalOwnerId = &v
	return s
}

func (s *StopGatewayResponseBodyAccessDeniedDetail) SetAuthPrincipalType(v string) *StopGatewayResponseBodyAccessDeniedDetail {
	s.AuthPrincipalType = &v
	return s
}

func (s *StopGatewayResponseBodyAccessDeniedDetail) SetEncodedDiagnosticMessage(v string) *StopGatewayResponseBodyAccessDeniedDetail {
	s.EncodedDiagnosticMessage = &v
	return s
}

func (s *StopGatewayResponseBodyAccessDeniedDetail) SetNoPermissionType(v string) *StopGatewayResponseBodyAccessDeniedDetail {
	s.NoPermissionType = &v
	return s
}

func (s *StopGatewayResponseBodyAccessDeniedDetail) SetPolicyType(v string) *StopGatewayResponseBodyAccessDeniedDetail {
	s.PolicyType = &v
	return s
}

func (s *StopGatewayResponseBodyAccessDeniedDetail) Validate() error {
	return dara.Validate(s)
}
