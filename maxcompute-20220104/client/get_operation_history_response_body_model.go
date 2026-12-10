// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetOperationHistoryResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v interface{}) *GetOperationHistoryResponseBody
	GetData() interface{}
	SetErrorCode(v string) *GetOperationHistoryResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetOperationHistoryResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetOperationHistoryResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetOperationHistoryResponseBody
	GetRequestId() *string
}

type GetOperationHistoryResponseBody struct {
	// The list of operation records for the job instance. This list can be empty if no records exist.
	//
	// example:
	//
	// []
	Data interface{} `json:"data,omitempty" xml:"data,omitempty"`
	// The error code. This field is empty when the request is successful.
	//
	// example:
	//
	// NO_PERMISSION
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message. This field is empty when the request is successful.
	//
	// example:
	//
	// Access denied.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The status code in the response body. This field is empty when the query is successful.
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

func (s GetOperationHistoryResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetOperationHistoryResponseBody) GoString() string {
	return s.String()
}

func (s *GetOperationHistoryResponseBody) GetData() interface{} {
	return s.Data
}

func (s *GetOperationHistoryResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetOperationHistoryResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetOperationHistoryResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetOperationHistoryResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetOperationHistoryResponseBody) SetData(v interface{}) *GetOperationHistoryResponseBody {
	s.Data = v
	return s
}

func (s *GetOperationHistoryResponseBody) SetErrorCode(v string) *GetOperationHistoryResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetOperationHistoryResponseBody) SetErrorMsg(v string) *GetOperationHistoryResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetOperationHistoryResponseBody) SetHttpCode(v int32) *GetOperationHistoryResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetOperationHistoryResponseBody) SetRequestId(v string) *GetOperationHistoryResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetOperationHistoryResponseBody) Validate() error {
	return dara.Validate(s)
}
