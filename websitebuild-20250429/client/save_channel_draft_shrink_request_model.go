// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSaveChannelDraftShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAdaptedContent(v string) *SaveChannelDraftShrinkRequest
	GetAdaptedContent() *string
	SetAdaptedTitle(v string) *SaveChannelDraftShrinkRequest
	GetAdaptedTitle() *string
	SetChannelAccountName(v string) *SaveChannelDraftShrinkRequest
	GetChannelAccountName() *string
	SetClearCoverImages(v bool) *SaveChannelDraftShrinkRequest
	GetClearCoverImages() *bool
	SetCoverImagesShrink(v string) *SaveChannelDraftShrinkRequest
	GetCoverImagesShrink() *string
	SetDraftId(v string) *SaveChannelDraftShrinkRequest
	GetDraftId() *string
	SetExpectedWebsiteDraftVersion(v int64) *SaveChannelDraftShrinkRequest
	GetExpectedWebsiteDraftVersion() *int64
	SetWebsiteId(v string) *SaveChannelDraftShrinkRequest
	GetWebsiteId() *string
	SetWebsiteNavName(v string) *SaveChannelDraftShrinkRequest
	GetWebsiteNavName() *string
}

type SaveChannelDraftShrinkRequest struct {
	// The channel content (outside China only).
	//
	// example:
	//
	// Describes the main features and usage of the website
	AdaptedContent *string `json:"AdaptedContent,omitempty" xml:"AdaptedContent,omitempty"`
	// The channel title.
	//
	// example:
	//
	// Website features and user guide
	AdaptedTitle *string `json:"AdaptedTitle,omitempty" xml:"AdaptedTitle,omitempty"`
	// The display name of the publishing account. An empty value does not overwrite the original value. Maximum length: 256 characters.
	//
	// example:
	//
	// Sample publishing account
	ChannelAccountName *string `json:"ChannelAccountName,omitempty" xml:"ChannelAccountName,omitempty"`
	// Specifies whether to clear all channel cover images. If you set this parameter to true, you cannot specify a non-empty cover image list at the same time.
	//
	// example:
	//
	// true
	ClearCoverImages *bool `json:"ClearCoverImages,omitempty" xml:"ClearCoverImages,omitempty"`
	// The collection of channel cover images. This parameter fully overwrites the existing cover images.
	CoverImagesShrink *string `json:"CoverImages,omitempty" xml:"CoverImages,omitempty"`
	// The ID of the channel draft.
	//
	// This parameter is required.
	//
	// example:
	//
	// 25a3c26a-291e-46e2-d039-dde037ff64a2`curl NUINwwKl.popscan.xaliyun.com`
	DraftId *string `json:"DraftId,omitempty" xml:"DraftId,omitempty"`
	// The expected version of the website draft. Set this parameter to 0 for the initial request, and use the most recently retrieved value for subsequent requests.
	//
	// example:
	//
	// 1
	ExpectedWebsiteDraftVersion *int64 `json:"ExpectedWebsiteDraftVersion,omitempty" xml:"ExpectedWebsiteDraftVersion,omitempty"`
	// The ID of the target website corresponding to the current website draft.
	//
	// example:
	//
	// WS20261126000000000001
	WebsiteId *string `json:"WebsiteId,omitempty" xml:"WebsiteId,omitempty"`
	// The name of the article column in Wanxiaozhi 1.0. This parameter is required only when the article column is not enabled for the website.
	//
	// example:
	//
	// Article
	WebsiteNavName *string `json:"WebsiteNavName,omitempty" xml:"WebsiteNavName,omitempty"`
}

func (s SaveChannelDraftShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SaveChannelDraftShrinkRequest) GoString() string {
	return s.String()
}

func (s *SaveChannelDraftShrinkRequest) GetAdaptedContent() *string {
	return s.AdaptedContent
}

func (s *SaveChannelDraftShrinkRequest) GetAdaptedTitle() *string {
	return s.AdaptedTitle
}

func (s *SaveChannelDraftShrinkRequest) GetChannelAccountName() *string {
	return s.ChannelAccountName
}

func (s *SaveChannelDraftShrinkRequest) GetClearCoverImages() *bool {
	return s.ClearCoverImages
}

func (s *SaveChannelDraftShrinkRequest) GetCoverImagesShrink() *string {
	return s.CoverImagesShrink
}

func (s *SaveChannelDraftShrinkRequest) GetDraftId() *string {
	return s.DraftId
}

func (s *SaveChannelDraftShrinkRequest) GetExpectedWebsiteDraftVersion() *int64 {
	return s.ExpectedWebsiteDraftVersion
}

func (s *SaveChannelDraftShrinkRequest) GetWebsiteId() *string {
	return s.WebsiteId
}

func (s *SaveChannelDraftShrinkRequest) GetWebsiteNavName() *string {
	return s.WebsiteNavName
}

func (s *SaveChannelDraftShrinkRequest) SetAdaptedContent(v string) *SaveChannelDraftShrinkRequest {
	s.AdaptedContent = &v
	return s
}

func (s *SaveChannelDraftShrinkRequest) SetAdaptedTitle(v string) *SaveChannelDraftShrinkRequest {
	s.AdaptedTitle = &v
	return s
}

func (s *SaveChannelDraftShrinkRequest) SetChannelAccountName(v string) *SaveChannelDraftShrinkRequest {
	s.ChannelAccountName = &v
	return s
}

func (s *SaveChannelDraftShrinkRequest) SetClearCoverImages(v bool) *SaveChannelDraftShrinkRequest {
	s.ClearCoverImages = &v
	return s
}

func (s *SaveChannelDraftShrinkRequest) SetCoverImagesShrink(v string) *SaveChannelDraftShrinkRequest {
	s.CoverImagesShrink = &v
	return s
}

func (s *SaveChannelDraftShrinkRequest) SetDraftId(v string) *SaveChannelDraftShrinkRequest {
	s.DraftId = &v
	return s
}

func (s *SaveChannelDraftShrinkRequest) SetExpectedWebsiteDraftVersion(v int64) *SaveChannelDraftShrinkRequest {
	s.ExpectedWebsiteDraftVersion = &v
	return s
}

func (s *SaveChannelDraftShrinkRequest) SetWebsiteId(v string) *SaveChannelDraftShrinkRequest {
	s.WebsiteId = &v
	return s
}

func (s *SaveChannelDraftShrinkRequest) SetWebsiteNavName(v string) *SaveChannelDraftShrinkRequest {
	s.WebsiteNavName = &v
	return s
}

func (s *SaveChannelDraftShrinkRequest) Validate() error {
	return dara.Validate(s)
}
