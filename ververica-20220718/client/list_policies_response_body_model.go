// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPoliciesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*RbacPolicy) *ListPoliciesResponseBody
	GetData() []*RbacPolicy
	SetErrorCode(v string) *ListPoliciesResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *ListPoliciesResponseBody
	GetErrorMessage() *string
	SetHttpCode(v int32) *ListPoliciesResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListPoliciesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListPoliciesResponseBody
	GetSuccess() *bool
}

type ListPoliciesResponseBody struct {
	// The list of all access policy items. This field is returned when success is true, and is empty when success is false.
	Data []*RbacPolicy `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
	// The business error code. This field is not empty when success is false, and is empty when success is true.
	//
	// example:
	//
	// ""
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The business error message. This field is not empty when success is false, and is empty when success is true.
	//
	// example:
	//
	// ""
	ErrorMessage *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	// The business status code, which is always 200. Use the success field to determine whether the business request is successful.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The request ID.
	//
	// example:
	//
	// CBC799F0-AS7S-1D30-8A4F-882ED4DD****
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the business request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s ListPoliciesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListPoliciesResponseBody) GoString() string {
	return s.String()
}

func (s *ListPoliciesResponseBody) GetData() []*RbacPolicy {
	return s.Data
}

func (s *ListPoliciesResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListPoliciesResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *ListPoliciesResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListPoliciesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListPoliciesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListPoliciesResponseBody) SetData(v []*RbacPolicy) *ListPoliciesResponseBody {
	s.Data = v
	return s
}

func (s *ListPoliciesResponseBody) SetErrorCode(v string) *ListPoliciesResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListPoliciesResponseBody) SetErrorMessage(v string) *ListPoliciesResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *ListPoliciesResponseBody) SetHttpCode(v int32) *ListPoliciesResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListPoliciesResponseBody) SetRequestId(v string) *ListPoliciesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListPoliciesResponseBody) SetSuccess(v bool) *ListPoliciesResponseBody {
	s.Success = &v
	return s
}

func (s *ListPoliciesResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
