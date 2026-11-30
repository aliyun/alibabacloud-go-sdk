// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iImageAsyncModerationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetService(v string) *ImageAsyncModerationRequest
	GetService() *string
	SetServiceParameters(v string) *ImageAsyncModerationRequest
	GetServiceParameters() *string
}

type ImageAsyncModerationRequest struct {
	// The moderation services supported by Image Moderation Enhancement Edition. Valid values:
	//
	// - baselineCheck: General baseline check.
	//
	// - baselineCheck_pro: General baseline check - Professional Edition.
	//
	// - baselineCheck_cb: General baseline check - Overseas Edition.
	//
	// - tonalityImprove: Content governance moderation.
	//
	// - aigcCheck: AIGC image moderation.
	//
	// - profilePhotoCheck: Profile photo moderation.
	//
	// - advertisingCheck: Marketing material moderation.
	//
	// - liveStreamCheck: Video or live stream snapshot moderation.
	//
	// example:
	//
	// baselineCheck
	Service *string `json:"Service,omitempty" xml:"Service,omitempty"`
	// The parameter set for the content moderation object in JSON character string format. When you specify imageUrl, the URL must be accessible from the Content Moderation backend via Direct Internet Access. Internal network URLs that require authentication, private links with access restrictions, or temporarily invalid URLs are not supported. Otherwise, a download error(imageUrl) fault is returned.
	//
	// example:
	//
	// {"imageUrl":"https://img.alicdn.com/tfs/TB1U4r9AeH2gK0jSZJnXXaT1FXa-2880-480.png","dataId":"img123****"}
	ServiceParameters *string `json:"ServiceParameters,omitempty" xml:"ServiceParameters,omitempty"`
}

func (s ImageAsyncModerationRequest) String() string {
	return dara.Prettify(s)
}

func (s ImageAsyncModerationRequest) GoString() string {
	return s.String()
}

func (s *ImageAsyncModerationRequest) GetService() *string {
	return s.Service
}

func (s *ImageAsyncModerationRequest) GetServiceParameters() *string {
	return s.ServiceParameters
}

func (s *ImageAsyncModerationRequest) SetService(v string) *ImageAsyncModerationRequest {
	s.Service = &v
	return s
}

func (s *ImageAsyncModerationRequest) SetServiceParameters(v string) *ImageAsyncModerationRequest {
	s.ServiceParameters = &v
	return s
}

func (s *ImageAsyncModerationRequest) Validate() error {
	return dara.Validate(s)
}
