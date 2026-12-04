// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateNetworkLinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v string) *CreateNetworkLinkRequest
	GetBody() *string
}

type CreateNetworkLinkRequest struct {
	// The JSON request body. The name parameter specifies the connection name, type specifies the connection type, region specifies the region ID, and vpcId specifies the VPC ID. For the PASSTHROUGH type, provide passthroughProperties (vSwitchId and securityGroup). For the REVERSEACCESS type, provide reverseaccessProperties (target and zoneId).
	//
	// example:
	//
	// {"name":"example_link","type":"PASSTHROUGH","region":"cn-hangzhou","vpcId":"vpc-example","passthroughProperties":{"vSwitchId":"vsw-example","securityGroup":"sg-example"}}
	Body *string `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateNetworkLinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateNetworkLinkRequest) GoString() string {
	return s.String()
}

func (s *CreateNetworkLinkRequest) GetBody() *string {
	return s.Body
}

func (s *CreateNetworkLinkRequest) SetBody(v string) *CreateNetworkLinkRequest {
	s.Body = &v
	return s
}

func (s *CreateNetworkLinkRequest) Validate() error {
	return dara.Validate(s)
}
