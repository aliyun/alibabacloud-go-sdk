// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRewriteChannelTitleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDraftId(v string) *RewriteChannelTitleRequest
	GetDraftId() *string
	SetExpectedWebsiteDraftVersion(v int64) *RewriteChannelTitleRequest
	GetExpectedWebsiteDraftVersion() *int64
	SetUserRequirement(v string) *RewriteChannelTitleRequest
	GetUserRequirement() *string
	SetWebsiteId(v string) *RewriteChannelTitleRequest
	GetWebsiteId() *string
}

type RewriteChannelTitleRequest struct {
	// The channel draft ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7c80359e-835d-4871-a971-8400d008828b
	DraftId *string `json:"DraftId,omitempty" xml:"DraftId,omitempty"`
	// The expected version of the website draft. Set this parameter to 0 for the first request and use the most recently retrieved value for subsequent requests.
	//
	// example:
	//
	// 1
	ExpectedWebsiteDraftVersion *int64 `json:"ExpectedWebsiteDraftVersion,omitempty" xml:"ExpectedWebsiteDraftVersion,omitempty"`
	// The custom requirement specified by the user. This parameter is optional and accepts free text.
	//
	// example:
	//
	// Highlight the main features and keep the title concise and clear
	UserRequirement *string `json:"UserRequirement,omitempty" xml:"UserRequirement,omitempty"`
	// The ID of the target website corresponding to the current website draft.
	//
	// example:
	//
	// WS20261126000000000001
	WebsiteId *string `json:"WebsiteId,omitempty" xml:"WebsiteId,omitempty"`
}

func (s RewriteChannelTitleRequest) String() string {
	return dara.Prettify(s)
}

func (s RewriteChannelTitleRequest) GoString() string {
	return s.String()
}

func (s *RewriteChannelTitleRequest) GetDraftId() *string {
	return s.DraftId
}

func (s *RewriteChannelTitleRequest) GetExpectedWebsiteDraftVersion() *int64 {
	return s.ExpectedWebsiteDraftVersion
}

func (s *RewriteChannelTitleRequest) GetUserRequirement() *string {
	return s.UserRequirement
}

func (s *RewriteChannelTitleRequest) GetWebsiteId() *string {
	return s.WebsiteId
}

func (s *RewriteChannelTitleRequest) SetDraftId(v string) *RewriteChannelTitleRequest {
	s.DraftId = &v
	return s
}

func (s *RewriteChannelTitleRequest) SetExpectedWebsiteDraftVersion(v int64) *RewriteChannelTitleRequest {
	s.ExpectedWebsiteDraftVersion = &v
	return s
}

func (s *RewriteChannelTitleRequest) SetUserRequirement(v string) *RewriteChannelTitleRequest {
	s.UserRequirement = &v
	return s
}

func (s *RewriteChannelTitleRequest) SetWebsiteId(v string) *RewriteChannelTitleRequest {
	s.WebsiteId = &v
	return s
}

func (s *RewriteChannelTitleRequest) Validate() error {
	return dara.Validate(s)
}
