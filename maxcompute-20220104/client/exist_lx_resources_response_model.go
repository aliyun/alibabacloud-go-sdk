// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExistLxResourcesResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *ExistLxResourcesResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *ExistLxResourcesResponse
  GetStatusCode() *int32 
  SetBody(v *ExistLxResourcesResponseBody) *ExistLxResourcesResponse
  GetBody() *ExistLxResourcesResponseBody 
}

type ExistLxResourcesResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *ExistLxResourcesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ExistLxResourcesResponse) String() string {
  return dara.Prettify(s)
}

func (s ExistLxResourcesResponse) GoString() string {
  return s.String()
}

func (s *ExistLxResourcesResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *ExistLxResourcesResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *ExistLxResourcesResponse) GetBody() *ExistLxResourcesResponseBody  {
  return s.Body
}

func (s *ExistLxResourcesResponse) SetHeaders(v map[string]*string) *ExistLxResourcesResponse {
  s.Headers = v
  return s
}

func (s *ExistLxResourcesResponse) SetStatusCode(v int32) *ExistLxResourcesResponse {
  s.StatusCode = &v
  return s
}

func (s *ExistLxResourcesResponse) SetBody(v *ExistLxResourcesResponseBody) *ExistLxResourcesResponse {
  s.Body = v
  return s
}

func (s *ExistLxResourcesResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}

