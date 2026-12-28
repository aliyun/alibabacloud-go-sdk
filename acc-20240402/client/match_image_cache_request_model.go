// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMatchImageCacheRequest interface {
	dara.Model
	String() string
	GoString() string
	SetImage(v string) *MatchImageCacheRequest
	GetImage() *string
	SetPlatform(v string) *MatchImageCacheRequest
	GetPlatform() *string
	SetRegionId(v string) *MatchImageCacheRequest
	GetRegionId() *string
}

type MatchImageCacheRequest struct {
	// The name of the container image to be matched.
	//
	// This parameter is required.
	Image *string `json:"Image,omitempty" xml:"Image,omitempty"`
	// The image platform used to match image caches. Default value: `linux/amd64`.
	//
	// example:
	//
	// windows/amd64
	Platform *string `json:"Platform,omitempty" xml:"Platform,omitempty"`
	// The region ID of the image caches to be matched.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s MatchImageCacheRequest) String() string {
	return dara.Prettify(s)
}

func (s MatchImageCacheRequest) GoString() string {
	return s.String()
}

func (s *MatchImageCacheRequest) GetImage() *string {
	return s.Image
}

func (s *MatchImageCacheRequest) GetPlatform() *string {
	return s.Platform
}

func (s *MatchImageCacheRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *MatchImageCacheRequest) SetImage(v string) *MatchImageCacheRequest {
	s.Image = &v
	return s
}

func (s *MatchImageCacheRequest) SetPlatform(v string) *MatchImageCacheRequest {
	s.Platform = &v
	return s
}

func (s *MatchImageCacheRequest) SetRegionId(v string) *MatchImageCacheRequest {
	s.RegionId = &v
	return s
}

func (s *MatchImageCacheRequest) Validate() error {
	return dara.Validate(s)
}
