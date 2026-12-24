// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableTelemetryResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *EnableTelemetryResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *EnableTelemetryResponse
  GetStatusCode() *int32 
  SetBody(v *EnableTelemetryResponseBody) *EnableTelemetryResponse
  GetBody() *EnableTelemetryResponseBody 
}

type EnableTelemetryResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *EnableTelemetryResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s EnableTelemetryResponse) String() string {
  return dara.Prettify(s)
}

func (s EnableTelemetryResponse) GoString() string {
  return s.String()
}

func (s *EnableTelemetryResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *EnableTelemetryResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *EnableTelemetryResponse) GetBody() *EnableTelemetryResponseBody  {
  return s.Body
}

func (s *EnableTelemetryResponse) SetHeaders(v map[string]*string) *EnableTelemetryResponse {
  s.Headers = v
  return s
}

func (s *EnableTelemetryResponse) SetStatusCode(v int32) *EnableTelemetryResponse {
  s.StatusCode = &v
  return s
}

func (s *EnableTelemetryResponse) SetBody(v *EnableTelemetryResponseBody) *EnableTelemetryResponse {
  s.Body = v
  return s
}

func (s *EnableTelemetryResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}

