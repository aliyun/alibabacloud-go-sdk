// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTenantSettingResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *UpdateTenantSettingResponseBody
	GetData() *string
	SetErrorCode(v string) *UpdateTenantSettingResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *UpdateTenantSettingResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *UpdateTenantSettingResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *UpdateTenantSettingResponseBody
	GetRequestId() *string
}

type UpdateTenantSettingResponseBody struct {
	// The response data. The value success is returned if the operation is successful.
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
	// The unique identifier of the API request. Provide this identifier when you troubleshoot API call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s UpdateTenantSettingResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateTenantSettingResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateTenantSettingResponseBody) GetData() *string {
	return s.Data
}

func (s *UpdateTenantSettingResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *UpdateTenantSettingResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *UpdateTenantSettingResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *UpdateTenantSettingResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateTenantSettingResponseBody) SetData(v string) *UpdateTenantSettingResponseBody {
	s.Data = &v
	return s
}

func (s *UpdateTenantSettingResponseBody) SetErrorCode(v string) *UpdateTenantSettingResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *UpdateTenantSettingResponseBody) SetErrorMsg(v string) *UpdateTenantSettingResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *UpdateTenantSettingResponseBody) SetHttpCode(v int32) *UpdateTenantSettingResponseBody {
	s.HttpCode = &v
	return s
}

func (s *UpdateTenantSettingResponseBody) SetRequestId(v string) *UpdateTenantSettingResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateTenantSettingResponseBody) Validate() error {
	return dara.Validate(s)
}
