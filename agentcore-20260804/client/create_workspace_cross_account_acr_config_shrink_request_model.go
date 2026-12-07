// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateWorkspaceCrossAccountAcrConfigShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBodyShrink(v string) *CreateWorkspaceCrossAccountAcrConfigShrinkRequest
	GetBodyShrink() *string
}

type CreateWorkspaceCrossAccountAcrConfigShrinkRequest struct {
	// Specifies the ACR Enterprise instance ID and RAM pull role ARN of the account that owns the image for shared use in the current workspace.
	//
	// This parameter is required.
	BodyShrink *string `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateWorkspaceCrossAccountAcrConfigShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkspaceCrossAccountAcrConfigShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateWorkspaceCrossAccountAcrConfigShrinkRequest) GetBodyShrink() *string {
	return s.BodyShrink
}

func (s *CreateWorkspaceCrossAccountAcrConfigShrinkRequest) SetBodyShrink(v string) *CreateWorkspaceCrossAccountAcrConfigShrinkRequest {
	s.BodyShrink = &v
	return s
}

func (s *CreateWorkspaceCrossAccountAcrConfigShrinkRequest) Validate() error {
	return dara.Validate(s)
}
