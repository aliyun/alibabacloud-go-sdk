// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckTunnelAdditionalResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v bool) *CheckTunnelAdditionalResponseBody
	GetData() *bool
	SetErrorCode(v string) *CheckTunnelAdditionalResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *CheckTunnelAdditionalResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *CheckTunnelAdditionalResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *CheckTunnelAdditionalResponseBody
	GetRequestId() *string
}

type CheckTunnelAdditionalResponseBody struct {
	// Indicates whether Tunnel overlay quota is enabled for the current tenant. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	Data *bool `json:"data,omitempty" xml:"data,omitempty"`
	// The error code returned when the call fails. The example indicates an internal server error.
	//
	// example:
	//
	// INTERNAL_SERVER_ERROR
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the call fails. The example indicates an internal server error.
	//
	// example:
	//
	// Internal Server Error
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code of the error response. The example indicates that the server encountered an unexpected exception.
	//
	// example:
	//
	// 500
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The ID of the request. You can use the request ID to query request logs and troubleshoot issues.
	//
	// example:
	//
	// A9E5C7F4-42AC-4FFA-9019-B6B2B57983EF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CheckTunnelAdditionalResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CheckTunnelAdditionalResponseBody) GoString() string {
	return s.String()
}

func (s *CheckTunnelAdditionalResponseBody) GetData() *bool {
	return s.Data
}

func (s *CheckTunnelAdditionalResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *CheckTunnelAdditionalResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *CheckTunnelAdditionalResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *CheckTunnelAdditionalResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CheckTunnelAdditionalResponseBody) SetData(v bool) *CheckTunnelAdditionalResponseBody {
	s.Data = &v
	return s
}

func (s *CheckTunnelAdditionalResponseBody) SetErrorCode(v string) *CheckTunnelAdditionalResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *CheckTunnelAdditionalResponseBody) SetErrorMsg(v string) *CheckTunnelAdditionalResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *CheckTunnelAdditionalResponseBody) SetHttpCode(v int32) *CheckTunnelAdditionalResponseBody {
	s.HttpCode = &v
	return s
}

func (s *CheckTunnelAdditionalResponseBody) SetRequestId(v string) *CheckTunnelAdditionalResponseBody {
	s.RequestId = &v
	return s
}

func (s *CheckTunnelAdditionalResponseBody) Validate() error {
	return dara.Validate(s)
}
