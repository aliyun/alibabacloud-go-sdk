// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateChunkShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBodyShrink(v string) *UpdateChunkShrinkRequest
	GetBodyShrink() *string
	SetClientToken(v string) *UpdateChunkShrinkRequest
	GetClientToken() *string
}

type UpdateChunkShrinkRequest struct {
	// The chunkToken must be provided, and at least one of content or enabled must be specified.
	//
	// This parameter is required.
	BodyShrink *string `json:"body,omitempty" xml:"body,omitempty"`
	// Required when modifying the content. Used for idempotent retries of asynchronous editing. This parameter is not used as a query parameter for GetAsset. If the same token is used with different parameters, IdempotencyConflict is returned. This parameter can be omitted when only the enabled status is modified, and no asynchronous receipt is created.
	//
	// example:
	//
	// chunk-update-001
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
}

func (s UpdateChunkShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateChunkShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateChunkShrinkRequest) GetBodyShrink() *string {
	return s.BodyShrink
}

func (s *UpdateChunkShrinkRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateChunkShrinkRequest) SetBodyShrink(v string) *UpdateChunkShrinkRequest {
	s.BodyShrink = &v
	return s
}

func (s *UpdateChunkShrinkRequest) SetClientToken(v string) *UpdateChunkShrinkRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateChunkShrinkRequest) Validate() error {
	return dara.Validate(s)
}
