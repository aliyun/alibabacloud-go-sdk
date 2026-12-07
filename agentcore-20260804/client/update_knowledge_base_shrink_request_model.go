// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateKnowledgeBaseShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBodyShrink(v string) *UpdateKnowledgeBaseShrinkRequest
	GetBodyShrink() *string
	SetClientToken(v string) *UpdateKnowledgeBaseShrinkRequest
	GetClientToken() *string
}

type UpdateKnowledgeBaseShrinkRequest struct {
	// The request body for updating a knowledge base. You must provide at least one field to update. Fields that are not provided remain unchanged. You can pass an empty string for the description field to clear the description. If the description field is omitted, it is not modified.
	//
	// This parameter is required.
	BodyShrink *string `json:"body,omitempty" xml:"body,omitempty"`
	// Optional. The client token for idempotency. If a retry is performed on the same knowledge base with the same client token and the same update content, the accepted result is returned without further modifications. If the content is different, an IdempotencyConflict error is returned.
	//
	// example:
	//
	// kb-update-001
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
}

func (s UpdateKnowledgeBaseShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseShrinkRequest) GetBodyShrink() *string {
	return s.BodyShrink
}

func (s *UpdateKnowledgeBaseShrinkRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateKnowledgeBaseShrinkRequest) SetBodyShrink(v string) *UpdateKnowledgeBaseShrinkRequest {
	s.BodyShrink = &v
	return s
}

func (s *UpdateKnowledgeBaseShrinkRequest) SetClientToken(v string) *UpdateKnowledgeBaseShrinkRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateKnowledgeBaseShrinkRequest) Validate() error {
	return dara.Validate(s)
}
