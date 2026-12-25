// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateOnlineDDLParamsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetErrorCode(v string) *UpdateOnlineDDLParamsResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *UpdateOnlineDDLParamsResponseBody
	GetErrorMessage() *string
	SetRequestId(v string) *UpdateOnlineDDLParamsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateOnlineDDLParamsResponseBody
	GetSuccess() *bool
}

type UpdateOnlineDDLParamsResponseBody struct {
	// The error code, which is returned when the call fails. You can use this code together with ErrorMessage to locate the issue.
	//
	// example:
	//
	// InvalidParameterValid
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message, which is returned when the call fails and describes the cause of the failure.
	//
	// example:
	//
	// UnknownError
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The request ID, which is used to locate and troubleshoot the call.
	//
	// example:
	//
	// 34E01EDD-6A16-4CF0-9541-C644D1BE01AA
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. A value of true indicates that the modification request was successfully processed. A value of false indicates that the request failed.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s UpdateOnlineDDLParamsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateOnlineDDLParamsResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateOnlineDDLParamsResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *UpdateOnlineDDLParamsResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *UpdateOnlineDDLParamsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateOnlineDDLParamsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateOnlineDDLParamsResponseBody) SetErrorCode(v string) *UpdateOnlineDDLParamsResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *UpdateOnlineDDLParamsResponseBody) SetErrorMessage(v string) *UpdateOnlineDDLParamsResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *UpdateOnlineDDLParamsResponseBody) SetRequestId(v string) *UpdateOnlineDDLParamsResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateOnlineDDLParamsResponseBody) SetSuccess(v bool) *UpdateOnlineDDLParamsResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateOnlineDDLParamsResponseBody) Validate() error {
	return dara.Validate(s)
}
