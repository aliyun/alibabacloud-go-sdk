// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCustomRolesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*CustomRoleBrief) *ListCustomRolesResponseBody
	GetData() []*CustomRoleBrief
	SetErrorCode(v string) *ListCustomRolesResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *ListCustomRolesResponseBody
	GetErrorMessage() *string
	SetHttpCode(v int32) *ListCustomRolesResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListCustomRolesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListCustomRolesResponseBody
	GetSuccess() *bool
}

type ListCustomRolesResponseBody struct {
	// The list of custom roles, excluding permission information. This field is not empty when success is true and is empty when success is false.
	Data []*CustomRoleBrief `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
	// The business error code. This field is not empty when success is false and is empty when success is true.
	//
	// example:
	//
	// ""
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message. This field is not empty when success is false and is empty when success is true.
	//
	// example:
	//
	// ""
	ErrorMessage *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	// The business status code. The value is always 200. Use the success field to determine whether the request is successful.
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
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s ListCustomRolesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListCustomRolesResponseBody) GoString() string {
	return s.String()
}

func (s *ListCustomRolesResponseBody) GetData() []*CustomRoleBrief {
	return s.Data
}

func (s *ListCustomRolesResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListCustomRolesResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *ListCustomRolesResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListCustomRolesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListCustomRolesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListCustomRolesResponseBody) SetData(v []*CustomRoleBrief) *ListCustomRolesResponseBody {
	s.Data = v
	return s
}

func (s *ListCustomRolesResponseBody) SetErrorCode(v string) *ListCustomRolesResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListCustomRolesResponseBody) SetErrorMessage(v string) *ListCustomRolesResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *ListCustomRolesResponseBody) SetHttpCode(v int32) *ListCustomRolesResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListCustomRolesResponseBody) SetRequestId(v string) *ListCustomRolesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListCustomRolesResponseBody) SetSuccess(v bool) *ListCustomRolesResponseBody {
	s.Success = &v
	return s
}

func (s *ListCustomRolesResponseBody) Validate() error {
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
