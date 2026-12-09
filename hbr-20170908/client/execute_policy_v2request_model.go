// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExecutePolicyV2Request interface {
  dara.Model
  String() string
  GoString() string
  SetAll(v bool) *ExecutePolicyV2Request
  GetAll() *bool 
  SetDataSourceId(v string) *ExecutePolicyV2Request
  GetDataSourceId() *string 
  SetPolicyId(v string) *ExecutePolicyV2Request
  GetPolicyId() *string 
  SetRuleId(v string) *ExecutePolicyV2Request
  GetRuleId() *string 
  SetSourceType(v string) *ExecutePolicyV2Request
  GetSourceType() *string 
}

type ExecutePolicyV2Request struct {
  // Specifies whether to execute the backup for all data sources associated with the policy. This parameter is valid only when DataSourceId is empty.
  // 
  // example:
  // 
  // false
  All *bool `json:"All,omitempty" xml:"All,omitempty"`
  // The data source ID.
  // 
  // example:
  // 
  // i-bp1************dtv
  DataSourceId *string `json:"DataSourceId,omitempty" xml:"DataSourceId,omitempty"`
  // The policy ID.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // po-000************hky
  PolicyId *string `json:"PolicyId,omitempty" xml:"PolicyId,omitempty"`
  // The rule ID. Only rules with a **RuleType*	- of **BACKUP*	- can be executed.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // rule-0002*****ux8
  RuleId *string `json:"RuleId,omitempty" xml:"RuleId,omitempty"`
  // The data source type. Valid values:
  // 
  // - **UDM_ECS**: ECS full backup.
  // 
  // - **CPFS**: CPFS agentless backup.
  // 
  // example:
  // 
  // UDM_ECS
  SourceType *string `json:"SourceType,omitempty" xml:"SourceType,omitempty"`
}

func (s ExecutePolicyV2Request) String() string {
  return dara.Prettify(s)
}

func (s ExecutePolicyV2Request) GoString() string {
  return s.String()
}

func (s *ExecutePolicyV2Request) GetAll() *bool  {
  return s.All
}

func (s *ExecutePolicyV2Request) GetDataSourceId() *string  {
  return s.DataSourceId
}

func (s *ExecutePolicyV2Request) GetPolicyId() *string  {
  return s.PolicyId
}

func (s *ExecutePolicyV2Request) GetRuleId() *string  {
  return s.RuleId
}

func (s *ExecutePolicyV2Request) GetSourceType() *string  {
  return s.SourceType
}

func (s *ExecutePolicyV2Request) SetAll(v bool) *ExecutePolicyV2Request {
  s.All = &v
  return s
}

func (s *ExecutePolicyV2Request) SetDataSourceId(v string) *ExecutePolicyV2Request {
  s.DataSourceId = &v
  return s
}

func (s *ExecutePolicyV2Request) SetPolicyId(v string) *ExecutePolicyV2Request {
  s.PolicyId = &v
  return s
}

func (s *ExecutePolicyV2Request) SetRuleId(v string) *ExecutePolicyV2Request {
  s.RuleId = &v
  return s
}

func (s *ExecutePolicyV2Request) SetSourceType(v string) *ExecutePolicyV2Request {
  s.SourceType = &v
  return s
}

func (s *ExecutePolicyV2Request) Validate() error {
  return dara.Validate(s)
}

