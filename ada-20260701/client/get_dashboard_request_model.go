// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDashboardRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDashboardId(v string) *GetDashboardRequest
	GetDashboardId() *string
	SetDashboardVersion(v string) *GetDashboardRequest
	GetDashboardVersion() *string
	SetIncludeContent(v bool) *GetDashboardRequest
	GetIncludeContent() *bool
	SetName(v string) *GetDashboardRequest
	GetName() *string
}

type GetDashboardRequest struct {
	// The unique identifier of the dashboard to be queried.
	//
	// example:
	//
	// dash_0123456789abcdef0123456789abcdef
	DashboardId *string `json:"DashboardId,omitempty" xml:"DashboardId,omitempty"`
	// The version number of the dashboard.
	//
	// example:
	//
	// 2
	DashboardVersion *string `json:"DashboardVersion,omitempty" xml:"DashboardVersion,omitempty"`
	// Specifies whether to return the version content.
	//
	// example:
	//
	// false
	IncludeContent *bool `json:"IncludeContent,omitempty" xml:"IncludeContent,omitempty"`
	// The URL name of the dashboard.
	//
	// example:
	//
	// revenue-dashboard
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s GetDashboardRequest) String() string {
	return dara.Prettify(s)
}

func (s GetDashboardRequest) GoString() string {
	return s.String()
}

func (s *GetDashboardRequest) GetDashboardId() *string {
	return s.DashboardId
}

func (s *GetDashboardRequest) GetDashboardVersion() *string {
	return s.DashboardVersion
}

func (s *GetDashboardRequest) GetIncludeContent() *bool {
	return s.IncludeContent
}

func (s *GetDashboardRequest) GetName() *string {
	return s.Name
}

func (s *GetDashboardRequest) SetDashboardId(v string) *GetDashboardRequest {
	s.DashboardId = &v
	return s
}

func (s *GetDashboardRequest) SetDashboardVersion(v string) *GetDashboardRequest {
	s.DashboardVersion = &v
	return s
}

func (s *GetDashboardRequest) SetIncludeContent(v bool) *GetDashboardRequest {
	s.IncludeContent = &v
	return s
}

func (s *GetDashboardRequest) SetName(v string) *GetDashboardRequest {
	s.Name = &v
	return s
}

func (s *GetDashboardRequest) Validate() error {
	return dara.Validate(s)
}
