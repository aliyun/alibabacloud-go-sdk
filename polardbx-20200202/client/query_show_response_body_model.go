// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryShowResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v *QueryShowResponseBodyAccessDeniedDetail) *QueryShowResponseBody
	GetAccessDeniedDetail() *QueryShowResponseBodyAccessDeniedDetail
	SetData(v []map[string]interface{}) *QueryShowResponseBody
	GetData() []map[string]interface{}
	SetMessage(v string) *QueryShowResponseBody
	GetMessage() *string
	SetPageNumber(v int32) *QueryShowResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *QueryShowResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *QueryShowResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *QueryShowResponseBody
	GetSuccess() *bool
	SetTotalNumber(v int32) *QueryShowResponseBody
	GetTotalNumber() *int32
}

type QueryShowResponseBody struct {
	// The diagnostic details returned when the request is denied by the permission check.
	AccessDeniedDetail *QueryShowResponseBodyAccessDeniedDetail `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty" type:"Struct"`
	// The results on the current page. Each object in the array represents a row, and the field names are the column names returned by the kernel. The columns vary based on the query type and Milvus version. SQL NULL values are represented as the character string `"null"`. If no results are found, an empty array is returned.
	Data []map[string]interface{} `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The message returned for the call. This parameter can be an empty string if the call is successful.
	//
	// example:
	//
	// Unable to connect to the instance
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The page number returned in the current response.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The maximum number of rows per page for the current request.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID, which is used to troubleshoot the call.
	//
	// example:
	//
	// 1090E608-D26F-5A08-BAE3-80D350E9FE20
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of rows returned for the current query.
	//
	// example:
	//
	// 1
	TotalNumber *int32 `json:"TotalNumber,omitempty" xml:"TotalNumber,omitempty"`
}

func (s QueryShowResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QueryShowResponseBody) GoString() string {
	return s.String()
}

func (s *QueryShowResponseBody) GetAccessDeniedDetail() *QueryShowResponseBodyAccessDeniedDetail {
	return s.AccessDeniedDetail
}

func (s *QueryShowResponseBody) GetData() []map[string]interface{} {
	return s.Data
}

func (s *QueryShowResponseBody) GetMessage() *string {
	return s.Message
}

func (s *QueryShowResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *QueryShowResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *QueryShowResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QueryShowResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *QueryShowResponseBody) GetTotalNumber() *int32 {
	return s.TotalNumber
}

func (s *QueryShowResponseBody) SetAccessDeniedDetail(v *QueryShowResponseBodyAccessDeniedDetail) *QueryShowResponseBody {
	s.AccessDeniedDetail = v
	return s
}

func (s *QueryShowResponseBody) SetData(v []map[string]interface{}) *QueryShowResponseBody {
	s.Data = v
	return s
}

func (s *QueryShowResponseBody) SetMessage(v string) *QueryShowResponseBody {
	s.Message = &v
	return s
}

func (s *QueryShowResponseBody) SetPageNumber(v int32) *QueryShowResponseBody {
	s.PageNumber = &v
	return s
}

func (s *QueryShowResponseBody) SetPageSize(v int32) *QueryShowResponseBody {
	s.PageSize = &v
	return s
}

func (s *QueryShowResponseBody) SetRequestId(v string) *QueryShowResponseBody {
	s.RequestId = &v
	return s
}

func (s *QueryShowResponseBody) SetSuccess(v bool) *QueryShowResponseBody {
	s.Success = &v
	return s
}

func (s *QueryShowResponseBody) SetTotalNumber(v int32) *QueryShowResponseBody {
	s.TotalNumber = &v
	return s
}

func (s *QueryShowResponseBody) Validate() error {
	if s.AccessDeniedDetail != nil {
		if err := s.AccessDeniedDetail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryShowResponseBodyAccessDeniedDetail struct {
	// The operation checked during authentication.
	//
	// example:
	//
	// polardbx:QueryShow
	AuthAction *string `json:"AuthAction,omitempty" xml:"AuthAction,omitempty"`
	// The type of the identity that initiated the call.
	//
	// example:
	//
	// SubUser
	AuthPrincipalType *string `json:"AuthPrincipalType,omitempty" xml:"AuthPrincipalType,omitempty"`
	// The encoded message used for RAM permission diagnostics.
	//
	// example:
	//
	// AQIBIAAAAMDAbkn...jHF4TLvjT8hp17I0RFKObkV4=
	EncodedDiagnosticMessage *string `json:"EncodedDiagnosticMessage,omitempty" xml:"EncodedDiagnosticMessage,omitempty"`
	// The type of the permission denial.
	//
	// example:
	//
	// ImplicitDeny
	NoPermissionType *string `json:"NoPermissionType,omitempty" xml:"NoPermissionType,omitempty"`
	// The type of the policy that caused the denial.
	//
	// example:
	//
	// AccountLevelIdentityBasedPolicy
	PolicyType *string `json:"PolicyType,omitempty" xml:"PolicyType,omitempty"`
}

func (s QueryShowResponseBodyAccessDeniedDetail) String() string {
	return dara.Prettify(s)
}

func (s QueryShowResponseBodyAccessDeniedDetail) GoString() string {
	return s.String()
}

func (s *QueryShowResponseBodyAccessDeniedDetail) GetAuthAction() *string {
	return s.AuthAction
}

func (s *QueryShowResponseBodyAccessDeniedDetail) GetAuthPrincipalType() *string {
	return s.AuthPrincipalType
}

func (s *QueryShowResponseBodyAccessDeniedDetail) GetEncodedDiagnosticMessage() *string {
	return s.EncodedDiagnosticMessage
}

func (s *QueryShowResponseBodyAccessDeniedDetail) GetNoPermissionType() *string {
	return s.NoPermissionType
}

func (s *QueryShowResponseBodyAccessDeniedDetail) GetPolicyType() *string {
	return s.PolicyType
}

func (s *QueryShowResponseBodyAccessDeniedDetail) SetAuthAction(v string) *QueryShowResponseBodyAccessDeniedDetail {
	s.AuthAction = &v
	return s
}

func (s *QueryShowResponseBodyAccessDeniedDetail) SetAuthPrincipalType(v string) *QueryShowResponseBodyAccessDeniedDetail {
	s.AuthPrincipalType = &v
	return s
}

func (s *QueryShowResponseBodyAccessDeniedDetail) SetEncodedDiagnosticMessage(v string) *QueryShowResponseBodyAccessDeniedDetail {
	s.EncodedDiagnosticMessage = &v
	return s
}

func (s *QueryShowResponseBodyAccessDeniedDetail) SetNoPermissionType(v string) *QueryShowResponseBodyAccessDeniedDetail {
	s.NoPermissionType = &v
	return s
}

func (s *QueryShowResponseBodyAccessDeniedDetail) SetPolicyType(v string) *QueryShowResponseBodyAccessDeniedDetail {
	s.PolicyType = &v
	return s
}

func (s *QueryShowResponseBodyAccessDeniedDetail) Validate() error {
	return dara.Validate(s)
}
