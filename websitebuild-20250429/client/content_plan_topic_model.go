// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iContentPlanTopic interface {
	dara.Model
	String() string
	GoString() string
	SetArticleConversationId(v string) *ContentPlanTopic
	GetArticleConversationId() *string
	SetArticleId(v string) *ContentPlanTopic
	GetArticleId() *string
	SetArticleStatus(v string) *ContentPlanTopic
	GetArticleStatus() *string
	SetDeliveryMode(v string) *ContentPlanTopic
	GetDeliveryMode() *string
	SetDiagnosisReferences(v []*string) *ContentPlanTopic
	GetDiagnosisReferences() []*string
	SetDirection(v string) *ContentPlanTopic
	GetDirection() *string
	SetFailReason(v string) *ContentPlanTopic
	GetFailReason() *string
	SetNeedsAttention(v bool) *ContentPlanTopic
	GetNeedsAttention() *bool
	SetOriginType(v string) *ContentPlanTopic
	GetOriginType() *string
	SetPlanId(v string) *ContentPlanTopic
	GetPlanId() *string
	SetPlannedWebsiteId(v string) *ContentPlanTopic
	GetPlannedWebsiteId() *string
	SetProjectId(v string) *ContentPlanTopic
	GetProjectId() *string
	SetRationale(v string) *ContentPlanTopic
	GetRationale() *string
	SetRecommendedChannels(v []*string) *ContentPlanTopic
	GetRecommendedChannels() []*string
	SetScheduledAt(v string) *ContentPlanTopic
	GetScheduledAt() *string
	SetSkipReason(v string) *ContentPlanTopic
	GetSkipReason() *string
	SetSocialStatus(v string) *ContentPlanTopic
	GetSocialStatus() *string
	SetStatus(v string) *ContentPlanTopic
	GetStatus() *string
	SetTitle(v string) *ContentPlanTopic
	GetTitle() *string
	SetTopicId(v string) *ContentPlanTopic
	GetTopicId() *string
	SetWebsiteDraftId(v string) *ContentPlanTopic
	GetWebsiteDraftId() *string
	SetWebsiteDraftVersion(v int64) *ContentPlanTopic
	GetWebsiteDraftVersion() *int64
	SetWebsiteId(v string) *ContentPlanTopic
	GetWebsiteId() *string
	SetWebsiteStatus(v string) *ContentPlanTopic
	GetWebsiteStatus() *string
	SetWritingDirection(v string) *ContentPlanTopic
	GetWritingDirection() *string
}

type ContentPlanTopic struct {
	ArticleConversationId *string `json:"ArticleConversationId,omitempty" xml:"ArticleConversationId,omitempty"`
	ArticleId             *string `json:"ArticleId,omitempty" xml:"ArticleId,omitempty"`
	ArticleStatus         *string `json:"ArticleStatus,omitempty" xml:"ArticleStatus,omitempty"`
	// example:
	//
	// BOTH
	DeliveryMode        *string   `json:"DeliveryMode,omitempty" xml:"DeliveryMode,omitempty"`
	DiagnosisReferences []*string `json:"DiagnosisReferences,omitempty" xml:"DiagnosisReferences,omitempty" type:"Repeated"`
	Direction           *string   `json:"Direction,omitempty" xml:"Direction,omitempty"`
	FailReason          *string   `json:"FailReason,omitempty" xml:"FailReason,omitempty"`
	NeedsAttention      *bool     `json:"NeedsAttention,omitempty" xml:"NeedsAttention,omitempty"`
	// example:
	//
	// PLAN
	OriginType *string `json:"OriginType,omitempty" xml:"OriginType,omitempty"`
	PlanId     *string `json:"PlanId,omitempty" xml:"PlanId,omitempty"`
	// example:
	//
	// WS20261126000000000002
	PlannedWebsiteId    *string   `json:"PlannedWebsiteId,omitempty" xml:"PlannedWebsiteId,omitempty"`
	ProjectId           *string   `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	Rationale           *string   `json:"Rationale,omitempty" xml:"Rationale,omitempty"`
	RecommendedChannels []*string `json:"RecommendedChannels,omitempty" xml:"RecommendedChannels,omitempty" type:"Repeated"`
	ScheduledAt         *string   `json:"ScheduledAt,omitempty" xml:"ScheduledAt,omitempty"`
	SkipReason          *string   `json:"SkipReason,omitempty" xml:"SkipReason,omitempty"`
	// example:
	//
	// PENDING
	SocialStatus *string `json:"SocialStatus,omitempty" xml:"SocialStatus,omitempty"`
	Status       *string `json:"Status,omitempty" xml:"Status,omitempty"`
	Title        *string `json:"Title,omitempty" xml:"Title,omitempty"`
	TopicId      *string `json:"TopicId,omitempty" xml:"TopicId,omitempty"`
	// example:
	//
	// draft_example001
	WebsiteDraftId *string `json:"WebsiteDraftId,omitempty" xml:"WebsiteDraftId,omitempty"`
	// example:
	//
	// 1
	WebsiteDraftVersion *int64 `json:"WebsiteDraftVersion,omitempty" xml:"WebsiteDraftVersion,omitempty"`
	// example:
	//
	// WS20261126000000000001
	WebsiteId *string `json:"WebsiteId,omitempty" xml:"WebsiteId,omitempty"`
	// example:
	//
	// SUCCESS
	WebsiteStatus    *string `json:"WebsiteStatus,omitempty" xml:"WebsiteStatus,omitempty"`
	WritingDirection *string `json:"WritingDirection,omitempty" xml:"WritingDirection,omitempty"`
}

func (s ContentPlanTopic) String() string {
	return dara.Prettify(s)
}

func (s ContentPlanTopic) GoString() string {
	return s.String()
}

func (s *ContentPlanTopic) GetArticleConversationId() *string {
	return s.ArticleConversationId
}

func (s *ContentPlanTopic) GetArticleId() *string {
	return s.ArticleId
}

func (s *ContentPlanTopic) GetArticleStatus() *string {
	return s.ArticleStatus
}

func (s *ContentPlanTopic) GetDeliveryMode() *string {
	return s.DeliveryMode
}

func (s *ContentPlanTopic) GetDiagnosisReferences() []*string {
	return s.DiagnosisReferences
}

func (s *ContentPlanTopic) GetDirection() *string {
	return s.Direction
}

func (s *ContentPlanTopic) GetFailReason() *string {
	return s.FailReason
}

func (s *ContentPlanTopic) GetNeedsAttention() *bool {
	return s.NeedsAttention
}

func (s *ContentPlanTopic) GetOriginType() *string {
	return s.OriginType
}

func (s *ContentPlanTopic) GetPlanId() *string {
	return s.PlanId
}

func (s *ContentPlanTopic) GetPlannedWebsiteId() *string {
	return s.PlannedWebsiteId
}

func (s *ContentPlanTopic) GetProjectId() *string {
	return s.ProjectId
}

func (s *ContentPlanTopic) GetRationale() *string {
	return s.Rationale
}

func (s *ContentPlanTopic) GetRecommendedChannels() []*string {
	return s.RecommendedChannels
}

func (s *ContentPlanTopic) GetScheduledAt() *string {
	return s.ScheduledAt
}

func (s *ContentPlanTopic) GetSkipReason() *string {
	return s.SkipReason
}

func (s *ContentPlanTopic) GetSocialStatus() *string {
	return s.SocialStatus
}

func (s *ContentPlanTopic) GetStatus() *string {
	return s.Status
}

func (s *ContentPlanTopic) GetTitle() *string {
	return s.Title
}

func (s *ContentPlanTopic) GetTopicId() *string {
	return s.TopicId
}

func (s *ContentPlanTopic) GetWebsiteDraftId() *string {
	return s.WebsiteDraftId
}

func (s *ContentPlanTopic) GetWebsiteDraftVersion() *int64 {
	return s.WebsiteDraftVersion
}

func (s *ContentPlanTopic) GetWebsiteId() *string {
	return s.WebsiteId
}

func (s *ContentPlanTopic) GetWebsiteStatus() *string {
	return s.WebsiteStatus
}

func (s *ContentPlanTopic) GetWritingDirection() *string {
	return s.WritingDirection
}

func (s *ContentPlanTopic) SetArticleConversationId(v string) *ContentPlanTopic {
	s.ArticleConversationId = &v
	return s
}

func (s *ContentPlanTopic) SetArticleId(v string) *ContentPlanTopic {
	s.ArticleId = &v
	return s
}

func (s *ContentPlanTopic) SetArticleStatus(v string) *ContentPlanTopic {
	s.ArticleStatus = &v
	return s
}

func (s *ContentPlanTopic) SetDeliveryMode(v string) *ContentPlanTopic {
	s.DeliveryMode = &v
	return s
}

func (s *ContentPlanTopic) SetDiagnosisReferences(v []*string) *ContentPlanTopic {
	s.DiagnosisReferences = v
	return s
}

func (s *ContentPlanTopic) SetDirection(v string) *ContentPlanTopic {
	s.Direction = &v
	return s
}

func (s *ContentPlanTopic) SetFailReason(v string) *ContentPlanTopic {
	s.FailReason = &v
	return s
}

func (s *ContentPlanTopic) SetNeedsAttention(v bool) *ContentPlanTopic {
	s.NeedsAttention = &v
	return s
}

func (s *ContentPlanTopic) SetOriginType(v string) *ContentPlanTopic {
	s.OriginType = &v
	return s
}

func (s *ContentPlanTopic) SetPlanId(v string) *ContentPlanTopic {
	s.PlanId = &v
	return s
}

func (s *ContentPlanTopic) SetPlannedWebsiteId(v string) *ContentPlanTopic {
	s.PlannedWebsiteId = &v
	return s
}

func (s *ContentPlanTopic) SetProjectId(v string) *ContentPlanTopic {
	s.ProjectId = &v
	return s
}

func (s *ContentPlanTopic) SetRationale(v string) *ContentPlanTopic {
	s.Rationale = &v
	return s
}

func (s *ContentPlanTopic) SetRecommendedChannels(v []*string) *ContentPlanTopic {
	s.RecommendedChannels = v
	return s
}

func (s *ContentPlanTopic) SetScheduledAt(v string) *ContentPlanTopic {
	s.ScheduledAt = &v
	return s
}

func (s *ContentPlanTopic) SetSkipReason(v string) *ContentPlanTopic {
	s.SkipReason = &v
	return s
}

func (s *ContentPlanTopic) SetSocialStatus(v string) *ContentPlanTopic {
	s.SocialStatus = &v
	return s
}

func (s *ContentPlanTopic) SetStatus(v string) *ContentPlanTopic {
	s.Status = &v
	return s
}

func (s *ContentPlanTopic) SetTitle(v string) *ContentPlanTopic {
	s.Title = &v
	return s
}

func (s *ContentPlanTopic) SetTopicId(v string) *ContentPlanTopic {
	s.TopicId = &v
	return s
}

func (s *ContentPlanTopic) SetWebsiteDraftId(v string) *ContentPlanTopic {
	s.WebsiteDraftId = &v
	return s
}

func (s *ContentPlanTopic) SetWebsiteDraftVersion(v int64) *ContentPlanTopic {
	s.WebsiteDraftVersion = &v
	return s
}

func (s *ContentPlanTopic) SetWebsiteId(v string) *ContentPlanTopic {
	s.WebsiteId = &v
	return s
}

func (s *ContentPlanTopic) SetWebsiteStatus(v string) *ContentPlanTopic {
	s.WebsiteStatus = &v
	return s
}

func (s *ContentPlanTopic) SetWritingDirection(v string) *ContentPlanTopic {
	s.WritingDirection = &v
	return s
}

func (s *ContentPlanTopic) Validate() error {
	return dara.Validate(s)
}
