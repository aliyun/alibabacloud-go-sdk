// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMarketingChannelDistribution interface {
	dara.Model
	String() string
	GoString() string
	SetArticleCount(v int64) *MarketingChannelDistribution
	GetArticleCount() *int64
	SetChannel(v string) *MarketingChannelDistribution
	GetChannel() *string
}

type MarketingChannelDistribution struct {
	// The number of articles in the channel.
	//
	// example:
	//
	// 5
	ArticleCount *int64 `json:"ArticleCount,omitempty" xml:"ArticleCount,omitempty"`
	// The content distribution channel.
	//
	// example:
	//
	// WEBSITE
	Channel *string `json:"Channel,omitempty" xml:"Channel,omitempty"`
}

func (s MarketingChannelDistribution) String() string {
	return dara.Prettify(s)
}

func (s MarketingChannelDistribution) GoString() string {
	return s.String()
}

func (s *MarketingChannelDistribution) GetArticleCount() *int64 {
	return s.ArticleCount
}

func (s *MarketingChannelDistribution) GetChannel() *string {
	return s.Channel
}

func (s *MarketingChannelDistribution) SetArticleCount(v int64) *MarketingChannelDistribution {
	s.ArticleCount = &v
	return s
}

func (s *MarketingChannelDistribution) SetChannel(v string) *MarketingChannelDistribution {
	s.Channel = &v
	return s
}

func (s *MarketingChannelDistribution) Validate() error {
	return dara.Validate(s)
}
