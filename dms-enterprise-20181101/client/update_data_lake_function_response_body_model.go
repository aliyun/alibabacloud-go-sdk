// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDataLakeFunctionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetErrorCode(v string) *UpdateDataLakeFunctionResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *UpdateDataLakeFunctionResponseBody
	GetErrorMessage() *string
	SetFunction(v *DLFunction) *UpdateDataLakeFunctionResponseBody
	GetFunction() *DLFunction
	SetRequestId(v string) *UpdateDataLakeFunctionResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateDataLakeFunctionResponseBody
	GetSuccess() *bool
}

type UpdateDataLakeFunctionResponseBody struct {
	// The error code returned when an exception occurs.
	//
	// example:
	//
	// UnknownError
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message returned when the call fails.
	//
	// example:
	//
	// UnknownError
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The details of the function.
	Function *DLFunction `json:"Function,omitempty" xml:"Function,omitempty"`
	// The request ID. You can use the ID to locate logs and troubleshoot issues.
	//
	// example:
	//
	// C1D39814-9808-47F8-AFE0-AF167239AC9B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful. Valid values:
	//
	// - **true**: The request was successful.
	//
	// - **false**: The request failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s UpdateDataLakeFunctionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataLakeFunctionResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateDataLakeFunctionResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *UpdateDataLakeFunctionResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *UpdateDataLakeFunctionResponseBody) GetFunction() *DLFunction {
	return s.Function
}

func (s *UpdateDataLakeFunctionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateDataLakeFunctionResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateDataLakeFunctionResponseBody) SetErrorCode(v string) *UpdateDataLakeFunctionResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *UpdateDataLakeFunctionResponseBody) SetErrorMessage(v string) *UpdateDataLakeFunctionResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *UpdateDataLakeFunctionResponseBody) SetFunction(v *DLFunction) *UpdateDataLakeFunctionResponseBody {
	s.Function = v
	return s
}

func (s *UpdateDataLakeFunctionResponseBody) SetRequestId(v string) *UpdateDataLakeFunctionResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateDataLakeFunctionResponseBody) SetSuccess(v bool) *UpdateDataLakeFunctionResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateDataLakeFunctionResponseBody) Validate() error {
	if s.Function != nil {
		if err := s.Function.Validate(); err != nil {
			return err
		}
	}
	return nil
}
