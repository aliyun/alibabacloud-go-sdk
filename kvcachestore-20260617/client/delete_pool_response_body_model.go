// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeletePoolResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPoolId(v string) *DeletePoolResponseBody
	GetPoolId() *string
	SetRequestId(v string) *DeletePoolResponseBody
	GetRequestId() *string
}

type DeletePoolResponseBody struct {
	// Deleted Pool ID
	//
	// example:
	//
	// kvcs-pool-xxx
	PoolId *string `json:"PoolId,omitempty" xml:"PoolId,omitempty"`
	// Request ID
	//
	// example:
	//
	// request-id-xxx
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DeletePoolResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeletePoolResponseBody) GoString() string {
	return s.String()
}

func (s *DeletePoolResponseBody) GetPoolId() *string {
	return s.PoolId
}

func (s *DeletePoolResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeletePoolResponseBody) SetPoolId(v string) *DeletePoolResponseBody {
	s.PoolId = &v
	return s
}

func (s *DeletePoolResponseBody) SetRequestId(v string) *DeletePoolResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeletePoolResponseBody) Validate() error {
	return dara.Validate(s)
}
