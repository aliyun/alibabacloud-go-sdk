// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iLivyProxyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *LivyProxyResponseBodyData) *LivyProxyResponseBody
	GetData() *LivyProxyResponseBodyData
	SetErrorCode(v string) *LivyProxyResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *LivyProxyResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *LivyProxyResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *LivyProxyResponseBody
	GetRequestId() *string
}

type LivyProxyResponseBody struct {
	// The status code, response headers, and response body returned by the Livy server.
	Data *LivyProxyResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s LivyProxyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s LivyProxyResponseBody) GoString() string {
	return s.String()
}

func (s *LivyProxyResponseBody) GetData() *LivyProxyResponseBodyData {
	return s.Data
}

func (s *LivyProxyResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *LivyProxyResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *LivyProxyResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *LivyProxyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *LivyProxyResponseBody) SetData(v *LivyProxyResponseBodyData) *LivyProxyResponseBody {
	s.Data = v
	return s
}

func (s *LivyProxyResponseBody) SetErrorCode(v string) *LivyProxyResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *LivyProxyResponseBody) SetErrorMsg(v string) *LivyProxyResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *LivyProxyResponseBody) SetHttpCode(v int32) *LivyProxyResponseBody {
	s.HttpCode = &v
	return s
}

func (s *LivyProxyResponseBody) SetRequestId(v string) *LivyProxyResponseBody {
	s.RequestId = &v
	return s
}

func (s *LivyProxyResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type LivyProxyResponseBodyData struct {
	// The HTTP response body returned by the Livy server, encoded in Base64.
	//
	// example:
	//
	// eyJpZCI6MCwic3RhdGUiOiJpZGxlIiwia2luZCI6InB5c3BhcmsifQ==
	Body *string `json:"body,omitempty" xml:"body,omitempty"`
	// The HTTP status code returned by the Livy server.
	//
	// example:
	//
	// 200
	Code *int32 `json:"code,omitempty" xml:"code,omitempty"`
	// The HTTP response headers returned by the Livy server.
	//
	// example:
	//
	// {"Content-Type":"application/json"}
	Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
}

func (s LivyProxyResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s LivyProxyResponseBodyData) GoString() string {
	return s.String()
}

func (s *LivyProxyResponseBodyData) GetBody() *string {
	return s.Body
}

func (s *LivyProxyResponseBodyData) GetCode() *int32 {
	return s.Code
}

func (s *LivyProxyResponseBodyData) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *LivyProxyResponseBodyData) SetBody(v string) *LivyProxyResponseBodyData {
	s.Body = &v
	return s
}

func (s *LivyProxyResponseBodyData) SetCode(v int32) *LivyProxyResponseBodyData {
	s.Code = &v
	return s
}

func (s *LivyProxyResponseBodyData) SetHeaders(v map[string]*string) *LivyProxyResponseBodyData {
	s.Headers = v
	return s
}

func (s *LivyProxyResponseBodyData) Validate() error {
	return dara.Validate(s)
}
