// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdatePoolResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPoolId(v string) *UpdatePoolResponseBody
	GetPoolId() *string
	SetRequestId(v string) *UpdatePoolResponseBody
	GetRequestId() *string
}

type UpdatePoolResponseBody struct {
	// The ID of the modified pool.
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

func (s UpdatePoolResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdatePoolResponseBody) GoString() string {
	return s.String()
}

func (s *UpdatePoolResponseBody) GetPoolId() *string {
	return s.PoolId
}

func (s *UpdatePoolResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdatePoolResponseBody) SetPoolId(v string) *UpdatePoolResponseBody {
	s.PoolId = &v
	return s
}

func (s *UpdatePoolResponseBody) SetRequestId(v string) *UpdatePoolResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdatePoolResponseBody) Validate() error {
	return dara.Validate(s)
}
