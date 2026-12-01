// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyNetworkPackageResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ModifyNetworkPackageResponseBody
	GetRequestId() *string
}

type ModifyNetworkPackageResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 269BDB16-2CD8-4865-84BD-11C40BC21DB0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ModifyNetworkPackageResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyNetworkPackageResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyNetworkPackageResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyNetworkPackageResponseBody) SetRequestId(v string) *ModifyNetworkPackageResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyNetworkPackageResponseBody) Validate() error {
	return dara.Validate(s)
}
