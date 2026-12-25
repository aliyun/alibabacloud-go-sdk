// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iImageRemovalProRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAsync(v bool) *ImageRemovalProRequest
	GetAsync() *bool
	SetImageUrl(v string) *ImageRemovalProRequest
	GetImageUrl() *string
	SetMode(v string) *ImageRemovalProRequest
	GetMode() *string
	SetPrompt(v string) *ImageRemovalProRequest
	GetPrompt() *string
}

type ImageRemovalProRequest struct {
	// This parameter is only available for the synchronous API. Specifies whether to invoke the API asynchronously. If this parameter is not specified or is set to false, a synchronous call is made. If this parameter is set to true, an asynchronous call is made.
	//
	// example:
	//
	// false
	Async *bool `json:"Async,omitempty" xml:"Async,omitempty"`
	// The URL of the original image. The image must be in JPG, JPEG, PNG, BMP, or WEBP format.
	//
	// - Synchronous mode: The resolution ranges from 256×256 to 3000×3000 pixels, and the file size is up to 10 MB.
	//
	// - Asynchronous mode: The resolution is 256×256 pixels or larger, the long side is up to 1920 pixels, the short side is up to 1080 pixels, and the file size is up to 5 MB.
	//
	// This parameter is required.
	//
	// example:
	//
	// "https://ae01.alicdn.com/kf/S342f0070dc9f4be09a6cbed34e90dc8fs.jpg"
	ImageUrl *string `json:"ImageUrl,omitempty" xml:"ImageUrl,omitempty"`
	// Valid values: lite and plus. Default value: lite. In lite mode, elements in the image are directly removed without user specification. The Prompt parameter is only used in plus mode, where users can specify the image content to protect.
	//
	// example:
	//
	// plus
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// In plus mode, this parameter specifies the image content to protect. Example: "Protect the size ruler and size codes, and protect all non-brand logo text on the product."
	//
	// example:
	//
	// This is a prompt
	Prompt *string `json:"Prompt,omitempty" xml:"Prompt,omitempty"`
}

func (s ImageRemovalProRequest) String() string {
	return dara.Prettify(s)
}

func (s ImageRemovalProRequest) GoString() string {
	return s.String()
}

func (s *ImageRemovalProRequest) GetAsync() *bool {
	return s.Async
}

func (s *ImageRemovalProRequest) GetImageUrl() *string {
	return s.ImageUrl
}

func (s *ImageRemovalProRequest) GetMode() *string {
	return s.Mode
}

func (s *ImageRemovalProRequest) GetPrompt() *string {
	return s.Prompt
}

func (s *ImageRemovalProRequest) SetAsync(v bool) *ImageRemovalProRequest {
	s.Async = &v
	return s
}

func (s *ImageRemovalProRequest) SetImageUrl(v string) *ImageRemovalProRequest {
	s.ImageUrl = &v
	return s
}

func (s *ImageRemovalProRequest) SetMode(v string) *ImageRemovalProRequest {
	s.Mode = &v
	return s
}

func (s *ImageRemovalProRequest) SetPrompt(v string) *ImageRemovalProRequest {
	s.Prompt = &v
	return s
}

func (s *ImageRemovalProRequest) Validate() error {
	return dara.Validate(s)
}
