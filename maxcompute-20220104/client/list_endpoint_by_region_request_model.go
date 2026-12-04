// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEndpointByRegionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegion(v string) *ListEndpointByRegionRequest
	GetRegion() *string
}

type ListEndpointByRegionRequest struct {
	// The ID of the MaxCompute region to query. If omitted, the region in the request context is used.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
}

func (s ListEndpointByRegionRequest) String() string {
	return dara.Prettify(s)
}

func (s ListEndpointByRegionRequest) GoString() string {
	return s.String()
}

func (s *ListEndpointByRegionRequest) GetRegion() *string {
	return s.Region
}

func (s *ListEndpointByRegionRequest) SetRegion(v string) *ListEndpointByRegionRequest {
	s.Region = &v
	return s
}

func (s *ListEndpointByRegionRequest) Validate() error {
	return dara.Validate(s)
}
