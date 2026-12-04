// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteMaterializedViewResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *DeleteMaterializedViewResponseBody
	GetData() *string
	SetErrorCode(v string) *DeleteMaterializedViewResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *DeleteMaterializedViewResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *DeleteMaterializedViewResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *DeleteMaterializedViewResponseBody
	GetRequestId() *string
}

type DeleteMaterializedViewResponseBody struct {
	// Returns success if the operation is successful.
	//
	// example:
	//
	// success
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// The error code returned when the request fails.
	//
	// example:
	//
	// InvalidArgument
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the request fails.
	//
	// example:
	//
	// The specified parameter is invalid.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code of the request.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique identifier of the API request. Provide this identifier when troubleshooting call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s DeleteMaterializedViewResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteMaterializedViewResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteMaterializedViewResponseBody) GetData() *string {
	return s.Data
}

func (s *DeleteMaterializedViewResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *DeleteMaterializedViewResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *DeleteMaterializedViewResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *DeleteMaterializedViewResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteMaterializedViewResponseBody) SetData(v string) *DeleteMaterializedViewResponseBody {
	s.Data = &v
	return s
}

func (s *DeleteMaterializedViewResponseBody) SetErrorCode(v string) *DeleteMaterializedViewResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *DeleteMaterializedViewResponseBody) SetErrorMsg(v string) *DeleteMaterializedViewResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *DeleteMaterializedViewResponseBody) SetHttpCode(v int32) *DeleteMaterializedViewResponseBody {
	s.HttpCode = &v
	return s
}

func (s *DeleteMaterializedViewResponseBody) SetRequestId(v string) *DeleteMaterializedViewResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteMaterializedViewResponseBody) Validate() error {
	return dara.Validate(s)
}
