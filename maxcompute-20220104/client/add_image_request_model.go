// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddImageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v string) *AddImageRequest
	GetBody() *string
	SetName(v string) *AddImageRequest
	GetName() *string
}

type AddImageRequest struct {
	// The JSON request body. The namespace, repository, and version parameters specify the image namespace, repository, and version tag, respectively. For Enterprise Edition images, you must specify imageInstance. You can set vpcId, vSwitchId, and securityGroupId based on your access requirements. The comment parameter is used to add remarks.
	//
	// example:
	//
	// {"namespace":"example_namespace","repository":"example_python","version":"1.0","comment":"Python data processing environment"}
	Body *string `json:"body,omitempty" xml:"body,omitempty"`
	// The name of the image.
	//
	// This parameter is required.
	//
	// example:
	//
	// example_python_image
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s AddImageRequest) String() string {
	return dara.Prettify(s)
}

func (s AddImageRequest) GoString() string {
	return s.String()
}

func (s *AddImageRequest) GetBody() *string {
	return s.Body
}

func (s *AddImageRequest) GetName() *string {
	return s.Name
}

func (s *AddImageRequest) SetBody(v string) *AddImageRequest {
	s.Body = &v
	return s
}

func (s *AddImageRequest) SetName(v string) *AddImageRequest {
	s.Name = &v
	return s
}

func (s *AddImageRequest) Validate() error {
	return dara.Validate(s)
}
