// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRevokeRoleFromUsersResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *RevokeRoleFromUsersResponseBody
	GetRequestId() *string
}

type RevokeRoleFromUsersResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 01A21B33-6F92-11E7-BFAF-CB64****AC9C
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s RevokeRoleFromUsersResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RevokeRoleFromUsersResponseBody) GoString() string {
	return s.String()
}

func (s *RevokeRoleFromUsersResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RevokeRoleFromUsersResponseBody) SetRequestId(v string) *RevokeRoleFromUsersResponseBody {
	s.RequestId = &v
	return s
}

func (s *RevokeRoleFromUsersResponseBody) Validate() error {
	return dara.Validate(s)
}
