// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateLivyServerResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *UpdateLivyServerResponseBody
	GetData() *string
	SetErrorCode(v string) *UpdateLivyServerResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *UpdateLivyServerResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *UpdateLivyServerResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *UpdateLivyServerResponseBody
	GetRequestId() *string
}

type UpdateLivyServerResponseBody struct {
	// Returns ok if the update request is processed successfully.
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

func (s UpdateLivyServerResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateLivyServerResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateLivyServerResponseBody) GetData() *string {
	return s.Data
}

func (s *UpdateLivyServerResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *UpdateLivyServerResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *UpdateLivyServerResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *UpdateLivyServerResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateLivyServerResponseBody) SetData(v string) *UpdateLivyServerResponseBody {
	s.Data = &v
	return s
}

func (s *UpdateLivyServerResponseBody) SetErrorCode(v string) *UpdateLivyServerResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *UpdateLivyServerResponseBody) SetErrorMsg(v string) *UpdateLivyServerResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *UpdateLivyServerResponseBody) SetHttpCode(v int32) *UpdateLivyServerResponseBody {
	s.HttpCode = &v
	return s
}

func (s *UpdateLivyServerResponseBody) SetRequestId(v string) *UpdateLivyServerResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateLivyServerResponseBody) Validate() error {
	return dara.Validate(s)
}
