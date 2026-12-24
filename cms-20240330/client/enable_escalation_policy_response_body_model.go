// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableEscalationPolicyResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetRequestId(v string) *EnableEscalationPolicyResponseBody
  GetRequestId() *string 
  SetUuid(v string) *EnableEscalationPolicyResponseBody
  GetUuid() *string 
}

type EnableEscalationPolicyResponseBody struct {
  // Id of the request
  // 
  // example:
  // 
  // 7C3A12F0-2B56-4C81-9E43-11D9B234568A
  RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
  // The ID of the enabled upgrade policy, which is the same as the `uuid` in the request path.
  // 
  // example:
  // 
  // 3f0a78b27c2d4e93a6f1d0c5b8e24719
  Uuid *string `json:"uuid,omitempty" xml:"uuid,omitempty"`
}

func (s EnableEscalationPolicyResponseBody) String() string {
  return dara.Prettify(s)
}

func (s EnableEscalationPolicyResponseBody) GoString() string {
  return s.String()
}

func (s *EnableEscalationPolicyResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *EnableEscalationPolicyResponseBody) GetUuid() *string  {
  return s.Uuid
}

func (s *EnableEscalationPolicyResponseBody) SetRequestId(v string) *EnableEscalationPolicyResponseBody {
  s.RequestId = &v
  return s
}

func (s *EnableEscalationPolicyResponseBody) SetUuid(v string) *EnableEscalationPolicyResponseBody {
  s.Uuid = &v
  return s
}

func (s *EnableEscalationPolicyResponseBody) Validate() error {
  return dara.Validate(s)
}

