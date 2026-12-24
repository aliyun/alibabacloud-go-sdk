// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBrandKnowledgeProfileFaq interface {
	dara.Model
	String() string
	GoString() string
	SetAnswer(v string) *BrandKnowledgeProfileFaq
	GetAnswer() *string
	SetQuestion(v string) *BrandKnowledgeProfileFaq
	GetQuestion() *string
}

type BrandKnowledgeProfileFaq struct {
	// example:
	//
	// 可按约定范围提供实施服务。
	Answer *string `json:"Answer,omitempty" xml:"Answer,omitempty"`
	// example:
	//
	// 是否提供实施服务？
	Question *string `json:"Question,omitempty" xml:"Question,omitempty"`
}

func (s BrandKnowledgeProfileFaq) String() string {
	return dara.Prettify(s)
}

func (s BrandKnowledgeProfileFaq) GoString() string {
	return s.String()
}

func (s *BrandKnowledgeProfileFaq) GetAnswer() *string {
	return s.Answer
}

func (s *BrandKnowledgeProfileFaq) GetQuestion() *string {
	return s.Question
}

func (s *BrandKnowledgeProfileFaq) SetAnswer(v string) *BrandKnowledgeProfileFaq {
	s.Answer = &v
	return s
}

func (s *BrandKnowledgeProfileFaq) SetQuestion(v string) *BrandKnowledgeProfileFaq {
	s.Question = &v
	return s
}

func (s *BrandKnowledgeProfileFaq) Validate() error {
	return dara.Validate(s)
}
