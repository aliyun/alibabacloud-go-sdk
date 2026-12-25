// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExpandCacheDiskResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *ExpandCacheDiskResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *ExpandCacheDiskResponse
  GetStatusCode() *int32 
  SetBody(v *ExpandCacheDiskResponseBody) *ExpandCacheDiskResponse
  GetBody() *ExpandCacheDiskResponseBody 
}

type ExpandCacheDiskResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *ExpandCacheDiskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ExpandCacheDiskResponse) String() string {
  return dara.Prettify(s)
}

func (s ExpandCacheDiskResponse) GoString() string {
  return s.String()
}

func (s *ExpandCacheDiskResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *ExpandCacheDiskResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *ExpandCacheDiskResponse) GetBody() *ExpandCacheDiskResponseBody  {
  return s.Body
}

func (s *ExpandCacheDiskResponse) SetHeaders(v map[string]*string) *ExpandCacheDiskResponse {
  s.Headers = v
  return s
}

func (s *ExpandCacheDiskResponse) SetStatusCode(v int32) *ExpandCacheDiskResponse {
  s.StatusCode = &v
  return s
}

func (s *ExpandCacheDiskResponse) SetBody(v *ExpandCacheDiskResponseBody) *ExpandCacheDiskResponse {
  s.Body = v
  return s
}

func (s *ExpandCacheDiskResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}

