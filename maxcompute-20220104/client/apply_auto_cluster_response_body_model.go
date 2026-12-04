// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iApplyAutoClusterResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *ApplyAutoClusterResponseBody
	GetData() *string
	SetErrorCode(v string) *ApplyAutoClusterResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ApplyAutoClusterResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ApplyAutoClusterResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ApplyAutoClusterResponseBody
	GetRequestId() *string
}

type ApplyAutoClusterResponseBody struct {
	// Returns success when the operation is successful.
	//
	// example:
	//
	// success
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// The error code returned when the request fails.
	//
	// example:
	//
	// InvalidArgument
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the request fails.
	//
	// example:
	//
	// The specified parameter is invalid.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code of the request.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique identifier of the API request. Provide this identifier when troubleshooting issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ApplyAutoClusterResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ApplyAutoClusterResponseBody) GoString() string {
	return s.String()
}

func (s *ApplyAutoClusterResponseBody) GetData() *string {
	return s.Data
}

func (s *ApplyAutoClusterResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ApplyAutoClusterResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ApplyAutoClusterResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ApplyAutoClusterResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ApplyAutoClusterResponseBody) SetData(v string) *ApplyAutoClusterResponseBody {
	s.Data = &v
	return s
}

func (s *ApplyAutoClusterResponseBody) SetErrorCode(v string) *ApplyAutoClusterResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ApplyAutoClusterResponseBody) SetErrorMsg(v string) *ApplyAutoClusterResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ApplyAutoClusterResponseBody) SetHttpCode(v int32) *ApplyAutoClusterResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ApplyAutoClusterResponseBody) SetRequestId(v string) *ApplyAutoClusterResponseBody {
	s.RequestId = &v
	return s
}

func (s *ApplyAutoClusterResponseBody) Validate() error {
	return dara.Validate(s)
}
