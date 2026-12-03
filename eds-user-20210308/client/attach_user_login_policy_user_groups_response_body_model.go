// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAttachUserLoginPolicyUserGroupsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *AttachUserLoginPolicyUserGroupsResponseBody
	GetRequestId() *string
}

type AttachUserLoginPolicyUserGroupsResponseBody struct {
	// The unique ID of the request.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s AttachUserLoginPolicyUserGroupsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s AttachUserLoginPolicyUserGroupsResponseBody) GoString() string {
	return s.String()
}

func (s *AttachUserLoginPolicyUserGroupsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *AttachUserLoginPolicyUserGroupsResponseBody) SetRequestId(v string) *AttachUserLoginPolicyUserGroupsResponseBody {
	s.RequestId = &v
	return s
}

func (s *AttachUserLoginPolicyUserGroupsResponseBody) Validate() error {
	return dara.Validate(s)
}
