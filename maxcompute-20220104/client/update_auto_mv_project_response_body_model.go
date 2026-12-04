// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAutoMvProjectResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *UpdateAutoMvProjectResponseBody
	GetData() *string
	SetErrorCode(v string) *UpdateAutoMvProjectResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *UpdateAutoMvProjectResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *UpdateAutoMvProjectResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *UpdateAutoMvProjectResponseBody
	GetRequestId() *string
}

type UpdateAutoMvProjectResponseBody struct {
	// The status string returned in the response.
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
	// The unique identifier of the API request. Provide this identifier when troubleshooting API call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s UpdateAutoMvProjectResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateAutoMvProjectResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateAutoMvProjectResponseBody) GetData() *string {
	return s.Data
}

func (s *UpdateAutoMvProjectResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *UpdateAutoMvProjectResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *UpdateAutoMvProjectResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *UpdateAutoMvProjectResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateAutoMvProjectResponseBody) SetData(v string) *UpdateAutoMvProjectResponseBody {
	s.Data = &v
	return s
}

func (s *UpdateAutoMvProjectResponseBody) SetErrorCode(v string) *UpdateAutoMvProjectResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *UpdateAutoMvProjectResponseBody) SetErrorMsg(v string) *UpdateAutoMvProjectResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *UpdateAutoMvProjectResponseBody) SetHttpCode(v int32) *UpdateAutoMvProjectResponseBody {
	s.HttpCode = &v
	return s
}

func (s *UpdateAutoMvProjectResponseBody) SetRequestId(v string) *UpdateAutoMvProjectResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateAutoMvProjectResponseBody) Validate() error {
	return dara.Validate(s)
}
