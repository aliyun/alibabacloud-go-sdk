// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iResolveGitConflictAsyncResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ResolveGitConflictAsyncResponseBodyData) *ResolveGitConflictAsyncResponseBody
	GetData() *ResolveGitConflictAsyncResponseBodyData
	SetErrorCode(v string) *ResolveGitConflictAsyncResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *ResolveGitConflictAsyncResponseBody
	GetErrorMessage() *string
	SetHttpCode(v int32) *ResolveGitConflictAsyncResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ResolveGitConflictAsyncResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ResolveGitConflictAsyncResponseBody
	GetSuccess() *bool
}

type ResolveGitConflictAsyncResponseBody struct {
	// The asynchronous ticket information.
	Data *ResolveGitConflictAsyncResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code. This field is not empty when success is false and is empty when success is true.
	//
	// example:
	//
	// ""
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message. This field is not empty when success is false and is empty when success is true.
	//
	// example:
	//
	// ""
	ErrorMessage *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	// The business status code. The value is always 200. Use the success field to determine whether the request is successful.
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

func (s ResolveGitConflictAsyncResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ResolveGitConflictAsyncResponseBody) GoString() string {
	return s.String()
}

func (s *ResolveGitConflictAsyncResponseBody) GetData() *ResolveGitConflictAsyncResponseBodyData {
	return s.Data
}

func (s *ResolveGitConflictAsyncResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ResolveGitConflictAsyncResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *ResolveGitConflictAsyncResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ResolveGitConflictAsyncResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ResolveGitConflictAsyncResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ResolveGitConflictAsyncResponseBody) SetData(v *ResolveGitConflictAsyncResponseBodyData) *ResolveGitConflictAsyncResponseBody {
	s.Data = v
	return s
}

func (s *ResolveGitConflictAsyncResponseBody) SetErrorCode(v string) *ResolveGitConflictAsyncResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ResolveGitConflictAsyncResponseBody) SetErrorMessage(v string) *ResolveGitConflictAsyncResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *ResolveGitConflictAsyncResponseBody) SetHttpCode(v int32) *ResolveGitConflictAsyncResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ResolveGitConflictAsyncResponseBody) SetRequestId(v string) *ResolveGitConflictAsyncResponseBody {
	s.RequestId = &v
	return s
}

func (s *ResolveGitConflictAsyncResponseBody) SetSuccess(v bool) *ResolveGitConflictAsyncResponseBody {
	s.Success = &v
	return s
}

func (s *ResolveGitConflictAsyncResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ResolveGitConflictAsyncResponseBodyData struct {
	// The asynchronous ticket ID. You can use this ID to query the result of the asynchronous operation.
	//
	// example:
	//
	// 5f2d9a8c-xxxx-xxxx-xxxx-xxxxxxxxxxxx
	TicketId *string `json:"ticketId,omitempty" xml:"ticketId,omitempty"`
}

func (s ResolveGitConflictAsyncResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ResolveGitConflictAsyncResponseBodyData) GoString() string {
	return s.String()
}

func (s *ResolveGitConflictAsyncResponseBodyData) GetTicketId() *string {
	return s.TicketId
}

func (s *ResolveGitConflictAsyncResponseBodyData) SetTicketId(v string) *ResolveGitConflictAsyncResponseBodyData {
	s.TicketId = &v
	return s
}

func (s *ResolveGitConflictAsyncResponseBodyData) Validate() error {
	return dara.Validate(s)
}
