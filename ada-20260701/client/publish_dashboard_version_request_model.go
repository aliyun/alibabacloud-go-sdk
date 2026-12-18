// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPublishDashboardVersionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDashboardId(v string) *PublishDashboardVersionRequest
	GetDashboardId() *string
	SetDashboardVersion(v string) *PublishDashboardVersionRequest
	GetDashboardVersion() *string
	SetExpectedRevision(v string) *PublishDashboardVersionRequest
	GetExpectedRevision() *string
}

type PublishDashboardVersionRequest struct {
	// The unique identifier of the target dashboard.
	//
	// This parameter is required.
	//
	// example:
	//
	// dash_0123456789abcdef0123456789abcdef
	DashboardId *string `json:"DashboardId,omitempty" xml:"DashboardId,omitempty"`
	// The version number of the dashboard to publish externally. This value is a string representing a positive integer.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2
	DashboardVersion *string `json:"DashboardVersion,omitempty" xml:"DashboardVersion,omitempty"`
	// Pass the current Revision of the dashboard as-is for optimistic lock validation. Returns 409 Conflict.ResourceVersion if the value does not match.
	//
	// This parameter is required.
	//
	// example:
	//
	// dash_0123456789abcdef0123456789abcdef.2
	ExpectedRevision *string `json:"ExpectedRevision,omitempty" xml:"ExpectedRevision,omitempty"`
}

func (s PublishDashboardVersionRequest) String() string {
	return dara.Prettify(s)
}

func (s PublishDashboardVersionRequest) GoString() string {
	return s.String()
}

func (s *PublishDashboardVersionRequest) GetDashboardId() *string {
	return s.DashboardId
}

func (s *PublishDashboardVersionRequest) GetDashboardVersion() *string {
	return s.DashboardVersion
}

func (s *PublishDashboardVersionRequest) GetExpectedRevision() *string {
	return s.ExpectedRevision
}

func (s *PublishDashboardVersionRequest) SetDashboardId(v string) *PublishDashboardVersionRequest {
	s.DashboardId = &v
	return s
}

func (s *PublishDashboardVersionRequest) SetDashboardVersion(v string) *PublishDashboardVersionRequest {
	s.DashboardVersion = &v
	return s
}

func (s *PublishDashboardVersionRequest) SetExpectedRevision(v string) *PublishDashboardVersionRequest {
	s.ExpectedRevision = &v
	return s
}

func (s *PublishDashboardVersionRequest) Validate() error {
	return dara.Validate(s)
}
