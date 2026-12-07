// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveMemberResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *RemoveMemberResponseBody
	GetRequestId() *string
}

type RemoveMemberResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 01A21B37-A236-1DD4-A131-B194***F77BB
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s RemoveMemberResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RemoveMemberResponseBody) GoString() string {
	return s.String()
}

func (s *RemoveMemberResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RemoveMemberResponseBody) SetRequestId(v string) *RemoveMemberResponseBody {
	s.RequestId = &v
	return s
}

func (s *RemoveMemberResponseBody) Validate() error {
	return dara.Validate(s)
}
