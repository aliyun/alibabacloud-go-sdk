// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableEscalationPolicyResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *EnableEscalationPolicyResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *EnableEscalationPolicyResponse
  GetStatusCode() *int32 
  SetBody(v *EnableEscalationPolicyResponseBody) *EnableEscalationPolicyResponse
  GetBody() *EnableEscalationPolicyResponseBody 
}

type EnableEscalationPolicyResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *EnableEscalationPolicyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s EnableEscalationPolicyResponse) String() string {
  return dara.Prettify(s)
}

func (s EnableEscalationPolicyResponse) GoString() string {
  return s.String()
}

func (s *EnableEscalationPolicyResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *EnableEscalationPolicyResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *EnableEscalationPolicyResponse) GetBody() *EnableEscalationPolicyResponseBody  {
  return s.Body
}

func (s *EnableEscalationPolicyResponse) SetHeaders(v map[string]*string) *EnableEscalationPolicyResponse {
  s.Headers = v
  return s
}

func (s *EnableEscalationPolicyResponse) SetStatusCode(v int32) *EnableEscalationPolicyResponse {
  s.StatusCode = &v
  return s
}

func (s *EnableEscalationPolicyResponse) SetBody(v *EnableEscalationPolicyResponseBody) *EnableEscalationPolicyResponse {
  s.Body = v
  return s
}

func (s *EnableEscalationPolicyResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}

