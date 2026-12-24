// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableAlertRulesResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *EnableAlertRulesResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *EnableAlertRulesResponse
  GetStatusCode() *int32 
  SetBody(v *EnableAlertRulesResponseBody) *EnableAlertRulesResponse
  GetBody() *EnableAlertRulesResponseBody 
}

type EnableAlertRulesResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *EnableAlertRulesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s EnableAlertRulesResponse) String() string {
  return dara.Prettify(s)
}

func (s EnableAlertRulesResponse) GoString() string {
  return s.String()
}

func (s *EnableAlertRulesResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *EnableAlertRulesResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *EnableAlertRulesResponse) GetBody() *EnableAlertRulesResponseBody  {
  return s.Body
}

func (s *EnableAlertRulesResponse) SetHeaders(v map[string]*string) *EnableAlertRulesResponse {
  s.Headers = v
  return s
}

func (s *EnableAlertRulesResponse) SetStatusCode(v int32) *EnableAlertRulesResponse {
  s.StatusCode = &v
  return s
}

func (s *EnableAlertRulesResponse) SetBody(v *EnableAlertRulesResponseBody) *EnableAlertRulesResponse {
  s.Body = v
  return s
}

func (s *EnableAlertRulesResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}

