// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteEndpointResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPoolId(v string) *DeleteEndpointResponseBody
	GetPoolId() *string
	SetRequestId(v string) *DeleteEndpointResponseBody
	GetRequestId() *string
	SetStatus(v string) *DeleteEndpointResponseBody
	GetStatus() *string
}

type DeleteEndpointResponseBody struct {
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
	// The endpoint status after the request is accepted. The value is Deleting. For idempotent requests on deleted records, Deleted is returned.
	//
	// example:
	//
	// Deleting
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s DeleteEndpointResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteEndpointResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteEndpointResponseBody) GetPoolId() *string {
	return s.PoolId
}

func (s *DeleteEndpointResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteEndpointResponseBody) GetStatus() *string {
	return s.Status
}

func (s *DeleteEndpointResponseBody) SetPoolId(v string) *DeleteEndpointResponseBody {
	s.PoolId = &v
	return s
}

func (s *DeleteEndpointResponseBody) SetRequestId(v string) *DeleteEndpointResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteEndpointResponseBody) SetStatus(v string) *DeleteEndpointResponseBody {
	s.Status = &v
	return s
}

func (s *DeleteEndpointResponseBody) Validate() error {
	return dara.Validate(s)
}
