// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExecuteDashboardQueriesResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *ExecuteDashboardQueriesResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *ExecuteDashboardQueriesResponse
  GetStatusCode() *int32 
  SetBody(v *ExecuteDashboardQueriesResponseBody) *ExecuteDashboardQueriesResponse
  GetBody() *ExecuteDashboardQueriesResponseBody 
}

type ExecuteDashboardQueriesResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *ExecuteDashboardQueriesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ExecuteDashboardQueriesResponse) String() string {
  return dara.Prettify(s)
}

func (s ExecuteDashboardQueriesResponse) GoString() string {
  return s.String()
}

func (s *ExecuteDashboardQueriesResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *ExecuteDashboardQueriesResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *ExecuteDashboardQueriesResponse) GetBody() *ExecuteDashboardQueriesResponseBody  {
  return s.Body
}

func (s *ExecuteDashboardQueriesResponse) SetHeaders(v map[string]*string) *ExecuteDashboardQueriesResponse {
  s.Headers = v
  return s
}

func (s *ExecuteDashboardQueriesResponse) SetStatusCode(v int32) *ExecuteDashboardQueriesResponse {
  s.StatusCode = &v
  return s
}

func (s *ExecuteDashboardQueriesResponse) SetBody(v *ExecuteDashboardQueriesResponseBody) *ExecuteDashboardQueriesResponse {
  s.Body = v
  return s
}

func (s *ExecuteDashboardQueriesResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}

