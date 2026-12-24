// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSkillMetaShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBodyShrink(v string) *UpdateSkillMetaShrinkRequest
	GetBodyShrink() *string
}

type UpdateSkillMetaShrinkRequest struct {
	// The request body.
	BodyShrink *string `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateSkillMetaShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateSkillMetaShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateSkillMetaShrinkRequest) GetBodyShrink() *string {
	return s.BodyShrink
}

func (s *UpdateSkillMetaShrinkRequest) SetBodyShrink(v string) *UpdateSkillMetaShrinkRequest {
	s.BodyShrink = &v
	return s
}

func (s *UpdateSkillMetaShrinkRequest) Validate() error {
	return dara.Validate(s)
}
