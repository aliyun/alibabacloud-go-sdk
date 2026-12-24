// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableSubscriptionAndNotifyStrategyResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *EnableSubscriptionAndNotifyStrategyResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *EnableSubscriptionAndNotifyStrategyResponse
  GetStatusCode() *int32 
  SetBody(v *EnableSubscriptionAndNotifyStrategyResponseBody) *EnableSubscriptionAndNotifyStrategyResponse
  GetBody() *EnableSubscriptionAndNotifyStrategyResponseBody 
}

type EnableSubscriptionAndNotifyStrategyResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *EnableSubscriptionAndNotifyStrategyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s EnableSubscriptionAndNotifyStrategyResponse) String() string {
  return dara.Prettify(s)
}

func (s EnableSubscriptionAndNotifyStrategyResponse) GoString() string {
  return s.String()
}

func (s *EnableSubscriptionAndNotifyStrategyResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *EnableSubscriptionAndNotifyStrategyResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *EnableSubscriptionAndNotifyStrategyResponse) GetBody() *EnableSubscriptionAndNotifyStrategyResponseBody  {
  return s.Body
}

func (s *EnableSubscriptionAndNotifyStrategyResponse) SetHeaders(v map[string]*string) *EnableSubscriptionAndNotifyStrategyResponse {
  s.Headers = v
  return s
}

func (s *EnableSubscriptionAndNotifyStrategyResponse) SetStatusCode(v int32) *EnableSubscriptionAndNotifyStrategyResponse {
  s.StatusCode = &v
  return s
}

func (s *EnableSubscriptionAndNotifyStrategyResponse) SetBody(v *EnableSubscriptionAndNotifyStrategyResponseBody) *EnableSubscriptionAndNotifyStrategyResponse {
  s.Body = v
  return s
}

func (s *EnableSubscriptionAndNotifyStrategyResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}

