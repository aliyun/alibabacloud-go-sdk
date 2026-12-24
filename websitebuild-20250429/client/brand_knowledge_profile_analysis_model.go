// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBrandKnowledgeProfileAnalysis interface {
	dara.Model
	String() string
	GoString() string
	SetAdvantages(v string) *BrandKnowledgeProfileAnalysis
	GetAdvantages() *string
	SetBaseVersion(v int64) *BrandKnowledgeProfileAnalysis
	GetBaseVersion() *int64
	SetDescription(v string) *BrandKnowledgeProfileAnalysis
	GetDescription() *string
	SetEvidence(v []*BrandKnowledgeProfileEvidence) *BrandKnowledgeProfileAnalysis
	GetEvidence() []*BrandKnowledgeProfileEvidence
	SetExcludedMaterials(v []*string) *BrandKnowledgeProfileAnalysis
	GetExcludedMaterials() []*string
	SetFaqs(v []*BrandKnowledgeProfileFaq) *BrandKnowledgeProfileAnalysis
	GetFaqs() []*BrandKnowledgeProfileFaq
	SetImpression(v *BrandKnowledgeProfile) *BrandKnowledgeProfileAnalysis
	GetImpression() *BrandKnowledgeProfile
	SetKeywords(v []*string) *BrandKnowledgeProfileAnalysis
	GetKeywords() []*string
	SetName(v string) *BrandKnowledgeProfileAnalysis
	GetName() *string
	SetPositioning(v string) *BrandKnowledgeProfileAnalysis
	GetPositioning() *string
	SetProducts(v string) *BrandKnowledgeProfileAnalysis
	GetProducts() *string
	SetQuestions(v []*BrandKnowledgeQuestion) *BrandKnowledgeProfileAnalysis
	GetQuestions() []*BrandKnowledgeQuestion
	SetReadPageIds(v []*string) *BrandKnowledgeProfileAnalysis
	GetReadPageIds() []*string
	SetSourceDocumentIds(v []*string) *BrandKnowledgeProfileAnalysis
	GetSourceDocumentIds() []*string
	SetTargetAudience(v string) *BrandKnowledgeProfileAnalysis
	GetTargetAudience() *string
	SetTaskId(v string) *BrandKnowledgeProfileAnalysis
	GetTaskId() *string
	SetUnreadPageIds(v []*string) *BrandKnowledgeProfileAnalysis
	GetUnreadPageIds() []*string
	SetWritingTone(v string) *BrandKnowledgeProfileAnalysis
	GetWritingTone() *string
}

type BrandKnowledgeProfileAnalysis struct {
	// example:
	//
	// 按业务流程提供实施支持
	Advantages *string `json:"Advantages,omitempty" xml:"Advantages,omitempty"`
	// example:
	//
	// 1
	BaseVersion *int64 `json:"BaseVersion,omitempty" xml:"BaseVersion,omitempty"`
	// example:
	//
	// 面向企业提供软件服务
	Description       *string                          `json:"Description,omitempty" xml:"Description,omitempty"`
	Evidence          []*BrandKnowledgeProfileEvidence `json:"Evidence,omitempty" xml:"Evidence,omitempty" type:"Repeated"`
	ExcludedMaterials []*string                        `json:"ExcludedMaterials,omitempty" xml:"ExcludedMaterials,omitempty" type:"Repeated"`
	Faqs              []*BrandKnowledgeProfileFaq      `json:"Faqs,omitempty" xml:"Faqs,omitempty" type:"Repeated"`
	Impression        *BrandKnowledgeProfile           `json:"Impression,omitempty" xml:"Impression,omitempty"`
	Keywords          []*string                        `json:"Keywords,omitempty" xml:"Keywords,omitempty" type:"Repeated"`
	// example:
	//
	// 示例科技
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// example:
	//
	// 面向中小企业的软件服务商
	Positioning *string `json:"Positioning,omitempty" xml:"Positioning,omitempty"`
	// example:
	//
	// 企业协同软件及实施服务
	Products          *string                   `json:"Products,omitempty" xml:"Products,omitempty"`
	Questions         []*BrandKnowledgeQuestion `json:"Questions,omitempty" xml:"Questions,omitempty" type:"Repeated"`
	ReadPageIds       []*string                 `json:"ReadPageIds,omitempty" xml:"ReadPageIds,omitempty" type:"Repeated"`
	SourceDocumentIds []*string                 `json:"SourceDocumentIds,omitempty" xml:"SourceDocumentIds,omitempty" type:"Repeated"`
	// example:
	//
	// 中小企业运营团队
	TargetAudience *string `json:"TargetAudience,omitempty" xml:"TargetAudience,omitempty"`
	// example:
	//
	// bwb_example001
	TaskId        *string   `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	UnreadPageIds []*string `json:"UnreadPageIds,omitempty" xml:"UnreadPageIds,omitempty" type:"Repeated"`
	// example:
	//
	// 务实、清晰
	WritingTone *string `json:"WritingTone,omitempty" xml:"WritingTone,omitempty"`
}

func (s BrandKnowledgeProfileAnalysis) String() string {
	return dara.Prettify(s)
}

func (s BrandKnowledgeProfileAnalysis) GoString() string {
	return s.String()
}

func (s *BrandKnowledgeProfileAnalysis) GetAdvantages() *string {
	return s.Advantages
}

func (s *BrandKnowledgeProfileAnalysis) GetBaseVersion() *int64 {
	return s.BaseVersion
}

func (s *BrandKnowledgeProfileAnalysis) GetDescription() *string {
	return s.Description
}

func (s *BrandKnowledgeProfileAnalysis) GetEvidence() []*BrandKnowledgeProfileEvidence {
	return s.Evidence
}

func (s *BrandKnowledgeProfileAnalysis) GetExcludedMaterials() []*string {
	return s.ExcludedMaterials
}

func (s *BrandKnowledgeProfileAnalysis) GetFaqs() []*BrandKnowledgeProfileFaq {
	return s.Faqs
}

func (s *BrandKnowledgeProfileAnalysis) GetImpression() *BrandKnowledgeProfile {
	return s.Impression
}

func (s *BrandKnowledgeProfileAnalysis) GetKeywords() []*string {
	return s.Keywords
}

func (s *BrandKnowledgeProfileAnalysis) GetName() *string {
	return s.Name
}

func (s *BrandKnowledgeProfileAnalysis) GetPositioning() *string {
	return s.Positioning
}

func (s *BrandKnowledgeProfileAnalysis) GetProducts() *string {
	return s.Products
}

func (s *BrandKnowledgeProfileAnalysis) GetQuestions() []*BrandKnowledgeQuestion {
	return s.Questions
}

func (s *BrandKnowledgeProfileAnalysis) GetReadPageIds() []*string {
	return s.ReadPageIds
}

func (s *BrandKnowledgeProfileAnalysis) GetSourceDocumentIds() []*string {
	return s.SourceDocumentIds
}

func (s *BrandKnowledgeProfileAnalysis) GetTargetAudience() *string {
	return s.TargetAudience
}

func (s *BrandKnowledgeProfileAnalysis) GetTaskId() *string {
	return s.TaskId
}

func (s *BrandKnowledgeProfileAnalysis) GetUnreadPageIds() []*string {
	return s.UnreadPageIds
}

func (s *BrandKnowledgeProfileAnalysis) GetWritingTone() *string {
	return s.WritingTone
}

func (s *BrandKnowledgeProfileAnalysis) SetAdvantages(v string) *BrandKnowledgeProfileAnalysis {
	s.Advantages = &v
	return s
}

func (s *BrandKnowledgeProfileAnalysis) SetBaseVersion(v int64) *BrandKnowledgeProfileAnalysis {
	s.BaseVersion = &v
	return s
}

func (s *BrandKnowledgeProfileAnalysis) SetDescription(v string) *BrandKnowledgeProfileAnalysis {
	s.Description = &v
	return s
}

func (s *BrandKnowledgeProfileAnalysis) SetEvidence(v []*BrandKnowledgeProfileEvidence) *BrandKnowledgeProfileAnalysis {
	s.Evidence = v
	return s
}

func (s *BrandKnowledgeProfileAnalysis) SetExcludedMaterials(v []*string) *BrandKnowledgeProfileAnalysis {
	s.ExcludedMaterials = v
	return s
}

func (s *BrandKnowledgeProfileAnalysis) SetFaqs(v []*BrandKnowledgeProfileFaq) *BrandKnowledgeProfileAnalysis {
	s.Faqs = v
	return s
}

func (s *BrandKnowledgeProfileAnalysis) SetImpression(v *BrandKnowledgeProfile) *BrandKnowledgeProfileAnalysis {
	s.Impression = v
	return s
}

func (s *BrandKnowledgeProfileAnalysis) SetKeywords(v []*string) *BrandKnowledgeProfileAnalysis {
	s.Keywords = v
	return s
}

func (s *BrandKnowledgeProfileAnalysis) SetName(v string) *BrandKnowledgeProfileAnalysis {
	s.Name = &v
	return s
}

func (s *BrandKnowledgeProfileAnalysis) SetPositioning(v string) *BrandKnowledgeProfileAnalysis {
	s.Positioning = &v
	return s
}

func (s *BrandKnowledgeProfileAnalysis) SetProducts(v string) *BrandKnowledgeProfileAnalysis {
	s.Products = &v
	return s
}

func (s *BrandKnowledgeProfileAnalysis) SetQuestions(v []*BrandKnowledgeQuestion) *BrandKnowledgeProfileAnalysis {
	s.Questions = v
	return s
}

func (s *BrandKnowledgeProfileAnalysis) SetReadPageIds(v []*string) *BrandKnowledgeProfileAnalysis {
	s.ReadPageIds = v
	return s
}

func (s *BrandKnowledgeProfileAnalysis) SetSourceDocumentIds(v []*string) *BrandKnowledgeProfileAnalysis {
	s.SourceDocumentIds = v
	return s
}

func (s *BrandKnowledgeProfileAnalysis) SetTargetAudience(v string) *BrandKnowledgeProfileAnalysis {
	s.TargetAudience = &v
	return s
}

func (s *BrandKnowledgeProfileAnalysis) SetTaskId(v string) *BrandKnowledgeProfileAnalysis {
	s.TaskId = &v
	return s
}

func (s *BrandKnowledgeProfileAnalysis) SetUnreadPageIds(v []*string) *BrandKnowledgeProfileAnalysis {
	s.UnreadPageIds = v
	return s
}

func (s *BrandKnowledgeProfileAnalysis) SetWritingTone(v string) *BrandKnowledgeProfileAnalysis {
	s.WritingTone = &v
	return s
}

func (s *BrandKnowledgeProfileAnalysis) Validate() error {
	if s.Evidence != nil {
		for _, item := range s.Evidence {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Faqs != nil {
		for _, item := range s.Faqs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Impression != nil {
		if err := s.Impression.Validate(); err != nil {
			return err
		}
	}
	if s.Questions != nil {
		for _, item := range s.Questions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
