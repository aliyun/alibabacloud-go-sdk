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
	// Provide at least one field to be updated. Unprovided fields remain unchanged. For the description field, passing an empty string clears the description, while omitting it leaves the description unmodified.
	//
	// This parameter is required.
	BodyShrink *string `json:"body,omitempty" xml:"body,omitempty"`
	// Optional. For the same knowledge base, a retry with the same clientToken and identical update content returns the accepted result without further modification. If the content differs, an IdempotencyConflict error is returned.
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
