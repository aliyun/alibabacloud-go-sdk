// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableAlertRulesRequest interface {
  dara.Model
  String() string
  GoString() string
  SetAlertRuleIds(v []*string) *EnableAlertRulesRequest
  GetAlertRuleIds() []*string 
  SetPartitionKey(v string) *EnableAlertRulesRequest
  GetPartitionKey() *string 
}

type EnableAlertRulesRequest struct {
  // The list of unique IDs of the alert rules.
  // 
  // This parameter is required.
  AlertRuleIds []*string `json:"alertRuleIds,omitempty" xml:"alertRuleIds,omitempty" type:"Repeated"`
  // The partition key to which the alert rules belong. If you specify a non-blank value, the system searches for each rule ID in alertRuleIds and matches the partition key in the rule record. If you omit this parameter or specify a blank value, the system searches only by rule ID.
  // 
  // example:
  // 
  // 1234567890123456
  PartitionKey *string `json:"partitionKey,omitempty" xml:"partitionKey,omitempty"`
}

func (s EnableAlertRulesRequest) String() string {
  return dara.Prettify(s)
}

func (s EnableAlertRulesRequest) GoString() string {
  return s.String()
}

func (s *EnableAlertRulesRequest) GetAlertRuleIds() []*string  {
  return s.AlertRuleIds
}

func (s *EnableAlertRulesRequest) GetPartitionKey() *string  {
  return s.PartitionKey
}

func (s *EnableAlertRulesRequest) SetAlertRuleIds(v []*string) *EnableAlertRulesRequest {
  s.AlertRuleIds = v
  return s
}

func (s *EnableAlertRulesRequest) SetPartitionKey(v string) *EnableAlertRulesRequest {
  s.PartitionKey = &v
  return s
}

func (s *EnableAlertRulesRequest) Validate() error {
  return dara.Validate(s)
}

