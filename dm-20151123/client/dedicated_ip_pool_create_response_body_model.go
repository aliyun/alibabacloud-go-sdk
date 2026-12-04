// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDedicatedIpPoolCreateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetId(v string) *DedicatedIpPoolCreateResponseBody
	GetId() *string
	SetRequestId(v string) *DedicatedIpPoolCreateResponseBody
	GetRequestId() *string
}

type DedicatedIpPoolCreateResponseBody struct {
	// The ID of the IP address pool.
	//
	// example:
	//
	// b4f9e2a1-6c30-4d85-a072-1e9c5f407b63
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 10A1AD70-E48E-476D-98D9-39BD92193837
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DedicatedIpPoolCreateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DedicatedIpPoolCreateResponseBody) GoString() string {
	return s.String()
}

func (s *DedicatedIpPoolCreateResponseBody) GetId() *string {
	return s.Id
}

func (s *DedicatedIpPoolCreateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DedicatedIpPoolCreateResponseBody) SetId(v string) *DedicatedIpPoolCreateResponseBody {
	s.Id = &v
	return s
}

func (s *DedicatedIpPoolCreateResponseBody) SetRequestId(v string) *DedicatedIpPoolCreateResponseBody {
	s.RequestId = &v
	return s
}

func (s *DedicatedIpPoolCreateResponseBody) Validate() error {
	return dara.Validate(s)
}
