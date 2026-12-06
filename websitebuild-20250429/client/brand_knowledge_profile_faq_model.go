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
	// The answer to the FAQ question.
	//
	// example:
	//
	// Implementation services can be provided within the agreed scope
	Answer *string `json:"Answer,omitempty" xml:"Answer,omitempty"`
	// The text of the FAQ question.
	//
	// example:
	//
	// Are implementation services provided?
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
