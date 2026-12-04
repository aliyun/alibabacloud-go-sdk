// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCompareSimilarByImageResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v *CompareSimilarByImageResponseBodyAccessDeniedDetail) *CompareSimilarByImageResponseBody
	GetAccessDeniedDetail() *CompareSimilarByImageResponseBodyAccessDeniedDetail
	SetCode(v int32) *CompareSimilarByImageResponseBody
	GetCode() *int32
	SetMsg(v string) *CompareSimilarByImageResponseBody
	GetMsg() *string
	SetRequestId(v string) *CompareSimilarByImageResponseBody
	GetRequestId() *string
	SetScore(v float64) *CompareSimilarByImageResponseBody
	GetScore() *float64
	SetSuccess(v bool) *CompareSimilarByImageResponseBody
	GetSuccess() *bool
}

type CompareSimilarByImageResponseBody struct {
	// The access denied details.
	AccessDeniedDetail *CompareSimilarByImageResponseBodyAccessDeniedDetail `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty" type:"Struct"`
	// The error code. Valid values:
	//
	// - 0: The request is successful.
	//
	// - Non-zero: The request fails.
	//
	// example:
	//
	// 0
	Code *int32 `json:"Code,omitempty" xml:"Code,omitempty"`
	// The error message.
	//
	// example:
	//
	// success
	Msg *string `json:"Msg,omitempty" xml:"Msg,omitempty"`
	// The request ID.
	//
	// example:
	//
	// B3137727-7D6E-488C-BA21-0E034C38A879
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The similarity score of the images. Valid values: 0 to 1.
	//
	// example:
	//
	// 0.85
	Score *float64 `json:"Score,omitempty" xml:"Score,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CompareSimilarByImageResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CompareSimilarByImageResponseBody) GoString() string {
	return s.String()
}

func (s *CompareSimilarByImageResponseBody) GetAccessDeniedDetail() *CompareSimilarByImageResponseBodyAccessDeniedDetail {
	return s.AccessDeniedDetail
}

func (s *CompareSimilarByImageResponseBody) GetCode() *int32 {
	return s.Code
}

func (s *CompareSimilarByImageResponseBody) GetMsg() *string {
	return s.Msg
}

func (s *CompareSimilarByImageResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CompareSimilarByImageResponseBody) GetScore() *float64 {
	return s.Score
}

func (s *CompareSimilarByImageResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CompareSimilarByImageResponseBody) SetAccessDeniedDetail(v *CompareSimilarByImageResponseBodyAccessDeniedDetail) *CompareSimilarByImageResponseBody {
	s.AccessDeniedDetail = v
	return s
}

func (s *CompareSimilarByImageResponseBody) SetCode(v int32) *CompareSimilarByImageResponseBody {
	s.Code = &v
	return s
}

func (s *CompareSimilarByImageResponseBody) SetMsg(v string) *CompareSimilarByImageResponseBody {
	s.Msg = &v
	return s
}

func (s *CompareSimilarByImageResponseBody) SetRequestId(v string) *CompareSimilarByImageResponseBody {
	s.RequestId = &v
	return s
}

func (s *CompareSimilarByImageResponseBody) SetScore(v float64) *CompareSimilarByImageResponseBody {
	s.Score = &v
	return s
}

func (s *CompareSimilarByImageResponseBody) SetSuccess(v bool) *CompareSimilarByImageResponseBody {
	s.Success = &v
	return s
}

func (s *CompareSimilarByImageResponseBody) Validate() error {
	if s.AccessDeniedDetail != nil {
		if err := s.AccessDeniedDetail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CompareSimilarByImageResponseBodyAccessDeniedDetail struct {
	// The action in the authorization request.
	//
	// example:
	//
	// xxx
	AuthAction *string `json:"AuthAction,omitempty" xml:"AuthAction,omitempty"`
	// The display name of the principal.
	//
	// example:
	//
	// 111
	AuthPrincipalDisplayName *string `json:"AuthPrincipalDisplayName,omitempty" xml:"AuthPrincipalDisplayName,omitempty"`
	// The ID of the Alibaba Cloud account that owns the principal.
	//
	// example:
	//
	// 222
	AuthPrincipalOwnerId *string `json:"AuthPrincipalOwnerId,omitempty" xml:"AuthPrincipalOwnerId,omitempty"`
	// The type of the principal.
	//
	// example:
	//
	// SubUser
	AuthPrincipalType *string `json:"AuthPrincipalType,omitempty" xml:"AuthPrincipalType,omitempty"`
	// The encoded complete diagnostic message.
	//
	// example:
	//
	// xxxxxx
	EncodedDiagnosticMessage *string `json:"EncodedDiagnosticMessage,omitempty" xml:"EncodedDiagnosticMessage,omitempty"`
	// The type of the no-permission error. Valid values:
	//
	// - ImplicitDeny: No policy is matched.
	//
	// - ExplicitDeny: A Deny policy is explicitly matched.
	//
	// example:
	//
	// ImplicitDeny
	NoPermissionType *string `json:"NoPermissionType,omitempty" xml:"NoPermissionType,omitempty"`
	// The type of the policy that causes the access denial.
	//
	// example:
	//
	// AccountLevelIdentityBasedPolicy
	PolicyType *string `json:"PolicyType,omitempty" xml:"PolicyType,omitempty"`
}

func (s CompareSimilarByImageResponseBodyAccessDeniedDetail) String() string {
	return dara.Prettify(s)
}

func (s CompareSimilarByImageResponseBodyAccessDeniedDetail) GoString() string {
	return s.String()
}

func (s *CompareSimilarByImageResponseBodyAccessDeniedDetail) GetAuthAction() *string {
	return s.AuthAction
}

func (s *CompareSimilarByImageResponseBodyAccessDeniedDetail) GetAuthPrincipalDisplayName() *string {
	return s.AuthPrincipalDisplayName
}

func (s *CompareSimilarByImageResponseBodyAccessDeniedDetail) GetAuthPrincipalOwnerId() *string {
	return s.AuthPrincipalOwnerId
}

func (s *CompareSimilarByImageResponseBodyAccessDeniedDetail) GetAuthPrincipalType() *string {
	return s.AuthPrincipalType
}

func (s *CompareSimilarByImageResponseBodyAccessDeniedDetail) GetEncodedDiagnosticMessage() *string {
	return s.EncodedDiagnosticMessage
}

func (s *CompareSimilarByImageResponseBodyAccessDeniedDetail) GetNoPermissionType() *string {
	return s.NoPermissionType
}

func (s *CompareSimilarByImageResponseBodyAccessDeniedDetail) GetPolicyType() *string {
	return s.PolicyType
}

func (s *CompareSimilarByImageResponseBodyAccessDeniedDetail) SetAuthAction(v string) *CompareSimilarByImageResponseBodyAccessDeniedDetail {
	s.AuthAction = &v
	return s
}

func (s *CompareSimilarByImageResponseBodyAccessDeniedDetail) SetAuthPrincipalDisplayName(v string) *CompareSimilarByImageResponseBodyAccessDeniedDetail {
	s.AuthPrincipalDisplayName = &v
	return s
}

func (s *CompareSimilarByImageResponseBodyAccessDeniedDetail) SetAuthPrincipalOwnerId(v string) *CompareSimilarByImageResponseBodyAccessDeniedDetail {
	s.AuthPrincipalOwnerId = &v
	return s
}

func (s *CompareSimilarByImageResponseBodyAccessDeniedDetail) SetAuthPrincipalType(v string) *CompareSimilarByImageResponseBodyAccessDeniedDetail {
	s.AuthPrincipalType = &v
	return s
}

func (s *CompareSimilarByImageResponseBodyAccessDeniedDetail) SetEncodedDiagnosticMessage(v string) *CompareSimilarByImageResponseBodyAccessDeniedDetail {
	s.EncodedDiagnosticMessage = &v
	return s
}

func (s *CompareSimilarByImageResponseBodyAccessDeniedDetail) SetNoPermissionType(v string) *CompareSimilarByImageResponseBodyAccessDeniedDetail {
	s.NoPermissionType = &v
	return s
}

func (s *CompareSimilarByImageResponseBodyAccessDeniedDetail) SetPolicyType(v string) *CompareSimilarByImageResponseBodyAccessDeniedDetail {
	s.PolicyType = &v
	return s
}

func (s *CompareSimilarByImageResponseBodyAccessDeniedDetail) Validate() error {
	return dara.Validate(s)
}
