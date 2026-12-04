// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateProjectTrustedProjectsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v string) *UpdateProjectTrustedProjectsRequest
	GetBody() *string
}

type UpdateProjectTrustedProjectsRequest struct {
	// The request body parameters.
	//
	// example:
	//
	// {
	//
	//   "add": [ project name list ], //json array
	//
	//   "remove": [ project name list ] //json array
	//
	// }
	Body *string `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateProjectTrustedProjectsRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateProjectTrustedProjectsRequest) GoString() string {
	return s.String()
}

func (s *UpdateProjectTrustedProjectsRequest) GetBody() *string {
	return s.Body
}

func (s *UpdateProjectTrustedProjectsRequest) SetBody(v string) *UpdateProjectTrustedProjectsRequest {
	s.Body = &v
	return s
}

func (s *UpdateProjectTrustedProjectsRequest) Validate() error {
	return dara.Validate(s)
}
