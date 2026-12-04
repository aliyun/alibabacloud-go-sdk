// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveNetworkLinkResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *RemoveNetworkLinkResponseBody
	GetData() *string
	SetErrorCode(v string) *RemoveNetworkLinkResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *RemoveNetworkLinkResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *RemoveNetworkLinkResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *RemoveNetworkLinkResponseBody
	GetRequestId() *string
}

type RemoveNetworkLinkResponseBody struct {
	// Returns success when the operation is successful.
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
	// The unique identifier of the API request, which can be used to troubleshoot call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s RemoveNetworkLinkResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RemoveNetworkLinkResponseBody) GoString() string {
	return s.String()
}

func (s *RemoveNetworkLinkResponseBody) GetData() *string {
	return s.Data
}

func (s *RemoveNetworkLinkResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *RemoveNetworkLinkResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *RemoveNetworkLinkResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *RemoveNetworkLinkResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RemoveNetworkLinkResponseBody) SetData(v string) *RemoveNetworkLinkResponseBody {
	s.Data = &v
	return s
}

func (s *RemoveNetworkLinkResponseBody) SetErrorCode(v string) *RemoveNetworkLinkResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *RemoveNetworkLinkResponseBody) SetErrorMsg(v string) *RemoveNetworkLinkResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *RemoveNetworkLinkResponseBody) SetHttpCode(v int32) *RemoveNetworkLinkResponseBody {
	s.HttpCode = &v
	return s
}

func (s *RemoveNetworkLinkResponseBody) SetRequestId(v string) *RemoveNetworkLinkResponseBody {
	s.RequestId = &v
	return s
}

func (s *RemoveNetworkLinkResponseBody) Validate() error {
	return dara.Validate(s)
}
