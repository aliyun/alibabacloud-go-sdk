// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDiagnosisCountResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v int64) *GetDiagnosisCountResponseBody
	GetData() *int64
	SetErrorCode(v string) *GetDiagnosisCountResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetDiagnosisCountResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetDiagnosisCountResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetDiagnosisCountResponseBody
	GetRequestId() *string
}

type GetDiagnosisCountResponseBody struct {
	// The number of diagnostic scenario records that match the query conditions.
	//
	// example:
	//
	// 12
	Data *int64 `json:"data,omitempty" xml:"data,omitempty"`
	// The error code. This parameter is empty if the request is successful.
	//
	// example:
	//
	// NO_PERMISSION
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message. This parameter is empty if the request is successful.
	//
	// example:
	//
	// Access denied.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code in the response body. This parameter is empty if the query is successful.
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

func (s GetDiagnosisCountResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetDiagnosisCountResponseBody) GoString() string {
	return s.String()
}

func (s *GetDiagnosisCountResponseBody) GetData() *int64 {
	return s.Data
}

func (s *GetDiagnosisCountResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetDiagnosisCountResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetDiagnosisCountResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetDiagnosisCountResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetDiagnosisCountResponseBody) SetData(v int64) *GetDiagnosisCountResponseBody {
	s.Data = &v
	return s
}

func (s *GetDiagnosisCountResponseBody) SetErrorCode(v string) *GetDiagnosisCountResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetDiagnosisCountResponseBody) SetErrorMsg(v string) *GetDiagnosisCountResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetDiagnosisCountResponseBody) SetHttpCode(v int32) *GetDiagnosisCountResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetDiagnosisCountResponseBody) SetRequestId(v string) *GetDiagnosisCountResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetDiagnosisCountResponseBody) Validate() error {
	return dara.Validate(s)
}
