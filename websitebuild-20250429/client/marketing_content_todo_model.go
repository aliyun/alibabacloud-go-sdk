// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMarketingContentTodo interface {
	dara.Model
	String() string
	GoString() string
	SetArticleId(v string) *MarketingContentTodo
	GetArticleId() *string
	SetConversationId(v string) *MarketingContentTodo
	GetConversationId() *string
	SetPlanId(v string) *MarketingContentTodo
	GetPlanId() *string
	SetProjectId(v string) *MarketingContentTodo
	GetProjectId() *string
	SetReason(v string) *MarketingContentTodo
	GetReason() *string
	SetScheduledAt(v string) *MarketingContentTodo
	GetScheduledAt() *string
	SetSocialStatus(v string) *MarketingContentTodo
	GetSocialStatus() *string
	SetTitle(v string) *MarketingContentTodo
	GetTitle() *string
	SetTopicId(v string) *MarketingContentTodo
	GetTopicId() *string
	SetWebsiteStatus(v string) *MarketingContentTodo
	GetWebsiteStatus() *string
}

type MarketingContentTodo struct {
	// example:
	//
	// article_example001
	ArticleId *string `json:"ArticleId,omitempty" xml:"ArticleId,omitempty"`
	// example:
	//
	// conversation_example001
	ConversationId *string `json:"ConversationId,omitempty" xml:"ConversationId,omitempty"`
	// example:
	//
	// plan_example001
	PlanId *string `json:"PlanId,omitempty" xml:"PlanId,omitempty"`
	// example:
	//
	// AW20261126000000000001
	ProjectId *string `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// example:
	//
	// WEBSITE_PUBLISH_FAILED
	Reason *string `json:"Reason,omitempty" xml:"Reason,omitempty"`
	// example:
	//
	// 2026-11-26
	ScheduledAt *string `json:"ScheduledAt,omitempty" xml:"ScheduledAt,omitempty"`
	// example:
	//
	// PENDING
	SocialStatus *string `json:"SocialStatus,omitempty" xml:"SocialStatus,omitempty"`
	// example:
	//
	// 关于示例科技
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
	// example:
	//
	// topic_example001
	TopicId *string `json:"TopicId,omitempty" xml:"TopicId,omitempty"`
	// example:
	//
	// SUCCESS
	WebsiteStatus *string `json:"WebsiteStatus,omitempty" xml:"WebsiteStatus,omitempty"`
}

func (s MarketingContentTodo) String() string {
	return dara.Prettify(s)
}

func (s MarketingContentTodo) GoString() string {
	return s.String()
}

func (s *MarketingContentTodo) GetArticleId() *string {
	return s.ArticleId
}

func (s *MarketingContentTodo) GetConversationId() *string {
	return s.ConversationId
}

func (s *MarketingContentTodo) GetPlanId() *string {
	return s.PlanId
}

func (s *MarketingContentTodo) GetProjectId() *string {
	return s.ProjectId
}

func (s *MarketingContentTodo) GetReason() *string {
	return s.Reason
}

func (s *MarketingContentTodo) GetScheduledAt() *string {
	return s.ScheduledAt
}

func (s *MarketingContentTodo) GetSocialStatus() *string {
	return s.SocialStatus
}

func (s *MarketingContentTodo) GetTitle() *string {
	return s.Title
}

func (s *MarketingContentTodo) GetTopicId() *string {
	return s.TopicId
}

func (s *MarketingContentTodo) GetWebsiteStatus() *string {
	return s.WebsiteStatus
}

func (s *MarketingContentTodo) SetArticleId(v string) *MarketingContentTodo {
	s.ArticleId = &v
	return s
}

func (s *MarketingContentTodo) SetConversationId(v string) *MarketingContentTodo {
	s.ConversationId = &v
	return s
}

func (s *MarketingContentTodo) SetPlanId(v string) *MarketingContentTodo {
	s.PlanId = &v
	return s
}

func (s *MarketingContentTodo) SetProjectId(v string) *MarketingContentTodo {
	s.ProjectId = &v
	return s
}

func (s *MarketingContentTodo) SetReason(v string) *MarketingContentTodo {
	s.Reason = &v
	return s
}

func (s *MarketingContentTodo) SetScheduledAt(v string) *MarketingContentTodo {
	s.ScheduledAt = &v
	return s
}

func (s *MarketingContentTodo) SetSocialStatus(v string) *MarketingContentTodo {
	s.SocialStatus = &v
	return s
}

func (s *MarketingContentTodo) SetTitle(v string) *MarketingContentTodo {
	s.Title = &v
	return s
}

func (s *MarketingContentTodo) SetTopicId(v string) *MarketingContentTodo {
	s.TopicId = &v
	return s
}

func (s *MarketingContentTodo) SetWebsiteStatus(v string) *MarketingContentTodo {
	s.WebsiteStatus = &v
	return s
}

func (s *MarketingContentTodo) Validate() error {
	return dara.Validate(s)
}
