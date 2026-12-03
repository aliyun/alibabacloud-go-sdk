// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateCustomRoleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *CustomRole) *UpdateCustomRoleResponseBody
	GetData() *CustomRole
	SetErrorCode(v string) *UpdateCustomRoleResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *UpdateCustomRoleResponseBody
	GetErrorMessage() *string
	SetHttpCode(v int32) *UpdateCustomRoleResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *UpdateCustomRoleResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateCustomRoleResponseBody
	GetSuccess() *bool
}

type UpdateCustomRoleResponseBody struct {
	// The updated custom role and its directly assigned permissions. This parameter is returned when success is true and is empty when success is false.
	Data *CustomRole `json:"data,omitempty" xml:"data,omitempty"`
	// The business error code. This parameter is not empty when success is false and is empty when success is true.
	//
	// example:
	//
	// ""
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The business error message. This parameter is not empty when success is false and is empty when success is true.
	//
	// example:
	//
	// ""
	ErrorMessage *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	// The business status code. The value is always 200. The success parameter indicates whether the request is successful.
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

func (s UpdateCustomRoleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomRoleResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateCustomRoleResponseBody) GetData() *CustomRole {
	return s.Data
}

func (s *UpdateCustomRoleResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *UpdateCustomRoleResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *UpdateCustomRoleResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *UpdateCustomRoleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateCustomRoleResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateCustomRoleResponseBody) SetData(v *CustomRole) *UpdateCustomRoleResponseBody {
	s.Data = v
	return s
}

func (s *UpdateCustomRoleResponseBody) SetErrorCode(v string) *UpdateCustomRoleResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *UpdateCustomRoleResponseBody) SetErrorMessage(v string) *UpdateCustomRoleResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *UpdateCustomRoleResponseBody) SetHttpCode(v int32) *UpdateCustomRoleResponseBody {
	s.HttpCode = &v
	return s
}

func (s *UpdateCustomRoleResponseBody) SetRequestId(v string) *UpdateCustomRoleResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateCustomRoleResponseBody) SetSuccess(v bool) *UpdateCustomRoleResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateCustomRoleResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}
