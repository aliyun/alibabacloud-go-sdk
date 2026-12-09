// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateVpcConnectionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *CreateVpcConnectionRequest
	GetDescription() *string
	SetName(v string) *CreateVpcConnectionRequest
	GetName() *string
	SetVpcId(v string) *CreateVpcConnectionRequest
	GetVpcId() *string
}

type CreateVpcConnectionRequest struct {
	// The description of the network connectivity.
	//
	// example:
	//
	// connection1
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The name of the network connectivity.
	//
	// example:
	//
	// connection1
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The VPC ID.
	//
	// example:
	//
	// vpc-xxx
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s CreateVpcConnectionRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateVpcConnectionRequest) GoString() string {
	return s.String()
}

func (s *CreateVpcConnectionRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateVpcConnectionRequest) GetName() *string {
	return s.Name
}

func (s *CreateVpcConnectionRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *CreateVpcConnectionRequest) SetDescription(v string) *CreateVpcConnectionRequest {
	s.Description = &v
	return s
}

func (s *CreateVpcConnectionRequest) SetName(v string) *CreateVpcConnectionRequest {
	s.Name = &v
	return s
}

func (s *CreateVpcConnectionRequest) SetVpcId(v string) *CreateVpcConnectionRequest {
	s.VpcId = &v
	return s
}

func (s *CreateVpcConnectionRequest) Validate() error {
	return dara.Validate(s)
}
