// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMatchImageCacheResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetImage(v string) *MatchImageCacheResponseBody
	GetImage() *string
	SetImageCacheId(v string) *MatchImageCacheResponseBody
	GetImageCacheId() *string
	SetRequestId(v string) *MatchImageCacheResponseBody
	GetRequestId() *string
	SetSize(v int32) *MatchImageCacheResponseBody
	GetSize() *int32
}

type MatchImageCacheResponseBody struct {
	// The name of the container image in the matched image cache.
	Image *string `json:"Image,omitempty" xml:"Image,omitempty"`
	// The ID of the matched image cache.
	//
	// example:
	//
	// imc-bp1dj*****
	ImageCacheId *string `json:"ImageCacheId,omitempty" xml:"ImageCacheId,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 0E234675-3465-4CC3-9D0F-9A864BC*****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The size of the matched image cache. Unit: GiB.
	//
	// example:
	//
	// 8
	Size *int32 `json:"Size,omitempty" xml:"Size,omitempty"`
}

func (s MatchImageCacheResponseBody) String() string {
	return dara.Prettify(s)
}

func (s MatchImageCacheResponseBody) GoString() string {
	return s.String()
}

func (s *MatchImageCacheResponseBody) GetImage() *string {
	return s.Image
}

func (s *MatchImageCacheResponseBody) GetImageCacheId() *string {
	return s.ImageCacheId
}

func (s *MatchImageCacheResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *MatchImageCacheResponseBody) GetSize() *int32 {
	return s.Size
}

func (s *MatchImageCacheResponseBody) SetImage(v string) *MatchImageCacheResponseBody {
	s.Image = &v
	return s
}

func (s *MatchImageCacheResponseBody) SetImageCacheId(v string) *MatchImageCacheResponseBody {
	s.ImageCacheId = &v
	return s
}

func (s *MatchImageCacheResponseBody) SetRequestId(v string) *MatchImageCacheResponseBody {
	s.RequestId = &v
	return s
}

func (s *MatchImageCacheResponseBody) SetSize(v int32) *MatchImageCacheResponseBody {
	s.Size = &v
	return s
}

func (s *MatchImageCacheResponseBody) Validate() error {
	return dara.Validate(s)
}
