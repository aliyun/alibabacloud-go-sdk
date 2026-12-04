// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOperateOdpsCatalogResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *OperateOdpsCatalogResponseBodyData) *OperateOdpsCatalogResponseBody
	GetData() *OperateOdpsCatalogResponseBodyData
	SetErrorCode(v string) *OperateOdpsCatalogResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *OperateOdpsCatalogResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *OperateOdpsCatalogResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *OperateOdpsCatalogResponseBody
	GetRequestId() *string
}

type OperateOdpsCatalogResponseBody struct {
	// The response returned when the catalog API operation is successfully executed, including the HTTP status code, status text, response headers, and body.
	Data *OperateOdpsCatalogResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code returned when the request fails.
	//
	// example:
	//
	// AccessDenied
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the request fails.
	//
	// example:
	//
	// Access denied.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code in the API result. You can omit this field when the call is successful. For the status code of the catalog, see data.statusCode.
	//
	// example:
	//
	// 403
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique identifier of the API request, which can be used to troubleshoot call issues.
	//
	// example:
	//
	// 3B5C4DB9-6E9F-4D68-9BA1-4E516A7B42CE
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s OperateOdpsCatalogResponseBody) String() string {
	return dara.Prettify(s)
}

func (s OperateOdpsCatalogResponseBody) GoString() string {
	return s.String()
}

func (s *OperateOdpsCatalogResponseBody) GetData() *OperateOdpsCatalogResponseBodyData {
	return s.Data
}

func (s *OperateOdpsCatalogResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *OperateOdpsCatalogResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *OperateOdpsCatalogResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *OperateOdpsCatalogResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *OperateOdpsCatalogResponseBody) SetData(v *OperateOdpsCatalogResponseBodyData) *OperateOdpsCatalogResponseBody {
	s.Data = v
	return s
}

func (s *OperateOdpsCatalogResponseBody) SetErrorCode(v string) *OperateOdpsCatalogResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *OperateOdpsCatalogResponseBody) SetErrorMsg(v string) *OperateOdpsCatalogResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *OperateOdpsCatalogResponseBody) SetHttpCode(v int32) *OperateOdpsCatalogResponseBody {
	s.HttpCode = &v
	return s
}

func (s *OperateOdpsCatalogResponseBody) SetRequestId(v string) *OperateOdpsCatalogResponseBody {
	s.RequestId = &v
	return s
}

func (s *OperateOdpsCatalogResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type OperateOdpsCatalogResponseBodyData struct {
	// The body string returned by the catalog. The specific structure is determined by the target API operation.
	//
	// example:
	//
	// {"semanticSpecs":[]}
	Body *string `json:"body,omitempty" xml:"body,omitempty"`
	// The HTTP response headers returned by the catalog. The key is the header name and the value is the corresponding string.
	//
	// example:
	//
	// {"Content-Type":"application/json; charset=utf-8"}
	Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
	// The HTTP status text of the catalog response. This field can be empty if the response does not provide a status text.
	//
	// example:
	//
	// OK
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The HTTP status code returned by the catalog API operation.
	//
	// example:
	//
	// 200
	StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
}

func (s OperateOdpsCatalogResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s OperateOdpsCatalogResponseBodyData) GoString() string {
	return s.String()
}

func (s *OperateOdpsCatalogResponseBodyData) GetBody() *string {
	return s.Body
}

func (s *OperateOdpsCatalogResponseBodyData) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *OperateOdpsCatalogResponseBodyData) GetMessage() *string {
	return s.Message
}

func (s *OperateOdpsCatalogResponseBodyData) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *OperateOdpsCatalogResponseBodyData) SetBody(v string) *OperateOdpsCatalogResponseBodyData {
	s.Body = &v
	return s
}

func (s *OperateOdpsCatalogResponseBodyData) SetHeaders(v map[string]*string) *OperateOdpsCatalogResponseBodyData {
	s.Headers = v
	return s
}

func (s *OperateOdpsCatalogResponseBodyData) SetMessage(v string) *OperateOdpsCatalogResponseBodyData {
	s.Message = &v
	return s
}

func (s *OperateOdpsCatalogResponseBodyData) SetStatusCode(v int32) *OperateOdpsCatalogResponseBodyData {
	s.StatusCode = &v
	return s
}

func (s *OperateOdpsCatalogResponseBodyData) Validate() error {
	return dara.Validate(s)
}
