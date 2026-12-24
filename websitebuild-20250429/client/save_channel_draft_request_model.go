// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSaveChannelDraftRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAdaptedContent(v string) *SaveChannelDraftRequest
	GetAdaptedContent() *string
	SetAdaptedTitle(v string) *SaveChannelDraftRequest
	GetAdaptedTitle() *string
	SetChannelAccountName(v string) *SaveChannelDraftRequest
	GetChannelAccountName() *string
	SetClearCoverImages(v bool) *SaveChannelDraftRequest
	GetClearCoverImages() *bool
	SetCoverImages(v []*SaveChannelDraftRequestCoverImages) *SaveChannelDraftRequest
	GetCoverImages() []*SaveChannelDraftRequestCoverImages
	SetDraftId(v string) *SaveChannelDraftRequest
	GetDraftId() *string
	SetExpectedWebsiteDraftVersion(v int64) *SaveChannelDraftRequest
	GetExpectedWebsiteDraftVersion() *int64
	SetWebsiteId(v string) *SaveChannelDraftRequest
	GetWebsiteId() *string
	SetWebsiteNavName(v string) *SaveChannelDraftRequest
	GetWebsiteNavName() *string
}

type SaveChannelDraftRequest struct {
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
	CoverImages []*SaveChannelDraftRequestCoverImages `json:"CoverImages,omitempty" xml:"CoverImages,omitempty" type:"Repeated"`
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

func (s SaveChannelDraftRequest) String() string {
	return dara.Prettify(s)
}

func (s SaveChannelDraftRequest) GoString() string {
	return s.String()
}

func (s *SaveChannelDraftRequest) GetAdaptedContent() *string {
	return s.AdaptedContent
}

func (s *SaveChannelDraftRequest) GetAdaptedTitle() *string {
	return s.AdaptedTitle
}

func (s *SaveChannelDraftRequest) GetChannelAccountName() *string {
	return s.ChannelAccountName
}

func (s *SaveChannelDraftRequest) GetClearCoverImages() *bool {
	return s.ClearCoverImages
}

func (s *SaveChannelDraftRequest) GetCoverImages() []*SaveChannelDraftRequestCoverImages {
	return s.CoverImages
}

func (s *SaveChannelDraftRequest) GetDraftId() *string {
	return s.DraftId
}

func (s *SaveChannelDraftRequest) GetExpectedWebsiteDraftVersion() *int64 {
	return s.ExpectedWebsiteDraftVersion
}

func (s *SaveChannelDraftRequest) GetWebsiteId() *string {
	return s.WebsiteId
}

func (s *SaveChannelDraftRequest) GetWebsiteNavName() *string {
	return s.WebsiteNavName
}

func (s *SaveChannelDraftRequest) SetAdaptedContent(v string) *SaveChannelDraftRequest {
	s.AdaptedContent = &v
	return s
}

func (s *SaveChannelDraftRequest) SetAdaptedTitle(v string) *SaveChannelDraftRequest {
	s.AdaptedTitle = &v
	return s
}

func (s *SaveChannelDraftRequest) SetChannelAccountName(v string) *SaveChannelDraftRequest {
	s.ChannelAccountName = &v
	return s
}

func (s *SaveChannelDraftRequest) SetClearCoverImages(v bool) *SaveChannelDraftRequest {
	s.ClearCoverImages = &v
	return s
}

func (s *SaveChannelDraftRequest) SetCoverImages(v []*SaveChannelDraftRequestCoverImages) *SaveChannelDraftRequest {
	s.CoverImages = v
	return s
}

func (s *SaveChannelDraftRequest) SetDraftId(v string) *SaveChannelDraftRequest {
	s.DraftId = &v
	return s
}

func (s *SaveChannelDraftRequest) SetExpectedWebsiteDraftVersion(v int64) *SaveChannelDraftRequest {
	s.ExpectedWebsiteDraftVersion = &v
	return s
}

func (s *SaveChannelDraftRequest) SetWebsiteId(v string) *SaveChannelDraftRequest {
	s.WebsiteId = &v
	return s
}

func (s *SaveChannelDraftRequest) SetWebsiteNavName(v string) *SaveChannelDraftRequest {
	s.WebsiteNavName = &v
	return s
}

func (s *SaveChannelDraftRequest) Validate() error {
	if s.CoverImages != nil {
		for _, item := range s.CoverImages {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SaveChannelDraftRequestCoverImages struct {
	// The image URL.
	//
	// This parameter is required.
	//
	// example:
	//
	// http://campus-retail-prod.oss-cn-hangzhou.aliyuncs.com/d1c5efed9b3a419bb54b75056d54dae6.jpg?Expires=4928263770&OSSAccessKeyId=LTAI5tLYir****VXoArh1VYt&Signature=******************************
	ImageUrl *string `json:"ImageUrl,omitempty" xml:"ImageUrl,omitempty"`
	// The file ID in the material center (optional).
	//
	// example:
	//
	// material-file-demo-001
	MaterialFileId *string `json:"MaterialFileId,omitempty" xml:"MaterialFileId,omitempty"`
	// The ordinal number.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	SortOrder *int32 `json:"SortOrder,omitempty" xml:"SortOrder,omitempty"`
}

func (s SaveChannelDraftRequestCoverImages) String() string {
	return dara.Prettify(s)
}

func (s SaveChannelDraftRequestCoverImages) GoString() string {
	return s.String()
}

func (s *SaveChannelDraftRequestCoverImages) GetImageUrl() *string {
	return s.ImageUrl
}

func (s *SaveChannelDraftRequestCoverImages) GetMaterialFileId() *string {
	return s.MaterialFileId
}

func (s *SaveChannelDraftRequestCoverImages) GetSortOrder() *int32 {
	return s.SortOrder
}

func (s *SaveChannelDraftRequestCoverImages) SetImageUrl(v string) *SaveChannelDraftRequestCoverImages {
	s.ImageUrl = &v
	return s
}

func (s *SaveChannelDraftRequestCoverImages) SetMaterialFileId(v string) *SaveChannelDraftRequestCoverImages {
	s.MaterialFileId = &v
	return s
}

func (s *SaveChannelDraftRequestCoverImages) SetSortOrder(v int32) *SaveChannelDraftRequestCoverImages {
	s.SortOrder = &v
	return s
}

func (s *SaveChannelDraftRequestCoverImages) Validate() error {
	return dara.Validate(s)
}
