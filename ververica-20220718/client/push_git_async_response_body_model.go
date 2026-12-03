// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPushGitAsyncResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *PushGitAsyncResponseBodyData) *PushGitAsyncResponseBody
	GetData() *PushGitAsyncResponseBodyData
	SetErrorCode(v string) *PushGitAsyncResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *PushGitAsyncResponseBody
	GetErrorMessage() *string
	SetHttpCode(v int32) *PushGitAsyncResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *PushGitAsyncResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *PushGitAsyncResponseBody
	GetSuccess() *bool
}

type PushGitAsyncResponseBody struct {
	// The asynchronous ticket information.
	Data *PushGitAsyncResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The business error code. This parameter is not empty when success is false, and is empty when success is true.
	//
	// example:
	//
	// ""
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The business error message. This parameter is not empty when success is false, and is empty when success is true.
	//
	// example:
	//
	// ""
	ErrorMessage *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	// The business status code, which is uniformly 200. The success field indicates whether the business request is successful.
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

func (s PushGitAsyncResponseBody) String() string {
	return dara.Prettify(s)
}

func (s PushGitAsyncResponseBody) GoString() string {
	return s.String()
}

func (s *PushGitAsyncResponseBody) GetData() *PushGitAsyncResponseBodyData {
	return s.Data
}

func (s *PushGitAsyncResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *PushGitAsyncResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *PushGitAsyncResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *PushGitAsyncResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *PushGitAsyncResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *PushGitAsyncResponseBody) SetData(v *PushGitAsyncResponseBodyData) *PushGitAsyncResponseBody {
	s.Data = v
	return s
}

func (s *PushGitAsyncResponseBody) SetErrorCode(v string) *PushGitAsyncResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *PushGitAsyncResponseBody) SetErrorMessage(v string) *PushGitAsyncResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *PushGitAsyncResponseBody) SetHttpCode(v int32) *PushGitAsyncResponseBody {
	s.HttpCode = &v
	return s
}

func (s *PushGitAsyncResponseBody) SetRequestId(v string) *PushGitAsyncResponseBody {
	s.RequestId = &v
	return s
}

func (s *PushGitAsyncResponseBody) SetSuccess(v bool) *PushGitAsyncResponseBody {
	s.Success = &v
	return s
}

func (s *PushGitAsyncResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type PushGitAsyncResponseBodyData struct {
	// The asynchronous ticket ID. You can use this ID to query the result of the asynchronous operation.
	//
	// example:
	//
	// 5f2d9a8c-xxxx-xxxx-xxxx-xxxxxxxxxxxx
	TicketId *string `json:"ticketId,omitempty" xml:"ticketId,omitempty"`
}

func (s PushGitAsyncResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s PushGitAsyncResponseBodyData) GoString() string {
	return s.String()
}

func (s *PushGitAsyncResponseBodyData) GetTicketId() *string {
	return s.TicketId
}

func (s *PushGitAsyncResponseBodyData) SetTicketId(v string) *PushGitAsyncResponseBodyData {
	s.TicketId = &v
	return s
}

func (s *PushGitAsyncResponseBodyData) Validate() error {
	return dara.Validate(s)
}
