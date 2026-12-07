// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSubStatusHistoryResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v interface{}) *GetSubStatusHistoryResponseBody
	GetData() interface{}
	SetErrorCode(v string) *GetSubStatusHistoryResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetSubStatusHistoryResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetSubStatusHistoryResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetSubStatusHistoryResponseBody
	GetRequestId() *string
}

type GetSubStatusHistoryResponseBody struct {
	// The list of sub-status history records of the instance.
	//
	// example:
	//
	// [{"code":1010,"description":"Waiting"}]
	Data interface{} `json:"data,omitempty" xml:"data,omitempty"`
	// The error code. This parameter is empty if the request succeeds.
	//
	// example:
	//
	// NO_PERMISSION
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message. This parameter is empty if the request succeeds.
	//
	// example:
	//
	// Access denied.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code in the response body. This parameter is empty if the query succeeds.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique identifier of the request, which can be used for troubleshooting.
	//
	// example:
	//
	// 4C10A9B2-301D-4D8F-A772-7EC99C000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetSubStatusHistoryResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetSubStatusHistoryResponseBody) GoString() string {
	return s.String()
}

func (s *GetSubStatusHistoryResponseBody) GetData() interface{} {
	return s.Data
}

func (s *GetSubStatusHistoryResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetSubStatusHistoryResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetSubStatusHistoryResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetSubStatusHistoryResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetSubStatusHistoryResponseBody) SetData(v interface{}) *GetSubStatusHistoryResponseBody {
	s.Data = v
	return s
}

func (s *GetSubStatusHistoryResponseBody) SetErrorCode(v string) *GetSubStatusHistoryResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetSubStatusHistoryResponseBody) SetErrorMsg(v string) *GetSubStatusHistoryResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetSubStatusHistoryResponseBody) SetHttpCode(v int32) *GetSubStatusHistoryResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetSubStatusHistoryResponseBody) SetRequestId(v string) *GetSubStatusHistoryResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetSubStatusHistoryResponseBody) Validate() error {
	return dara.Validate(s)
}
