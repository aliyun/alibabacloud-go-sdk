// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFuxiSensorResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v interface{}) *GetFuxiSensorResponseBody
	GetData() interface{}
	SetErrorCode(v string) *GetFuxiSensorResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetFuxiSensorResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetFuxiSensorResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetFuxiSensorResponseBody
	GetRequestId() *string
}

type GetFuxiSensorResponseBody struct {
	// The queried Sensor data, represented in JSON text format.
	//
	// example:
	//
	// {}
	Data interface{} `json:"data,omitempty" xml:"data,omitempty"`
	// The error code. This parameter is empty when the request is successful.
	//
	// example:
	//
	// NO_PERMISSION
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message. This parameter is empty when the request is successful.
	//
	// example:
	//
	// Access denied.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The status code in the response body. This parameter is empty when the query is successful.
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

func (s GetFuxiSensorResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetFuxiSensorResponseBody) GoString() string {
	return s.String()
}

func (s *GetFuxiSensorResponseBody) GetData() interface{} {
	return s.Data
}

func (s *GetFuxiSensorResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetFuxiSensorResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetFuxiSensorResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetFuxiSensorResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetFuxiSensorResponseBody) SetData(v interface{}) *GetFuxiSensorResponseBody {
	s.Data = v
	return s
}

func (s *GetFuxiSensorResponseBody) SetErrorCode(v string) *GetFuxiSensorResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetFuxiSensorResponseBody) SetErrorMsg(v string) *GetFuxiSensorResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetFuxiSensorResponseBody) SetHttpCode(v int32) *GetFuxiSensorResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetFuxiSensorResponseBody) SetRequestId(v string) *GetFuxiSensorResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetFuxiSensorResponseBody) Validate() error {
	return dara.Validate(s)
}
