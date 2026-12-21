// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRestoreDashboardVersionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDashboardId(v string) *RestoreDashboardVersionRequest
	GetDashboardId() *string
	SetDashboardVersion(v string) *RestoreDashboardVersionRequest
	GetDashboardVersion() *string
	SetExpectedRevision(v string) *RestoreDashboardVersionRequest
	GetExpectedRevision() *string
}

type RestoreDashboardVersionRequest struct {
	// The unique identifier of the target dashboard.
	//
	// This parameter is required.
	//
	// example:
	//
	// dash_0123456789abcdef0123456789abcdef
	DashboardId *string `json:"DashboardId,omitempty" xml:"DashboardId,omitempty"`
	// The historical version number to restore. The value is a positive integer string.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	DashboardVersion *string `json:"DashboardVersion,omitempty" xml:"DashboardVersion,omitempty"`
	// The current `Revision` of the dashboard, which is passed as-is for optimistic locking validation. If the value does not match, a `409 Conflict.ResourceVersion` error is returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// dash_0123456789abcdef0123456789abcdef.3
	ExpectedRevision *string `json:"ExpectedRevision,omitempty" xml:"ExpectedRevision,omitempty"`
}

func (s RestoreDashboardVersionRequest) String() string {
	return dara.Prettify(s)
}

func (s RestoreDashboardVersionRequest) GoString() string {
	return s.String()
}

func (s *RestoreDashboardVersionRequest) GetDashboardId() *string {
	return s.DashboardId
}

func (s *RestoreDashboardVersionRequest) GetDashboardVersion() *string {
	return s.DashboardVersion
}

func (s *RestoreDashboardVersionRequest) GetExpectedRevision() *string {
	return s.ExpectedRevision
}

func (s *RestoreDashboardVersionRequest) SetDashboardId(v string) *RestoreDashboardVersionRequest {
	s.DashboardId = &v
	return s
}

func (s *RestoreDashboardVersionRequest) SetDashboardVersion(v string) *RestoreDashboardVersionRequest {
	s.DashboardVersion = &v
	return s
}

func (s *RestoreDashboardVersionRequest) SetExpectedRevision(v string) *RestoreDashboardVersionRequest {
	s.ExpectedRevision = &v
	return s
}

func (s *RestoreDashboardVersionRequest) Validate() error {
	return dara.Validate(s)
}
