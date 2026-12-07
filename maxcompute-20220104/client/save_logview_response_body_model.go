// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSaveLogviewResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v interface{}) *SaveLogviewResponseBody
	GetData() interface{}
	SetErrorCode(v string) *SaveLogviewResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *SaveLogviewResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *SaveLogviewResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *SaveLogviewResponseBody
	GetRequestId() *string
}

type SaveLogviewResponseBody struct {
	// The file stream in the HTTP response. Read this stream upon a successful download.
	//
	// example:
	//
	// {"currentEpochMilli":1767225600000,"subStatusHistory":[],"operationHistory":[]}
	Data interface{} `json:"data,omitempty" xml:"data,omitempty"`
	// The error code. This field is empty upon success.
	//
	// example:
	//
	// NO_PERMISSION
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message. This field is empty upon success.
	//
	// example:
	//
	// Access denied.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The status code in the response body. This field is empty upon a successful query.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique identifier of the request. You can use this ID to troubleshoot issues.
	//
	// example:
	//
	// 4C10A9B2-301D-4D8F-A772-7EC99C000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s SaveLogviewResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SaveLogviewResponseBody) GoString() string {
	return s.String()
}

func (s *SaveLogviewResponseBody) GetData() interface{} {
	return s.Data
}

func (s *SaveLogviewResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *SaveLogviewResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *SaveLogviewResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *SaveLogviewResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SaveLogviewResponseBody) SetData(v interface{}) *SaveLogviewResponseBody {
	s.Data = v
	return s
}

func (s *SaveLogviewResponseBody) SetErrorCode(v string) *SaveLogviewResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *SaveLogviewResponseBody) SetErrorMsg(v string) *SaveLogviewResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *SaveLogviewResponseBody) SetHttpCode(v int32) *SaveLogviewResponseBody {
	s.HttpCode = &v
	return s
}

func (s *SaveLogviewResponseBody) SetRequestId(v string) *SaveLogviewResponseBody {
	s.RequestId = &v
	return s
}

func (s *SaveLogviewResponseBody) Validate() error {
	return dara.Validate(s)
}
