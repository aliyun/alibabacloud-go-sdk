// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryDataAnalysisGraphResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v interface{}) *QueryDataAnalysisGraphResponseBody
	GetData() interface{}
	SetErrorCode(v string) *QueryDataAnalysisGraphResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *QueryDataAnalysisGraphResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *QueryDataAnalysisGraphResponseBody
	GetHttpCode() *int32
	SetIsSuccess(v bool) *QueryDataAnalysisGraphResponseBody
	GetIsSuccess() *bool
	SetOk(v bool) *QueryDataAnalysisGraphResponseBody
	GetOk() *bool
	SetRequestId(v string) *QueryDataAnalysisGraphResponseBody
	GetRequestId() *string
}

type QueryDataAnalysisGraphResponseBody struct {
	// The payload of the graph query result. A full graph query returns an object that contains the ok and data fields. The data field contains the nodes (node list) and edges (edge list) fields. An incremental operation returns the result of the corresponding operation. For example, the datasources operation returns a pagination structure that includes the records, total, size, and page fields, and the domains operation returns a domains list.
	//
	// example:
	//
	// {"ok":true,"data":{"nodes":[],"edges":[]}}
	Data interface{} `json:"data,omitempty" xml:"data,omitempty"`
	// The error code. This field is not returned if the call is successful. If the call fails, a specific error code is returned to help identify the cause of the error.
	//
	// example:
	//
	// InvalidParameter
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message. This field is not returned if the call is successful. If the call fails, a readable error description is returned.
	//
	// example:
	//
	// The specified parameter is invalid.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The business status code. This field is not returned if the call is successful. If the call fails, the corresponding HTTP error code is returned, such as 400, 403, 404, or 500.
	//
	// example:
	//
	// 400
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// Indicates whether the call is successful. A value of true indicates success, and a value of false indicates failure. If the call fails, use the errorCode and errorMsg fields to identify the cause.
	IsSuccess *bool `json:"isSuccess,omitempty" xml:"isSuccess,omitempty"`
	// Indicates whether the graph query is successful. A value of true indicates that the upstream graph service returned a successful result.
	Ok *bool `json:"ok,omitempty" xml:"ok,omitempty"`
	// The request ID. This ID uniquely identifies the request and can be used for troubleshooting and log association.
	//
	// example:
	//
	// A3F5B7C9-1D2E-4F6A-8B9C-0D1E2F3A4B5C
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s QueryDataAnalysisGraphResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QueryDataAnalysisGraphResponseBody) GoString() string {
	return s.String()
}

func (s *QueryDataAnalysisGraphResponseBody) GetData() interface{} {
	return s.Data
}

func (s *QueryDataAnalysisGraphResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *QueryDataAnalysisGraphResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *QueryDataAnalysisGraphResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *QueryDataAnalysisGraphResponseBody) GetIsSuccess() *bool {
	return s.IsSuccess
}

func (s *QueryDataAnalysisGraphResponseBody) GetOk() *bool {
	return s.Ok
}

func (s *QueryDataAnalysisGraphResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QueryDataAnalysisGraphResponseBody) SetData(v interface{}) *QueryDataAnalysisGraphResponseBody {
	s.Data = v
	return s
}

func (s *QueryDataAnalysisGraphResponseBody) SetErrorCode(v string) *QueryDataAnalysisGraphResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *QueryDataAnalysisGraphResponseBody) SetErrorMsg(v string) *QueryDataAnalysisGraphResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *QueryDataAnalysisGraphResponseBody) SetHttpCode(v int32) *QueryDataAnalysisGraphResponseBody {
	s.HttpCode = &v
	return s
}

func (s *QueryDataAnalysisGraphResponseBody) SetIsSuccess(v bool) *QueryDataAnalysisGraphResponseBody {
	s.IsSuccess = &v
	return s
}

func (s *QueryDataAnalysisGraphResponseBody) SetOk(v bool) *QueryDataAnalysisGraphResponseBody {
	s.Ok = &v
	return s
}

func (s *QueryDataAnalysisGraphResponseBody) SetRequestId(v string) *QueryDataAnalysisGraphResponseBody {
	s.RequestId = &v
	return s
}

func (s *QueryDataAnalysisGraphResponseBody) Validate() error {
	return dara.Validate(s)
}
