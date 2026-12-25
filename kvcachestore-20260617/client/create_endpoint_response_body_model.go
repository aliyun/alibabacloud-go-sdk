// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateEndpointResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPoolId(v string) *CreateEndpointResponseBody
	GetPoolId() *string
	SetRequestId(v string) *CreateEndpointResponseBody
	GetRequestId() *string
	SetStatus(v string) *CreateEndpointResponseBody
	GetStatus() *string
}

type CreateEndpointResponseBody struct {
	// Pool ID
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
	// The status of the endpoint after the request is accepted.
	//
	// example:
	//
	// Creating
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s CreateEndpointResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateEndpointResponseBody) GoString() string {
	return s.String()
}

func (s *CreateEndpointResponseBody) GetPoolId() *string {
	return s.PoolId
}

func (s *CreateEndpointResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateEndpointResponseBody) GetStatus() *string {
	return s.Status
}

func (s *CreateEndpointResponseBody) SetPoolId(v string) *CreateEndpointResponseBody {
	s.PoolId = &v
	return s
}

func (s *CreateEndpointResponseBody) SetRequestId(v string) *CreateEndpointResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateEndpointResponseBody) SetStatus(v string) *CreateEndpointResponseBody {
	s.Status = &v
	return s
}

func (s *CreateEndpointResponseBody) Validate() error {
	return dara.Validate(s)
}
