// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableAlertRulesResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetData(v int32) *EnableAlertRulesResponseBody
  GetData() *int32 
  SetRequestId(v string) *EnableAlertRulesResponseBody
  GetRequestId() *string 
}

type EnableAlertRulesResponseBody struct {
  // The number of updated rules.
  // 
  // example:
  // 
  // 1
  Data *int32 `json:"data,omitempty" xml:"data,omitempty"`
  // The request ID.
  // 
  // example:
  // 
  // 1E92F783-E057-58F1-BD5C-92DED088E7A5
  RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s EnableAlertRulesResponseBody) String() string {
  return dara.Prettify(s)
}

func (s EnableAlertRulesResponseBody) GoString() string {
  return s.String()
}

func (s *EnableAlertRulesResponseBody) GetData() *int32  {
  return s.Data
}

func (s *EnableAlertRulesResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *EnableAlertRulesResponseBody) SetData(v int32) *EnableAlertRulesResponseBody {
  s.Data = &v
  return s
}

func (s *EnableAlertRulesResponseBody) SetRequestId(v string) *EnableAlertRulesResponseBody {
  s.RequestId = &v
  return s
}

func (s *EnableAlertRulesResponseBody) Validate() error {
  return dara.Validate(s)
}

