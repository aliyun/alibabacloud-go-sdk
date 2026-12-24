// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableAlertRulesShrinkRequest interface {
  dara.Model
  String() string
  GoString() string
  SetAlertRuleIdsShrink(v string) *EnableAlertRulesShrinkRequest
  GetAlertRuleIdsShrink() *string 
  SetPartitionKey(v string) *EnableAlertRulesShrinkRequest
  GetPartitionKey() *string 
}

type EnableAlertRulesShrinkRequest struct {
  // The list of unique IDs of the alert rules.
  // 
  // This parameter is required.
  AlertRuleIdsShrink *string `json:"alertRuleIds,omitempty" xml:"alertRuleIds,omitempty"`
  // The partition key to which the alert rules belong. If you specify a non-blank value, the system searches for each rule ID in alertRuleIds and matches the partition key in the rule record. If you omit this parameter or specify a blank value, the system searches only by rule ID.
  // 
  // example:
  // 
  // 1234567890123456
  PartitionKey *string `json:"partitionKey,omitempty" xml:"partitionKey,omitempty"`
}

func (s EnableAlertRulesShrinkRequest) String() string {
  return dara.Prettify(s)
}

func (s EnableAlertRulesShrinkRequest) GoString() string {
  return s.String()
}

func (s *EnableAlertRulesShrinkRequest) GetAlertRuleIdsShrink() *string  {
  return s.AlertRuleIdsShrink
}

func (s *EnableAlertRulesShrinkRequest) GetPartitionKey() *string  {
  return s.PartitionKey
}

func (s *EnableAlertRulesShrinkRequest) SetAlertRuleIdsShrink(v string) *EnableAlertRulesShrinkRequest {
  s.AlertRuleIdsShrink = &v
  return s
}

func (s *EnableAlertRulesShrinkRequest) SetPartitionKey(v string) *EnableAlertRulesShrinkRequest {
  s.PartitionKey = &v
  return s
}

func (s *EnableAlertRulesShrinkRequest) Validate() error {
  return dara.Validate(s)
}

