// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExistLxResourcesResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetData(v bool) *ExistLxResourcesResponseBody
  GetData() *bool 
  SetErrorCode(v string) *ExistLxResourcesResponseBody
  GetErrorCode() *string 
  SetErrorMsg(v string) *ExistLxResourcesResponseBody
  GetErrorMsg() *string 
  SetHttpCode(v int32) *ExistLxResourcesResponseBody
  GetHttpCode() *int32 
  SetRequestId(v string) *ExistLxResourcesResponseBody
  GetRequestId() *string 
}

type ExistLxResourcesResponseBody struct {
  // Indicates whether a matching commodity instance exists. A value of true indicates that the instance exists. A value of false indicates that the instance does not exist. The result may be empty if the account ownership or region is missing.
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
  // The request ID of the call. You can use the ID to query request logs and troubleshoot exceptions.
  // 
  // example:
  // 
  // A9E5C7F4-42AC-4FFA-9019-B6B2B57983EF
  RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ExistLxResourcesResponseBody) String() string {
  return dara.Prettify(s)
}

func (s ExistLxResourcesResponseBody) GoString() string {
  return s.String()
}

func (s *ExistLxResourcesResponseBody) GetData() *bool  {
  return s.Data
}

func (s *ExistLxResourcesResponseBody) GetErrorCode() *string  {
  return s.ErrorCode
}

func (s *ExistLxResourcesResponseBody) GetErrorMsg() *string  {
  return s.ErrorMsg
}

func (s *ExistLxResourcesResponseBody) GetHttpCode() *int32  {
  return s.HttpCode
}

func (s *ExistLxResourcesResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *ExistLxResourcesResponseBody) SetData(v bool) *ExistLxResourcesResponseBody {
  s.Data = &v
  return s
}

func (s *ExistLxResourcesResponseBody) SetErrorCode(v string) *ExistLxResourcesResponseBody {
  s.ErrorCode = &v
  return s
}

func (s *ExistLxResourcesResponseBody) SetErrorMsg(v string) *ExistLxResourcesResponseBody {
  s.ErrorMsg = &v
  return s
}

func (s *ExistLxResourcesResponseBody) SetHttpCode(v int32) *ExistLxResourcesResponseBody {
  s.HttpCode = &v
  return s
}

func (s *ExistLxResourcesResponseBody) SetRequestId(v string) *ExistLxResourcesResponseBody {
  s.RequestId = &v
  return s
}

func (s *ExistLxResourcesResponseBody) Validate() error {
  return dara.Validate(s)
}

