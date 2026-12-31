// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iHandleApprovalTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *HandleApprovalTaskResponseBody
	GetCode() *string
	SetHandleResult(v bool) *HandleApprovalTaskResponseBody
	GetHandleResult() *bool
	SetHttpStatusCode(v int32) *HandleApprovalTaskResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *HandleApprovalTaskResponseBody
	GetMessage() *string
	SetRequestId(v string) *HandleApprovalTaskResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *HandleApprovalTaskResponseBody
	GetSuccess() *bool
}

type HandleApprovalTaskResponseBody struct {
	// The backend response code.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The processing result. A value of true indicates that the processing was successful.
	//
	// example:
	//
	// true
	HandleResult *bool `json:"HandleResult,omitempty" xml:"HandleResult,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The backend response error details.
	//
	// example:
	//
	// internal error
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 82E78D6B-AA8F-1FEF-8AA3-5C9DA2A79140
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s HandleApprovalTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s HandleApprovalTaskResponseBody) GoString() string {
	return s.String()
}

func (s *HandleApprovalTaskResponseBody) GetCode() *string {
	return s.Code
}

func (s *HandleApprovalTaskResponseBody) GetHandleResult() *bool {
	return s.HandleResult
}

func (s *HandleApprovalTaskResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *HandleApprovalTaskResponseBody) GetMessage() *string {
	return s.Message
}

func (s *HandleApprovalTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *HandleApprovalTaskResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *HandleApprovalTaskResponseBody) SetCode(v string) *HandleApprovalTaskResponseBody {
	s.Code = &v
	return s
}

func (s *HandleApprovalTaskResponseBody) SetHandleResult(v bool) *HandleApprovalTaskResponseBody {
	s.HandleResult = &v
	return s
}

func (s *HandleApprovalTaskResponseBody) SetHttpStatusCode(v int32) *HandleApprovalTaskResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *HandleApprovalTaskResponseBody) SetMessage(v string) *HandleApprovalTaskResponseBody {
	s.Message = &v
	return s
}

func (s *HandleApprovalTaskResponseBody) SetRequestId(v string) *HandleApprovalTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *HandleApprovalTaskResponseBody) SetSuccess(v bool) *HandleApprovalTaskResponseBody {
	s.Success = &v
	return s
}

func (s *HandleApprovalTaskResponseBody) Validate() error {
	return dara.Validate(s)
}
