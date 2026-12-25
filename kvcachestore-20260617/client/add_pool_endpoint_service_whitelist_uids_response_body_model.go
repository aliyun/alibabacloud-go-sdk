// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddPoolEndpointServiceWhitelistUidsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPoolId(v string) *AddPoolEndpointServiceWhitelistUidsResponseBody
	GetPoolId() *string
	SetRequestId(v string) *AddPoolEndpointServiceWhitelistUidsResponseBody
	GetRequestId() *string
}

type AddPoolEndpointServiceWhitelistUidsResponseBody struct {
	// The ID of the pool to which the whitelist is added.
	//
	// example:
	//
	// kvcs-pool-xxx
	PoolId *string `json:"PoolId,omitempty" xml:"PoolId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// request-id-xxx
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s AddPoolEndpointServiceWhitelistUidsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s AddPoolEndpointServiceWhitelistUidsResponseBody) GoString() string {
	return s.String()
}

func (s *AddPoolEndpointServiceWhitelistUidsResponseBody) GetPoolId() *string {
	return s.PoolId
}

func (s *AddPoolEndpointServiceWhitelistUidsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *AddPoolEndpointServiceWhitelistUidsResponseBody) SetPoolId(v string) *AddPoolEndpointServiceWhitelistUidsResponseBody {
	s.PoolId = &v
	return s
}

func (s *AddPoolEndpointServiceWhitelistUidsResponseBody) SetRequestId(v string) *AddPoolEndpointServiceWhitelistUidsResponseBody {
	s.RequestId = &v
	return s
}

func (s *AddPoolEndpointServiceWhitelistUidsResponseBody) Validate() error {
	return dara.Validate(s)
}
