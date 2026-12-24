// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateChunksShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBodyShrink(v string) *UpdateChunksShrinkRequest
	GetBodyShrink() *string
}

type UpdateChunksShrinkRequest struct {
	// A maximum of 100 items within the same asset.
	//
	// This parameter is required.
	BodyShrink *string `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateChunksShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateChunksShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateChunksShrinkRequest) GetBodyShrink() *string {
	return s.BodyShrink
}

func (s *UpdateChunksShrinkRequest) SetBodyShrink(v string) *UpdateChunksShrinkRequest {
	s.BodyShrink = &v
	return s
}

func (s *UpdateChunksShrinkRequest) Validate() error {
	return dara.Validate(s)
}
