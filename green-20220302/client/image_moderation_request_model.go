// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iImageModerationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetService(v string) *ImageModerationRequest
	GetService() *string
	SetServiceParameters(v string) *ImageModerationRequest
	GetServiceParameters() *string
}

type ImageModerationRequest struct {
	// The detection types supported by Enhanced Image Moderation. Valid values:
	//
	// - postImageCheckByVL: image moderation service integrating large and small models
	//
	// - postImageCheckByVL_cb: image moderation service integrating large and small models (Global Edition)
	//
	// - adCheckByVL: ad traffic diversion detection service based on large models
	//
	// - baselineCheckByVL: general-purpose image moderation large model service
	//
	// - aigcDetectorFull: AI-generated image detection with implicit identifiers
	//
	// - aigcDetector_ultra: AI-generated image detection (Ultimate Edition)
	//
	// example:
	//
	// baselineCheck
	Service *string `json:"Service,omitempty" xml:"Service,omitempty"`
	// The parameter set for the content moderation object. The value is a JSON string.
	//
	// - imageUrl: the URL of the object to be moderated. This parameter is required.
	//
	// - dataId: the data ID of the object to be moderated. This parameter is optional.
	//
	// - referer: the Referer request header, which is used in scenarios such as hotlink protection. This parameter is optional.
	//
	// example:
	//
	// {"imageUrl":"https://img.alicdn.com/tfs/TB1U4r9AeH2gK0jSZJnXXaT1FXa-2880-480.png","dataId":"img1234567"}
	ServiceParameters *string `json:"ServiceParameters,omitempty" xml:"ServiceParameters,omitempty"`
}

func (s ImageModerationRequest) String() string {
	return dara.Prettify(s)
}

func (s ImageModerationRequest) GoString() string {
	return s.String()
}

func (s *ImageModerationRequest) GetService() *string {
	return s.Service
}

func (s *ImageModerationRequest) GetServiceParameters() *string {
	return s.ServiceParameters
}

func (s *ImageModerationRequest) SetService(v string) *ImageModerationRequest {
	s.Service = &v
	return s
}

func (s *ImageModerationRequest) SetServiceParameters(v string) *ImageModerationRequest {
	s.ServiceParameters = &v
	return s
}

func (s *ImageModerationRequest) Validate() error {
	return dara.Validate(s)
}
