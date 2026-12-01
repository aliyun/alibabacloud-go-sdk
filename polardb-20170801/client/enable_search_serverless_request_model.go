// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableSearchServerlessRequest interface {
  dara.Model
  String() string
  GoString() string
  SetDBClusterId(v string) *EnableSearchServerlessRequest
  GetDBClusterId() *string 
  SetScaleMax(v string) *EnableSearchServerlessRequest
  GetScaleMax() *string 
  SetScaleMin(v string) *EnableSearchServerlessRequest
  GetScaleMin() *string 
  SetServerlessRuleCpuEnlargeThreshold(v int32) *EnableSearchServerlessRequest
  GetServerlessRuleCpuEnlargeThreshold() *int32 
  SetServerlessRuleCpuShrinkThreshold(v int32) *EnableSearchServerlessRequest
  GetServerlessRuleCpuShrinkThreshold() *int32 
  SetServerlessRuleMode(v string) *EnableSearchServerlessRequest
  GetServerlessRuleMode() *string 
}

type EnableSearchServerlessRequest struct {
  // The ID of the parent PolarDB primary cluster. This ID is used to locate the associated Search cluster and is not the Search cluster ID. This operation only manages Search and does not synchronize with DB Serverless.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // pc-bp10gr51qasnl****
  DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
  // The upper limit of additional elastic resources per Search node, in PCUs. This limit does not include the defined specifications. The value must be a non-negative number and a multiple of 0.5, not less than ScaleMin, and not greater than the TraditionalScaleMaxThreshold value returned by DescribeSearchServerlessConf. You must specify this parameter together with ScaleMin. If both are set to 0, the enabling operation is not performed.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // 16
  ScaleMax *string `json:"ScaleMax,omitempty" xml:"ScaleMax,omitempty"`
  // The lower limit of additional elastic resources per Search node, in PCUs. This limit does not include the defined specifications. The value must be a non-negative number and a multiple of 0.5, and cannot be greater than ScaleMax. You must specify this parameter together with ScaleMax. If both are set to 0, the enabling operation is not performed.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // 0
  ScaleMin *string `json:"ScaleMin,omitempty" xml:"ScaleMin,omitempty"`
  // The CPU scale-up threshold, in percentage. The value must be an integer from 0 to 100. The value must be at least 30 percentage points higher than the CPU scale-down threshold. If you do not specify this parameter, the default configurations of the Search enabling flow are used, and the default value is 80. The threshold is evaluated based on the elastic rule window and does not indicate that the scale-up is completed immediately after the threshold is reached.
  // 
  // example:
  // 
  // 80
  ServerlessRuleCpuEnlargeThreshold *int32 `json:"ServerlessRuleCpuEnlargeThreshold,omitempty" xml:"ServerlessRuleCpuEnlargeThreshold,omitempty"`
  // The CPU scale-down threshold, in percentage. The value must be an integer from 0 to 100. The value must be at least 30 percentage points lower than the CPU scale-up threshold. If you do not specify this parameter, the default configurations of the Search enabling flow are used, and the default value is 50. The threshold is evaluated based on the elastic rule window and does not indicate that the scale-down is completed immediately after the threshold is reached.
  // 
  // example:
  // 
  // 50
  ServerlessRuleCpuShrinkThreshold *int32 `json:"ServerlessRuleCpuShrinkThreshold,omitempty" xml:"ServerlessRuleCpuShrinkThreshold,omitempty"`
  // The elastic sensitivity of Search. Valid values: normal (standard) and flexible (sensitive). If you do not specify this parameter, the default configurations of the Search enabling flow are used. This value is saved independently of the database and is not subject to automatic synchronization with the database.
  // 
  // example:
  // 
  // normal
  ServerlessRuleMode *string `json:"ServerlessRuleMode,omitempty" xml:"ServerlessRuleMode,omitempty"`
}

func (s EnableSearchServerlessRequest) String() string {
  return dara.Prettify(s)
}

func (s EnableSearchServerlessRequest) GoString() string {
  return s.String()
}

func (s *EnableSearchServerlessRequest) GetDBClusterId() *string  {
  return s.DBClusterId
}

func (s *EnableSearchServerlessRequest) GetScaleMax() *string  {
  return s.ScaleMax
}

func (s *EnableSearchServerlessRequest) GetScaleMin() *string  {
  return s.ScaleMin
}

func (s *EnableSearchServerlessRequest) GetServerlessRuleCpuEnlargeThreshold() *int32  {
  return s.ServerlessRuleCpuEnlargeThreshold
}

func (s *EnableSearchServerlessRequest) GetServerlessRuleCpuShrinkThreshold() *int32  {
  return s.ServerlessRuleCpuShrinkThreshold
}

func (s *EnableSearchServerlessRequest) GetServerlessRuleMode() *string  {
  return s.ServerlessRuleMode
}

func (s *EnableSearchServerlessRequest) SetDBClusterId(v string) *EnableSearchServerlessRequest {
  s.DBClusterId = &v
  return s
}

func (s *EnableSearchServerlessRequest) SetScaleMax(v string) *EnableSearchServerlessRequest {
  s.ScaleMax = &v
  return s
}

func (s *EnableSearchServerlessRequest) SetScaleMin(v string) *EnableSearchServerlessRequest {
  s.ScaleMin = &v
  return s
}

func (s *EnableSearchServerlessRequest) SetServerlessRuleCpuEnlargeThreshold(v int32) *EnableSearchServerlessRequest {
  s.ServerlessRuleCpuEnlargeThreshold = &v
  return s
}

func (s *EnableSearchServerlessRequest) SetServerlessRuleCpuShrinkThreshold(v int32) *EnableSearchServerlessRequest {
  s.ServerlessRuleCpuShrinkThreshold = &v
  return s
}

func (s *EnableSearchServerlessRequest) SetServerlessRuleMode(v string) *EnableSearchServerlessRequest {
  s.ServerlessRuleMode = &v
  return s
}

func (s *EnableSearchServerlessRequest) Validate() error {
  return dara.Validate(s)
}

