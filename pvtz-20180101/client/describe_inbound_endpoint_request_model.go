// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeInboundEndpointRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndpointId(v string) *DescribeInboundEndpointRequest
	GetEndpointId() *string
	SetLang(v string) *DescribeInboundEndpointRequest
	GetLang() *string
}

type DescribeInboundEndpointRequest struct {
	// The endpoint ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 872630462376975360
	EndpointId *string `json:"EndpointId,omitempty" xml:"EndpointId,omitempty"`
	// The language.
	//
	// example:
	//
	// en
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
}

func (s DescribeInboundEndpointRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeInboundEndpointRequest) GoString() string {
	return s.String()
}

func (s *DescribeInboundEndpointRequest) GetEndpointId() *string {
	return s.EndpointId
}

func (s *DescribeInboundEndpointRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeInboundEndpointRequest) SetEndpointId(v string) *DescribeInboundEndpointRequest {
	s.EndpointId = &v
	return s
}

func (s *DescribeInboundEndpointRequest) SetLang(v string) *DescribeInboundEndpointRequest {
	s.Lang = &v
	return s
}

func (s *DescribeInboundEndpointRequest) Validate() error {
	return dara.Validate(s)
}
