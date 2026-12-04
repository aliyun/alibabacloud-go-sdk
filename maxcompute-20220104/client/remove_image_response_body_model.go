// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveImageResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *RemoveImageResponseBody
	GetData() *string
	SetErrorCode(v string) *RemoveImageResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *RemoveImageResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *RemoveImageResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *RemoveImageResponseBody
	GetRequestId() *string
}

type RemoveImageResponseBody struct {
	// The response data. A value of success indicates that the operation is successful.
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
	// The unique identifier of the API request. You can provide this identifier when troubleshooting API call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s RemoveImageResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RemoveImageResponseBody) GoString() string {
	return s.String()
}

func (s *RemoveImageResponseBody) GetData() *string {
	return s.Data
}

func (s *RemoveImageResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *RemoveImageResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *RemoveImageResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *RemoveImageResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RemoveImageResponseBody) SetData(v string) *RemoveImageResponseBody {
	s.Data = &v
	return s
}

func (s *RemoveImageResponseBody) SetErrorCode(v string) *RemoveImageResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *RemoveImageResponseBody) SetErrorMsg(v string) *RemoveImageResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *RemoveImageResponseBody) SetHttpCode(v int32) *RemoveImageResponseBody {
	s.HttpCode = &v
	return s
}

func (s *RemoveImageResponseBody) SetRequestId(v string) *RemoveImageResponseBody {
	s.RequestId = &v
	return s
}

func (s *RemoveImageResponseBody) Validate() error {
	return dara.Validate(s)
}
