// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDashboardRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDashboardId(v string) *DeleteDashboardRequest
	GetDashboardId() *string
	SetExpectedRevision(v string) *DeleteDashboardRequest
	GetExpectedRevision() *string
}

type DeleteDashboardRequest struct {
	// The unique identifier of the dashboard to delete.
	//
	// This parameter is required.
	//
	// example:
	//
	// dash_0123456789abcdef0123456789abcdef
	DashboardId *string `json:"DashboardId,omitempty" xml:"DashboardId,omitempty"`
	// Specifies the current `Revision` of the dashboard for optimistic locking validation. If the value does not match, a `409 Conflict.ResourceVersion` error is returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// dash_0123456789abcdef0123456789abcdef.3
	ExpectedRevision *string `json:"ExpectedRevision,omitempty" xml:"ExpectedRevision,omitempty"`
}

func (s DeleteDashboardRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteDashboardRequest) GoString() string {
	return s.String()
}

func (s *DeleteDashboardRequest) GetDashboardId() *string {
	return s.DashboardId
}

func (s *DeleteDashboardRequest) GetExpectedRevision() *string {
	return s.ExpectedRevision
}

func (s *DeleteDashboardRequest) SetDashboardId(v string) *DeleteDashboardRequest {
	s.DashboardId = &v
	return s
}

func (s *DeleteDashboardRequest) SetExpectedRevision(v string) *DeleteDashboardRequest {
	s.ExpectedRevision = &v
	return s
}

func (s *DeleteDashboardRequest) Validate() error {
	return dara.Validate(s)
}
