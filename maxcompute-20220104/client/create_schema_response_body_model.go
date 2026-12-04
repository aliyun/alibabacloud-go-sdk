// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSchemaResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *CreateSchemaResponseBody
	GetData() *string
	SetErrorCode(v string) *CreateSchemaResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *CreateSchemaResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *CreateSchemaResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *CreateSchemaResponseBody
	GetRequestId() *string
}

type CreateSchemaResponseBody struct {
	// The result returned after the schema is created.
	//
	// example:
	//
	// success
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// The error code returned when the call fails.
	//
	// example:
	//
	// ILLEGAL_ARGUMENT
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the call fails.
	//
	// example:
	//
	// schemaName cannot be empty
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code of the error response. The example shows the status code for a request parameter validation failure.
	//
	// example:
	//
	// 400
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The ID of the request. You can use the request ID to query request logs and troubleshoot exceptions.
	//
	// example:
	//
	// A9E5C7F4-42AC-4FFA-9019-B6B2B57983EF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CreateSchemaResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateSchemaResponseBody) GoString() string {
	return s.String()
}

func (s *CreateSchemaResponseBody) GetData() *string {
	return s.Data
}

func (s *CreateSchemaResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *CreateSchemaResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *CreateSchemaResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *CreateSchemaResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateSchemaResponseBody) SetData(v string) *CreateSchemaResponseBody {
	s.Data = &v
	return s
}

func (s *CreateSchemaResponseBody) SetErrorCode(v string) *CreateSchemaResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *CreateSchemaResponseBody) SetErrorMsg(v string) *CreateSchemaResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *CreateSchemaResponseBody) SetHttpCode(v int32) *CreateSchemaResponseBody {
	s.HttpCode = &v
	return s
}

func (s *CreateSchemaResponseBody) SetRequestId(v string) *CreateSchemaResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateSchemaResponseBody) Validate() error {
	return dara.Validate(s)
}
