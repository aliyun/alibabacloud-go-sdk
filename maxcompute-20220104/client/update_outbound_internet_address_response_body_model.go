// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateOutboundInternetAddressResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *UpdateOutboundInternetAddressResponseBody
	GetData() *string
	SetErrorCode(v string) *UpdateOutboundInternetAddressResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *UpdateOutboundInternetAddressResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *UpdateOutboundInternetAddressResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *UpdateOutboundInternetAddressResponseBody
	GetRequestId() *string
}

type UpdateOutboundInternetAddressResponseBody struct {
	// The result returned when the operation is successful. The value is success.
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
	// The unique identifier of the API request. You can provide this identifier when troubleshooting API call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s UpdateOutboundInternetAddressResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateOutboundInternetAddressResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateOutboundInternetAddressResponseBody) GetData() *string {
	return s.Data
}

func (s *UpdateOutboundInternetAddressResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *UpdateOutboundInternetAddressResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *UpdateOutboundInternetAddressResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *UpdateOutboundInternetAddressResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateOutboundInternetAddressResponseBody) SetData(v string) *UpdateOutboundInternetAddressResponseBody {
	s.Data = &v
	return s
}

func (s *UpdateOutboundInternetAddressResponseBody) SetErrorCode(v string) *UpdateOutboundInternetAddressResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *UpdateOutboundInternetAddressResponseBody) SetErrorMsg(v string) *UpdateOutboundInternetAddressResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *UpdateOutboundInternetAddressResponseBody) SetHttpCode(v int32) *UpdateOutboundInternetAddressResponseBody {
	s.HttpCode = &v
	return s
}

func (s *UpdateOutboundInternetAddressResponseBody) SetRequestId(v string) *UpdateOutboundInternetAddressResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateOutboundInternetAddressResponseBody) Validate() error {
	return dara.Validate(s)
}
