// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpGetTemplateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCategoryList(v []*SddpGetTemplateResponseBodyCategoryList) *SddpGetTemplateResponseBody
	GetCategoryList() []*SddpGetTemplateResponseBodyCategoryList
	SetRequestId(v string) *SddpGetTemplateResponseBody
	GetRequestId() *string
}

type SddpGetTemplateResponseBody struct {
	// The list of categories and recognition models of the built-in template. Each record is categorized by CategoryType.
	CategoryList []*SddpGetTemplateResponseBodyCategoryList `json:"CategoryList,omitempty" xml:"CategoryList,omitempty" type:"Repeated"`
	// The unique identifier of the request. You can use this ID to query call records.
	//
	// example:
	//
	// 7C1D2A98-8B6C-4213-9139-861EDF84EE39
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s SddpGetTemplateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SddpGetTemplateResponseBody) GoString() string {
	return s.String()
}

func (s *SddpGetTemplateResponseBody) GetCategoryList() []*SddpGetTemplateResponseBodyCategoryList {
	return s.CategoryList
}

func (s *SddpGetTemplateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SddpGetTemplateResponseBody) SetCategoryList(v []*SddpGetTemplateResponseBodyCategoryList) *SddpGetTemplateResponseBody {
	s.CategoryList = v
	return s
}

func (s *SddpGetTemplateResponseBody) SetRequestId(v string) *SddpGetTemplateResponseBody {
	s.RequestId = &v
	return s
}

func (s *SddpGetTemplateResponseBody) Validate() error {
	if s.CategoryList != nil {
		for _, item := range s.CategoryList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SddpGetTemplateResponseBodyCategoryList struct {
	// The record type in the template tree. `0` indicates a category node used to organize models. `1` indicates a model that performs recognition. Only model IDs can be passed to SddpUpdateTemplateRuleStatus.
	//
	// example:
	//
	// 1
	CategoryType *int32 `json:"CategoryType,omitempty" xml:"CategoryType,omitempty"`
	// The hit threshold configuration of the model, returned as a JSON object string. OSS object recognition primarily reads the unstructuredAsset field.
	//
	// | Key | JSON type | Description |
	//
	// | --- | --- | --- |
	//
	// | `unstructuredAsset` | integer | The minimum number of hits for unstructured assets. For example, if the value is 3, the threshold is 3 hits. |
	//
	// | `structuredAsset` | number | The hit ratio for structured assets that may be provided in a shared model, ranging from 0 to 1. For example, 0.01 indicates 1%. |
	//
	// ```json
	//
	// {
	//
	//   "unstructuredAsset": 3,
	//
	//   "structuredAsset": 0.01
	//
	// }
	//
	// ```
	//
	// example:
	//
	// {"unstructuredAsset":1}
	Confidence *string `json:"Confidence,omitempty" xml:"Confidence,omitempty"`
	// The description of the category or recognition model.
	//
	// example:
	//
	// Identifies email addresses in files
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The last modification time of the category or model record, as a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1797552000000
	GmtModified *int64 `json:"GmtModified,omitempty" xml:"GmtModified,omitempty"`
	// The ID of the category or recognition model.
	//
	// example:
	//
	// 2601
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The names of the built-in rules associated with the recognition model.
	//
	// example:
	//
	// Email address
	IdentificationRuleNames *string `json:"IdentificationRuleNames,omitempty" xml:"IdentificationRuleNames,omitempty"`
	// The AI recognition switch. A value of `1` indicates that AI recognition is enabled for the model. A value of `0` indicates that AI recognition is disabled. The model switch is managed separately by the Status parameter.
	//
	// example:
	//
	// 1
	LlmStatus *int32 `json:"LlmStatus,omitempty" xml:"LlmStatus,omitempty"`
	// The name of the category or recognition model.
	//
	// example:
	//
	// Email address
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the parent category.
	//
	// example:
	//
	// 2600
	ParentCategoryId *int64 `json:"ParentCategoryId,omitempty" xml:"ParentCategoryId,omitempty"`
	// The risk level ID. ID `1` corresponds to `S0`, and IDs `2` to `11` correspond to `S1` through `S10` in sequence. A larger number indicates a higher risk level. This level represents the risk associated with a model hit.
	//
	// example:
	//
	// 3
	RiskLevelId *int64 `json:"RiskLevelId,omitempty" xml:"RiskLevelId,omitempty"`
	// The model switch. A value of `1` indicates that the model is enabled for recognition. A value of `0` indicates that the model is disabled. You can use this parameter to adjust the data categories covered by the fixed OSS recognition template.
	//
	// example:
	//
	// 1
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s SddpGetTemplateResponseBodyCategoryList) String() string {
	return dara.Prettify(s)
}

func (s SddpGetTemplateResponseBodyCategoryList) GoString() string {
	return s.String()
}

func (s *SddpGetTemplateResponseBodyCategoryList) GetCategoryType() *int32 {
	return s.CategoryType
}

func (s *SddpGetTemplateResponseBodyCategoryList) GetConfidence() *string {
	return s.Confidence
}

func (s *SddpGetTemplateResponseBodyCategoryList) GetDescription() *string {
	return s.Description
}

func (s *SddpGetTemplateResponseBodyCategoryList) GetGmtModified() *int64 {
	return s.GmtModified
}

func (s *SddpGetTemplateResponseBodyCategoryList) GetId() *int64 {
	return s.Id
}

func (s *SddpGetTemplateResponseBodyCategoryList) GetIdentificationRuleNames() *string {
	return s.IdentificationRuleNames
}

func (s *SddpGetTemplateResponseBodyCategoryList) GetLlmStatus() *int32 {
	return s.LlmStatus
}

func (s *SddpGetTemplateResponseBodyCategoryList) GetName() *string {
	return s.Name
}

func (s *SddpGetTemplateResponseBodyCategoryList) GetParentCategoryId() *int64 {
	return s.ParentCategoryId
}

func (s *SddpGetTemplateResponseBodyCategoryList) GetRiskLevelId() *int64 {
	return s.RiskLevelId
}

func (s *SddpGetTemplateResponseBodyCategoryList) GetStatus() *int32 {
	return s.Status
}

func (s *SddpGetTemplateResponseBodyCategoryList) SetCategoryType(v int32) *SddpGetTemplateResponseBodyCategoryList {
	s.CategoryType = &v
	return s
}

func (s *SddpGetTemplateResponseBodyCategoryList) SetConfidence(v string) *SddpGetTemplateResponseBodyCategoryList {
	s.Confidence = &v
	return s
}

func (s *SddpGetTemplateResponseBodyCategoryList) SetDescription(v string) *SddpGetTemplateResponseBodyCategoryList {
	s.Description = &v
	return s
}

func (s *SddpGetTemplateResponseBodyCategoryList) SetGmtModified(v int64) *SddpGetTemplateResponseBodyCategoryList {
	s.GmtModified = &v
	return s
}

func (s *SddpGetTemplateResponseBodyCategoryList) SetId(v int64) *SddpGetTemplateResponseBodyCategoryList {
	s.Id = &v
	return s
}

func (s *SddpGetTemplateResponseBodyCategoryList) SetIdentificationRuleNames(v string) *SddpGetTemplateResponseBodyCategoryList {
	s.IdentificationRuleNames = &v
	return s
}

func (s *SddpGetTemplateResponseBodyCategoryList) SetLlmStatus(v int32) *SddpGetTemplateResponseBodyCategoryList {
	s.LlmStatus = &v
	return s
}

func (s *SddpGetTemplateResponseBodyCategoryList) SetName(v string) *SddpGetTemplateResponseBodyCategoryList {
	s.Name = &v
	return s
}

func (s *SddpGetTemplateResponseBodyCategoryList) SetParentCategoryId(v int64) *SddpGetTemplateResponseBodyCategoryList {
	s.ParentCategoryId = &v
	return s
}

func (s *SddpGetTemplateResponseBodyCategoryList) SetRiskLevelId(v int64) *SddpGetTemplateResponseBodyCategoryList {
	s.RiskLevelId = &v
	return s
}

func (s *SddpGetTemplateResponseBodyCategoryList) SetStatus(v int32) *SddpGetTemplateResponseBodyCategoryList {
	s.Status = &v
	return s
}

func (s *SddpGetTemplateResponseBodyCategoryList) Validate() error {
	return dara.Validate(s)
}
