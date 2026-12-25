// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteEndpointRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPoolId(v string) *DeleteEndpointRequest
	GetPoolId() *string
	SetPrivatelinkEndpointId(v string) *DeleteEndpointRequest
	GetPrivatelinkEndpointId() *string
	SetRegionId(v string) *DeleteEndpointRequest
	GetRegionId() *string
}

type DeleteEndpointRequest struct {
	// The pool ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// kvcs-pool-xxx
	PoolId *string `json:"PoolId,omitempty" xml:"PoolId,omitempty"`
	// The user-side PrivateLink endpoint ID. If this parameter is omitted, the latest record in the pool is located, including deleted records. An idempotent success response is returned for already deleted records. This covers scenarios where creation failed and no ID was generated.
	//
	// example:
	//
	// ep-xxx
	PrivatelinkEndpointId *string `json:"PrivatelinkEndpointId,omitempty" xml:"PrivatelinkEndpointId,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s DeleteEndpointRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteEndpointRequest) GoString() string {
	return s.String()
}

func (s *DeleteEndpointRequest) GetPoolId() *string {
	return s.PoolId
}

func (s *DeleteEndpointRequest) GetPrivatelinkEndpointId() *string {
	return s.PrivatelinkEndpointId
}

func (s *DeleteEndpointRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DeleteEndpointRequest) SetPoolId(v string) *DeleteEndpointRequest {
	s.PoolId = &v
	return s
}

func (s *DeleteEndpointRequest) SetPrivatelinkEndpointId(v string) *DeleteEndpointRequest {
	s.PrivatelinkEndpointId = &v
	return s
}

func (s *DeleteEndpointRequest) SetRegionId(v string) *DeleteEndpointRequest {
	s.RegionId = &v
	return s
}

func (s *DeleteEndpointRequest) Validate() error {
	return dara.Validate(s)
}
