// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRetryChannelPublishRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDraftId(v string) *RetryChannelPublishRequest
	GetDraftId() *string
	SetExpectedWebsiteDraftVersion(v int64) *RetryChannelPublishRequest
	GetExpectedWebsiteDraftVersion() *int64
	SetWebsiteId(v string) *RetryChannelPublishRequest
	GetWebsiteId() *string
}

type RetryChannelPublishRequest struct {
	// The channel draft ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// draft-789
	DraftId *string `json:"DraftId,omitempty" xml:"DraftId,omitempty"`
	// The expected version of the website draft. Set this parameter to 0 for the first request, and use the most recently retrieved value for subsequent requests.
	//
	// example:
	//
	// 1
	ExpectedWebsiteDraftVersion *int64 `json:"ExpectedWebsiteDraftVersion,omitempty" xml:"ExpectedWebsiteDraftVersion,omitempty"`
	// The ID of the target website corresponding to this website draft.
	//
	// example:
	//
	// WS20261126000000000001
	WebsiteId *string `json:"WebsiteId,omitempty" xml:"WebsiteId,omitempty"`
}

func (s RetryChannelPublishRequest) String() string {
	return dara.Prettify(s)
}

func (s RetryChannelPublishRequest) GoString() string {
	return s.String()
}

func (s *RetryChannelPublishRequest) GetDraftId() *string {
	return s.DraftId
}

func (s *RetryChannelPublishRequest) GetExpectedWebsiteDraftVersion() *int64 {
	return s.ExpectedWebsiteDraftVersion
}

func (s *RetryChannelPublishRequest) GetWebsiteId() *string {
	return s.WebsiteId
}

func (s *RetryChannelPublishRequest) SetDraftId(v string) *RetryChannelPublishRequest {
	s.DraftId = &v
	return s
}

func (s *RetryChannelPublishRequest) SetExpectedWebsiteDraftVersion(v int64) *RetryChannelPublishRequest {
	s.ExpectedWebsiteDraftVersion = &v
	return s
}

func (s *RetryChannelPublishRequest) SetWebsiteId(v string) *RetryChannelPublishRequest {
	s.WebsiteId = &v
	return s
}

func (s *RetryChannelPublishRequest) Validate() error {
	return dara.Validate(s)
}
