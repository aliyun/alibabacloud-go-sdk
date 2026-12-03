// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveOrgChildrenResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *RemoveOrgChildrenResponseBody
	GetRequestId() *string
}

type RemoveOrgChildrenResponseBody struct {
	// The unique ID of the request.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s RemoveOrgChildrenResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RemoveOrgChildrenResponseBody) GoString() string {
	return s.String()
}

func (s *RemoveOrgChildrenResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RemoveOrgChildrenResponseBody) SetRequestId(v string) *RemoveOrgChildrenResponseBody {
	s.RequestId = &v
	return s
}

func (s *RemoveOrgChildrenResponseBody) Validate() error {
	return dara.Validate(s)
}
