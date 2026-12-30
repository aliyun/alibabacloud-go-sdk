// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDashboardResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDashboard(v *CreateDashboardResponseBodyDashboard) *CreateDashboardResponseBody
	GetDashboard() *CreateDashboardResponseBodyDashboard
	SetRequestId(v string) *CreateDashboardResponseBody
	GetRequestId() *string
	SetVersion(v string) *CreateDashboardResponseBody
	GetVersion() *string
}

type CreateDashboardResponseBody struct {
	// The metadata object of the created dashboard.
	//
	// example:
	//
	// {"DashboardId":"dash_0123456789abcdef0123456789abcdef","Name":"revenue-dashboard","Title":"Revenue overview dashboard","Description":"Displays the daily revenue and order trends of core channels.","LatestVersion":"1","Permission":"OWNER","Revision":"dash_0123456789abcdef0123456789abcdef.1","GmtCreate":1795140000000,"GmtModified":1795140000000}
	Dashboard *CreateDashboardResponseBodyDashboard `json:"Dashboard,omitempty" xml:"Dashboard,omitempty" type:"Struct"`
	// The unique identity of the request, which is used for Tracing Analysis and troubleshooting.
	//
	// example:
	//
	// 0A1B2C3D-4E5F-6789-ABCD-EF0123456789
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The initial version number generated for the newly created dashboard, which is usually 1.
	//
	// example:
	//
	// 1
	Version *string `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s CreateDashboardResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateDashboardResponseBody) GoString() string {
	return s.String()
}

func (s *CreateDashboardResponseBody) GetDashboard() *CreateDashboardResponseBodyDashboard {
	return s.Dashboard
}

func (s *CreateDashboardResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateDashboardResponseBody) GetVersion() *string {
	return s.Version
}

func (s *CreateDashboardResponseBody) SetDashboard(v *CreateDashboardResponseBodyDashboard) *CreateDashboardResponseBody {
	s.Dashboard = v
	return s
}

func (s *CreateDashboardResponseBody) SetRequestId(v string) *CreateDashboardResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateDashboardResponseBody) SetVersion(v string) *CreateDashboardResponseBody {
	s.Version = &v
	return s
}

func (s *CreateDashboardResponseBody) Validate() error {
	if s.Dashboard != nil {
		if err := s.Dashboard.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateDashboardResponseBodyDashboard struct {
	// The unique identifier of the dashboard.
	//
	// example:
	//
	// dash_0123456789abcdef0123456789abcdef
	DashboardId *string `json:"DashboardId,omitempty" xml:"DashboardId,omitempty"`
	// The description of the dashboard. It can be up to 2,000 characters in length. If not set, it is an empty string.
	//
	// example:
	//
	// Displays the daily revenue and order trends of core channels
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The time when the dashboard was created (UNIX timestamp in milliseconds).
	//
	// example:
	//
	// 1795140000000
	GmtCreate *int64 `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The time when the dashboard was last modified (UNIX timestamp in milliseconds).
	//
	// example:
	//
	// 1795140300000
	GmtModified *int64 `json:"GmtModified,omitempty" xml:"GmtModified,omitempty"`
	// The latest saved version number of the dashboard, which monotonically increases starting from 1.
	//
	// example:
	//
	// 2
	LatestVersion *string `json:"LatestVersion,omitempty" xml:"LatestVersion,omitempty"`
	// The URL name of the dashboard, which must be unique within the same tenant. It contains only lowercase letters, digits, underscores, and hyphens, and must be 1 to 128 characters in length.
	//
	// example:
	//
	// revenue-dashboard
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The permission level of the current caller for the dashboard. Valid values: OWNER (owner, including the override right of the primary account administrator), EDIT (editable), and READ (read-only).
	//
	// example:
	//
	// OWNER
	Permission *string `json:"Permission,omitempty" xml:"Permission,omitempty"`
	// The currently published version number. This field is not returned if the dashboard has not been published.
	//
	// example:
	//
	// 1
	PublishedVersion *string `json:"PublishedVersion,omitempty" xml:"PublishedVersion,omitempty"`
	// The concurrency control version number of the dashboard (opaque string). You must pass it as is for ExpectedRevision when performing subsequent write operations.
	//
	// example:
	//
	// dash_0123456789abcdef0123456789abcdef.2
	Revision *string `json:"Revision,omitempty" xml:"Revision,omitempty"`
	// The temporary signed access URL for the dashboard thumbnail (WebP image, recommended size 1200×630, no pixel size limit enforced by the server). This field is not returned if the thumbnail has not been generated. In common metadata and list queries: READ reads only the published version. OWNER or EDIT prioritizes reading the latest version and falls back to the published version if the image is missing. When DashboardVersion is specified in GetDashboard(IncludeContent=true), only the target snapshot is signed (no fallback if the image is missing, and READ can only read the published version). When UpdateDashboard binds a thumbnail, the response directly signs the bound thumbnail.
	//
	// example:
	//
	// https://example-bucket.oss-cn-hangzhou.aliyuncs.com/snapshot-thumbnail/demo.webp
	ThumbnailUrl *string `json:"ThumbnailUrl,omitempty" xml:"ThumbnailUrl,omitempty"`
	// The display title of the dashboard. It must be 1 to 128 characters in length.
	//
	// example:
	//
	// Revenue overview dashboard
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s CreateDashboardResponseBodyDashboard) String() string {
	return dara.Prettify(s)
}

func (s CreateDashboardResponseBodyDashboard) GoString() string {
	return s.String()
}

func (s *CreateDashboardResponseBodyDashboard) GetDashboardId() *string {
	return s.DashboardId
}

func (s *CreateDashboardResponseBodyDashboard) GetDescription() *string {
	return s.Description
}

func (s *CreateDashboardResponseBodyDashboard) GetGmtCreate() *int64 {
	return s.GmtCreate
}

func (s *CreateDashboardResponseBodyDashboard) GetGmtModified() *int64 {
	return s.GmtModified
}

func (s *CreateDashboardResponseBodyDashboard) GetLatestVersion() *string {
	return s.LatestVersion
}

func (s *CreateDashboardResponseBodyDashboard) GetName() *string {
	return s.Name
}

func (s *CreateDashboardResponseBodyDashboard) GetPermission() *string {
	return s.Permission
}

func (s *CreateDashboardResponseBodyDashboard) GetPublishedVersion() *string {
	return s.PublishedVersion
}

func (s *CreateDashboardResponseBodyDashboard) GetRevision() *string {
	return s.Revision
}

func (s *CreateDashboardResponseBodyDashboard) GetThumbnailUrl() *string {
	return s.ThumbnailUrl
}

func (s *CreateDashboardResponseBodyDashboard) GetTitle() *string {
	return s.Title
}

func (s *CreateDashboardResponseBodyDashboard) SetDashboardId(v string) *CreateDashboardResponseBodyDashboard {
	s.DashboardId = &v
	return s
}

func (s *CreateDashboardResponseBodyDashboard) SetDescription(v string) *CreateDashboardResponseBodyDashboard {
	s.Description = &v
	return s
}

func (s *CreateDashboardResponseBodyDashboard) SetGmtCreate(v int64) *CreateDashboardResponseBodyDashboard {
	s.GmtCreate = &v
	return s
}

func (s *CreateDashboardResponseBodyDashboard) SetGmtModified(v int64) *CreateDashboardResponseBodyDashboard {
	s.GmtModified = &v
	return s
}

func (s *CreateDashboardResponseBodyDashboard) SetLatestVersion(v string) *CreateDashboardResponseBodyDashboard {
	s.LatestVersion = &v
	return s
}

func (s *CreateDashboardResponseBodyDashboard) SetName(v string) *CreateDashboardResponseBodyDashboard {
	s.Name = &v
	return s
}

func (s *CreateDashboardResponseBodyDashboard) SetPermission(v string) *CreateDashboardResponseBodyDashboard {
	s.Permission = &v
	return s
}

func (s *CreateDashboardResponseBodyDashboard) SetPublishedVersion(v string) *CreateDashboardResponseBodyDashboard {
	s.PublishedVersion = &v
	return s
}

func (s *CreateDashboardResponseBodyDashboard) SetRevision(v string) *CreateDashboardResponseBodyDashboard {
	s.Revision = &v
	return s
}

func (s *CreateDashboardResponseBodyDashboard) SetThumbnailUrl(v string) *CreateDashboardResponseBodyDashboard {
	s.ThumbnailUrl = &v
	return s
}

func (s *CreateDashboardResponseBodyDashboard) SetTitle(v string) *CreateDashboardResponseBodyDashboard {
	s.Title = &v
	return s
}

func (s *CreateDashboardResponseBodyDashboard) Validate() error {
	return dara.Validate(s)
}
