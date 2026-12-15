// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateTransformerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *TransformerForModify) *CreateTransformerRequest
	GetBody() *TransformerForModify
	SetWorkspace(v string) *CreateTransformerRequest
	GetWorkspace() *string
}

type CreateTransformerRequest struct {
	// The request body.
	Body *TransformerForModify `json:"body,omitempty" xml:"body,omitempty"`
	// The name of the workspace.
	//
	// example:
	//
	// workspace-test
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s CreateTransformerRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateTransformerRequest) GoString() string {
	return s.String()
}

func (s *CreateTransformerRequest) GetBody() *TransformerForModify {
	return s.Body
}

func (s *CreateTransformerRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *CreateTransformerRequest) SetBody(v *TransformerForModify) *CreateTransformerRequest {
	s.Body = v
	return s
}

func (s *CreateTransformerRequest) SetWorkspace(v string) *CreateTransformerRequest {
	s.Workspace = &v
	return s
}

func (s *CreateTransformerRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
