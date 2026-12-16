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

func (s *CreateDistributionRequest) SetWebsiteId(v string) *CreateDistributionRequest {
	s.WebsiteId = &v
	return s
}

func (s *CreateDistributionRequest) Validate() error {
	return dara.Validate(s)
}
