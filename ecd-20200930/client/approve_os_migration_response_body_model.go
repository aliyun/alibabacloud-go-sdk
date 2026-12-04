// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iApproveOsMigrationResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ApproveOsMigrationResponseBody
	GetRequestId() *string
}

type ApproveOsMigrationResponseBody struct {
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ApproveOsMigrationResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ApproveOsMigrationResponseBody) GoString() string {
	return s.String()
}

func (s *ApproveOsMigrationResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ApproveOsMigrationResponseBody) SetRequestId(v string) *ApproveOsMigrationResponseBody {
	s.RequestId = &v
	return s
}

func (s *ApproveOsMigrationResponseBody) Validate() error {
	return dara.Validate(s)
}
