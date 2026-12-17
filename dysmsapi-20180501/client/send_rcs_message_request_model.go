// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendRcsMessageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentId(v string) *SendRcsMessageRequest
	GetAgentId() *string
	SetContent(v *SendRcsMessageRequestContent) *SendRcsMessageRequest
	GetContent() *SendRcsMessageRequestContent
	SetExtra(v string) *SendRcsMessageRequest
	GetExtra() *string
	SetRecipient(v string) *SendRcsMessageRequest
	GetRecipient() *string
}

type SendRcsMessageRequest struct {
	// example:
	//
	// demo-agent
	AgentId *string                       `json:"AgentId,omitempty" xml:"AgentId,omitempty"`
	Content *SendRcsMessageRequestContent `json:"Content,omitempty" xml:"Content,omitempty" type:"Struct"`
	// example:
	//
	// APPT-001
	Extra *string `json:"Extra,omitempty" xml:"Extra,omitempty"`
	// example:
	//
	// +12025550123
	Recipient *string `json:"Recipient,omitempty" xml:"Recipient,omitempty"`
}

func (s SendRcsMessageRequest) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequest) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequest) GetAgentId() *string {
	return s.AgentId
}

func (s *SendRcsMessageRequest) GetContent() *SendRcsMessageRequestContent {
	return s.Content
}

func (s *SendRcsMessageRequest) GetExtra() *string {
	return s.Extra
}

func (s *SendRcsMessageRequest) GetRecipient() *string {
	return s.Recipient
}

func (s *SendRcsMessageRequest) SetAgentId(v string) *SendRcsMessageRequest {
	s.AgentId = &v
	return s
}

func (s *SendRcsMessageRequest) SetContent(v *SendRcsMessageRequestContent) *SendRcsMessageRequest {
	s.Content = v
	return s
}

func (s *SendRcsMessageRequest) SetExtra(v string) *SendRcsMessageRequest {
	s.Extra = &v
	return s
}

func (s *SendRcsMessageRequest) SetRecipient(v string) *SendRcsMessageRequest {
	s.Recipient = &v
	return s
}

func (s *SendRcsMessageRequest) Validate() error {
	if s.Content != nil {
		if err := s.Content.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SendRcsMessageRequestContent struct {
	Media       *SendRcsMessageRequestContentMedia         `json:"Media,omitempty" xml:"Media,omitempty" type:"Struct"`
	RichCard    *SendRcsMessageRequestContentRichCard      `json:"RichCard,omitempty" xml:"RichCard,omitempty" type:"Struct"`
	Suggestions []*SendRcsMessageRequestContentSuggestions `json:"Suggestions,omitempty" xml:"Suggestions,omitempty" type:"Repeated"`
	// example:
	//
	// 您的预约时间为明天上午10点，请确认是否到店。
	Text *string `json:"Text,omitempty" xml:"Text,omitempty"`
	// example:
	//
	// TEXT
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s SendRcsMessageRequestContent) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContent) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContent) GetMedia() *SendRcsMessageRequestContentMedia {
	return s.Media
}

func (s *SendRcsMessageRequestContent) GetRichCard() *SendRcsMessageRequestContentRichCard {
	return s.RichCard
}

func (s *SendRcsMessageRequestContent) GetSuggestions() []*SendRcsMessageRequestContentSuggestions {
	return s.Suggestions
}

func (s *SendRcsMessageRequestContent) GetText() *string {
	return s.Text
}

func (s *SendRcsMessageRequestContent) GetType() *string {
	return s.Type
}

func (s *SendRcsMessageRequestContent) SetMedia(v *SendRcsMessageRequestContentMedia) *SendRcsMessageRequestContent {
	s.Media = v
	return s
}

func (s *SendRcsMessageRequestContent) SetRichCard(v *SendRcsMessageRequestContentRichCard) *SendRcsMessageRequestContent {
	s.RichCard = v
	return s
}

func (s *SendRcsMessageRequestContent) SetSuggestions(v []*SendRcsMessageRequestContentSuggestions) *SendRcsMessageRequestContent {
	s.Suggestions = v
	return s
}

func (s *SendRcsMessageRequestContent) SetText(v string) *SendRcsMessageRequestContent {
	s.Text = &v
	return s
}

func (s *SendRcsMessageRequestContent) SetType(v string) *SendRcsMessageRequestContent {
	s.Type = &v
	return s
}

func (s *SendRcsMessageRequestContent) Validate() error {
	if s.Media != nil {
		if err := s.Media.Validate(); err != nil {
			return err
		}
	}
	if s.RichCard != nil {
		if err := s.RichCard.Validate(); err != nil {
			return err
		}
	}
	if s.Suggestions != nil {
		for _, item := range s.Suggestions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SendRcsMessageRequestContentMedia struct {
	ContentInfo *SendRcsMessageRequestContentMediaContentInfo `json:"ContentInfo,omitempty" xml:"ContentInfo,omitempty" type:"Struct"`
	Height      *string                                       `json:"Height,omitempty" xml:"Height,omitempty"`
}

func (s SendRcsMessageRequestContentMedia) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentMedia) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentMedia) GetContentInfo() *SendRcsMessageRequestContentMediaContentInfo {
	return s.ContentInfo
}

func (s *SendRcsMessageRequestContentMedia) GetHeight() *string {
	return s.Height
}

func (s *SendRcsMessageRequestContentMedia) SetContentInfo(v *SendRcsMessageRequestContentMediaContentInfo) *SendRcsMessageRequestContentMedia {
	s.ContentInfo = v
	return s
}

func (s *SendRcsMessageRequestContentMedia) SetHeight(v string) *SendRcsMessageRequestContentMedia {
	s.Height = &v
	return s
}

func (s *SendRcsMessageRequestContentMedia) Validate() error {
	if s.ContentInfo != nil {
		if err := s.ContentInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SendRcsMessageRequestContentMediaContentInfo struct {
	// example:
	//
	// https://example.com/media/appointment.jpg
	FileUrl *string `json:"FileUrl,omitempty" xml:"FileUrl,omitempty"`
	// example:
	//
	// https://example.com/media/appointment-thumb.jpg
	ThumbnailUrl *string `json:"ThumbnailUrl,omitempty" xml:"ThumbnailUrl,omitempty"`
}

func (s SendRcsMessageRequestContentMediaContentInfo) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentMediaContentInfo) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentMediaContentInfo) GetFileUrl() *string {
	return s.FileUrl
}

func (s *SendRcsMessageRequestContentMediaContentInfo) GetThumbnailUrl() *string {
	return s.ThumbnailUrl
}

func (s *SendRcsMessageRequestContentMediaContentInfo) SetFileUrl(v string) *SendRcsMessageRequestContentMediaContentInfo {
	s.FileUrl = &v
	return s
}

func (s *SendRcsMessageRequestContentMediaContentInfo) SetThumbnailUrl(v string) *SendRcsMessageRequestContentMediaContentInfo {
	s.ThumbnailUrl = &v
	return s
}

func (s *SendRcsMessageRequestContentMediaContentInfo) Validate() error {
	return dara.Validate(s)
}

type SendRcsMessageRequestContentRichCard struct {
	CarouselCard   *SendRcsMessageRequestContentRichCardCarouselCard   `json:"CarouselCard,omitempty" xml:"CarouselCard,omitempty" type:"Struct"`
	StandaloneCard *SendRcsMessageRequestContentRichCardStandaloneCard `json:"StandaloneCard,omitempty" xml:"StandaloneCard,omitempty" type:"Struct"`
}

func (s SendRcsMessageRequestContentRichCard) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentRichCard) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentRichCard) GetCarouselCard() *SendRcsMessageRequestContentRichCardCarouselCard {
	return s.CarouselCard
}

func (s *SendRcsMessageRequestContentRichCard) GetStandaloneCard() *SendRcsMessageRequestContentRichCardStandaloneCard {
	return s.StandaloneCard
}

func (s *SendRcsMessageRequestContentRichCard) SetCarouselCard(v *SendRcsMessageRequestContentRichCardCarouselCard) *SendRcsMessageRequestContentRichCard {
	s.CarouselCard = v
	return s
}

func (s *SendRcsMessageRequestContentRichCard) SetStandaloneCard(v *SendRcsMessageRequestContentRichCardStandaloneCard) *SendRcsMessageRequestContentRichCard {
	s.StandaloneCard = v
	return s
}

func (s *SendRcsMessageRequestContentRichCard) Validate() error {
	if s.CarouselCard != nil {
		if err := s.CarouselCard.Validate(); err != nil {
			return err
		}
	}
	if s.StandaloneCard != nil {
		if err := s.StandaloneCard.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SendRcsMessageRequestContentRichCardCarouselCard struct {
	CardContents []*SendRcsMessageRequestContentRichCardCarouselCardCardContents `json:"CardContents,omitempty" xml:"CardContents,omitempty" type:"Repeated"`
	// example:
	//
	// MEDIUM
	CardWidth *string `json:"CardWidth,omitempty" xml:"CardWidth,omitempty"`
}

func (s SendRcsMessageRequestContentRichCardCarouselCard) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentRichCardCarouselCard) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentRichCardCarouselCard) GetCardContents() []*SendRcsMessageRequestContentRichCardCarouselCardCardContents {
	return s.CardContents
}

func (s *SendRcsMessageRequestContentRichCardCarouselCard) GetCardWidth() *string {
	return s.CardWidth
}

func (s *SendRcsMessageRequestContentRichCardCarouselCard) SetCardContents(v []*SendRcsMessageRequestContentRichCardCarouselCardCardContents) *SendRcsMessageRequestContentRichCardCarouselCard {
	s.CardContents = v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCard) SetCardWidth(v string) *SendRcsMessageRequestContentRichCardCarouselCard {
	s.CardWidth = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCard) Validate() error {
	if s.CardContents != nil {
		for _, item := range s.CardContents {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SendRcsMessageRequestContentRichCardCarouselCardCardContents struct {
	// example:
	//
	// 请提前十分钟到店。
	Description *string                                                                    `json:"Description,omitempty" xml:"Description,omitempty"`
	Media       *SendRcsMessageRequestContentRichCardCarouselCardCardContentsMedia         `json:"Media,omitempty" xml:"Media,omitempty" type:"Struct"`
	Suggestions []*SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestions `json:"Suggestions,omitempty" xml:"Suggestions,omitempty" type:"Repeated"`
	// example:
	//
	// 预约提醒
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s SendRcsMessageRequestContentRichCardCarouselCardCardContents) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentRichCardCarouselCardCardContents) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContents) GetDescription() *string {
	return s.Description
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContents) GetMedia() *SendRcsMessageRequestContentRichCardCarouselCardCardContentsMedia {
	return s.Media
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContents) GetSuggestions() []*SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestions {
	return s.Suggestions
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContents) GetTitle() *string {
	return s.Title
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContents) SetDescription(v string) *SendRcsMessageRequestContentRichCardCarouselCardCardContents {
	s.Description = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContents) SetMedia(v *SendRcsMessageRequestContentRichCardCarouselCardCardContentsMedia) *SendRcsMessageRequestContentRichCardCarouselCardCardContents {
	s.Media = v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContents) SetSuggestions(v []*SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestions) *SendRcsMessageRequestContentRichCardCarouselCardCardContents {
	s.Suggestions = v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContents) SetTitle(v string) *SendRcsMessageRequestContentRichCardCarouselCardCardContents {
	s.Title = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContents) Validate() error {
	if s.Media != nil {
		if err := s.Media.Validate(); err != nil {
			return err
		}
	}
	if s.Suggestions != nil {
		for _, item := range s.Suggestions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SendRcsMessageRequestContentRichCardCarouselCardCardContentsMedia struct {
	ContentInfo *SendRcsMessageRequestContentRichCardCarouselCardCardContentsMediaContentInfo `json:"ContentInfo,omitempty" xml:"ContentInfo,omitempty" type:"Struct"`
	// example:
	//
	// MEDIUM
	Height *string `json:"Height,omitempty" xml:"Height,omitempty"`
}

func (s SendRcsMessageRequestContentRichCardCarouselCardCardContentsMedia) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentRichCardCarouselCardCardContentsMedia) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsMedia) GetContentInfo() *SendRcsMessageRequestContentRichCardCarouselCardCardContentsMediaContentInfo {
	return s.ContentInfo
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsMedia) GetHeight() *string {
	return s.Height
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsMedia) SetContentInfo(v *SendRcsMessageRequestContentRichCardCarouselCardCardContentsMediaContentInfo) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsMedia {
	s.ContentInfo = v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsMedia) SetHeight(v string) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsMedia {
	s.Height = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsMedia) Validate() error {
	if s.ContentInfo != nil {
		if err := s.ContentInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SendRcsMessageRequestContentRichCardCarouselCardCardContentsMediaContentInfo struct {
	// example:
	//
	// https://example.com/media/appointment.jpg
	FileUrl *string `json:"FileUrl,omitempty" xml:"FileUrl,omitempty"`
	// example:
	//
	// https://example.com/media/appointment-thumb.jpg
	ThumbnailUrl *string `json:"ThumbnailUrl,omitempty" xml:"ThumbnailUrl,omitempty"`
}

func (s SendRcsMessageRequestContentRichCardCarouselCardCardContentsMediaContentInfo) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentRichCardCarouselCardCardContentsMediaContentInfo) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsMediaContentInfo) GetFileUrl() *string {
	return s.FileUrl
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsMediaContentInfo) GetThumbnailUrl() *string {
	return s.ThumbnailUrl
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsMediaContentInfo) SetFileUrl(v string) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsMediaContentInfo {
	s.FileUrl = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsMediaContentInfo) SetThumbnailUrl(v string) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsMediaContentInfo {
	s.ThumbnailUrl = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsMediaContentInfo) Validate() error {
	return dara.Validate(s)
}

type SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestions struct {
	Action            *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction `json:"Action,omitempty" xml:"Action,omitempty" type:"Struct"`
	Reply             *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsReply  `json:"Reply,omitempty" xml:"Reply,omitempty" type:"Struct"`
	SuggestionDisplay *string                                                                        `json:"SuggestionDisplay,omitempty" xml:"SuggestionDisplay,omitempty"`
}

func (s SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestions) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestions) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestions) GetAction() *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction {
	return s.Action
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestions) GetReply() *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsReply {
	return s.Reply
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestions) GetSuggestionDisplay() *string {
	return s.SuggestionDisplay
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestions) SetAction(v *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestions {
	s.Action = v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestions) SetReply(v *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsReply) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestions {
	s.Reply = v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestions) SetSuggestionDisplay(v string) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestions {
	s.SuggestionDisplay = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestions) Validate() error {
	if s.Action != nil {
		if err := s.Action.Validate(); err != nil {
			return err
		}
	}
	if s.Reply != nil {
		if err := s.Reply.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction struct {
	CreateCalendarEventAction *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionCreateCalendarEventAction `json:"CreateCalendarEventAction,omitempty" xml:"CreateCalendarEventAction,omitempty" type:"Struct"`
	DialAction                *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionDialAction                `json:"DialAction,omitempty" xml:"DialAction,omitempty" type:"Struct"`
	// example:
	//
	// https://example.com/appointments/APPT-001
	FallbackUrl   *string                                                                                     `json:"FallbackUrl,omitempty" xml:"FallbackUrl,omitempty"`
	OpenUrlAction *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionOpenUrlAction `json:"OpenUrlAction,omitempty" xml:"OpenUrlAction,omitempty" type:"Struct"`
	// example:
	//
	// dmlldw==
	PostbackData        *string                `json:"PostbackData,omitempty" xml:"PostbackData,omitempty"`
	ShareLocationAction map[string]interface{} `json:"ShareLocationAction,omitempty" xml:"ShareLocationAction,omitempty"`
	// example:
	//
	// 查看预约
	Text               *string                                                                                          `json:"Text,omitempty" xml:"Text,omitempty"`
	ViewLocationAction *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionViewLocationAction `json:"ViewLocationAction,omitempty" xml:"ViewLocationAction,omitempty" type:"Struct"`
}

func (s SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction) GetCreateCalendarEventAction() *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionCreateCalendarEventAction {
	return s.CreateCalendarEventAction
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction) GetDialAction() *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionDialAction {
	return s.DialAction
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction) GetFallbackUrl() *string {
	return s.FallbackUrl
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction) GetOpenUrlAction() *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionOpenUrlAction {
	return s.OpenUrlAction
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction) GetPostbackData() *string {
	return s.PostbackData
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction) GetShareLocationAction() map[string]interface{} {
	return s.ShareLocationAction
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction) GetText() *string {
	return s.Text
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction) GetViewLocationAction() *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionViewLocationAction {
	return s.ViewLocationAction
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction) SetCreateCalendarEventAction(v *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionCreateCalendarEventAction) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction {
	s.CreateCalendarEventAction = v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction) SetDialAction(v *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionDialAction) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction {
	s.DialAction = v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction) SetFallbackUrl(v string) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction {
	s.FallbackUrl = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction) SetOpenUrlAction(v *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionOpenUrlAction) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction {
	s.OpenUrlAction = v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction) SetPostbackData(v string) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction {
	s.PostbackData = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction) SetShareLocationAction(v map[string]interface{}) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction {
	s.ShareLocationAction = v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction) SetText(v string) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction {
	s.Text = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction) SetViewLocationAction(v *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionViewLocationAction) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction {
	s.ViewLocationAction = v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsAction) Validate() error {
	if s.CreateCalendarEventAction != nil {
		if err := s.CreateCalendarEventAction.Validate(); err != nil {
			return err
		}
	}
	if s.DialAction != nil {
		if err := s.DialAction.Validate(); err != nil {
			return err
		}
	}
	if s.OpenUrlAction != nil {
		if err := s.OpenUrlAction.Validate(); err != nil {
			return err
		}
	}
	if s.ViewLocationAction != nil {
		if err := s.ViewLocationAction.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionCreateCalendarEventAction struct {
	// example:
	//
	// 请提前十分钟到店。
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// example:
	//
	// 1796094000000
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// example:
	//
	// 1796090400000
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// example:
	//
	// 到店预约
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionCreateCalendarEventAction) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionCreateCalendarEventAction) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionCreateCalendarEventAction) GetDescription() *string {
	return s.Description
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionCreateCalendarEventAction) GetEndTime() *int64 {
	return s.EndTime
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionCreateCalendarEventAction) GetStartTime() *int64 {
	return s.StartTime
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionCreateCalendarEventAction) GetTitle() *string {
	return s.Title
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionCreateCalendarEventAction) SetDescription(v string) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionCreateCalendarEventAction {
	s.Description = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionCreateCalendarEventAction) SetEndTime(v int64) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionCreateCalendarEventAction {
	s.EndTime = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionCreateCalendarEventAction) SetStartTime(v int64) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionCreateCalendarEventAction {
	s.StartTime = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionCreateCalendarEventAction) SetTitle(v string) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionCreateCalendarEventAction {
	s.Title = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionCreateCalendarEventAction) Validate() error {
	return dara.Validate(s)
}

type SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionDialAction struct {
	// example:
	//
	// +12025550124
	PhoneNumber *string `json:"PhoneNumber,omitempty" xml:"PhoneNumber,omitempty"`
}

func (s SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionDialAction) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionDialAction) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionDialAction) GetPhoneNumber() *string {
	return s.PhoneNumber
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionDialAction) SetPhoneNumber(v string) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionDialAction {
	s.PhoneNumber = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionDialAction) Validate() error {
	return dara.Validate(s)
}

type SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionOpenUrlAction struct {
	// example:
	//
	// WEBVIEW
	Application *string `json:"Application,omitempty" xml:"Application,omitempty"`
	// example:
	//
	// 预约详情
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// example:
	//
	// https://example.com/appointments/APPT-001
	Url *string `json:"Url,omitempty" xml:"Url,omitempty"`
	// example:
	//
	// HALF
	WebviewViewMode *string `json:"WebviewViewMode,omitempty" xml:"WebviewViewMode,omitempty"`
}

func (s SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionOpenUrlAction) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionOpenUrlAction) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionOpenUrlAction) GetApplication() *string {
	return s.Application
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionOpenUrlAction) GetDescription() *string {
	return s.Description
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionOpenUrlAction) GetUrl() *string {
	return s.Url
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionOpenUrlAction) GetWebviewViewMode() *string {
	return s.WebviewViewMode
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionOpenUrlAction) SetApplication(v string) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionOpenUrlAction {
	s.Application = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionOpenUrlAction) SetDescription(v string) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionOpenUrlAction {
	s.Description = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionOpenUrlAction) SetUrl(v string) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionOpenUrlAction {
	s.Url = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionOpenUrlAction) SetWebviewViewMode(v string) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionOpenUrlAction {
	s.WebviewViewMode = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionOpenUrlAction) Validate() error {
	return dara.Validate(s)
}

type SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionViewLocationAction struct {
	// example:
	//
	// 示例门店
	Label   *string                                                                                                 `json:"Label,omitempty" xml:"Label,omitempty"`
	LatLong *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionViewLocationActionLatLong `json:"LatLong,omitempty" xml:"LatLong,omitempty" type:"Struct"`
	// example:
	//
	// Marina Bay, Singapore
	Query *string `json:"Query,omitempty" xml:"Query,omitempty"`
}

func (s SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionViewLocationAction) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionViewLocationAction) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionViewLocationAction) GetLabel() *string {
	return s.Label
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionViewLocationAction) GetLatLong() *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionViewLocationActionLatLong {
	return s.LatLong
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionViewLocationAction) GetQuery() *string {
	return s.Query
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionViewLocationAction) SetLabel(v string) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionViewLocationAction {
	s.Label = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionViewLocationAction) SetLatLong(v *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionViewLocationActionLatLong) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionViewLocationAction {
	s.LatLong = v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionViewLocationAction) SetQuery(v string) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionViewLocationAction {
	s.Query = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionViewLocationAction) Validate() error {
	if s.LatLong != nil {
		if err := s.LatLong.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionViewLocationActionLatLong struct {
	// example:
	//
	// 1.2868
	Latitude *float64 `json:"Latitude,omitempty" xml:"Latitude,omitempty"`
	// example:
	//
	// 103.8545
	Longitude *float64 `json:"Longitude,omitempty" xml:"Longitude,omitempty"`
}

func (s SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionViewLocationActionLatLong) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionViewLocationActionLatLong) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionViewLocationActionLatLong) GetLatitude() *float64 {
	return s.Latitude
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionViewLocationActionLatLong) GetLongitude() *float64 {
	return s.Longitude
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionViewLocationActionLatLong) SetLatitude(v float64) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionViewLocationActionLatLong {
	s.Latitude = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionViewLocationActionLatLong) SetLongitude(v float64) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionViewLocationActionLatLong {
	s.Longitude = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsActionViewLocationActionLatLong) Validate() error {
	return dara.Validate(s)
}

type SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsReply struct {
	// example:
	//
	// Y29uZmlybQ==
	PostbackData *string `json:"PostbackData,omitempty" xml:"PostbackData,omitempty"`
	// example:
	//
	// 确认到店
	Text *string `json:"Text,omitempty" xml:"Text,omitempty"`
}

func (s SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsReply) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsReply) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsReply) GetPostbackData() *string {
	return s.PostbackData
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsReply) GetText() *string {
	return s.Text
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsReply) SetPostbackData(v string) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsReply {
	s.PostbackData = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsReply) SetText(v string) *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsReply {
	s.Text = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardCarouselCardCardContentsSuggestionsReply) Validate() error {
	return dara.Validate(s)
}

type SendRcsMessageRequestContentRichCardStandaloneCard struct {
	CardContent *SendRcsMessageRequestContentRichCardStandaloneCardCardContent `json:"CardContent,omitempty" xml:"CardContent,omitempty" type:"Struct"`
	// example:
	//
	// HORIZONTAL
	CardOrientation *string `json:"CardOrientation,omitempty" xml:"CardOrientation,omitempty"`
	// example:
	//
	// LEFT
	ThumbnailImageAlignment *string `json:"ThumbnailImageAlignment,omitempty" xml:"ThumbnailImageAlignment,omitempty"`
}

func (s SendRcsMessageRequestContentRichCardStandaloneCard) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentRichCardStandaloneCard) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCard) GetCardContent() *SendRcsMessageRequestContentRichCardStandaloneCardCardContent {
	return s.CardContent
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCard) GetCardOrientation() *string {
	return s.CardOrientation
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCard) GetThumbnailImageAlignment() *string {
	return s.ThumbnailImageAlignment
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCard) SetCardContent(v *SendRcsMessageRequestContentRichCardStandaloneCardCardContent) *SendRcsMessageRequestContentRichCardStandaloneCard {
	s.CardContent = v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCard) SetCardOrientation(v string) *SendRcsMessageRequestContentRichCardStandaloneCard {
	s.CardOrientation = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCard) SetThumbnailImageAlignment(v string) *SendRcsMessageRequestContentRichCardStandaloneCard {
	s.ThumbnailImageAlignment = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCard) Validate() error {
	if s.CardContent != nil {
		if err := s.CardContent.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SendRcsMessageRequestContentRichCardStandaloneCardCardContent struct {
	// example:
	//
	// 请提前十分钟到店。
	Description *string                                                                     `json:"Description,omitempty" xml:"Description,omitempty"`
	Media       *SendRcsMessageRequestContentRichCardStandaloneCardCardContentMedia         `json:"Media,omitempty" xml:"Media,omitempty" type:"Struct"`
	Suggestions []*SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestions `json:"Suggestions,omitempty" xml:"Suggestions,omitempty" type:"Repeated"`
	// example:
	//
	// 预约提醒
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s SendRcsMessageRequestContentRichCardStandaloneCardCardContent) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentRichCardStandaloneCardCardContent) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContent) GetDescription() *string {
	return s.Description
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContent) GetMedia() *SendRcsMessageRequestContentRichCardStandaloneCardCardContentMedia {
	return s.Media
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContent) GetSuggestions() []*SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestions {
	return s.Suggestions
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContent) GetTitle() *string {
	return s.Title
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContent) SetDescription(v string) *SendRcsMessageRequestContentRichCardStandaloneCardCardContent {
	s.Description = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContent) SetMedia(v *SendRcsMessageRequestContentRichCardStandaloneCardCardContentMedia) *SendRcsMessageRequestContentRichCardStandaloneCardCardContent {
	s.Media = v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContent) SetSuggestions(v []*SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestions) *SendRcsMessageRequestContentRichCardStandaloneCardCardContent {
	s.Suggestions = v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContent) SetTitle(v string) *SendRcsMessageRequestContentRichCardStandaloneCardCardContent {
	s.Title = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContent) Validate() error {
	if s.Media != nil {
		if err := s.Media.Validate(); err != nil {
			return err
		}
	}
	if s.Suggestions != nil {
		for _, item := range s.Suggestions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SendRcsMessageRequestContentRichCardStandaloneCardCardContentMedia struct {
	ContentInfo *SendRcsMessageRequestContentRichCardStandaloneCardCardContentMediaContentInfo `json:"ContentInfo,omitempty" xml:"ContentInfo,omitempty" type:"Struct"`
	// example:
	//
	// MEDIUM
	Height *string `json:"Height,omitempty" xml:"Height,omitempty"`
}

func (s SendRcsMessageRequestContentRichCardStandaloneCardCardContentMedia) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentRichCardStandaloneCardCardContentMedia) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentMedia) GetContentInfo() *SendRcsMessageRequestContentRichCardStandaloneCardCardContentMediaContentInfo {
	return s.ContentInfo
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentMedia) GetHeight() *string {
	return s.Height
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentMedia) SetContentInfo(v *SendRcsMessageRequestContentRichCardStandaloneCardCardContentMediaContentInfo) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentMedia {
	s.ContentInfo = v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentMedia) SetHeight(v string) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentMedia {
	s.Height = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentMedia) Validate() error {
	if s.ContentInfo != nil {
		if err := s.ContentInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SendRcsMessageRequestContentRichCardStandaloneCardCardContentMediaContentInfo struct {
	// example:
	//
	// https://example.com/media/appointment.jpg
	FileUrl *string `json:"FileUrl,omitempty" xml:"FileUrl,omitempty"`
	// example:
	//
	// https://example.com/media/appointment-thumb.jpg
	ThumbnailUrl *string `json:"ThumbnailUrl,omitempty" xml:"ThumbnailUrl,omitempty"`
}

func (s SendRcsMessageRequestContentRichCardStandaloneCardCardContentMediaContentInfo) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentRichCardStandaloneCardCardContentMediaContentInfo) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentMediaContentInfo) GetFileUrl() *string {
	return s.FileUrl
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentMediaContentInfo) GetThumbnailUrl() *string {
	return s.ThumbnailUrl
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentMediaContentInfo) SetFileUrl(v string) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentMediaContentInfo {
	s.FileUrl = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentMediaContentInfo) SetThumbnailUrl(v string) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentMediaContentInfo {
	s.ThumbnailUrl = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentMediaContentInfo) Validate() error {
	return dara.Validate(s)
}

type SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestions struct {
	Action            *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction `json:"Action,omitempty" xml:"Action,omitempty" type:"Struct"`
	Reply             *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsReply  `json:"Reply,omitempty" xml:"Reply,omitempty" type:"Struct"`
	SuggestionDisplay *string                                                                         `json:"SuggestionDisplay,omitempty" xml:"SuggestionDisplay,omitempty"`
}

func (s SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestions) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestions) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestions) GetAction() *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction {
	return s.Action
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestions) GetReply() *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsReply {
	return s.Reply
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestions) GetSuggestionDisplay() *string {
	return s.SuggestionDisplay
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestions) SetAction(v *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestions {
	s.Action = v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestions) SetReply(v *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsReply) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestions {
	s.Reply = v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestions) SetSuggestionDisplay(v string) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestions {
	s.SuggestionDisplay = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestions) Validate() error {
	if s.Action != nil {
		if err := s.Action.Validate(); err != nil {
			return err
		}
	}
	if s.Reply != nil {
		if err := s.Reply.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction struct {
	CreateCalendarEventAction *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionCreateCalendarEventAction `json:"CreateCalendarEventAction,omitempty" xml:"CreateCalendarEventAction,omitempty" type:"Struct"`
	DialAction                *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionDialAction                `json:"DialAction,omitempty" xml:"DialAction,omitempty" type:"Struct"`
	// example:
	//
	// https://example.com/appointments/APPT-001
	FallbackUrl   *string                                                                                      `json:"FallbackUrl,omitempty" xml:"FallbackUrl,omitempty"`
	OpenUrlAction *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionOpenUrlAction `json:"OpenUrlAction,omitempty" xml:"OpenUrlAction,omitempty" type:"Struct"`
	// example:
	//
	// dmlldw==
	PostbackData        *string                `json:"PostbackData,omitempty" xml:"PostbackData,omitempty"`
	ShareLocationAction map[string]interface{} `json:"ShareLocationAction,omitempty" xml:"ShareLocationAction,omitempty"`
	// example:
	//
	// 查看预约
	Text               *string                                                                                           `json:"Text,omitempty" xml:"Text,omitempty"`
	ViewLocationAction *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionViewLocationAction `json:"ViewLocationAction,omitempty" xml:"ViewLocationAction,omitempty" type:"Struct"`
}

func (s SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction) GetCreateCalendarEventAction() *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionCreateCalendarEventAction {
	return s.CreateCalendarEventAction
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction) GetDialAction() *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionDialAction {
	return s.DialAction
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction) GetFallbackUrl() *string {
	return s.FallbackUrl
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction) GetOpenUrlAction() *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionOpenUrlAction {
	return s.OpenUrlAction
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction) GetPostbackData() *string {
	return s.PostbackData
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction) GetShareLocationAction() map[string]interface{} {
	return s.ShareLocationAction
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction) GetText() *string {
	return s.Text
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction) GetViewLocationAction() *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionViewLocationAction {
	return s.ViewLocationAction
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction) SetCreateCalendarEventAction(v *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionCreateCalendarEventAction) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction {
	s.CreateCalendarEventAction = v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction) SetDialAction(v *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionDialAction) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction {
	s.DialAction = v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction) SetFallbackUrl(v string) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction {
	s.FallbackUrl = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction) SetOpenUrlAction(v *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionOpenUrlAction) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction {
	s.OpenUrlAction = v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction) SetPostbackData(v string) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction {
	s.PostbackData = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction) SetShareLocationAction(v map[string]interface{}) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction {
	s.ShareLocationAction = v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction) SetText(v string) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction {
	s.Text = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction) SetViewLocationAction(v *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionViewLocationAction) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction {
	s.ViewLocationAction = v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsAction) Validate() error {
	if s.CreateCalendarEventAction != nil {
		if err := s.CreateCalendarEventAction.Validate(); err != nil {
			return err
		}
	}
	if s.DialAction != nil {
		if err := s.DialAction.Validate(); err != nil {
			return err
		}
	}
	if s.OpenUrlAction != nil {
		if err := s.OpenUrlAction.Validate(); err != nil {
			return err
		}
	}
	if s.ViewLocationAction != nil {
		if err := s.ViewLocationAction.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionCreateCalendarEventAction struct {
	// example:
	//
	// 请提前十分钟到店。
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// example:
	//
	// 1796094000000
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// example:
	//
	// 1796090400000
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// example:
	//
	// 到店预约
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionCreateCalendarEventAction) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionCreateCalendarEventAction) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionCreateCalendarEventAction) GetDescription() *string {
	return s.Description
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionCreateCalendarEventAction) GetEndTime() *int64 {
	return s.EndTime
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionCreateCalendarEventAction) GetStartTime() *int64 {
	return s.StartTime
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionCreateCalendarEventAction) GetTitle() *string {
	return s.Title
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionCreateCalendarEventAction) SetDescription(v string) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionCreateCalendarEventAction {
	s.Description = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionCreateCalendarEventAction) SetEndTime(v int64) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionCreateCalendarEventAction {
	s.EndTime = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionCreateCalendarEventAction) SetStartTime(v int64) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionCreateCalendarEventAction {
	s.StartTime = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionCreateCalendarEventAction) SetTitle(v string) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionCreateCalendarEventAction {
	s.Title = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionCreateCalendarEventAction) Validate() error {
	return dara.Validate(s)
}

type SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionDialAction struct {
	// example:
	//
	// +12025550124
	PhoneNumber *string `json:"PhoneNumber,omitempty" xml:"PhoneNumber,omitempty"`
}

func (s SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionDialAction) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionDialAction) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionDialAction) GetPhoneNumber() *string {
	return s.PhoneNumber
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionDialAction) SetPhoneNumber(v string) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionDialAction {
	s.PhoneNumber = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionDialAction) Validate() error {
	return dara.Validate(s)
}

type SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionOpenUrlAction struct {
	// example:
	//
	// WEBVIEW
	Application *string `json:"Application,omitempty" xml:"Application,omitempty"`
	// example:
	//
	// 预约详情
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// example:
	//
	// https://example.com/appointments/APPT-001
	Url *string `json:"Url,omitempty" xml:"Url,omitempty"`
	// example:
	//
	// HALF
	WebviewViewMode *string `json:"WebviewViewMode,omitempty" xml:"WebviewViewMode,omitempty"`
}

func (s SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionOpenUrlAction) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionOpenUrlAction) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionOpenUrlAction) GetApplication() *string {
	return s.Application
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionOpenUrlAction) GetDescription() *string {
	return s.Description
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionOpenUrlAction) GetUrl() *string {
	return s.Url
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionOpenUrlAction) GetWebviewViewMode() *string {
	return s.WebviewViewMode
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionOpenUrlAction) SetApplication(v string) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionOpenUrlAction {
	s.Application = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionOpenUrlAction) SetDescription(v string) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionOpenUrlAction {
	s.Description = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionOpenUrlAction) SetUrl(v string) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionOpenUrlAction {
	s.Url = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionOpenUrlAction) SetWebviewViewMode(v string) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionOpenUrlAction {
	s.WebviewViewMode = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionOpenUrlAction) Validate() error {
	return dara.Validate(s)
}

type SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionViewLocationAction struct {
	// example:
	//
	// 示例门店
	Label   *string                                                                                                  `json:"Label,omitempty" xml:"Label,omitempty"`
	LatLong *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionViewLocationActionLatLong `json:"LatLong,omitempty" xml:"LatLong,omitempty" type:"Struct"`
	// example:
	//
	// Marina Bay, Singapore
	Query *string `json:"Query,omitempty" xml:"Query,omitempty"`
}

func (s SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionViewLocationAction) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionViewLocationAction) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionViewLocationAction) GetLabel() *string {
	return s.Label
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionViewLocationAction) GetLatLong() *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionViewLocationActionLatLong {
	return s.LatLong
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionViewLocationAction) GetQuery() *string {
	return s.Query
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionViewLocationAction) SetLabel(v string) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionViewLocationAction {
	s.Label = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionViewLocationAction) SetLatLong(v *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionViewLocationActionLatLong) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionViewLocationAction {
	s.LatLong = v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionViewLocationAction) SetQuery(v string) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionViewLocationAction {
	s.Query = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionViewLocationAction) Validate() error {
	if s.LatLong != nil {
		if err := s.LatLong.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionViewLocationActionLatLong struct {
	// example:
	//
	// 1.2868
	Latitude *float64 `json:"Latitude,omitempty" xml:"Latitude,omitempty"`
	// example:
	//
	// 103.8545
	Longitude *float64 `json:"Longitude,omitempty" xml:"Longitude,omitempty"`
}

func (s SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionViewLocationActionLatLong) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionViewLocationActionLatLong) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionViewLocationActionLatLong) GetLatitude() *float64 {
	return s.Latitude
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionViewLocationActionLatLong) GetLongitude() *float64 {
	return s.Longitude
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionViewLocationActionLatLong) SetLatitude(v float64) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionViewLocationActionLatLong {
	s.Latitude = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionViewLocationActionLatLong) SetLongitude(v float64) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionViewLocationActionLatLong {
	s.Longitude = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsActionViewLocationActionLatLong) Validate() error {
	return dara.Validate(s)
}

type SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsReply struct {
	// example:
	//
	// Y29uZmlybQ==
	PostbackData *string `json:"PostbackData,omitempty" xml:"PostbackData,omitempty"`
	// example:
	//
	// 确认到店
	Text *string `json:"Text,omitempty" xml:"Text,omitempty"`
}

func (s SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsReply) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsReply) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsReply) GetPostbackData() *string {
	return s.PostbackData
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsReply) GetText() *string {
	return s.Text
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsReply) SetPostbackData(v string) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsReply {
	s.PostbackData = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsReply) SetText(v string) *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsReply {
	s.Text = &v
	return s
}

func (s *SendRcsMessageRequestContentRichCardStandaloneCardCardContentSuggestionsReply) Validate() error {
	return dara.Validate(s)
}

type SendRcsMessageRequestContentSuggestions struct {
	Action *SendRcsMessageRequestContentSuggestionsAction `json:"Action,omitempty" xml:"Action,omitempty" type:"Struct"`
	Reply  *SendRcsMessageRequestContentSuggestionsReply  `json:"Reply,omitempty" xml:"Reply,omitempty" type:"Struct"`
	// example:
	//
	// PERSISTENT
	SuggestionDisplay *string `json:"SuggestionDisplay,omitempty" xml:"SuggestionDisplay,omitempty"`
}

func (s SendRcsMessageRequestContentSuggestions) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentSuggestions) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentSuggestions) GetAction() *SendRcsMessageRequestContentSuggestionsAction {
	return s.Action
}

func (s *SendRcsMessageRequestContentSuggestions) GetReply() *SendRcsMessageRequestContentSuggestionsReply {
	return s.Reply
}

func (s *SendRcsMessageRequestContentSuggestions) GetSuggestionDisplay() *string {
	return s.SuggestionDisplay
}

func (s *SendRcsMessageRequestContentSuggestions) SetAction(v *SendRcsMessageRequestContentSuggestionsAction) *SendRcsMessageRequestContentSuggestions {
	s.Action = v
	return s
}

func (s *SendRcsMessageRequestContentSuggestions) SetReply(v *SendRcsMessageRequestContentSuggestionsReply) *SendRcsMessageRequestContentSuggestions {
	s.Reply = v
	return s
}

func (s *SendRcsMessageRequestContentSuggestions) SetSuggestionDisplay(v string) *SendRcsMessageRequestContentSuggestions {
	s.SuggestionDisplay = &v
	return s
}

func (s *SendRcsMessageRequestContentSuggestions) Validate() error {
	if s.Action != nil {
		if err := s.Action.Validate(); err != nil {
			return err
		}
	}
	if s.Reply != nil {
		if err := s.Reply.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SendRcsMessageRequestContentSuggestionsAction struct {
	CreateCalendarEventAction *SendRcsMessageRequestContentSuggestionsActionCreateCalendarEventAction `json:"CreateCalendarEventAction,omitempty" xml:"CreateCalendarEventAction,omitempty" type:"Struct"`
	DialAction                *SendRcsMessageRequestContentSuggestionsActionDialAction                `json:"DialAction,omitempty" xml:"DialAction,omitempty" type:"Struct"`
	// example:
	//
	// https://example.com/appointments/APPT-001
	FallbackUrl   *string                                                     `json:"FallbackUrl,omitempty" xml:"FallbackUrl,omitempty"`
	OpenUrlAction *SendRcsMessageRequestContentSuggestionsActionOpenUrlAction `json:"OpenUrlAction,omitempty" xml:"OpenUrlAction,omitempty" type:"Struct"`
	// example:
	//
	// dmlldw==
	PostbackData        *string                `json:"PostbackData,omitempty" xml:"PostbackData,omitempty"`
	ShareLocationAction map[string]interface{} `json:"ShareLocationAction,omitempty" xml:"ShareLocationAction,omitempty"`
	// example:
	//
	// 查看预约
	Text               *string                                                          `json:"Text,omitempty" xml:"Text,omitempty"`
	ViewLocationAction *SendRcsMessageRequestContentSuggestionsActionViewLocationAction `json:"ViewLocationAction,omitempty" xml:"ViewLocationAction,omitempty" type:"Struct"`
}

func (s SendRcsMessageRequestContentSuggestionsAction) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentSuggestionsAction) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentSuggestionsAction) GetCreateCalendarEventAction() *SendRcsMessageRequestContentSuggestionsActionCreateCalendarEventAction {
	return s.CreateCalendarEventAction
}

func (s *SendRcsMessageRequestContentSuggestionsAction) GetDialAction() *SendRcsMessageRequestContentSuggestionsActionDialAction {
	return s.DialAction
}

func (s *SendRcsMessageRequestContentSuggestionsAction) GetFallbackUrl() *string {
	return s.FallbackUrl
}

func (s *SendRcsMessageRequestContentSuggestionsAction) GetOpenUrlAction() *SendRcsMessageRequestContentSuggestionsActionOpenUrlAction {
	return s.OpenUrlAction
}

func (s *SendRcsMessageRequestContentSuggestionsAction) GetPostbackData() *string {
	return s.PostbackData
}

func (s *SendRcsMessageRequestContentSuggestionsAction) GetShareLocationAction() map[string]interface{} {
	return s.ShareLocationAction
}

func (s *SendRcsMessageRequestContentSuggestionsAction) GetText() *string {
	return s.Text
}

func (s *SendRcsMessageRequestContentSuggestionsAction) GetViewLocationAction() *SendRcsMessageRequestContentSuggestionsActionViewLocationAction {
	return s.ViewLocationAction
}

func (s *SendRcsMessageRequestContentSuggestionsAction) SetCreateCalendarEventAction(v *SendRcsMessageRequestContentSuggestionsActionCreateCalendarEventAction) *SendRcsMessageRequestContentSuggestionsAction {
	s.CreateCalendarEventAction = v
	return s
}

func (s *SendRcsMessageRequestContentSuggestionsAction) SetDialAction(v *SendRcsMessageRequestContentSuggestionsActionDialAction) *SendRcsMessageRequestContentSuggestionsAction {
	s.DialAction = v
	return s
}

func (s *SendRcsMessageRequestContentSuggestionsAction) SetFallbackUrl(v string) *SendRcsMessageRequestContentSuggestionsAction {
	s.FallbackUrl = &v
	return s
}

func (s *SendRcsMessageRequestContentSuggestionsAction) SetOpenUrlAction(v *SendRcsMessageRequestContentSuggestionsActionOpenUrlAction) *SendRcsMessageRequestContentSuggestionsAction {
	s.OpenUrlAction = v
	return s
}

func (s *SendRcsMessageRequestContentSuggestionsAction) SetPostbackData(v string) *SendRcsMessageRequestContentSuggestionsAction {
	s.PostbackData = &v
	return s
}

func (s *SendRcsMessageRequestContentSuggestionsAction) SetShareLocationAction(v map[string]interface{}) *SendRcsMessageRequestContentSuggestionsAction {
	s.ShareLocationAction = v
	return s
}

func (s *SendRcsMessageRequestContentSuggestionsAction) SetText(v string) *SendRcsMessageRequestContentSuggestionsAction {
	s.Text = &v
	return s
}

func (s *SendRcsMessageRequestContentSuggestionsAction) SetViewLocationAction(v *SendRcsMessageRequestContentSuggestionsActionViewLocationAction) *SendRcsMessageRequestContentSuggestionsAction {
	s.ViewLocationAction = v
	return s
}

func (s *SendRcsMessageRequestContentSuggestionsAction) Validate() error {
	if s.CreateCalendarEventAction != nil {
		if err := s.CreateCalendarEventAction.Validate(); err != nil {
			return err
		}
	}
	if s.DialAction != nil {
		if err := s.DialAction.Validate(); err != nil {
			return err
		}
	}
	if s.OpenUrlAction != nil {
		if err := s.OpenUrlAction.Validate(); err != nil {
			return err
		}
	}
	if s.ViewLocationAction != nil {
		if err := s.ViewLocationAction.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SendRcsMessageRequestContentSuggestionsActionCreateCalendarEventAction struct {
	// example:
	//
	// 请提前十分钟到店。
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// example:
	//
	// 1796094000000
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// example:
	//
	// 1796090400000
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// example:
	//
	// 到店预约
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s SendRcsMessageRequestContentSuggestionsActionCreateCalendarEventAction) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentSuggestionsActionCreateCalendarEventAction) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentSuggestionsActionCreateCalendarEventAction) GetDescription() *string {
	return s.Description
}

func (s *SendRcsMessageRequestContentSuggestionsActionCreateCalendarEventAction) GetEndTime() *int64 {
	return s.EndTime
}

func (s *SendRcsMessageRequestContentSuggestionsActionCreateCalendarEventAction) GetStartTime() *int64 {
	return s.StartTime
}

func (s *SendRcsMessageRequestContentSuggestionsActionCreateCalendarEventAction) GetTitle() *string {
	return s.Title
}

func (s *SendRcsMessageRequestContentSuggestionsActionCreateCalendarEventAction) SetDescription(v string) *SendRcsMessageRequestContentSuggestionsActionCreateCalendarEventAction {
	s.Description = &v
	return s
}

func (s *SendRcsMessageRequestContentSuggestionsActionCreateCalendarEventAction) SetEndTime(v int64) *SendRcsMessageRequestContentSuggestionsActionCreateCalendarEventAction {
	s.EndTime = &v
	return s
}

func (s *SendRcsMessageRequestContentSuggestionsActionCreateCalendarEventAction) SetStartTime(v int64) *SendRcsMessageRequestContentSuggestionsActionCreateCalendarEventAction {
	s.StartTime = &v
	return s
}

func (s *SendRcsMessageRequestContentSuggestionsActionCreateCalendarEventAction) SetTitle(v string) *SendRcsMessageRequestContentSuggestionsActionCreateCalendarEventAction {
	s.Title = &v
	return s
}

func (s *SendRcsMessageRequestContentSuggestionsActionCreateCalendarEventAction) Validate() error {
	return dara.Validate(s)
}

type SendRcsMessageRequestContentSuggestionsActionDialAction struct {
	// example:
	//
	// +12025550124
	PhoneNumber *string `json:"PhoneNumber,omitempty" xml:"PhoneNumber,omitempty"`
}

func (s SendRcsMessageRequestContentSuggestionsActionDialAction) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentSuggestionsActionDialAction) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentSuggestionsActionDialAction) GetPhoneNumber() *string {
	return s.PhoneNumber
}

func (s *SendRcsMessageRequestContentSuggestionsActionDialAction) SetPhoneNumber(v string) *SendRcsMessageRequestContentSuggestionsActionDialAction {
	s.PhoneNumber = &v
	return s
}

func (s *SendRcsMessageRequestContentSuggestionsActionDialAction) Validate() error {
	return dara.Validate(s)
}

type SendRcsMessageRequestContentSuggestionsActionOpenUrlAction struct {
	// example:
	//
	// WEBVIEW
	Application *string `json:"Application,omitempty" xml:"Application,omitempty"`
	// example:
	//
	// 预约详情
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// example:
	//
	// https://example.com/appointments/APPT-001
	Url *string `json:"Url,omitempty" xml:"Url,omitempty"`
	// example:
	//
	// HALF
	WebviewViewMode *string `json:"WebviewViewMode,omitempty" xml:"WebviewViewMode,omitempty"`
}

func (s SendRcsMessageRequestContentSuggestionsActionOpenUrlAction) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentSuggestionsActionOpenUrlAction) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentSuggestionsActionOpenUrlAction) GetApplication() *string {
	return s.Application
}

func (s *SendRcsMessageRequestContentSuggestionsActionOpenUrlAction) GetDescription() *string {
	return s.Description
}

func (s *SendRcsMessageRequestContentSuggestionsActionOpenUrlAction) GetUrl() *string {
	return s.Url
}

func (s *SendRcsMessageRequestContentSuggestionsActionOpenUrlAction) GetWebviewViewMode() *string {
	return s.WebviewViewMode
}

func (s *SendRcsMessageRequestContentSuggestionsActionOpenUrlAction) SetApplication(v string) *SendRcsMessageRequestContentSuggestionsActionOpenUrlAction {
	s.Application = &v
	return s
}

func (s *SendRcsMessageRequestContentSuggestionsActionOpenUrlAction) SetDescription(v string) *SendRcsMessageRequestContentSuggestionsActionOpenUrlAction {
	s.Description = &v
	return s
}

func (s *SendRcsMessageRequestContentSuggestionsActionOpenUrlAction) SetUrl(v string) *SendRcsMessageRequestContentSuggestionsActionOpenUrlAction {
	s.Url = &v
	return s
}

func (s *SendRcsMessageRequestContentSuggestionsActionOpenUrlAction) SetWebviewViewMode(v string) *SendRcsMessageRequestContentSuggestionsActionOpenUrlAction {
	s.WebviewViewMode = &v
	return s
}

func (s *SendRcsMessageRequestContentSuggestionsActionOpenUrlAction) Validate() error {
	return dara.Validate(s)
}

type SendRcsMessageRequestContentSuggestionsActionViewLocationAction struct {
	// example:
	//
	// 示例门店
	Label   *string                                                                 `json:"Label,omitempty" xml:"Label,omitempty"`
	LatLong *SendRcsMessageRequestContentSuggestionsActionViewLocationActionLatLong `json:"LatLong,omitempty" xml:"LatLong,omitempty" type:"Struct"`
	// example:
	//
	// Marina Bay, Singapore
	Query *string `json:"Query,omitempty" xml:"Query,omitempty"`
}

func (s SendRcsMessageRequestContentSuggestionsActionViewLocationAction) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentSuggestionsActionViewLocationAction) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentSuggestionsActionViewLocationAction) GetLabel() *string {
	return s.Label
}

func (s *SendRcsMessageRequestContentSuggestionsActionViewLocationAction) GetLatLong() *SendRcsMessageRequestContentSuggestionsActionViewLocationActionLatLong {
	return s.LatLong
}

func (s *SendRcsMessageRequestContentSuggestionsActionViewLocationAction) GetQuery() *string {
	return s.Query
}

func (s *SendRcsMessageRequestContentSuggestionsActionViewLocationAction) SetLabel(v string) *SendRcsMessageRequestContentSuggestionsActionViewLocationAction {
	s.Label = &v
	return s
}

func (s *SendRcsMessageRequestContentSuggestionsActionViewLocationAction) SetLatLong(v *SendRcsMessageRequestContentSuggestionsActionViewLocationActionLatLong) *SendRcsMessageRequestContentSuggestionsActionViewLocationAction {
	s.LatLong = v
	return s
}

func (s *SendRcsMessageRequestContentSuggestionsActionViewLocationAction) SetQuery(v string) *SendRcsMessageRequestContentSuggestionsActionViewLocationAction {
	s.Query = &v
	return s
}

func (s *SendRcsMessageRequestContentSuggestionsActionViewLocationAction) Validate() error {
	if s.LatLong != nil {
		if err := s.LatLong.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SendRcsMessageRequestContentSuggestionsActionViewLocationActionLatLong struct {
	// example:
	//
	// 1.2868
	Latitude *float64 `json:"Latitude,omitempty" xml:"Latitude,omitempty"`
	// example:
	//
	// 103.8545
	Longitude *float64 `json:"Longitude,omitempty" xml:"Longitude,omitempty"`
}

func (s SendRcsMessageRequestContentSuggestionsActionViewLocationActionLatLong) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentSuggestionsActionViewLocationActionLatLong) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentSuggestionsActionViewLocationActionLatLong) GetLatitude() *float64 {
	return s.Latitude
}

func (s *SendRcsMessageRequestContentSuggestionsActionViewLocationActionLatLong) GetLongitude() *float64 {
	return s.Longitude
}

func (s *SendRcsMessageRequestContentSuggestionsActionViewLocationActionLatLong) SetLatitude(v float64) *SendRcsMessageRequestContentSuggestionsActionViewLocationActionLatLong {
	s.Latitude = &v
	return s
}

func (s *SendRcsMessageRequestContentSuggestionsActionViewLocationActionLatLong) SetLongitude(v float64) *SendRcsMessageRequestContentSuggestionsActionViewLocationActionLatLong {
	s.Longitude = &v
	return s
}

func (s *SendRcsMessageRequestContentSuggestionsActionViewLocationActionLatLong) Validate() error {
	return dara.Validate(s)
}

type SendRcsMessageRequestContentSuggestionsReply struct {
	// example:
	//
	// Y29uZmlybQ==
	PostbackData *string `json:"PostbackData,omitempty" xml:"PostbackData,omitempty"`
	// example:
	//
	// 确认到店
	Text *string `json:"Text,omitempty" xml:"Text,omitempty"`
}

func (s SendRcsMessageRequestContentSuggestionsReply) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageRequestContentSuggestionsReply) GoString() string {
	return s.String()
}

func (s *SendRcsMessageRequestContentSuggestionsReply) GetPostbackData() *string {
	return s.PostbackData
}

func (s *SendRcsMessageRequestContentSuggestionsReply) GetText() *string {
	return s.Text
}

func (s *SendRcsMessageRequestContentSuggestionsReply) SetPostbackData(v string) *SendRcsMessageRequestContentSuggestionsReply {
	s.PostbackData = &v
	return s
}

func (s *SendRcsMessageRequestContentSuggestionsReply) SetText(v string) *SendRcsMessageRequestContentSuggestionsReply {
	s.Text = &v
	return s
}

func (s *SendRcsMessageRequestContentSuggestionsReply) Validate() error {
	return dara.Validate(s)
}
