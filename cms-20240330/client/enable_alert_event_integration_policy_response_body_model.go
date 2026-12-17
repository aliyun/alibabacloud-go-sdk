// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableAlertEventIntegrationPolicyResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetAlertEventIntegrationPolicyId(v string) *EnableAlertEventIntegrationPolicyResponseBody
  GetAlertEventIntegrationPolicyId() *string 
  SetRequestId(v string) *EnableAlertEventIntegrationPolicyResponseBody
  GetRequestId() *string 
}

type EnableAlertEventIntegrationPolicyResponseBody struct {
  // The returned integration ID.
  // 
  // example:
  // 
  // 11ebd9ef8b614829bcb492af2c941a3f
  AlertEventIntegrationPolicyId *string `json:"alertEventIntegrationPolicyId,omitempty" xml:"alertEventIntegrationPolicyId,omitempty"`
  // Id of the request
  // 
  // example:
  // 
  // 123-0F43-23423-AC43-34234
  RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s EnableAlertEventIntegrationPolicyResponseBody) String() string {
  return dara.Prettify(s)
}

func (s EnableAlertEventIntegrationPolicyResponseBody) GoString() string {
  return s.String()
}

func (s *EnableAlertEventIntegrationPolicyResponseBody) GetAlertEventIntegrationPolicyId() *string  {
  return s.AlertEventIntegrationPolicyId
}

func (s *EnableAlertEventIntegrationPolicyResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *EnableAlertEventIntegrationPolicyResponseBody) SetAlertEventIntegrationPolicyId(v string) *EnableAlertEventIntegrationPolicyResponseBody {
  s.AlertEventIntegrationPolicyId = &v
  return s
}

func (s *EnableAlertEventIntegrationPolicyResponseBody) SetRequestId(v string) *EnableAlertEventIntegrationPolicyResponseBody {
  s.RequestId = &v
  return s
}

func (s *EnableAlertEventIntegrationPolicyResponseBody) Validate() error {
  return dara.Validate(s)
}

