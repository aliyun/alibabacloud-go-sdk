// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableSiteMonitorResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *EnableSiteMonitorResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *EnableSiteMonitorResponse
  GetStatusCode() *int32 
  SetBody(v *EnableSiteMonitorResponseBody) *EnableSiteMonitorResponse
  GetBody() *EnableSiteMonitorResponseBody 
}

type EnableSiteMonitorResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *EnableSiteMonitorResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s EnableSiteMonitorResponse) String() string {
  return dara.Prettify(s)
}

func (s EnableSiteMonitorResponse) GoString() string {
  return s.String()
}

func (s *EnableSiteMonitorResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *EnableSiteMonitorResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *EnableSiteMonitorResponse) GetBody() *EnableSiteMonitorResponseBody  {
  return s.Body
}

func (s *EnableSiteMonitorResponse) SetHeaders(v map[string]*string) *EnableSiteMonitorResponse {
  s.Headers = v
  return s
}

func (s *EnableSiteMonitorResponse) SetStatusCode(v int32) *EnableSiteMonitorResponse {
  s.StatusCode = &v
  return s
}

func (s *EnableSiteMonitorResponse) SetBody(v *EnableSiteMonitorResponseBody) *EnableSiteMonitorResponse {
  s.Body = v
  return s
}

func (s *EnableSiteMonitorResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}

