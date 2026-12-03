// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveWaIdsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *RemoveWaIdsResponseBody
	GetRequestId() *string
}

type RemoveWaIdsResponseBody struct {
	// The unique ID of the request.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s RemoveWaIdsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RemoveWaIdsResponseBody) GoString() string {
	return s.String()
}

func (s *RemoveWaIdsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RemoveWaIdsResponseBody) SetRequestId(v string) *RemoveWaIdsResponseBody {
	s.RequestId = &v
	return s
}

func (s *RemoveWaIdsResponseBody) Validate() error {
	return dara.Validate(s)
}
