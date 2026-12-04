// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveMyFocusResourceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *RemoveMyFocusResourceResponseBody
	GetData() *string
	SetErrorCode(v string) *RemoveMyFocusResourceResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *RemoveMyFocusResourceResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *RemoveMyFocusResourceResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *RemoveMyFocusResourceResponseBody
	GetRequestId() *string
}

type RemoveMyFocusResourceResponseBody struct {
	// The result returned after the unwatch request is successfully processed.
	//
	// example:
	//
	// success
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// The error code returned when the call fails. The example indicates an internal server error.
	//
	// example:
	//
	// INTERNAL_SERVER_ERROR
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the call fails. The example indicates that a database operation failed.
	//
	// example:
	//
	// Database operation failed
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code of the error response. The example indicates that the server encountered an unexpected exception.
	//
	// example:
	//
	// 500
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The ID of the request. You can use this ID to query request logs and troubleshoot issues.
	//
	// example:
	//
	// A9E5C7F4-42AC-4FFA-9019-B6B2B57983EF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s RemoveMyFocusResourceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RemoveMyFocusResourceResponseBody) GoString() string {
	return s.String()
}

func (s *RemoveMyFocusResourceResponseBody) GetData() *string {
	return s.Data
}

func (s *RemoveMyFocusResourceResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *RemoveMyFocusResourceResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *RemoveMyFocusResourceResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *RemoveMyFocusResourceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RemoveMyFocusResourceResponseBody) SetData(v string) *RemoveMyFocusResourceResponseBody {
	s.Data = &v
	return s
}

func (s *RemoveMyFocusResourceResponseBody) SetErrorCode(v string) *RemoveMyFocusResourceResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *RemoveMyFocusResourceResponseBody) SetErrorMsg(v string) *RemoveMyFocusResourceResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *RemoveMyFocusResourceResponseBody) SetHttpCode(v int32) *RemoveMyFocusResourceResponseBody {
	s.HttpCode = &v
	return s
}

func (s *RemoveMyFocusResourceResponseBody) SetRequestId(v string) *RemoveMyFocusResourceResponseBody {
	s.RequestId = &v
	return s
}

func (s *RemoveMyFocusResourceResponseBody) Validate() error {
	return dara.Validate(s)
}
