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
	// The detection services supported by enhanced image detection. Valid values:
	//
	// - postImageCheckByVL: image moderation service that integrates large and small models
	//
	// - postImageCheckByVL_cb: image moderation service that integrates large and small models (international edition)
	//
	// - adCheckByVL: ad traffic diversion detection service based on large models
	//
	// - baselineCheckByVL: general-purpose image moderation service based on large models
	//
	// - aigcDetector_explain: AI-generated image detection service (explainable edition)
	//
	// example:
	//
	// postImageCheckByVL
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
