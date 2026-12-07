// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateWorkspaceCrossAccountAcrConfigShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBodyShrink(v string) *UpdateWorkspaceCrossAccountAcrConfigShrinkRequest
	GetBodyShrink() *string
}

type UpdateWorkspaceCrossAccountAcrConfigShrinkRequest struct {
	// Specifies the new RAM pull role ARN and the impactToken obtained when the user confirms the list of associated agents. This credential is required even if the list is empty.
	//
	// This parameter is required.
	BodyShrink *string `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateWorkspaceCrossAccountAcrConfigShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateWorkspaceCrossAccountAcrConfigShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateWorkspaceCrossAccountAcrConfigShrinkRequest) GetBodyShrink() *string {
	return s.BodyShrink
}

func (s *UpdateWorkspaceCrossAccountAcrConfigShrinkRequest) SetBodyShrink(v string) *UpdateWorkspaceCrossAccountAcrConfigShrinkRequest {
	s.BodyShrink = &v
	return s
}

func (s *UpdateWorkspaceCrossAccountAcrConfigShrinkRequest) Validate() error {
	return dara.Validate(s)
}
