// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateMaterializedViewResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *CreateMaterializedViewResponseBody
	GetData() *string
	SetErrorCode(v string) *CreateMaterializedViewResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *CreateMaterializedViewResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *CreateMaterializedViewResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *CreateMaterializedViewResponseBody
	GetRequestId() *string
}

type CreateMaterializedViewResponseBody struct {
	// The instance ID of the creation job.
	//
	// example:
	//
	// 20261120000000000g1a2b3c4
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
	// The unique identifier of the API request. Provide this identifier when troubleshooting API call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CreateMaterializedViewResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateMaterializedViewResponseBody) GoString() string {
	return s.String()
}

func (s *CreateMaterializedViewResponseBody) GetData() *string {
	return s.Data
}

func (s *CreateMaterializedViewResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *CreateMaterializedViewResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *CreateMaterializedViewResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *CreateMaterializedViewResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateMaterializedViewResponseBody) SetData(v string) *CreateMaterializedViewResponseBody {
	s.Data = &v
	return s
}

func (s *CreateMaterializedViewResponseBody) SetErrorCode(v string) *CreateMaterializedViewResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *CreateMaterializedViewResponseBody) SetErrorMsg(v string) *CreateMaterializedViewResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *CreateMaterializedViewResponseBody) SetHttpCode(v int32) *CreateMaterializedViewResponseBody {
	s.HttpCode = &v
	return s
}

func (s *CreateMaterializedViewResponseBody) SetRequestId(v string) *CreateMaterializedViewResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateMaterializedViewResponseBody) Validate() error {
	return dara.Validate(s)
}
