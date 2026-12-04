// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateIpamResourceCidrResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdateIpamResourceCidrResponseBody
	GetRequestId() *string
}

type UpdateIpamResourceCidrResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 49A9DE56-B68C-5FFC-BC06-509D086F287C
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s UpdateIpamResourceCidrResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateIpamResourceCidrResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateIpamResourceCidrResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateIpamResourceCidrResponseBody) SetRequestId(v string) *UpdateIpamResourceCidrResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateIpamResourceCidrResponseBody) Validate() error {
	return dara.Validate(s)
}
