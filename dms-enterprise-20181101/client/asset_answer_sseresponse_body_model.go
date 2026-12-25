// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAssetAnswerSSEResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v *AssetAnswerSSEResponseBodyAccessDeniedDetail) *AssetAnswerSSEResponseBody
	GetAccessDeniedDetail() *AssetAnswerSSEResponseBodyAccessDeniedDetail
	SetCode(v string) *AssetAnswerSSEResponseBody
	GetCode() *string
	SetData(v interface{}) *AssetAnswerSSEResponseBody
	GetData() interface{}
	SetErrorCode(v string) *AssetAnswerSSEResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *AssetAnswerSSEResponseBody
	GetErrorMessage() *string
	SetHostId(v string) *AssetAnswerSSEResponseBody
	GetHostId() *string
	SetMessage(v string) *AssetAnswerSSEResponseBody
	GetMessage() *string
	SetRecommend(v string) *AssetAnswerSSEResponseBody
	GetRecommend() *string
	SetRequestId(v string) *AssetAnswerSSEResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *AssetAnswerSSEResponseBody
	GetSuccess() *bool
	SetTraceId(v string) *AssetAnswerSSEResponseBody
	GetTraceId() *string
}

type AssetAnswerSSEResponseBody struct {
	// The details of the RAM authentication failure.
	AccessDeniedDetail *AssetAnswerSSEResponseBodyAccessDeniedDetail `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty" type:"Struct"`
	// The error code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The paginated results of table assets.
	//
	// example:
	//
	// 1001
	Data interface{} `json:"Data,omitempty" xml:"Data,omitempty"`
	// The error code.
	//
	// example:
	//
	// 200
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// UnknownError
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The host ID.
	//
	// example:
	//
	// 100.127.196.34
	HostId *string `json:"HostId,omitempty" xml:"HostId,omitempty"`
	// The error message.
	//
	// example:
	//
	// UnknownError
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Specifies whether the service is published to the service catalog as a recommended service.
	//
	// example:
	//
	// true
	Recommend *string `json:"Recommend,omitempty" xml:"Recommend,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 7FAD400F-7A5C-4193-8F9A-39D86C4F0231
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// - **true**: Disabled successfully.
	//
	// - **false**: Failed to disable.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The trace ID used to track the service request.
	//
	// example:
	//
	// 0a06e1e316757357507896067d3780
	TraceId *string `json:"TraceId,omitempty" xml:"TraceId,omitempty"`
}

func (s AssetAnswerSSEResponseBody) String() string {
	return dara.Prettify(s)
}

func (s AssetAnswerSSEResponseBody) GoString() string {
	return s.String()
}

func (s *AssetAnswerSSEResponseBody) GetAccessDeniedDetail() *AssetAnswerSSEResponseBodyAccessDeniedDetail {
	return s.AccessDeniedDetail
}

func (s *AssetAnswerSSEResponseBody) GetCode() *string {
	return s.Code
}

func (s *AssetAnswerSSEResponseBody) GetData() interface{} {
	return s.Data
}

func (s *AssetAnswerSSEResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *AssetAnswerSSEResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *AssetAnswerSSEResponseBody) GetHostId() *string {
	return s.HostId
}

func (s *AssetAnswerSSEResponseBody) GetMessage() *string {
	return s.Message
}

func (s *AssetAnswerSSEResponseBody) GetRecommend() *string {
	return s.Recommend
}

func (s *AssetAnswerSSEResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *AssetAnswerSSEResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *AssetAnswerSSEResponseBody) GetTraceId() *string {
	return s.TraceId
}

func (s *AssetAnswerSSEResponseBody) SetAccessDeniedDetail(v *AssetAnswerSSEResponseBodyAccessDeniedDetail) *AssetAnswerSSEResponseBody {
	s.AccessDeniedDetail = v
	return s
}

func (s *AssetAnswerSSEResponseBody) SetCode(v string) *AssetAnswerSSEResponseBody {
	s.Code = &v
	return s
}

func (s *AssetAnswerSSEResponseBody) SetData(v interface{}) *AssetAnswerSSEResponseBody {
	s.Data = v
	return s
}

func (s *AssetAnswerSSEResponseBody) SetErrorCode(v string) *AssetAnswerSSEResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *AssetAnswerSSEResponseBody) SetErrorMessage(v string) *AssetAnswerSSEResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *AssetAnswerSSEResponseBody) SetHostId(v string) *AssetAnswerSSEResponseBody {
	s.HostId = &v
	return s
}

func (s *AssetAnswerSSEResponseBody) SetMessage(v string) *AssetAnswerSSEResponseBody {
	s.Message = &v
	return s
}

func (s *AssetAnswerSSEResponseBody) SetRecommend(v string) *AssetAnswerSSEResponseBody {
	s.Recommend = &v
	return s
}

func (s *AssetAnswerSSEResponseBody) SetRequestId(v string) *AssetAnswerSSEResponseBody {
	s.RequestId = &v
	return s
}

func (s *AssetAnswerSSEResponseBody) SetSuccess(v bool) *AssetAnswerSSEResponseBody {
	s.Success = &v
	return s
}

func (s *AssetAnswerSSEResponseBody) SetTraceId(v string) *AssetAnswerSSEResponseBody {
	s.TraceId = &v
	return s
}

func (s *AssetAnswerSSEResponseBody) Validate() error {
	if s.AccessDeniedDetail != nil {
		if err := s.AccessDeniedDetail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type AssetAnswerSSEResponseBodyAccessDeniedDetail struct {
	// The name of the API operation.
	//
	// example:
	//
	// AssetAnswerSSE
	AuthAction *string `json:"AuthAction,omitempty" xml:"AuthAction,omitempty"`
	// The identity identifier used for authentication in the request.
	//
	// example:
	//
	// xx
	AuthPrincipalDisplayName *string `json:"AuthPrincipalDisplayName,omitempty" xml:"AuthPrincipalDisplayName,omitempty"`
	// The ID of the authorization principal owner.
	//
	// example:
	//
	// xx
	AuthPrincipalOwnerId *string `json:"AuthPrincipalOwnerId,omitempty" xml:"AuthPrincipalOwnerId,omitempty"`
	// The type of the authorization principal.
	//
	// example:
	//
	// xx
	AuthPrincipalType *string `json:"AuthPrincipalType,omitempty" xml:"AuthPrincipalType,omitempty"`
	// The encoded complete diagnostic message.
	//
	// example:
	//
	// AQEAAAAAaJQJ5zhGNzBCNzFGLUJEODctNTAzQi1CNTUxLUMwODI2NzhFRDRERA==
	EncodedDiagnosticMessage *string `json:"EncodedDiagnosticMessage,omitempty" xml:"EncodedDiagnosticMessage,omitempty"`
	// The cause of the authentication failure.
	//
	// example:
	//
	// xx
	NoPermissionType *string `json:"NoPermissionType,omitempty" xml:"NoPermissionType,omitempty"`
	// The policy type.
	//
	// example:
	//
	// System
	PolicyType *string `json:"PolicyType,omitempty" xml:"PolicyType,omitempty"`
}

func (s AssetAnswerSSEResponseBodyAccessDeniedDetail) String() string {
	return dara.Prettify(s)
}

func (s AssetAnswerSSEResponseBodyAccessDeniedDetail) GoString() string {
	return s.String()
}

func (s *AssetAnswerSSEResponseBodyAccessDeniedDetail) GetAuthAction() *string {
	return s.AuthAction
}

func (s *AssetAnswerSSEResponseBodyAccessDeniedDetail) GetAuthPrincipalDisplayName() *string {
	return s.AuthPrincipalDisplayName
}

func (s *AssetAnswerSSEResponseBodyAccessDeniedDetail) GetAuthPrincipalOwnerId() *string {
	return s.AuthPrincipalOwnerId
}

func (s *AssetAnswerSSEResponseBodyAccessDeniedDetail) GetAuthPrincipalType() *string {
	return s.AuthPrincipalType
}

func (s *AssetAnswerSSEResponseBodyAccessDeniedDetail) GetEncodedDiagnosticMessage() *string {
	return s.EncodedDiagnosticMessage
}

func (s *AssetAnswerSSEResponseBodyAccessDeniedDetail) GetNoPermissionType() *string {
	return s.NoPermissionType
}

func (s *AssetAnswerSSEResponseBodyAccessDeniedDetail) GetPolicyType() *string {
	return s.PolicyType
}

func (s *AssetAnswerSSEResponseBodyAccessDeniedDetail) SetAuthAction(v string) *AssetAnswerSSEResponseBodyAccessDeniedDetail {
	s.AuthAction = &v
	return s
}

func (s *AssetAnswerSSEResponseBodyAccessDeniedDetail) SetAuthPrincipalDisplayName(v string) *AssetAnswerSSEResponseBodyAccessDeniedDetail {
	s.AuthPrincipalDisplayName = &v
	return s
}

func (s *AssetAnswerSSEResponseBodyAccessDeniedDetail) SetAuthPrincipalOwnerId(v string) *AssetAnswerSSEResponseBodyAccessDeniedDetail {
	s.AuthPrincipalOwnerId = &v
	return s
}

func (s *AssetAnswerSSEResponseBodyAccessDeniedDetail) SetAuthPrincipalType(v string) *AssetAnswerSSEResponseBodyAccessDeniedDetail {
	s.AuthPrincipalType = &v
	return s
}

func (s *AssetAnswerSSEResponseBodyAccessDeniedDetail) SetEncodedDiagnosticMessage(v string) *AssetAnswerSSEResponseBodyAccessDeniedDetail {
	s.EncodedDiagnosticMessage = &v
	return s
}

func (s *AssetAnswerSSEResponseBodyAccessDeniedDetail) SetNoPermissionType(v string) *AssetAnswerSSEResponseBodyAccessDeniedDetail {
	s.NoPermissionType = &v
	return s
}

func (s *AssetAnswerSSEResponseBodyAccessDeniedDetail) SetPolicyType(v string) *AssetAnswerSSEResponseBodyAccessDeniedDetail {
	s.PolicyType = &v
	return s
}

func (s *AssetAnswerSSEResponseBodyAccessDeniedDetail) Validate() error {
	return dara.Validate(s)
}
