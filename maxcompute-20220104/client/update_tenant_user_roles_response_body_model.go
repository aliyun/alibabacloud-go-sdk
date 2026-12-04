// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTenantUserRolesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *UpdateTenantUserRolesResponseBody
	GetData() *string
	SetErrorCode(v string) *UpdateTenantUserRolesResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *UpdateTenantUserRolesResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *UpdateTenantUserRolesResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *UpdateTenantUserRolesResponseBody
	GetRequestId() *string
}

type UpdateTenantUserRolesResponseBody struct {
	// The response data. The value is success if the operation is successful.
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
	// The unique identifier of the API request, which can be used to troubleshoot issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s UpdateTenantUserRolesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateTenantUserRolesResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateTenantUserRolesResponseBody) GetData() *string {
	return s.Data
}

func (s *UpdateTenantUserRolesResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *UpdateTenantUserRolesResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *UpdateTenantUserRolesResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *UpdateTenantUserRolesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateTenantUserRolesResponseBody) SetData(v string) *UpdateTenantUserRolesResponseBody {
	s.Data = &v
	return s
}

func (s *UpdateTenantUserRolesResponseBody) SetErrorCode(v string) *UpdateTenantUserRolesResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *UpdateTenantUserRolesResponseBody) SetErrorMsg(v string) *UpdateTenantUserRolesResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *UpdateTenantUserRolesResponseBody) SetHttpCode(v int32) *UpdateTenantUserRolesResponseBody {
	s.HttpCode = &v
	return s
}

func (s *UpdateTenantUserRolesResponseBody) SetRequestId(v string) *UpdateTenantUserRolesResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateTenantUserRolesResponseBody) Validate() error {
	return dara.Validate(s)
}
