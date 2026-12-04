// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateNetworkLinkResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *CreateNetworkLinkResponseBody
	GetData() *string
	SetErrorCode(v string) *CreateNetworkLinkResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *CreateNetworkLinkResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *CreateNetworkLinkResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *CreateNetworkLinkResponseBody
	GetRequestId() *string
}

type CreateNetworkLinkResponseBody struct {
	// The returned data. The value is success when the operation succeeds.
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
	// The unique identifier of the API request. Provide this identifier when you troubleshoot issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CreateNetworkLinkResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateNetworkLinkResponseBody) GoString() string {
	return s.String()
}

func (s *CreateNetworkLinkResponseBody) GetData() *string {
	return s.Data
}

func (s *CreateNetworkLinkResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *CreateNetworkLinkResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *CreateNetworkLinkResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *CreateNetworkLinkResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateNetworkLinkResponseBody) SetData(v string) *CreateNetworkLinkResponseBody {
	s.Data = &v
	return s
}

func (s *CreateNetworkLinkResponseBody) SetErrorCode(v string) *CreateNetworkLinkResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *CreateNetworkLinkResponseBody) SetErrorMsg(v string) *CreateNetworkLinkResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *CreateNetworkLinkResponseBody) SetHttpCode(v int32) *CreateNetworkLinkResponseBody {
	s.HttpCode = &v
	return s
}

func (s *CreateNetworkLinkResponseBody) SetRequestId(v string) *CreateNetworkLinkResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateNetworkLinkResponseBody) Validate() error {
	return dara.Validate(s)
}
