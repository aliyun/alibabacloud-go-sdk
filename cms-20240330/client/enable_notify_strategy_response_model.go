// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableNotifyStrategyResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *EnableNotifyStrategyResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *EnableNotifyStrategyResponse
  GetStatusCode() *int32 
  SetBody(v *EnableNotifyStrategyResponseBody) *EnableNotifyStrategyResponse
  GetBody() *EnableNotifyStrategyResponseBody 
}

type EnableNotifyStrategyResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *EnableNotifyStrategyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s EnableNotifyStrategyResponse) String() string {
  return dara.Prettify(s)
}

func (s EnableNotifyStrategyResponse) GoString() string {
  return s.String()
}

func (s *EnableNotifyStrategyResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *EnableNotifyStrategyResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *EnableNotifyStrategyResponse) GetBody() *EnableNotifyStrategyResponseBody  {
  return s.Body
}

func (s *EnableNotifyStrategyResponse) SetHeaders(v map[string]*string) *EnableNotifyStrategyResponse {
  s.Headers = v
  return s
}

func (s *EnableNotifyStrategyResponse) SetStatusCode(v int32) *EnableNotifyStrategyResponse {
  s.StatusCode = &v
  return s
}

func (s *EnableNotifyStrategyResponse) SetBody(v *EnableNotifyStrategyResponseBody) *EnableNotifyStrategyResponse {
  s.Body = v
  return s
}

func (s *EnableNotifyStrategyResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}

