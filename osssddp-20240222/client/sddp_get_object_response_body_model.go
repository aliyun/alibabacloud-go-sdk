// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpGetObjectResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetOssObjectDetail(v *SddpGetObjectResponseBodyOssObjectDetail) *SddpGetObjectResponseBody
	GetOssObjectDetail() *SddpGetObjectResponseBodyOssObjectDetail
	SetRequestId(v string) *SddpGetObjectResponseBody
	GetRequestId() *string
}

type SddpGetObjectResponseBody struct {
	// The details of rule hits for the current object.
	OssObjectDetail *SddpGetObjectResponseBodyOssObjectDetail `json:"OssObjectDetail,omitempty" xml:"OssObjectDetail,omitempty" type:"Struct"`
	// The unique identifier of the request. You can use this ID to query call records.
	//
	// example:
	//
	// 7C1D2A98-8B6C-4213-9139-861EDF84EE39
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s SddpGetObjectResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SddpGetObjectResponseBody) GoString() string {
	return s.String()
}

func (s *SddpGetObjectResponseBody) GetOssObjectDetail() *SddpGetObjectResponseBodyOssObjectDetail {
	return s.OssObjectDetail
}

func (s *SddpGetObjectResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SddpGetObjectResponseBody) SetOssObjectDetail(v *SddpGetObjectResponseBodyOssObjectDetail) *SddpGetObjectResponseBody {
	s.OssObjectDetail = v
	return s
}

func (s *SddpGetObjectResponseBody) SetRequestId(v string) *SddpGetObjectResponseBody {
	s.RequestId = &v
	return s
}

func (s *SddpGetObjectResponseBody) Validate() error {
	if s.OssObjectDetail != nil {
		if err := s.OssObjectDetail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SddpGetObjectResponseBodyOssObjectDetail struct {
	// The hit details sorted by rule ID. An empty list is returned if no rules are hit for the object.
	RuleList []*SddpGetObjectResponseBodyOssObjectDetailRuleList `json:"RuleList,omitempty" xml:"RuleList,omitempty" type:"Repeated"`
}

func (s SddpGetObjectResponseBodyOssObjectDetail) String() string {
	return dara.Prettify(s)
}

func (s SddpGetObjectResponseBodyOssObjectDetail) GoString() string {
	return s.String()
}

func (s *SddpGetObjectResponseBodyOssObjectDetail) GetRuleList() []*SddpGetObjectResponseBodyOssObjectDetailRuleList {
	return s.RuleList
}

func (s *SddpGetObjectResponseBodyOssObjectDetail) SetRuleList(v []*SddpGetObjectResponseBodyOssObjectDetailRuleList) *SddpGetObjectResponseBodyOssObjectDetail {
	s.RuleList = v
	return s
}

func (s *SddpGetObjectResponseBodyOssObjectDetail) Validate() error {
	if s.RuleList != nil {
		for _, item := range s.RuleList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SddpGetObjectResponseBodyOssObjectDetailRuleList struct {
	// The categorization name of the rule hits.
	//
	// example:
	//
	// Contact information
	CategoryName *string `json:"CategoryName,omitempty" xml:"CategoryName,omitempty"`
	// The number of times the rule is hit.
	//
	// example:
	//
	// 12
	Count *int64 `json:"Count,omitempty" xml:"Count,omitempty"`
	// The list of tags associated with the hit model.
	ModelTags []*SddpGetObjectResponseBodyOssObjectDetailRuleListModelTags `json:"ModelTags,omitempty" xml:"ModelTags,omitempty" type:"Repeated"`
	// The risk level of the rule hits. The risk level ID. An ID of `1` corresponds to `S0`, and IDs `2` to `11` correspond to `S1` to `S10` in sequence. A larger number indicates a higher risk level.
	//
	// example:
	//
	// 3
	RiskLevelId *int64 `json:"RiskLevelId,omitempty" xml:"RiskLevelId,omitempty"`
	// The name of the hit recognition rule.
	//
	// example:
	//
	// Email address
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
	// The list of hit samples returned for the rule.
	SampleList []*string `json:"SampleList,omitempty" xml:"SampleList,omitempty" type:"Repeated"`
	// The original JSON array string of the hit samples. After parsing, it becomes a string array where each string represents a sample. For example, the following array contains one email sample. You can directly use the parsed SampleList field.
	//
	// ```json
	//
	// [
	//
	//   "name@example.com"
	//
	// ]
	//
	// ```
	//
	// example:
	//
	// ["name@example.com"]
	SampleListString *string `json:"SampleListString,omitempty" xml:"SampleListString,omitempty"`
}

func (s SddpGetObjectResponseBodyOssObjectDetailRuleList) String() string {
	return dara.Prettify(s)
}

func (s SddpGetObjectResponseBodyOssObjectDetailRuleList) GoString() string {
	return s.String()
}

func (s *SddpGetObjectResponseBodyOssObjectDetailRuleList) GetCategoryName() *string {
	return s.CategoryName
}

func (s *SddpGetObjectResponseBodyOssObjectDetailRuleList) GetCount() *int64 {
	return s.Count
}

func (s *SddpGetObjectResponseBodyOssObjectDetailRuleList) GetModelTags() []*SddpGetObjectResponseBodyOssObjectDetailRuleListModelTags {
	return s.ModelTags
}

func (s *SddpGetObjectResponseBodyOssObjectDetailRuleList) GetRiskLevelId() *int64 {
	return s.RiskLevelId
}

func (s *SddpGetObjectResponseBodyOssObjectDetailRuleList) GetRuleName() *string {
	return s.RuleName
}

func (s *SddpGetObjectResponseBodyOssObjectDetailRuleList) GetSampleList() []*string {
	return s.SampleList
}

func (s *SddpGetObjectResponseBodyOssObjectDetailRuleList) GetSampleListString() *string {
	return s.SampleListString
}

func (s *SddpGetObjectResponseBodyOssObjectDetailRuleList) SetCategoryName(v string) *SddpGetObjectResponseBodyOssObjectDetailRuleList {
	s.CategoryName = &v
	return s
}

func (s *SddpGetObjectResponseBodyOssObjectDetailRuleList) SetCount(v int64) *SddpGetObjectResponseBodyOssObjectDetailRuleList {
	s.Count = &v
	return s
}

func (s *SddpGetObjectResponseBodyOssObjectDetailRuleList) SetModelTags(v []*SddpGetObjectResponseBodyOssObjectDetailRuleListModelTags) *SddpGetObjectResponseBodyOssObjectDetailRuleList {
	s.ModelTags = v
	return s
}

func (s *SddpGetObjectResponseBodyOssObjectDetailRuleList) SetRiskLevelId(v int64) *SddpGetObjectResponseBodyOssObjectDetailRuleList {
	s.RiskLevelId = &v
	return s
}

func (s *SddpGetObjectResponseBodyOssObjectDetailRuleList) SetRuleName(v string) *SddpGetObjectResponseBodyOssObjectDetailRuleList {
	s.RuleName = &v
	return s
}

func (s *SddpGetObjectResponseBodyOssObjectDetailRuleList) SetSampleList(v []*string) *SddpGetObjectResponseBodyOssObjectDetailRuleList {
	s.SampleList = v
	return s
}

func (s *SddpGetObjectResponseBodyOssObjectDetailRuleList) SetSampleListString(v string) *SddpGetObjectResponseBodyOssObjectDetailRuleList {
	s.SampleListString = &v
	return s
}

func (s *SddpGetObjectResponseBodyOssObjectDetailRuleList) Validate() error {
	if s.ModelTags != nil {
		for _, item := range s.ModelTags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SddpGetObjectResponseBodyOssObjectDetailRuleListModelTags struct {
	// The ID of the model tag.
	//
	// example:
	//
	// 101
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The name of the model tag. This field is available only when the name is included in the response.
	//
	// example:
	//
	// Sensitive data
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s SddpGetObjectResponseBodyOssObjectDetailRuleListModelTags) String() string {
	return dara.Prettify(s)
}

func (s SddpGetObjectResponseBodyOssObjectDetailRuleListModelTags) GoString() string {
	return s.String()
}

func (s *SddpGetObjectResponseBodyOssObjectDetailRuleListModelTags) GetId() *int64 {
	return s.Id
}

func (s *SddpGetObjectResponseBodyOssObjectDetailRuleListModelTags) GetName() *string {
	return s.Name
}

func (s *SddpGetObjectResponseBodyOssObjectDetailRuleListModelTags) SetId(v int64) *SddpGetObjectResponseBodyOssObjectDetailRuleListModelTags {
	s.Id = &v
	return s
}

func (s *SddpGetObjectResponseBodyOssObjectDetailRuleListModelTags) SetName(v string) *SddpGetObjectResponseBodyOssObjectDetailRuleListModelTags {
	s.Name = &v
	return s
}

func (s *SddpGetObjectResponseBodyOssObjectDetailRuleListModelTags) Validate() error {
	return dara.Validate(s)
}
