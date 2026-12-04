// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListOutboundInternetAddressResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*string) *ListOutboundInternetAddressResponseBody
	GetData() []*string
	SetErrorCode(v string) *ListOutboundInternetAddressResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListOutboundInternetAddressResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListOutboundInternetAddressResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListOutboundInternetAddressResponseBody
	GetRequestId() *string
}

type ListOutboundInternetAddressResponseBody struct {
	// The list of internet destination addresses configured for the project.
	Data []*string `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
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

func (s ListOutboundInternetAddressResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListOutboundInternetAddressResponseBody) GoString() string {
	return s.String()
}

func (s *ListOutboundInternetAddressResponseBody) GetData() []*string {
	return s.Data
}

func (s *ListOutboundInternetAddressResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListOutboundInternetAddressResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListOutboundInternetAddressResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListOutboundInternetAddressResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListOutboundInternetAddressResponseBody) SetData(v []*string) *ListOutboundInternetAddressResponseBody {
	s.Data = v
	return s
}

func (s *ListOutboundInternetAddressResponseBody) SetErrorCode(v string) *ListOutboundInternetAddressResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListOutboundInternetAddressResponseBody) SetErrorMsg(v string) *ListOutboundInternetAddressResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListOutboundInternetAddressResponseBody) SetHttpCode(v int32) *ListOutboundInternetAddressResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListOutboundInternetAddressResponseBody) SetRequestId(v string) *ListOutboundInternetAddressResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListOutboundInternetAddressResponseBody) Validate() error {
	return dara.Validate(s)
}
