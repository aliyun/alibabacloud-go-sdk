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
	// Provide at least one field to update. Unprovided fields remain unchanged. To clear the description, pass an empty string for the description field. If the description field is omitted, it is not modified.
	//
	// This parameter is required.
	BodyShrink *string `json:"body,omitempty" xml:"body,omitempty"`
	// Optional. For the same knowledge base, a retry with the same clientToken and identical update content returns the accepted result without making further modifications. If the content differs, an IdempotencyConflict error is returned.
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
