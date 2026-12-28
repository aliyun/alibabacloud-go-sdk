// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddAdInsertionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAdMarkerPassthrough(v string) *AddAdInsertionRequest
	GetAdMarkerPassthrough() *string
	SetAdsUrl(v string) *AddAdInsertionRequest
	GetAdsUrl() *string
	SetCdnAdSegmentUrlPrefix(v string) *AddAdInsertionRequest
	GetCdnAdSegmentUrlPrefix() *string
	SetCdnContentSegmentUrlPrefix(v string) *AddAdInsertionRequest
	GetCdnContentSegmentUrlPrefix() *string
	SetClientToken(v string) *AddAdInsertionRequest
	GetClientToken() *string
	SetConfigAliases(v string) *AddAdInsertionRequest
	GetConfigAliases() *string
	SetContentUrlPrefix(v string) *AddAdInsertionRequest
	GetContentUrlPrefix() *string
	SetName(v string) *AddAdInsertionRequest
	GetName() *string
	SetPersonalizationThreshold(v int32) *AddAdInsertionRequest
	GetPersonalizationThreshold() *int32
	SetSlateAdUrl(v string) *AddAdInsertionRequest
	GetSlateAdUrl() *string
}

type AddAdInsertionRequest struct {
	// Specifies whether ad marker passthrough is enabled. Valid values: ON and OFF. Default value: OFF.
	//
	// example:
	//
	// ON
	AdMarkerPassthrough *string `json:"AdMarkerPassthrough,omitempty" xml:"AdMarkerPassthrough,omitempty"`
	// The ad decision server URL. It supports the HTTP and HTTPS protocols and can be up to 2,048 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// http://ads.com/ad1?param1=[palyer_params.p1]
	AdsUrl *string `json:"AdsUrl,omitempty" xml:"AdsUrl,omitempty"`
	// The CDN prefix for ad segments. It supports the HTTP and HTTPS protocols and can be up to 512 characters in length.
	//
	// example:
	//
	// http://cdn.com/
	CdnAdSegmentUrlPrefix *string `json:"CdnAdSegmentUrlPrefix,omitempty" xml:"CdnAdSegmentUrlPrefix,omitempty"`
	// The CDN prefix for video content segments. It supports the HTTP and HTTPS protocols and can be up to 512 characters in length.
	//
	// example:
	//
	// http://cdn.com/
	CdnContentSegmentUrlPrefix *string `json:"CdnContentSegmentUrlPrefix,omitempty" xml:"CdnContentSegmentUrlPrefix,omitempty"`
	// The client token that is used to ensure idempotency. Each submission must use a unique token to prevent duplicate form submissions. It can be up to 200 characters in length.
	//
	// example:
	//
	// ****0311a423d11a5f7dee713535****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The dynamic configuration aliases. This parameter is a JSON string. You can add up to 20 player_params.{name} entries. The name part can be up to 150 characters in length. Under each player_params.xxx, you can add up to 50 key-value pairs. The key can be up to 150 characters in length, and the value can be up to 500 characters in length. Example:
	//
	// {
	//
	//   "player_params.{name}": {
	//
	//     "{key}": "{value}"
	//
	//   }
	//
	// }
	//
	// example:
	//
	// { "player_params.p1": { "1": "abc" } }
	ConfigAliases *string `json:"ConfigAliases,omitempty" xml:"ConfigAliases,omitempty"`
	// The content URL prefix. It supports the HTTP and HTTPS protocols and can be up to 512 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// https://source.com/
	ContentUrlPrefix *string `json:"ContentUrlPrefix,omitempty" xml:"ContentUrlPrefix,omitempty"`
	// The configuration name. The name must be unique within the same account. It can be up to 128 characters in length and can contain only letters, digits, underscores (_), and hyphens (-).
	//
	// This parameter is required.
	//
	// example:
	//
	// my_ad
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The personalization configuration threshold. Unit: seconds. Default value: 8.
	//
	// example:
	//
	// 5
	PersonalizationThreshold *int32 `json:"PersonalizationThreshold,omitempty" xml:"PersonalizationThreshold,omitempty"`
	// The slate ad URL. It supports the HTTP and HTTPS protocols and only MP4 files (.mp4). It can be up to 2,048 characters in length.
	//
	// example:
	//
	// http://storage.com/slate1.mp4
	SlateAdUrl *string `json:"SlateAdUrl,omitempty" xml:"SlateAdUrl,omitempty"`
}

func (s AddAdInsertionRequest) String() string {
	return dara.Prettify(s)
}

func (s AddAdInsertionRequest) GoString() string {
	return s.String()
}

func (s *AddAdInsertionRequest) GetAdMarkerPassthrough() *string {
	return s.AdMarkerPassthrough
}

func (s *AddAdInsertionRequest) GetAdsUrl() *string {
	return s.AdsUrl
}

func (s *AddAdInsertionRequest) GetCdnAdSegmentUrlPrefix() *string {
	return s.CdnAdSegmentUrlPrefix
}

func (s *AddAdInsertionRequest) GetCdnContentSegmentUrlPrefix() *string {
	return s.CdnContentSegmentUrlPrefix
}

func (s *AddAdInsertionRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *AddAdInsertionRequest) GetConfigAliases() *string {
	return s.ConfigAliases
}

func (s *AddAdInsertionRequest) GetContentUrlPrefix() *string {
	return s.ContentUrlPrefix
}

func (s *AddAdInsertionRequest) GetName() *string {
	return s.Name
}

func (s *AddAdInsertionRequest) GetPersonalizationThreshold() *int32 {
	return s.PersonalizationThreshold
}

func (s *AddAdInsertionRequest) GetSlateAdUrl() *string {
	return s.SlateAdUrl
}

func (s *AddAdInsertionRequest) SetAdMarkerPassthrough(v string) *AddAdInsertionRequest {
	s.AdMarkerPassthrough = &v
	return s
}

func (s *AddAdInsertionRequest) SetAdsUrl(v string) *AddAdInsertionRequest {
	s.AdsUrl = &v
	return s
}

func (s *AddAdInsertionRequest) SetCdnAdSegmentUrlPrefix(v string) *AddAdInsertionRequest {
	s.CdnAdSegmentUrlPrefix = &v
	return s
}

func (s *AddAdInsertionRequest) SetCdnContentSegmentUrlPrefix(v string) *AddAdInsertionRequest {
	s.CdnContentSegmentUrlPrefix = &v
	return s
}

func (s *AddAdInsertionRequest) SetClientToken(v string) *AddAdInsertionRequest {
	s.ClientToken = &v
	return s
}

func (s *AddAdInsertionRequest) SetConfigAliases(v string) *AddAdInsertionRequest {
	s.ConfigAliases = &v
	return s
}

func (s *AddAdInsertionRequest) SetContentUrlPrefix(v string) *AddAdInsertionRequest {
	s.ContentUrlPrefix = &v
	return s
}

func (s *AddAdInsertionRequest) SetName(v string) *AddAdInsertionRequest {
	s.Name = &v
	return s
}

func (s *AddAdInsertionRequest) SetPersonalizationThreshold(v int32) *AddAdInsertionRequest {
	s.PersonalizationThreshold = &v
	return s
}

func (s *AddAdInsertionRequest) SetSlateAdUrl(v string) *AddAdInsertionRequest {
	s.SlateAdUrl = &v
	return s
}

func (s *AddAdInsertionRequest) Validate() error {
	return dara.Validate(s)
}
