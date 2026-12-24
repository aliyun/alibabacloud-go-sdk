// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDistributionShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetArticleId(v string) *CreateDistributionShrinkRequest
	GetArticleId() *string
	SetChannelsShrink(v string) *CreateDistributionShrinkRequest
	GetChannelsShrink() *string
	SetClientToken(v string) *CreateDistributionShrinkRequest
	GetClientToken() *string
	SetExpectedWebsiteDraftVersion(v int64) *CreateDistributionShrinkRequest
	GetExpectedWebsiteDraftVersion() *int64
	SetTakeOverWebsite(v bool) *CreateDistributionShrinkRequest
	GetTakeOverWebsite() *bool
	SetWebsiteId(v string) *CreateDistributionShrinkRequest
	GetWebsiteId() *string
}

type CreateDistributionShrinkRequest struct {
	// The article ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 28733
	ArticleId *string `json:"ArticleId,omitempty" xml:"ArticleId,omitempty"`
	// The list of selected channels.
	//
	// This parameter is required.
	ChannelsShrink *string `json:"Channels,omitempty" xml:"Channels,omitempty"`
	// The website selection request token. Keep this value unchanged for retries of the same request. The length must be 1 to 128 characters.
	//
	// example:
	//
	// selection-01-f86b72f5
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The expected website draft version. Set this parameter to 0 for the first request, and use the most recently retrieved value for subsequent requests.
	//
	// example:
	//
	// 1
	ExpectedWebsiteDraftVersion *int64 `json:"ExpectedWebsiteDraftVersion,omitempty" xml:"ExpectedWebsiteDraftVersion,omitempty"`
	// Specifies whether to explicitly take over the automatic delivery of this website, which requires manual submission.
	//
	// example:
	//
	// true
	TakeOverWebsite *bool `json:"TakeOverWebsite,omitempty" xml:"TakeOverWebsite,omitempty"`
	// The target website ID for the current official website distribution. This does not change the ownership of the main draft, session, or plan.
	//
	// example:
	//
	// WS123456
	WebsiteId *string `json:"WebsiteId,omitempty" xml:"WebsiteId,omitempty"`
}

func (s CreateDistributionShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDistributionShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateDistributionShrinkRequest) GetArticleId() *string {
	return s.ArticleId
}

func (s *CreateDistributionShrinkRequest) GetChannelsShrink() *string {
	return s.ChannelsShrink
}

func (s *CreateDistributionShrinkRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateDistributionShrinkRequest) GetExpectedWebsiteDraftVersion() *int64 {
	return s.ExpectedWebsiteDraftVersion
}

func (s *CreateDistributionShrinkRequest) GetTakeOverWebsite() *bool {
	return s.TakeOverWebsite
}

func (s *CreateDistributionShrinkRequest) GetWebsiteId() *string {
	return s.WebsiteId
}

func (s *CreateDistributionShrinkRequest) SetArticleId(v string) *CreateDistributionShrinkRequest {
	s.ArticleId = &v
	return s
}

func (s *CreateDistributionShrinkRequest) SetChannelsShrink(v string) *CreateDistributionShrinkRequest {
	s.ChannelsShrink = &v
	return s
}

func (s *CreateDistributionShrinkRequest) SetClientToken(v string) *CreateDistributionShrinkRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateDistributionShrinkRequest) SetExpectedWebsiteDraftVersion(v int64) *CreateDistributionShrinkRequest {
	s.ExpectedWebsiteDraftVersion = &v
	return s
}

func (s *CreateDistributionShrinkRequest) SetTakeOverWebsite(v bool) *CreateDistributionShrinkRequest {
	s.TakeOverWebsite = &v
	return s
}

func (s *CreateDistributionShrinkRequest) SetWebsiteId(v string) *CreateDistributionShrinkRequest {
	s.WebsiteId = &v
	return s
}

func (s *CreateDistributionShrinkRequest) Validate() error {
	return dara.Validate(s)
}
