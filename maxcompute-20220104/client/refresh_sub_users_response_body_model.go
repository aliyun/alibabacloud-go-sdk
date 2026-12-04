// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRefreshSubUsersResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *RefreshSubUsersResponseBody
	GetData() *string
	SetErrorCode(v string) *RefreshSubUsersResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *RefreshSubUsersResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *RefreshSubUsersResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *RefreshSubUsersResponseBody
	GetRequestId() *string
}

type RefreshSubUsersResponseBody struct {
	// The result returned after the RAM user refresh request is processed.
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
	// The error message returned when the call fails. The example indicates an internal server error.
	//
	// example:
	//
	// Internal Server Error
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

func (s RefreshSubUsersResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RefreshSubUsersResponseBody) GoString() string {
	return s.String()
}

func (s *RefreshSubUsersResponseBody) GetData() *string {
	return s.Data
}

func (s *RefreshSubUsersResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *RefreshSubUsersResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *RefreshSubUsersResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *RefreshSubUsersResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RefreshSubUsersResponseBody) SetData(v string) *RefreshSubUsersResponseBody {
	s.Data = &v
	return s
}

func (s *RefreshSubUsersResponseBody) SetErrorCode(v string) *RefreshSubUsersResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *RefreshSubUsersResponseBody) SetErrorMsg(v string) *RefreshSubUsersResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *RefreshSubUsersResponseBody) SetHttpCode(v int32) *RefreshSubUsersResponseBody {
	s.HttpCode = &v
	return s
}

func (s *RefreshSubUsersResponseBody) SetRequestId(v string) *RefreshSubUsersResponseBody {
	s.RequestId = &v
	return s
}

func (s *RefreshSubUsersResponseBody) Validate() error {
	return dara.Validate(s)
}
