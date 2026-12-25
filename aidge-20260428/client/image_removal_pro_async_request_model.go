// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iImageRemovalProAsyncRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *ImageRemovalProAsyncRequest
	GetBizId() *string
	SetImageUrl(v string) *ImageRemovalProAsyncRequest
	GetImageUrl() *string
	SetMode(v string) *ImageRemovalProAsyncRequest
	GetMode() *string
	SetPrompt(v string) *ImageRemovalProAsyncRequest
	GetPrompt() *string
}

type ImageRemovalProAsyncRequest struct {
	// The business order ID of the caller. It is recorded upon acceptance and returned as is when querying the asynchronous task result.
	//
	// example:
	//
	// order-20260928-001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The URL of the original image. The image must be in JPG, JPEG, PNG, BMP, or WEBP format. The resolution must be between 256×256 and 3000×3000 pixels, and the file size must be less than or equal to 10 MB.
	//
	// This parameter is required.
	//
	// example:
	//
	// https://ae01.alicdn.com/kf/S342f0070dc9f4be09a6cbed34e90dc8fs.jpg
	ImageUrl *string `json:"ImageUrl,omitempty" xml:"ImageUrl,omitempty"`
	// The erasure mode. Valid values: lite and plus. The lite value uses the original intelligent erasure pipeline, and the plus value uses Vidu 2.5. If this parameter is not passed, is null, or is an empty string, the default value is lite.
	//
	// example:
	//
	// lite
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The content in the image that needs to be protected. The maximum length is 200 characters. This parameter takes effect only in plus mode. You do not need to enter a complete erasure prompt. If this parameter is not passed, is null, or is an empty string, no user protection requirements are added.
	//
	// example:
	//
	// Protect the size ruler and size code, and protect all non-brand logo text on the product
	Prompt *string `json:"Prompt,omitempty" xml:"Prompt,omitempty"`
}

func (s ImageRemovalProAsyncRequest) String() string {
	return dara.Prettify(s)
}

func (s ImageRemovalProAsyncRequest) GoString() string {
	return s.String()
}

func (s *ImageRemovalProAsyncRequest) GetBizId() *string {
	return s.BizId
}

func (s *ImageRemovalProAsyncRequest) GetImageUrl() *string {
	return s.ImageUrl
}

func (s *ImageRemovalProAsyncRequest) GetMode() *string {
	return s.Mode
}

func (s *ImageRemovalProAsyncRequest) GetPrompt() *string {
	return s.Prompt
}

func (s *ImageRemovalProAsyncRequest) SetBizId(v string) *ImageRemovalProAsyncRequest {
	s.BizId = &v
	return s
}

func (s *ImageRemovalProAsyncRequest) SetImageUrl(v string) *ImageRemovalProAsyncRequest {
	s.ImageUrl = &v
	return s
}

func (s *ImageRemovalProAsyncRequest) SetMode(v string) *ImageRemovalProAsyncRequest {
	s.Mode = &v
	return s
}

func (s *ImageRemovalProAsyncRequest) SetPrompt(v string) *ImageRemovalProAsyncRequest {
	s.Prompt = &v
	return s
}

func (s *ImageRemovalProAsyncRequest) Validate() error {
	return dara.Validate(s)
}
