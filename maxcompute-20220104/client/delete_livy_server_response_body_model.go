// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteLivyServerResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *DeleteLivyServerResponseBody
	GetData() *string
	SetErrorCode(v string) *DeleteLivyServerResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *DeleteLivyServerResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *DeleteLivyServerResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *DeleteLivyServerResponseBody
	GetRequestId() *string
}

type DeleteLivyServerResponseBody struct {
	// The response data. The value ok is returned if the deletion is successful.
	//
	// example:
	//
	// ok
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// The error code returned when the API request fails.
	//
	// example:
	//
	// Bad Request
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the API request fails.
	//
	// example:
	//
	// Invalid request parameter.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code of the API request.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique identifier of the request.
	//
	// example:
	//
	// 688003E1-D1B4-5468-957E-2FFB3AC8D79B
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s DeleteLivyServerResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteLivyServerResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteLivyServerResponseBody) GetData() *string {
	return s.Data
}

func (s *DeleteLivyServerResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *DeleteLivyServerResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *DeleteLivyServerResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *DeleteLivyServerResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteLivyServerResponseBody) SetData(v string) *DeleteLivyServerResponseBody {
	s.Data = &v
	return s
}

func (s *DeleteLivyServerResponseBody) SetErrorCode(v string) *DeleteLivyServerResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *DeleteLivyServerResponseBody) SetErrorMsg(v string) *DeleteLivyServerResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *DeleteLivyServerResponseBody) SetHttpCode(v int32) *DeleteLivyServerResponseBody {
	s.HttpCode = &v
	return s
}

func (s *DeleteLivyServerResponseBody) SetRequestId(v string) *DeleteLivyServerResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteLivyServerResponseBody) Validate() error {
	return dara.Validate(s)
}
