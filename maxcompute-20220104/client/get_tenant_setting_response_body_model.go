// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTenantSettingResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v map[string]*bool) *GetTenantSettingResponseBody
	GetData() map[string]*bool
	SetErrorCode(v string) *GetTenantSettingResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetTenantSettingResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetTenantSettingResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetTenantSettingResponseBody
	GetRequestId() *string
}

type GetTenantSettingResponseBody struct {
	// The keys are tenant settings, and the values are Boolean values. true indicates that the setting is enabled, and false indicates that the setting is disabled.
	//
	// example:
	//
	// {"namespaceSchema":true,"openStorage":false}
	Data map[string]*bool `json:"data,omitempty" xml:"data,omitempty"`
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

func (s GetTenantSettingResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetTenantSettingResponseBody) GoString() string {
	return s.String()
}

func (s *GetTenantSettingResponseBody) GetData() map[string]*bool {
	return s.Data
}

func (s *GetTenantSettingResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetTenantSettingResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetTenantSettingResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetTenantSettingResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetTenantSettingResponseBody) SetData(v map[string]*bool) *GetTenantSettingResponseBody {
	s.Data = v
	return s
}

func (s *GetTenantSettingResponseBody) SetErrorCode(v string) *GetTenantSettingResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetTenantSettingResponseBody) SetErrorMsg(v string) *GetTenantSettingResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetTenantSettingResponseBody) SetHttpCode(v int32) *GetTenantSettingResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetTenantSettingResponseBody) SetRequestId(v string) *GetTenantSettingResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetTenantSettingResponseBody) Validate() error {
	return dara.Validate(s)
}
