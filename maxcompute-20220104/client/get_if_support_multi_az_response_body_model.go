// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetIfSupportMultiAzResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v bool) *GetIfSupportMultiAzResponseBody
	GetData() *bool
	SetErrorCode(v string) *GetIfSupportMultiAzResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetIfSupportMultiAzResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetIfSupportMultiAzResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetIfSupportMultiAzResponseBody
	GetRequestId() *string
}

type GetIfSupportMultiAzResponseBody struct {
	// Indicates whether multi-zone projects can be created. A value of true indicates that the tenant and region associated with the current call support this feature, and false indicates that they do not.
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
	// The request ID of the API call. You can use this ID to query request logs and troubleshoot exceptions.
	//
	// example:
	//
	// A9E5C7F4-42AC-4FFA-9019-B6B2B57983EF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetIfSupportMultiAzResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetIfSupportMultiAzResponseBody) GoString() string {
	return s.String()
}

func (s *GetIfSupportMultiAzResponseBody) GetData() *bool {
	return s.Data
}

func (s *GetIfSupportMultiAzResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetIfSupportMultiAzResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetIfSupportMultiAzResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetIfSupportMultiAzResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetIfSupportMultiAzResponseBody) SetData(v bool) *GetIfSupportMultiAzResponseBody {
	s.Data = &v
	return s
}

func (s *GetIfSupportMultiAzResponseBody) SetErrorCode(v string) *GetIfSupportMultiAzResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetIfSupportMultiAzResponseBody) SetErrorMsg(v string) *GetIfSupportMultiAzResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetIfSupportMultiAzResponseBody) SetHttpCode(v int32) *GetIfSupportMultiAzResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetIfSupportMultiAzResponseBody) SetRequestId(v string) *GetIfSupportMultiAzResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetIfSupportMultiAzResponseBody) Validate() error {
	return dara.Validate(s)
}
