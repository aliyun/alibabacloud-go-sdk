// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTransferUserResourcesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *TransferUserResourcesResponseBody
	GetRequestId() *string
}

type TransferUserResourcesResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s TransferUserResourcesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s TransferUserResourcesResponseBody) GoString() string {
	return s.String()
}

func (s *TransferUserResourcesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *TransferUserResourcesResponseBody) SetRequestId(v string) *TransferUserResourcesResponseBody {
	s.RequestId = &v
	return s
}

func (s *TransferUserResourcesResponseBody) Validate() error {
	return dara.Validate(s)
}
