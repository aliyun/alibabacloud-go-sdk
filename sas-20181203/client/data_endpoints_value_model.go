// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDataEndpointsValue interface {
	dara.Model
	String() string
	GoString() string
	SetShareEndpoint(v string) *DataEndpointsValue
	GetShareEndpoint() *string
	SetVpcEndpoint(v string) *DataEndpointsValue
	GetVpcEndpoint() *string
}

type DataEndpointsValue struct {
	// The shared public network access endpoint domain name, which is used to call the service API of the management center over the Internet.
	//
	// example:
	//
	// tds.cn-hangzhou.aliyuncs.com
	ShareEndpoint *string `json:"ShareEndpoint,omitempty" xml:"ShareEndpoint,omitempty"`
	// The VPC internal network access endpoint domain name, which is used to call the service API of the management center from the VPC internal network. This endpoint is paired with the ShareEndpoint.
	//
	// example:
	//
	// vpc-endpoint.example.com
	VpcEndpoint *string `json:"VpcEndpoint,omitempty" xml:"VpcEndpoint,omitempty"`
}

func (s DataEndpointsValue) String() string {
	return dara.Prettify(s)
}

func (s DataEndpointsValue) GoString() string {
	return s.String()
}

func (s *DataEndpointsValue) GetShareEndpoint() *string {
	return s.ShareEndpoint
}

func (s *DataEndpointsValue) GetVpcEndpoint() *string {
	return s.VpcEndpoint
}

func (s *DataEndpointsValue) SetShareEndpoint(v string) *DataEndpointsValue {
	s.ShareEndpoint = &v
	return s
}

func (s *DataEndpointsValue) SetVpcEndpoint(v string) *DataEndpointsValue {
	s.VpcEndpoint = &v
	return s
}

func (s *DataEndpointsValue) Validate() error {
	return dara.Validate(s)
}
