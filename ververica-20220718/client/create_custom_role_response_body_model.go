// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCustomRoleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *CustomRole) *CreateCustomRoleResponseBody
	GetData() *CustomRole
	SetErrorCode(v string) *CreateCustomRoleResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *CreateCustomRoleResponseBody
	GetErrorMessage() *string
	SetHttpCode(v int32) *CreateCustomRoleResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *CreateCustomRoleResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateCustomRoleResponseBody
	GetSuccess() *bool
}

type CreateCustomRoleResponseBody struct {
	// The created custom role and its directly assigned permissions. This field is returned when success is true, and is empty when success is false.
	Data *CustomRole `json:"data,omitempty" xml:"data,omitempty"`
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
	// The business status code, which is always 200. The success field indicates whether the business request is successful.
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

func (s CreateCustomRoleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomRoleResponseBody) GoString() string {
	return s.String()
}

func (s *CreateCustomRoleResponseBody) GetData() *CustomRole {
	return s.Data
}

func (s *CreateCustomRoleResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *CreateCustomRoleResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *CreateCustomRoleResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *CreateCustomRoleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateCustomRoleResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateCustomRoleResponseBody) SetData(v *CustomRole) *CreateCustomRoleResponseBody {
	s.Data = v
	return s
}

func (s *CreateCustomRoleResponseBody) SetErrorCode(v string) *CreateCustomRoleResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *CreateCustomRoleResponseBody) SetErrorMessage(v string) *CreateCustomRoleResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *CreateCustomRoleResponseBody) SetHttpCode(v int32) *CreateCustomRoleResponseBody {
	s.HttpCode = &v
	return s
}

func (s *CreateCustomRoleResponseBody) SetRequestId(v string) *CreateCustomRoleResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateCustomRoleResponseBody) SetSuccess(v bool) *CreateCustomRoleResponseBody {
	s.Success = &v
	return s
}

func (s *CreateCustomRoleResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}
