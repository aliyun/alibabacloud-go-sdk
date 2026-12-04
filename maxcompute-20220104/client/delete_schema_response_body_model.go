// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSchemaResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *DeleteSchemaResponseBody
	GetData() *string
	SetErrorCode(v string) *DeleteSchemaResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *DeleteSchemaResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *DeleteSchemaResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *DeleteSchemaResponseBody
	GetRequestId() *string
}

type DeleteSchemaResponseBody struct {
	// The result returned after the schema is successfully deleted.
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
	// The ID of the request. You can use the request ID to query request logs and troubleshoot issues.
	//
	// example:
	//
	// A9E5C7F4-42AC-4FFA-9019-B6B2B57983EF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s DeleteSchemaResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteSchemaResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteSchemaResponseBody) GetData() *string {
	return s.Data
}

func (s *DeleteSchemaResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *DeleteSchemaResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *DeleteSchemaResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *DeleteSchemaResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteSchemaResponseBody) SetData(v string) *DeleteSchemaResponseBody {
	s.Data = &v
	return s
}

func (s *DeleteSchemaResponseBody) SetErrorCode(v string) *DeleteSchemaResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *DeleteSchemaResponseBody) SetErrorMsg(v string) *DeleteSchemaResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *DeleteSchemaResponseBody) SetHttpCode(v int32) *DeleteSchemaResponseBody {
	s.HttpCode = &v
	return s
}

func (s *DeleteSchemaResponseBody) SetRequestId(v string) *DeleteSchemaResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteSchemaResponseBody) Validate() error {
	return dara.Validate(s)
}
