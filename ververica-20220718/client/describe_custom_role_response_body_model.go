// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCustomRoleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *CustomRoleDetail) *DescribeCustomRoleResponseBody
	GetData() *CustomRoleDetail
	SetErrorCode(v string) *DescribeCustomRoleResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *DescribeCustomRoleResponseBody
	GetErrorMessage() *string
	SetHttpCode(v int32) *DescribeCustomRoleResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *DescribeCustomRoleResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeCustomRoleResponseBody
	GetSuccess() *bool
}

type DescribeCustomRoleResponseBody struct {
	// The details of the custom role, including the effective permission view. This field is returned only when success is true.
	Data *CustomRoleDetail `json:"data,omitempty" xml:"data,omitempty"`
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
	// The business status code, which is always 200. The success field indicates whether the request is successful.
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

func (s DescribeCustomRoleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeCustomRoleResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeCustomRoleResponseBody) GetData() *CustomRoleDetail {
	return s.Data
}

func (s *DescribeCustomRoleResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *DescribeCustomRoleResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *DescribeCustomRoleResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *DescribeCustomRoleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeCustomRoleResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeCustomRoleResponseBody) SetData(v *CustomRoleDetail) *DescribeCustomRoleResponseBody {
	s.Data = v
	return s
}

func (s *DescribeCustomRoleResponseBody) SetErrorCode(v string) *DescribeCustomRoleResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *DescribeCustomRoleResponseBody) SetErrorMessage(v string) *DescribeCustomRoleResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *DescribeCustomRoleResponseBody) SetHttpCode(v int32) *DescribeCustomRoleResponseBody {
	s.HttpCode = &v
	return s
}

func (s *DescribeCustomRoleResponseBody) SetRequestId(v string) *DescribeCustomRoleResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeCustomRoleResponseBody) SetSuccess(v bool) *DescribeCustomRoleResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeCustomRoleResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}
