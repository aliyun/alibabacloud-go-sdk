// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUploadProtectedOriginalShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBodyShrink(v string) *UploadProtectedOriginalShrinkRequest
	GetBodyShrink() *string
}

type UploadProtectedOriginalShrinkRequest struct {
	// The content is transmitted in Base64 encoding. The decoded original file size ranges from 1 byte to 8 MiB.
	//
	// This parameter is required.
	BodyShrink *string `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UploadProtectedOriginalShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UploadProtectedOriginalShrinkRequest) GoString() string {
	return s.String()
}

func (s *UploadProtectedOriginalShrinkRequest) GetBodyShrink() *string {
	return s.BodyShrink
}

func (s *UploadProtectedOriginalShrinkRequest) SetBodyShrink(v string) *UploadProtectedOriginalShrinkRequest {
	s.BodyShrink = &v
	return s
}

func (s *UploadProtectedOriginalShrinkRequest) Validate() error {
	return dara.Validate(s)
}
