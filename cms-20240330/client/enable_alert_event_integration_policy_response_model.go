// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableAlertEventIntegrationPolicyResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *EnableAlertEventIntegrationPolicyResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *EnableAlertEventIntegrationPolicyResponse
  GetStatusCode() *int32 
  SetBody(v *EnableAlertEventIntegrationPolicyResponseBody) *EnableAlertEventIntegrationPolicyResponse
  GetBody() *EnableAlertEventIntegrationPolicyResponseBody 
}

type EnableAlertEventIntegrationPolicyResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *EnableAlertEventIntegrationPolicyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s EnableAlertEventIntegrationPolicyResponse) String() string {
  return dara.Prettify(s)
}

func (s EnableAlertEventIntegrationPolicyResponse) GoString() string {
  return s.String()
}

func (s *EnableAlertEventIntegrationPolicyResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *EnableAlertEventIntegrationPolicyResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *EnableAlertEventIntegrationPolicyResponse) GetBody() *EnableAlertEventIntegrationPolicyResponseBody  {
  return s.Body
}

func (s *EnableAlertEventIntegrationPolicyResponse) SetHeaders(v map[string]*string) *EnableAlertEventIntegrationPolicyResponse {
  s.Headers = v
  return s
}

func (s *EnableAlertEventIntegrationPolicyResponse) SetStatusCode(v int32) *EnableAlertEventIntegrationPolicyResponse {
  s.StatusCode = &v
  return s
}

func (s *EnableAlertEventIntegrationPolicyResponse) SetBody(v *EnableAlertEventIntegrationPolicyResponseBody) *EnableAlertEventIntegrationPolicyResponse {
  s.Body = v
  return s
}

func (s *EnableAlertEventIntegrationPolicyResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}

