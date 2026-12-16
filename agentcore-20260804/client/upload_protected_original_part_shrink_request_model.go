// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUploadProtectedOriginalPartShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBodyShrink(v string) *UploadProtectedOriginalPartShrinkRequest
	GetBodyShrink() *string
}

type UploadProtectedOriginalPartShrinkRequest struct {
	// Each part is 4 MiB in size, except for the last part, which can be smaller than 4 MiB. Parts with the same asset ID and file checksum can be uploaded out of order and retried.
	//
	// This parameter is required.
	BodyShrink *string `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UploadProtectedOriginalPartShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UploadProtectedOriginalPartShrinkRequest) GoString() string {
	return s.String()
}

func (s *UploadProtectedOriginalPartShrinkRequest) GetBodyShrink() *string {
	return s.BodyShrink
}

func (s *UploadProtectedOriginalPartShrinkRequest) SetBodyShrink(v string) *UploadProtectedOriginalPartShrinkRequest {
	s.BodyShrink = &v
	return s
}

func (s *UploadProtectedOriginalPartShrinkRequest) Validate() error {
	return dara.Validate(s)
}
