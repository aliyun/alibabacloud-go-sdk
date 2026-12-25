// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTestInstanceConnectionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetErrorCode(v string) *TestInstanceConnectionResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *TestInstanceConnectionResponseBody
	GetErrorMessage() *string
	SetPingResult(v *TestInstanceConnectionResponseBodyPingResult) *TestInstanceConnectionResponseBody
	GetPingResult() *TestInstanceConnectionResponseBodyPingResult
	SetRequestId(v string) *TestInstanceConnectionResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *TestInstanceConnectionResponseBody
	GetSuccess() *bool
}

type TestInstanceConnectionResponseBody struct {
	// The error code returned if an exception occurs during the request.
	//
	// example:
	//
	// UnknownError
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message returned if the call fails.
	//
	// example:
	//
	// Specified parameter PageSize is not valid.
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The returned result.
	PingResult *TestInstanceConnectionResponseBodyPingResult `json:"PingResult,omitempty" xml:"PingResult,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 31853A2B-DC9D-5B39-8492-D2AC8BCF550E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s TestInstanceConnectionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s TestInstanceConnectionResponseBody) GoString() string {
	return s.String()
}

func (s *TestInstanceConnectionResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *TestInstanceConnectionResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *TestInstanceConnectionResponseBody) GetPingResult() *TestInstanceConnectionResponseBodyPingResult {
	return s.PingResult
}

func (s *TestInstanceConnectionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *TestInstanceConnectionResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *TestInstanceConnectionResponseBody) SetErrorCode(v string) *TestInstanceConnectionResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *TestInstanceConnectionResponseBody) SetErrorMessage(v string) *TestInstanceConnectionResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *TestInstanceConnectionResponseBody) SetPingResult(v *TestInstanceConnectionResponseBodyPingResult) *TestInstanceConnectionResponseBody {
	s.PingResult = v
	return s
}

func (s *TestInstanceConnectionResponseBody) SetRequestId(v string) *TestInstanceConnectionResponseBody {
	s.RequestId = &v
	return s
}

func (s *TestInstanceConnectionResponseBody) SetSuccess(v bool) *TestInstanceConnectionResponseBody {
	s.Success = &v
	return s
}

func (s *TestInstanceConnectionResponseBody) Validate() error {
	if s.PingResult != nil {
		if err := s.PingResult.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TestInstanceConnectionResponseBodyPingResult struct {
	// The error type.
	//
	// example:
	//
	// ACCESS_DENIED
	ErrorType *string `json:"ErrorType,omitempty" xml:"ErrorType,omitempty"`
	// The error message returned if the execution fails.
	//
	// example:
	//
	// successful!
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Indicates whether the request is successful. Valid values:
	//
	// - **true**: The request is successful.
	//
	// - **false**: The request fails.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The title.
	//
	// example:
	//
	// Access denied
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s TestInstanceConnectionResponseBodyPingResult) String() string {
	return dara.Prettify(s)
}

func (s TestInstanceConnectionResponseBodyPingResult) GoString() string {
	return s.String()
}

func (s *TestInstanceConnectionResponseBodyPingResult) GetErrorType() *string {
	return s.ErrorType
}

func (s *TestInstanceConnectionResponseBodyPingResult) GetMessage() *string {
	return s.Message
}

func (s *TestInstanceConnectionResponseBodyPingResult) GetSuccess() *bool {
	return s.Success
}

func (s *TestInstanceConnectionResponseBodyPingResult) GetTitle() *string {
	return s.Title
}

func (s *TestInstanceConnectionResponseBodyPingResult) SetErrorType(v string) *TestInstanceConnectionResponseBodyPingResult {
	s.ErrorType = &v
	return s
}

func (s *TestInstanceConnectionResponseBodyPingResult) SetMessage(v string) *TestInstanceConnectionResponseBodyPingResult {
	s.Message = &v
	return s
}

func (s *TestInstanceConnectionResponseBodyPingResult) SetSuccess(v bool) *TestInstanceConnectionResponseBodyPingResult {
	s.Success = &v
	return s
}

func (s *TestInstanceConnectionResponseBodyPingResult) SetTitle(v string) *TestInstanceConnectionResponseBodyPingResult {
	s.Title = &v
	return s
}

func (s *TestInstanceConnectionResponseBodyPingResult) Validate() error {
	return dara.Validate(s)
}
