// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDedicatedIpPoolUpdateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetId(v string) *DedicatedIpPoolUpdateResponseBody
	GetId() *string
	SetRequestId(v string) *DedicatedIpPoolUpdateResponseBody
	GetRequestId() *string
}

type DedicatedIpPoolUpdateResponseBody struct {
	// The ID of the IP address pool.
	//
	// example:
	//
	// 55xxxcff-ff22-4c00-854b-8997xxxxxx3a
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The request ID.
	//
	// example:
	//
	// A9724682-1A02-5B00-9644-E13F5FE95556
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DedicatedIpPoolUpdateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DedicatedIpPoolUpdateResponseBody) GoString() string {
	return s.String()
}

func (s *DedicatedIpPoolUpdateResponseBody) GetId() *string {
	return s.Id
}

func (s *DedicatedIpPoolUpdateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DedicatedIpPoolUpdateResponseBody) SetId(v string) *DedicatedIpPoolUpdateResponseBody {
	s.Id = &v
	return s
}

func (s *DedicatedIpPoolUpdateResponseBody) SetRequestId(v string) *DedicatedIpPoolUpdateResponseBody {
	s.RequestId = &v
	return s
}

func (s *DedicatedIpPoolUpdateResponseBody) Validate() error {
	return dara.Validate(s)
}
