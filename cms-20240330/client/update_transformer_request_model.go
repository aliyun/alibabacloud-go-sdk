// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTransformerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *TransformerForModify) *UpdateTransformerRequest
	GetBody() *TransformerForModify
	SetWorkspace(v string) *UpdateTransformerRequest
	GetWorkspace() *string
}

type UpdateTransformerRequest struct {
	// The request body.
	Body *TransformerForModify `json:"body,omitempty" xml:"body,omitempty"`
	// The workspace name.
	//
	// example:
	//
	// workspace-test
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s UpdateTransformerRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateTransformerRequest) GoString() string {
	return s.String()
}

func (s *UpdateTransformerRequest) GetBody() *TransformerForModify {
	return s.Body
}

func (s *UpdateTransformerRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *UpdateTransformerRequest) SetBody(v *TransformerForModify) *UpdateTransformerRequest {
	s.Body = v
	return s
}

func (s *UpdateTransformerRequest) SetWorkspace(v string) *UpdateTransformerRequest {
	s.Workspace = &v
	return s
}

func (s *UpdateTransformerRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
