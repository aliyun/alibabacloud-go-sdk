// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCompleteProtectedOriginalUploadShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBodyShrink(v string) *CompleteProtectedOriginalUploadShrinkRequest
	GetBodyShrink() *string
}

type CompleteProtectedOriginalUploadShrinkRequest struct {
	// The original document information. You must use the same asset ID, file size, and checksum as those used when uploading the chunks.
	//
	// This parameter is required.
	BodyShrink *string `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CompleteProtectedOriginalUploadShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CompleteProtectedOriginalUploadShrinkRequest) GoString() string {
	return s.String()
}

func (s *CompleteProtectedOriginalUploadShrinkRequest) GetBodyShrink() *string {
	return s.BodyShrink
}

func (s *CompleteProtectedOriginalUploadShrinkRequest) SetBodyShrink(v string) *CompleteProtectedOriginalUploadShrinkRequest {
	s.BodyShrink = &v
	return s
}

func (s *CompleteProtectedOriginalUploadShrinkRequest) Validate() error {
	return dara.Validate(s)
}
