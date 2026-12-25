// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAssetShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBodyShrink(v string) *UpdateAssetShrinkRequest
	GetBodyShrink() *string
}

type UpdateAssetShrinkRequest struct {
	// At least one of the following fields must be provided: name, enabled, metadata, or chunkConfiguration.
	//
	// This parameter is required.
	BodyShrink *string `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateAssetShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAssetShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateAssetShrinkRequest) GetBodyShrink() *string {
	return s.BodyShrink
}

func (s *UpdateAssetShrinkRequest) SetBodyShrink(v string) *UpdateAssetShrinkRequest {
	s.BodyShrink = &v
	return s
}

func (s *UpdateAssetShrinkRequest) Validate() error {
	return dara.Validate(s)
}
