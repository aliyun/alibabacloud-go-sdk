// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPublishDashboardVersionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *PublishDashboardVersionResponseBody
	GetRequestId() *string
	SetRevision(v string) *PublishDashboardVersionResponseBody
	GetRevision() *string
}

type PublishDashboardVersionResponseBody struct {
	// The unique identity of the request. This ID is used for Tracing Analysis and troubleshooting.
	//
	// example:
	//
	// 0A1B2C3D-4E5F-6789-ABCD-EF0123456789
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The incremented Revision of the dashboard after a successful publish. Pass this value as ExpectedRevision in subsequent write operations.
	//
	// example:
	//
	// dash_0123456789abcdef0123456789abcdef.3
	Revision *string `json:"Revision,omitempty" xml:"Revision,omitempty"`
}

func (s PublishDashboardVersionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s PublishDashboardVersionResponseBody) GoString() string {
	return s.String()
}

func (s *PublishDashboardVersionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *PublishDashboardVersionResponseBody) GetRevision() *string {
	return s.Revision
}

func (s *PublishDashboardVersionResponseBody) SetRequestId(v string) *PublishDashboardVersionResponseBody {
	s.RequestId = &v
	return s
}

func (s *PublishDashboardVersionResponseBody) SetRevision(v string) *PublishDashboardVersionResponseBody {
	s.Revision = &v
	return s
}

func (s *PublishDashboardVersionResponseBody) Validate() error {
	return dara.Validate(s)
}
