// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBrandKnowledgeQuestion interface {
	dara.Model
	String() string
	GoString() string
	SetPrompt(v string) *BrandKnowledgeQuestion
	GetPrompt() *string
	SetPurpose(v string) *BrandKnowledgeQuestion
	GetPurpose() *string
	SetQuestionType(v string) *BrandKnowledgeQuestion
	GetQuestionType() *string
	SetTopic(v string) *BrandKnowledgeQuestion
	GetTopic() *string
}

type BrandKnowledgeQuestion struct {
	// example:
	//
	// 企业软件如何选型？
	Prompt *string `json:"Prompt,omitempty" xml:"Prompt,omitempty"`
	// example:
	//
	// NORMAL
	Purpose *string `json:"Purpose,omitempty" xml:"Purpose,omitempty"`
	// example:
	//
	// product_comparison
	QuestionType *string `json:"QuestionType,omitempty" xml:"QuestionType,omitempty"`
	// example:
	//
	// 产品选择
	Topic *string `json:"Topic,omitempty" xml:"Topic,omitempty"`
}

func (s BrandKnowledgeQuestion) String() string {
	return dara.Prettify(s)
}

func (s BrandKnowledgeQuestion) GoString() string {
	return s.String()
}

func (s *BrandKnowledgeQuestion) GetPrompt() *string {
	return s.Prompt
}

func (s *BrandKnowledgeQuestion) GetPurpose() *string {
	return s.Purpose
}

func (s *BrandKnowledgeQuestion) GetQuestionType() *string {
	return s.QuestionType
}

func (s *BrandKnowledgeQuestion) GetTopic() *string {
	return s.Topic
}

func (s *BrandKnowledgeQuestion) SetPrompt(v string) *BrandKnowledgeQuestion {
	s.Prompt = &v
	return s
}

func (s *BrandKnowledgeQuestion) SetPurpose(v string) *BrandKnowledgeQuestion {
	s.Purpose = &v
	return s
}

func (s *BrandKnowledgeQuestion) SetQuestionType(v string) *BrandKnowledgeQuestion {
	s.QuestionType = &v
	return s
}

func (s *BrandKnowledgeQuestion) SetTopic(v string) *BrandKnowledgeQuestion {
	s.Topic = &v
	return s
}

func (s *BrandKnowledgeQuestion) Validate() error {
	return dara.Validate(s)
}
