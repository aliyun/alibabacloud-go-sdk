// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateProjectSecurityRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v string) *UpdateProjectSecurityRequest
	GetBody() *string
}

type UpdateProjectSecurityRequest struct {
	// The request body parameters.
	//
	// example:
	//
	// {
	//
	//   "usingAcl":true,
	//
	//   "usingPolicy":true,
	//
	//   "objectCreatorHasAccessPermission":true,
	//
	//   "objectCreatorHasGrantPermission":true,
	//
	//   "labelSecurity":true,
	//
	//   "enableDownloadPrivilege":true,
	//
	//   "projectProtection":
	//
	//   {
	//
	//   "protected": true/false
	//
	//   "exceptionPolicy":""
	//
	//   },
	//
	// }
	Body *string `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateProjectSecurityRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateProjectSecurityRequest) GoString() string {
	return s.String()
}

func (s *UpdateProjectSecurityRequest) GetBody() *string {
	return s.Body
}

func (s *UpdateProjectSecurityRequest) SetBody(v string) *UpdateProjectSecurityRequest {
	s.Body = &v
	return s
}

func (s *UpdateProjectSecurityRequest) Validate() error {
	return dara.Validate(s)
}
