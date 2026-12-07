// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckSasePermissionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAuthorize(v bool) *CheckSasePermissionResponseBody
	GetAuthorize() *bool
	SetRequestId(v string) *CheckSasePermissionResponseBody
	GetRequestId() *string
}

type CheckSasePermissionResponseBody struct {
	// Indicates whether SASE service authorization has been granted.
	Authorize *bool `json:"Authorize,omitempty" xml:"Authorize,omitempty"`
	// The unique ID of the request.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CheckSasePermissionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CheckSasePermissionResponseBody) GoString() string {
	return s.String()
}

func (s *CheckSasePermissionResponseBody) GetAuthorize() *bool {
	return s.Authorize
}

func (s *CheckSasePermissionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CheckSasePermissionResponseBody) SetAuthorize(v bool) *CheckSasePermissionResponseBody {
	s.Authorize = &v
	return s
}

func (s *CheckSasePermissionResponseBody) SetRequestId(v string) *CheckSasePermissionResponseBody {
	s.RequestId = &v
	return s
}

func (s *CheckSasePermissionResponseBody) Validate() error {
	return dara.Validate(s)
}
