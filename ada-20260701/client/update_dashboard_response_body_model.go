// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDashboardResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDashboard(v *UpdateDashboardResponseBodyDashboard) *UpdateDashboardResponseBody
	GetDashboard() *UpdateDashboardResponseBodyDashboard
	SetRequestId(v string) *UpdateDashboardResponseBody
	GetRequestId() *string
	SetRevision(v string) *UpdateDashboardResponseBody
	GetRevision() *string
	SetVersion(v string) *UpdateDashboardResponseBody
	GetVersion() *string
}

type UpdateDashboardResponseBody struct {
	// The dashboard metadata.
	//
	// example:
	//
	// {"DashboardId":"dash_0123456789abcdef0123456789abcdef","Name":"revenue-overview","Title":"Revenue Overview Dashboard (Quarterly)","Description":"Displays quarterly revenue and year-over-year changes by region.","LatestVersion":"2","PublishedVersion":"1","Permission":"OWNER","Revision":"dash_0123456789abcdef0123456789abcdef.3","GmtCreate":1795140000000,"GmtModified":1795140600000}
	Dashboard *UpdateDashboardResponseBodyDashboard `json:"Dashboard,omitempty" xml:"Dashboard,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 0A1B2C3D-4E5F-6789-ABCD-EF0123456789
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The updated concurrency control version number.
	//
	// example:
	//
	// dash_0123456789abcdef0123456789abcdef.3
	Revision *string `json:"Revision,omitempty" xml:"Revision,omitempty"`
	// The new version number.
	//
	// example:
	//
	// 3
	Version *string `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s UpdateDashboardResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateDashboardResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateDashboardResponseBody) GetDashboard() *UpdateDashboardResponseBodyDashboard {
	return s.Dashboard
}

func (s *UpdateDashboardResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateDashboardResponseBody) GetRevision() *string {
	return s.Revision
}

func (s *UpdateDashboardResponseBody) GetVersion() *string {
	return s.Version
}

func (s *UpdateDashboardResponseBody) SetDashboard(v *UpdateDashboardResponseBodyDashboard) *UpdateDashboardResponseBody {
	s.Dashboard = v
	return s
}

func (s *UpdateDashboardResponseBody) SetRequestId(v string) *UpdateDashboardResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateDashboardResponseBody) SetRevision(v string) *UpdateDashboardResponseBody {
	s.Revision = &v
	return s
}

func (s *UpdateDashboardResponseBody) SetVersion(v string) *UpdateDashboardResponseBody {
	s.Version = &v
	return s
}

func (s *UpdateDashboardResponseBody) Validate() error {
	if s.Dashboard != nil {
		if err := s.Dashboard.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateDashboardResponseBodyDashboard struct {
	// The ID of the dashboard.
	//
	// example:
	//
	// dash_0123456789abcdef0123456789abcdef
	DashboardId *string `json:"DashboardId,omitempty" xml:"DashboardId,omitempty"`
	// The dashboard description.
	//
	// example:
	//
	// Displays daily revenue and order trends for core channels
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The creation time.
	//
	// example:
	//
	// 1795140000000
	GmtCreate *int64 `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The last modified time.
	//
	// example:
	//
	// 1795140300000
	GmtModified *int64 `json:"GmtModified,omitempty" xml:"GmtModified,omitempty"`
	// The latest version number.
	//
	// example:
	//
	// 2
	LatestVersion *string `json:"LatestVersion,omitempty" xml:"LatestVersion,omitempty"`
	// The URL name.
	//
	// example:
	//
	// revenue-dashboard
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The current permission.
	//
	// example:
	//
	// OWNER
	Permission *string `json:"Permission,omitempty" xml:"Permission,omitempty"`
	// The published version number.
	//
	// example:
	//
	// 1
	PublishedVersion *string `json:"PublishedVersion,omitempty" xml:"PublishedVersion,omitempty"`
	// The concurrency control version number.
	//
	// example:
	//
	// dash_0123456789abcdef0123456789abcdef.2
	Revision *string `json:"Revision,omitempty" xml:"Revision,omitempty"`
	// The temporary signed access URL for the dashboard thumbnail (WebP image, recommended size 1200×630, no pixel size limit enforced by the server). Not returned if no thumbnail has been generated. In common metadata and list queries: `READ` only reads the published version; `OWNER` and `EDIT` prioritize reading the latest version and fall back to the published version if the image is missing. In `GetDashboard(IncludeContent=true)` with a specified `DashboardVersion`, only the target snapshot is signed (no fallback if the image is missing, and `READ` can only read the published version). In `UpdateDashboard`, the response for binding a thumbnail directly signs the thumbnail bound in this request.
	//
	// example:
	//
	// https://example-bucket.oss-cn-hangzhou.aliyuncs.com/snapshot-thumbnail/demo.webp
	ThumbnailUrl *string `json:"ThumbnailUrl,omitempty" xml:"ThumbnailUrl,omitempty"`
	// The display title.
	//
	// example:
	//
	// Revenue Overview Dashboard
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s UpdateDashboardResponseBodyDashboard) String() string {
	return dara.Prettify(s)
}

func (s UpdateDashboardResponseBodyDashboard) GoString() string {
	return s.String()
}

func (s *UpdateDashboardResponseBodyDashboard) GetDashboardId() *string {
	return s.DashboardId
}

func (s *UpdateDashboardResponseBodyDashboard) GetDescription() *string {
	return s.Description
}

func (s *UpdateDashboardResponseBodyDashboard) GetGmtCreate() *int64 {
	return s.GmtCreate
}

func (s *UpdateDashboardResponseBodyDashboard) GetGmtModified() *int64 {
	return s.GmtModified
}

func (s *UpdateDashboardResponseBodyDashboard) GetLatestVersion() *string {
	return s.LatestVersion
}

func (s *UpdateDashboardResponseBodyDashboard) GetName() *string {
	return s.Name
}

func (s *UpdateDashboardResponseBodyDashboard) GetPermission() *string {
	return s.Permission
}

func (s *UpdateDashboardResponseBodyDashboard) GetPublishedVersion() *string {
	return s.PublishedVersion
}

func (s *UpdateDashboardResponseBodyDashboard) GetRevision() *string {
	return s.Revision
}

func (s *UpdateDashboardResponseBodyDashboard) GetThumbnailUrl() *string {
	return s.ThumbnailUrl
}

func (s *UpdateDashboardResponseBodyDashboard) GetTitle() *string {
	return s.Title
}

func (s *UpdateDashboardResponseBodyDashboard) SetDashboardId(v string) *UpdateDashboardResponseBodyDashboard {
	s.DashboardId = &v
	return s
}

func (s *UpdateDashboardResponseBodyDashboard) SetDescription(v string) *UpdateDashboardResponseBodyDashboard {
	s.Description = &v
	return s
}

func (s *UpdateDashboardResponseBodyDashboard) SetGmtCreate(v int64) *UpdateDashboardResponseBodyDashboard {
	s.GmtCreate = &v
	return s
}

func (s *UpdateDashboardResponseBodyDashboard) SetGmtModified(v int64) *UpdateDashboardResponseBodyDashboard {
	s.GmtModified = &v
	return s
}

func (s *UpdateDashboardResponseBodyDashboard) SetLatestVersion(v string) *UpdateDashboardResponseBodyDashboard {
	s.LatestVersion = &v
	return s
}

func (s *UpdateDashboardResponseBodyDashboard) SetName(v string) *UpdateDashboardResponseBodyDashboard {
	s.Name = &v
	return s
}

func (s *UpdateDashboardResponseBodyDashboard) SetPermission(v string) *UpdateDashboardResponseBodyDashboard {
	s.Permission = &v
	return s
}

func (s *UpdateDashboardResponseBodyDashboard) SetPublishedVersion(v string) *UpdateDashboardResponseBodyDashboard {
	s.PublishedVersion = &v
	return s
}

func (s *UpdateDashboardResponseBodyDashboard) SetRevision(v string) *UpdateDashboardResponseBodyDashboard {
	s.Revision = &v
	return s
}

func (s *UpdateDashboardResponseBodyDashboard) SetThumbnailUrl(v string) *UpdateDashboardResponseBodyDashboard {
	s.ThumbnailUrl = &v
	return s
}

func (s *UpdateDashboardResponseBodyDashboard) SetTitle(v string) *UpdateDashboardResponseBodyDashboard {
	s.Title = &v
	return s
}

func (s *UpdateDashboardResponseBodyDashboard) Validate() error {
	return dara.Validate(s)
}
