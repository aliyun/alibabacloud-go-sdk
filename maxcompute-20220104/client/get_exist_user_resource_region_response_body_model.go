// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetExistUserResourceRegionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*string) *GetExistUserResourceRegionResponseBody
	GetData() []*string
	SetErrorCode(v string) *GetExistUserResourceRegionResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetExistUserResourceRegionResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetExistUserResourceRegionResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetExistUserResourceRegionResponseBody
	GetRequestId() *string
}

type GetExistUserResourceRegionResponseBody struct {
	// The list of region IDs that have matching resources. An empty list is returned if no matching resources are found.
	Data []*string `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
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
	// The request ID of the API call. You can use this ID to query request logs and troubleshoot issues.
	//
	// example:
	//
	// A9E5C7F4-42AC-4FFA-9019-B6B2B57983EF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetExistUserResourceRegionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetExistUserResourceRegionResponseBody) GoString() string {
	return s.String()
}

func (s *GetExistUserResourceRegionResponseBody) GetData() []*string {
	return s.Data
}

func (s *GetExistUserResourceRegionResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetExistUserResourceRegionResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetExistUserResourceRegionResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetExistUserResourceRegionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetExistUserResourceRegionResponseBody) SetData(v []*string) *GetExistUserResourceRegionResponseBody {
	s.Data = v
	return s
}

func (s *GetExistUserResourceRegionResponseBody) SetErrorCode(v string) *GetExistUserResourceRegionResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetExistUserResourceRegionResponseBody) SetErrorMsg(v string) *GetExistUserResourceRegionResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetExistUserResourceRegionResponseBody) SetHttpCode(v int32) *GetExistUserResourceRegionResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetExistUserResourceRegionResponseBody) SetRequestId(v string) *GetExistUserResourceRegionResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetExistUserResourceRegionResponseBody) Validate() error {
	return dara.Validate(s)
}
