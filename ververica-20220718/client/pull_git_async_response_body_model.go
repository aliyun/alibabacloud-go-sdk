// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPullGitAsyncResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *PullGitAsyncResponseBodyData) *PullGitAsyncResponseBody
	GetData() *PullGitAsyncResponseBodyData
	SetErrorCode(v string) *PullGitAsyncResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *PullGitAsyncResponseBody
	GetErrorMessage() *string
	SetHttpCode(v int32) *PullGitAsyncResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *PullGitAsyncResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *PullGitAsyncResponseBody
	GetSuccess() *bool
}

type PullGitAsyncResponseBody struct {
	// The asynchronous ticket information.
	Data *PullGitAsyncResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code. This parameter is not empty when success is false, and is empty when success is true.
	//
	// example:
	//
	// ""
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message. This parameter is not empty when success is false, and is empty when success is true.
	//
	// example:
	//
	// ""
	ErrorMessage *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	// The HTTP status code. The value is always 200. Use the success parameter to check whether the request is successful.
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

func (s PullGitAsyncResponseBody) String() string {
	return dara.Prettify(s)
}

func (s PullGitAsyncResponseBody) GoString() string {
	return s.String()
}

func (s *PullGitAsyncResponseBody) GetData() *PullGitAsyncResponseBodyData {
	return s.Data
}

func (s *PullGitAsyncResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *PullGitAsyncResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *PullGitAsyncResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *PullGitAsyncResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *PullGitAsyncResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *PullGitAsyncResponseBody) SetData(v *PullGitAsyncResponseBodyData) *PullGitAsyncResponseBody {
	s.Data = v
	return s
}

func (s *PullGitAsyncResponseBody) SetErrorCode(v string) *PullGitAsyncResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *PullGitAsyncResponseBody) SetErrorMessage(v string) *PullGitAsyncResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *PullGitAsyncResponseBody) SetHttpCode(v int32) *PullGitAsyncResponseBody {
	s.HttpCode = &v
	return s
}

func (s *PullGitAsyncResponseBody) SetRequestId(v string) *PullGitAsyncResponseBody {
	s.RequestId = &v
	return s
}

func (s *PullGitAsyncResponseBody) SetSuccess(v bool) *PullGitAsyncResponseBody {
	s.Success = &v
	return s
}

func (s *PullGitAsyncResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type PullGitAsyncResponseBodyData struct {
	// The asynchronous ticket ID. You can use this ID to query the result of the asynchronous operation.
	//
	// example:
	//
	// 5f2d9a8c-xxxx-xxxx-xxxx-xxxxxxxxxxxx
	TicketId *string `json:"ticketId,omitempty" xml:"ticketId,omitempty"`
}

func (s PullGitAsyncResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s PullGitAsyncResponseBodyData) GoString() string {
	return s.String()
}

func (s *PullGitAsyncResponseBodyData) GetTicketId() *string {
	return s.TicketId
}

func (s *PullGitAsyncResponseBodyData) SetTicketId(v string) *PullGitAsyncResponseBodyData {
	s.TicketId = &v
	return s
}

func (s *PullGitAsyncResponseBodyData) Validate() error {
	return dara.Validate(s)
}
