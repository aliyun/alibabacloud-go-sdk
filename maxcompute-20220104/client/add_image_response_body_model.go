// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddImageResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *AddImageResponseBody
	GetData() *string
	SetErrorCode(v string) *AddImageResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *AddImageResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *AddImageResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *AddImageResponseBody
	GetRequestId() *string
}

type AddImageResponseBody struct {
	// The name of the image returned after the request is successfully accepted.
	//
	// example:
	//
	// example_python_image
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

func (s AddImageResponseBody) String() string {
	return dara.Prettify(s)
}

func (s AddImageResponseBody) GoString() string {
	return s.String()
}

func (s *AddImageResponseBody) GetData() *string {
	return s.Data
}

func (s *AddImageResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *AddImageResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *AddImageResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *AddImageResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *AddImageResponseBody) SetData(v string) *AddImageResponseBody {
	s.Data = &v
	return s
}

func (s *AddImageResponseBody) SetErrorCode(v string) *AddImageResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *AddImageResponseBody) SetErrorMsg(v string) *AddImageResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *AddImageResponseBody) SetHttpCode(v int32) *AddImageResponseBody {
	s.HttpCode = &v
	return s
}

func (s *AddImageResponseBody) SetRequestId(v string) *AddImageResponseBody {
	s.RequestId = &v
	return s
}

func (s *AddImageResponseBody) Validate() error {
	return dara.Validate(s)
}
