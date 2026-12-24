// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableTelemetryResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetCode(v string) *EnableTelemetryResponseBody
  GetCode() *string 
  SetErrorMessage(v string) *EnableTelemetryResponseBody
  GetErrorMessage() *string 
  SetRequestId(v string) *EnableTelemetryResponseBody
  GetRequestId() *string 
  SetSuccess(v bool) *EnableTelemetryResponseBody
  GetSuccess() *bool 
}

type EnableTelemetryResponseBody struct {
  // The business error code. This parameter is usually empty or not returned when the call is successful.
  // 
  // example:
  // 
  // Telemetry.StatusUpdateFailed
  Code *string `json:"code,omitempty" xml:"code,omitempty"`
  // The business error message. This parameter is usually empty or not returned when the call is successful. The language is determined by the `locale` parameter.
  // 
  // example:
  // 
  // Telemetry status update failed, please try again later
  ErrorMessage *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
  // The request ID, which is used to locate and troubleshoot issues.
  // 
  // example:
  // 
  // 01A1F397-6D12-12CF-9575-FF4383C5EA11
  RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
  // Indicates whether the request was successful. Valid values:
  // 
  // - `true`: The request was successful.
  // 
  // - `false`: The request failed.
  // 
  // example:
  // 
  // true
  Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s EnableTelemetryResponseBody) String() string {
  return dara.Prettify(s)
}

func (s EnableTelemetryResponseBody) GoString() string {
  return s.String()
}

func (s *EnableTelemetryResponseBody) GetCode() *string  {
  return s.Code
}

func (s *EnableTelemetryResponseBody) GetErrorMessage() *string  {
  return s.ErrorMessage
}

func (s *EnableTelemetryResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *EnableTelemetryResponseBody) GetSuccess() *bool  {
  return s.Success
}

func (s *EnableTelemetryResponseBody) SetCode(v string) *EnableTelemetryResponseBody {
  s.Code = &v
  return s
}

func (s *EnableTelemetryResponseBody) SetErrorMessage(v string) *EnableTelemetryResponseBody {
  s.ErrorMessage = &v
  return s
}

func (s *EnableTelemetryResponseBody) SetRequestId(v string) *EnableTelemetryResponseBody {
  s.RequestId = &v
  return s
}

func (s *EnableTelemetryResponseBody) SetSuccess(v bool) *EnableTelemetryResponseBody {
  s.Success = &v
  return s
}

func (s *EnableTelemetryResponseBody) Validate() error {
  return dara.Validate(s)
}

