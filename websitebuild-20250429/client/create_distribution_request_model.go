// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDistributionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetArticleId(v string) *CreateDistributionRequest
	GetArticleId() *string
	SetChannels(v []*string) *CreateDistributionRequest
	GetChannels() []*string
	SetClientToken(v string) *CreateDistributionRequest
	GetClientToken() *string
	SetExpectedWebsiteDraftVersion(v int64) *CreateDistributionRequest
	GetExpectedWebsiteDraftVersion() *int64
	SetTakeOverWebsite(v bool) *CreateDistributionRequest
	GetTakeOverWebsite() *bool
	SetWebsiteId(v string) *CreateDistributionRequest
	GetWebsiteId() *string
}

type CreateDistributionRequest struct {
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
	Channels []*string `json:"Channels,omitempty" xml:"Channels,omitempty" type:"Repeated"`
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

func (s CreateDistributionRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDistributionRequest) GoString() string {
	return s.String()
}

func (s *CreateDistributionRequest) GetArticleId() *string {
	return s.ArticleId
}

func (s *CreateDistributionRequest) GetChannels() []*string {
	return s.Channels
}

func (s *CreateDistributionRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateDistributionRequest) GetExpectedWebsiteDraftVersion() *int64 {
	return s.ExpectedWebsiteDraftVersion
}

func (s *CreateDistributionRequest) GetTakeOverWebsite() *bool {
	return s.TakeOverWebsite
}

func (s *CreateDistributionRequest) GetWebsiteId() *string {
	return s.WebsiteId
}

func (s *CreateDistributionRequest) SetArticleId(v string) *CreateDistributionRequest {
	s.ArticleId = &v
	return s
}

func (s *CreateDistributionRequest) SetChannels(v []*string) *CreateDistributionRequest {
	s.Channels = v
	return s
}

func (s *CreateDistributionRequest) SetClientToken(v string) *CreateDistributionRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateDistributionRequest) SetExpectedWebsiteDraftVersion(v int64) *CreateDistributionRequest {
	s.ExpectedWebsiteDraftVersion = &v
	return s
}

func (s *CreateDistributionRequest) SetTakeOverWebsite(v bool) *CreateDistributionRequest {
	s.TakeOverWebsite = &v
	return s
}

func (s *CreateDistributionRequest) SetWebsiteId(v string) *CreateDistributionRequest {
	s.WebsiteId = &v
	return s
}

func (s *CreateDistributionRequest) Validate() error {
	return dara.Validate(s)
}
