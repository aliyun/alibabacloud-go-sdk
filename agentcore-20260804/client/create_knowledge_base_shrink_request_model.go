// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateKnowledgeBaseShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBodyShrink(v string) *CreateKnowledgeBaseShrinkRequest
	GetBodyShrink() *string
	SetClientToken(v string) *CreateKnowledgeBaseShrinkRequest
	GetClientToken() *string
}

type CreateKnowledgeBaseShrinkRequest struct {
	// The request parameters for creating a knowledge base.
	//
	// This parameter is required.
	BodyShrink *string `json:"body,omitempty" xml:"body,omitempty"`
	// The optional idempotency token for the creation request. If provided, it must be a non-blank string with a maximum length of 128 characters. Within the same workspace, the same token and identical request return the original result, while a different request returns an IdempotencyConflict error. If not provided, each call is processed as a new request, and idempotency across request retries is not guaranteed. Creation with the same name is still subject to the name uniqueness constraint.
	//
	// example:
	//
	// kb-create-001
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
}

func (s CreateKnowledgeBaseShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseShrinkRequest) GetBodyShrink() *string {
	return s.BodyShrink
}

func (s *CreateKnowledgeBaseShrinkRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateKnowledgeBaseShrinkRequest) SetBodyShrink(v string) *CreateKnowledgeBaseShrinkRequest {
	s.BodyShrink = &v
	return s
}

func (s *CreateKnowledgeBaseShrinkRequest) SetClientToken(v string) *CreateKnowledgeBaseShrinkRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateKnowledgeBaseShrinkRequest) Validate() error {
	return dara.Validate(s)
}
