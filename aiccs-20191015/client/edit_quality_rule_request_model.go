// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEditQualityRuleRequest interface {
  dara.Model
  String() string
  GoString() string
  SetInstanceId(v string) *EditQualityRuleRequest
  GetInstanceId() *string 
  SetKeyWords(v []*string) *EditQualityRuleRequest
  GetKeyWords() []*string 
  SetMatchType(v int32) *EditQualityRuleRequest
  GetMatchType() *int32 
  SetName(v string) *EditQualityRuleRequest
  GetName() *string 
  SetQualityRuleId(v int64) *EditQualityRuleRequest
  GetQualityRuleId() *int64 
  SetRuleTag(v int32) *EditQualityRuleRequest
  GetRuleTag() *int32 
}

type EditQualityRuleRequest struct {
  // The ID of the AICCS instance. You can obtain the instance ID in the Artificial Intelligence Cloud Call Service console.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // ccc_xp_pre***
  InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
  // The list of keywords.
  // 
  // This parameter is required.
  KeyWords []*string `json:"KeyWords,omitempty" xml:"KeyWords,omitempty" type:"Repeated"`
  // The keyword match type. Valid values:
  // 
  // - **1**: Matches any keyword.
  // 
  // - **2**: Matches all keywords.
  // 
  // - **3**: Matches no keyword.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // 1
  MatchType *int32 `json:"MatchType,omitempty" xml:"MatchType,omitempty"`
  // The name of the quality check rule.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // Automated quality check rule
  Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
  // The ID of the quality check item rule.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // 5369
  QualityRuleId *int64 `json:"QualityRuleId,omitempty" xml:"QualityRuleId,omitempty"`
  // The tag of the quality check rule.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // 638
  RuleTag *int32 `json:"RuleTag,omitempty" xml:"RuleTag,omitempty"`
}

func (s EditQualityRuleRequest) String() string {
  return dara.Prettify(s)
}

func (s EditQualityRuleRequest) GoString() string {
  return s.String()
}

func (s *EditQualityRuleRequest) GetInstanceId() *string  {
  return s.InstanceId
}

func (s *EditQualityRuleRequest) GetKeyWords() []*string  {
  return s.KeyWords
}

func (s *EditQualityRuleRequest) GetMatchType() *int32  {
  return s.MatchType
}

func (s *EditQualityRuleRequest) GetName() *string  {
  return s.Name
}

func (s *EditQualityRuleRequest) GetQualityRuleId() *int64  {
  return s.QualityRuleId
}

func (s *EditQualityRuleRequest) GetRuleTag() *int32  {
  return s.RuleTag
}

func (s *EditQualityRuleRequest) SetInstanceId(v string) *EditQualityRuleRequest {
  s.InstanceId = &v
  return s
}

func (s *EditQualityRuleRequest) SetKeyWords(v []*string) *EditQualityRuleRequest {
  s.KeyWords = v
  return s
}

func (s *EditQualityRuleRequest) SetMatchType(v int32) *EditQualityRuleRequest {
  s.MatchType = &v
  return s
}

func (s *EditQualityRuleRequest) SetName(v string) *EditQualityRuleRequest {
  s.Name = &v
  return s
}

func (s *EditQualityRuleRequest) SetQualityRuleId(v int64) *EditQualityRuleRequest {
  s.QualityRuleId = &v
  return s
}

func (s *EditQualityRuleRequest) SetRuleTag(v int32) *EditQualityRuleRequest {
  s.RuleTag = &v
  return s
}

func (s *EditQualityRuleRequest) Validate() error {
  return dara.Validate(s)
}

