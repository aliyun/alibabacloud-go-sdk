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
	SetWebsiteId(v string) *ContentPlanTopic
	GetWebsiteId() *string
	SetWebsiteStatus(v string) *ContentPlanTopic
	GetWebsiteStatus() *string
	SetWritingDirection(v string) *ContentPlanTopic
	GetWritingDirection() *string
}

type ContentPlanTopic struct {
	// The session ID for article generation.
	//
	// example:
	//
	// conv_8a2b3c
	ArticleConversationId *string `json:"ArticleConversationId,omitempty" xml:"ArticleConversationId,omitempty"`
	// The ID of the generated article.
	//
	// example:
	//
	// art_9f2k3d
	ArticleId *string `json:"ArticleId,omitempty" xml:"ArticleId,omitempty"`
	// The status of the associated article. Valid values: DRAFT, PUBLISHED, and PUBLISH_FAILED. This field is empty if no article is generated.
	//
	// example:
	//
	// PUBLISHED
	ArticleStatus *string `json:"ArticleStatus,omitempty" xml:"ArticleStatus,omitempty"`
	// The delivery mode inherited from the plan. Valid values: SOCIAL, WEBSITE, and BOTH. Historical and unplanned manual entries default to SOCIAL.
	//
	// example:
	//
	// BOTH
	DeliveryMode *string `json:"DeliveryMode,omitempty" xml:"DeliveryMode,omitempty"`
	// The GEO diagnostic references.
	DiagnosisReferences []*string `json:"DiagnosisReferences,omitempty" xml:"DiagnosisReferences,omitempty" type:"Repeated"`
	// The content direction.
	//
	// example:
	//
	// Introduction to product capabilities
	Direction *string `json:"Direction,omitempty" xml:"Direction,omitempty"`
	// The reason for execution failure.
	//
	// example:
	//
	// Article generation failed. Try again later
	FailReason *string `json:"FailReason,omitempty" xml:"FailReason,omitempty"`
	// Specifies whether user action is still required. Ignored or successful channels are not counted as pending tasks.
	NeedsAttention *bool `json:"NeedsAttention,omitempty" xml:"NeedsAttention,omitempty"`
	// The origin type. Valid values: PLAN for full-term plans and MANUAL for manual scheduling.
	//
	// example:
	//
	// PLAN
	OriginType *string `json:"OriginType,omitempty" xml:"OriginType,omitempty"`
	// The content plan ID.
	//
	// example:
	//
	// plan_3f7a1c2e9b7d4a5f8c0e1d2b3a4c5d6e
	PlanId *string `json:"PlanId,omitempty" xml:"PlanId,omitempty"`
	// The workspace ID, which refers to the appWorkspaceId for GEO workspaces of the brand marketing type.
	//
	// example:
	//
	// d4e5f60718293a4b5c6d7e8f90a1b2c3
	ProjectId *string `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The topic rationale.
	//
	// example:
	//
	// Users show high interest in the capabilities of AI website building products, making it a suitable entry point for brand awareness
	Rationale *string `json:"Rationale,omitempty" xml:"Rationale,omitempty"`
	// The recommended publishing channels.
	RecommendedChannels []*string `json:"RecommendedChannels,omitempty" xml:"RecommendedChannels,omitempty" type:"Repeated"`
	// The scheduled publish date in the yyyy-MM-dd format.
	//
	// example:
	//
	// 2026-10-12
	ScheduledAt *string `json:"ScheduledAt,omitempty" xml:"ScheduledAt,omitempty"`
	// The reason for skipping.
	//
	// example:
	//
	// This topic is a duplicate of a published article and has been skipped
	SkipReason *string `json:"SkipReason,omitempty" xml:"SkipReason,omitempty"`
	// The social media delivery status. Valid values: PENDING, RUNNING, FAILED, SUCCESS, and IGNORED. This field is empty if no record exists. Platform drafts are not considered successful.
	//
	// example:
	//
	// PENDING
	SocialStatus *string `json:"SocialStatus,omitempty" xml:"SocialStatus,omitempty"`
	// The topic status.
	//
	// example:
	//
	// PENDING
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The content title.
	//
	// example:
	//
	// Core capabilities of the Wanxiaozhi AI website builder
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
	// The topic ID.
	//
	// example:
	//
	// topic_3f7a1c2e9b7d4a5f8c0e1d2b3a4c5d6e
	TopicId *string `json:"TopicId,omitempty" xml:"TopicId,omitempty"`
	// The channel draft ID bound to the website delivery. This field is empty if no draft is created or no record exists.
	//
	// example:
	//
	// draft_example001
	WebsiteDraftId *string `json:"WebsiteDraftId,omitempty" xml:"WebsiteDraftId,omitempty"`
	// The website target ID for the entry. If delivery exists, the bound website is used. If no article is generated, the plan configuration is inherited.
	//
	// example:
	//
	// WS20261126000000000001
	WebsiteId *string `json:"WebsiteId,omitempty" xml:"WebsiteId,omitempty"`
	// The website delivery status. Valid values: PENDING, RUNNING, UNKNOWN, FAILED, SUCCESS, and IGNORED. This field is empty if no record exists.
	//
	// example:
	//
	// SUCCESS
	WebsiteStatus *string `json:"WebsiteStatus,omitempty" xml:"WebsiteStatus,omitempty"`
	// The writing direction, which describes only the structure and perspective.
	//
	// example:
	//
	// Start with an overview of the product positioning, introduce the core capabilities in bullet points, and conclude with applicable scenarios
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
