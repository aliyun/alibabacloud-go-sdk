// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCompleteAssetUploadShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBodyShrink(v string) *CompleteAssetUploadShrinkRequest
	GetBodyShrink() *string
}

type CompleteAssetUploadShrinkRequest struct {
	// Explicitly specifies the upload session returned by BeginAssetUpload to prevent delayed confirmations from affecting subsequent uploads.
	//
	// This parameter is required.
	BodyShrink *string `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CompleteAssetUploadShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CompleteAssetUploadShrinkRequest) GoString() string {
	return s.String()
}

func (s *CompleteAssetUploadShrinkRequest) GetBodyShrink() *string {
	return s.BodyShrink
}

func (s *CompleteAssetUploadShrinkRequest) SetBodyShrink(v string) *CompleteAssetUploadShrinkRequest {
	s.BodyShrink = &v
	return s
}

func (s *CompleteAssetUploadShrinkRequest) Validate() error {
	return dara.Validate(s)
}
