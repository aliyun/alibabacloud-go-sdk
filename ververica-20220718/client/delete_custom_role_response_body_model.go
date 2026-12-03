// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteCustomRoleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetErrorCode(v string) *DeleteCustomRoleResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *DeleteCustomRoleResponseBody
	GetErrorMessage() *string
	SetHttpCode(v int32) *DeleteCustomRoleResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *DeleteCustomRoleResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteCustomRoleResponseBody
	GetSuccess() *bool
}

type DeleteCustomRoleResponseBody struct {
	// The business error code. This parameter is not empty when the success parameter is false, and is empty when the success parameter is true.
	//
	// example:
	//
	// ""
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The business error message. This parameter is not empty when the success parameter is false, and is empty when the success parameter is true.
	//
	// example:
	//
	// ""
	ErrorMessage *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	// The business status code, which is always 200. Use the success parameter to determine whether the request is successful.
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

func (s DeleteCustomRoleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteCustomRoleResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteCustomRoleResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *DeleteCustomRoleResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *DeleteCustomRoleResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *DeleteCustomRoleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteCustomRoleResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteCustomRoleResponseBody) SetErrorCode(v string) *DeleteCustomRoleResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *DeleteCustomRoleResponseBody) SetErrorMessage(v string) *DeleteCustomRoleResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *DeleteCustomRoleResponseBody) SetHttpCode(v int32) *DeleteCustomRoleResponseBody {
	s.HttpCode = &v
	return s
}

func (s *DeleteCustomRoleResponseBody) SetRequestId(v string) *DeleteCustomRoleResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteCustomRoleResponseBody) SetSuccess(v bool) *DeleteCustomRoleResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteCustomRoleResponseBody) Validate() error {
	return dara.Validate(s)
}
