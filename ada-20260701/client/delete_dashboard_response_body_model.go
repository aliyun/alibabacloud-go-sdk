// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDashboardResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteDashboardResponseBody
	GetRequestId() *string
}

type DeleteDashboardResponseBody struct {
	// The unique identity of the request, used for Tracing Analysis and troubleshooting.
	//
	// example:
	//
	// 0A1B2C3D-4E5F-6789-ABCD-EF0123456789
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DeleteDashboardResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteDashboardResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteDashboardResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteDashboardResponseBody) SetRequestId(v string) *DeleteDashboardResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteDashboardResponseBody) Validate() error {
	return dara.Validate(s)
}
