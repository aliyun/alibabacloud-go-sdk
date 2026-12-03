// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetGitStatusAsyncResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetGitStatusAsyncResponseBodyData) *GetGitStatusAsyncResponseBody
	GetData() *GetGitStatusAsyncResponseBodyData
	SetErrorCode(v string) *GetGitStatusAsyncResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *GetGitStatusAsyncResponseBody
	GetErrorMessage() *string
	SetHttpCode(v int32) *GetGitStatusAsyncResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetGitStatusAsyncResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetGitStatusAsyncResponseBody
	GetSuccess() *bool
}

type GetGitStatusAsyncResponseBody struct {
	// The asynchronous ticket information.
	Data *GetGitStatusAsyncResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The business error code. This field is not empty when success is false and is empty when success is true.
	//
	// example:
	//
	// ""
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The business error message. This field is not empty when success is false and is empty when success is true.
	//
	// example:
	//
	// ""
	ErrorMessage *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	// The business status code, which is uniformly set to 200. Use the success field to determine whether the business request is successful.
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

func (s GetGitStatusAsyncResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetGitStatusAsyncResponseBody) GoString() string {
	return s.String()
}

func (s *GetGitStatusAsyncResponseBody) GetData() *GetGitStatusAsyncResponseBodyData {
	return s.Data
}

func (s *GetGitStatusAsyncResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetGitStatusAsyncResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetGitStatusAsyncResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetGitStatusAsyncResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetGitStatusAsyncResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetGitStatusAsyncResponseBody) SetData(v *GetGitStatusAsyncResponseBodyData) *GetGitStatusAsyncResponseBody {
	s.Data = v
	return s
}

func (s *GetGitStatusAsyncResponseBody) SetErrorCode(v string) *GetGitStatusAsyncResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetGitStatusAsyncResponseBody) SetErrorMessage(v string) *GetGitStatusAsyncResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *GetGitStatusAsyncResponseBody) SetHttpCode(v int32) *GetGitStatusAsyncResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetGitStatusAsyncResponseBody) SetRequestId(v string) *GetGitStatusAsyncResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetGitStatusAsyncResponseBody) SetSuccess(v bool) *GetGitStatusAsyncResponseBody {
	s.Success = &v
	return s
}

func (s *GetGitStatusAsyncResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetGitStatusAsyncResponseBodyData struct {
	// The asynchronous ticket ID. You can use this ID to query the result of the asynchronous operation.
	//
	// example:
	//
	// 5f2d9a8c-xxxx-xxxx-xxxx-xxxxxxxxxxxx
	TicketId *string `json:"ticketId,omitempty" xml:"ticketId,omitempty"`
}

func (s GetGitStatusAsyncResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetGitStatusAsyncResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetGitStatusAsyncResponseBodyData) GetTicketId() *string {
	return s.TicketId
}

func (s *GetGitStatusAsyncResponseBodyData) SetTicketId(v string) *GetGitStatusAsyncResponseBodyData {
	s.TicketId = &v
	return s
}

func (s *GetGitStatusAsyncResponseBodyData) Validate() error {
	return dara.Validate(s)
}
