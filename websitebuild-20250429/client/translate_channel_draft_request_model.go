// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTranslateChannelDraftRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDraftId(v string) *TranslateChannelDraftRequest
	GetDraftId() *string
	SetExpectedWebsiteDraftVersion(v int64) *TranslateChannelDraftRequest
	GetExpectedWebsiteDraftVersion() *int64
	SetWebsiteId(v string) *TranslateChannelDraftRequest
	GetWebsiteId() *string
}

type TranslateChannelDraftRequest struct {
	// The ID of the channel draft.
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
	// The ID of the target website for the current website draft.
	//
	// example:
	//
	// WS20261126000000000001
	WebsiteId *string `json:"WebsiteId,omitempty" xml:"WebsiteId,omitempty"`
}

func (s TranslateChannelDraftRequest) String() string {
	return dara.Prettify(s)
}

func (s TranslateChannelDraftRequest) GoString() string {
	return s.String()
}

func (s *TranslateChannelDraftRequest) GetDraftId() *string {
	return s.DraftId
}

func (s *TranslateChannelDraftRequest) GetExpectedWebsiteDraftVersion() *int64 {
	return s.ExpectedWebsiteDraftVersion
}

func (s *TranslateChannelDraftRequest) GetWebsiteId() *string {
	return s.WebsiteId
}

func (s *TranslateChannelDraftRequest) SetDraftId(v string) *TranslateChannelDraftRequest {
	s.DraftId = &v
	return s
}

func (s *TranslateChannelDraftRequest) SetExpectedWebsiteDraftVersion(v int64) *TranslateChannelDraftRequest {
	s.ExpectedWebsiteDraftVersion = &v
	return s
}

func (s *TranslateChannelDraftRequest) SetWebsiteId(v string) *TranslateChannelDraftRequest {
	s.WebsiteId = &v
	return s
}

func (s *TranslateChannelDraftRequest) Validate() error {
	return dara.Validate(s)
}
