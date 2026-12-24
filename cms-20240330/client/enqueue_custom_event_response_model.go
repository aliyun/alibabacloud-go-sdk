// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnqueueCustomEventResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *EnqueueCustomEventResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *EnqueueCustomEventResponse
  GetStatusCode() *int32 
  SetBody(v *EnqueueCustomEventResponseBody) *EnqueueCustomEventResponse
  GetBody() *EnqueueCustomEventResponseBody 
}

type EnqueueCustomEventResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *EnqueueCustomEventResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s EnqueueCustomEventResponse) String() string {
  return dara.Prettify(s)
}

func (s EnqueueCustomEventResponse) GoString() string {
  return s.String()
}

func (s *EnqueueCustomEventResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *EnqueueCustomEventResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *EnqueueCustomEventResponse) GetBody() *EnqueueCustomEventResponseBody  {
  return s.Body
}

func (s *EnqueueCustomEventResponse) SetHeaders(v map[string]*string) *EnqueueCustomEventResponse {
  s.Headers = v
  return s
}

func (s *EnqueueCustomEventResponse) SetStatusCode(v int32) *EnqueueCustomEventResponse {
  s.StatusCode = &v
  return s
}

func (s *EnqueueCustomEventResponse) SetBody(v *EnqueueCustomEventResponseBody) *EnqueueCustomEventResponse {
  s.Body = v
  return s
}

func (s *EnqueueCustomEventResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}

