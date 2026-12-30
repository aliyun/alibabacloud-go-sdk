// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDashboardsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDashboards(v []*ListDashboardsResponseBodyDashboards) *ListDashboardsResponseBody
	GetDashboards() []*ListDashboardsResponseBodyDashboards
	SetMaxResults(v int32) *ListDashboardsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListDashboardsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListDashboardsResponseBody
	GetRequestId() *string
}

type ListDashboardsResponseBody struct {
	// The list of metadata for accessible dashboards on the current page.
	//
	// example:
	//
	// [{"DashboardId":"dash_0123456789abcdef0123456789abcdef","Name":"revenue-dashboard","Title":"Revenue Overview Dashboard","Description":"Displays daily revenue and order trends for core channels.","LatestVersion":"2","PublishedVersion":"1","Permission":"OWNER","Revision":"dash_0123456789abcdef0123456789abcdef.2","GmtCreate":1795140000000,"GmtModified":1795140300000}]
	Dashboards []*ListDashboardsResponseBodyDashboards `json:"Dashboards,omitempty" xml:"Dashboards,omitempty" type:"Repeated"`
	// The actual maximum number of results per page applied in this query.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The opaque pagination token required to query the next page. This field is empty or not returned when the last page is reached.
	//
	// example:
	//
	// eyJrIjoiZGFzaGJvYXJkcyJ9.0123456789abcdef012345
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The unique identity of the request, used for tracing and troubleshooting.
	//
	// example:
	//
	// 0A1B2C3D-4E5F-6789-ABCD-EF0123456789
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListDashboardsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListDashboardsResponseBody) GoString() string {
	return s.String()
}

func (s *ListDashboardsResponseBody) GetDashboards() []*ListDashboardsResponseBodyDashboards {
	return s.Dashboards
}

func (s *ListDashboardsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListDashboardsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListDashboardsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListDashboardsResponseBody) SetDashboards(v []*ListDashboardsResponseBodyDashboards) *ListDashboardsResponseBody {
	s.Dashboards = v
	return s
}

func (s *ListDashboardsResponseBody) SetMaxResults(v int32) *ListDashboardsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListDashboardsResponseBody) SetNextToken(v string) *ListDashboardsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListDashboardsResponseBody) SetRequestId(v string) *ListDashboardsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListDashboardsResponseBody) Validate() error {
	if s.Dashboards != nil {
		for _, item := range s.Dashboards {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListDashboardsResponseBodyDashboards struct {
	// The unique identifier of the dashboard.
	//
	// example:
	//
	// dash_0123456789abcdef0123456789abcdef
	DashboardId *string `json:"DashboardId,omitempty" xml:"DashboardId,omitempty"`
	// The description of the dashboard. The length cannot exceed 2,000 characters. If not set, an empty string is returned.
	//
	// example:
	//
	// Displays daily revenue and order trends for core channels
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The time when the dashboard was created. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1795140000000
	GmtCreate *int64 `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The time when the dashboard was last modified. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1795140300000
	GmtModified *int64 `json:"GmtModified,omitempty" xml:"GmtModified,omitempty"`
	// The latest saved version number of the dashboard. It monotonically increases starting from 1.
	//
	// example:
	//
	// 2
	LatestVersion *string `json:"LatestVersion,omitempty" xml:"LatestVersion,omitempty"`
	// The URL name of the dashboard. It must be unique within the same tenant and can contain only lowercase letters, digits, underscores, and hyphens. The length must be 1 to 128 characters.
	//
	// example:
	//
	// revenue-dashboard
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The permission level of the current caller for the dashboard. Valid values: `OWNER` (owner, including override rights for the primary account administrator), `EDIT` (editable), and `READ` (read-only).
	//
	// example:
	//
	// OWNER
	Permission *string `json:"Permission,omitempty" xml:"Permission,omitempty"`
	// The currently published version number. This field is not returned if no version has been published.
	//
	// example:
	//
	// 1
	PublishedVersion *string `json:"PublishedVersion,omitempty" xml:"PublishedVersion,omitempty"`
	// The concurrency control version number of the dashboard (opaque string). You must pass this value exactly as `ExpectedRevision` when performing subsequent write operations.
	//
	// example:
	//
	// dash_0123456789abcdef0123456789abcdef.2
	Revision *string `json:"Revision,omitempty" xml:"Revision,omitempty"`
	// The temporary signed access URL for the dashboard thumbnail (WebP image, recommended size 1200×630, no pixel size limit enforced by the server). This field is not returned if the thumbnail has not been generated. In the list, `READ` permission only retrieves the thumbnail of the published version, while `OWNER` or `EDIT` permission prioritizes the latest version and falls back to the published version if the thumbnail is missing.
	//
	// example:
	//
	// https://example-bucket.oss-cn-hangzhou.aliyuncs.com/snapshot-thumbnail/demo.webp
	ThumbnailUrl *string `json:"ThumbnailUrl,omitempty" xml:"ThumbnailUrl,omitempty"`
	// The display title of the dashboard. The length must be 1 to 128 characters.
	//
	// example:
	//
	// Revenue Overview Dashboard
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s ListDashboardsResponseBodyDashboards) String() string {
	return dara.Prettify(s)
}

func (s ListDashboardsResponseBodyDashboards) GoString() string {
	return s.String()
}

func (s *ListDashboardsResponseBodyDashboards) GetDashboardId() *string {
	return s.DashboardId
}

func (s *ListDashboardsResponseBodyDashboards) GetDescription() *string {
	return s.Description
}

func (s *ListDashboardsResponseBodyDashboards) GetGmtCreate() *int64 {
	return s.GmtCreate
}

func (s *ListDashboardsResponseBodyDashboards) GetGmtModified() *int64 {
	return s.GmtModified
}

func (s *ListDashboardsResponseBodyDashboards) GetLatestVersion() *string {
	return s.LatestVersion
}

func (s *ListDashboardsResponseBodyDashboards) GetName() *string {
	return s.Name
}

func (s *ListDashboardsResponseBodyDashboards) GetPermission() *string {
	return s.Permission
}

func (s *ListDashboardsResponseBodyDashboards) GetPublishedVersion() *string {
	return s.PublishedVersion
}

func (s *ListDashboardsResponseBodyDashboards) GetRevision() *string {
	return s.Revision
}

func (s *ListDashboardsResponseBodyDashboards) GetThumbnailUrl() *string {
	return s.ThumbnailUrl
}

func (s *ListDashboardsResponseBodyDashboards) GetTitle() *string {
	return s.Title
}

func (s *ListDashboardsResponseBodyDashboards) SetDashboardId(v string) *ListDashboardsResponseBodyDashboards {
	s.DashboardId = &v
	return s
}

func (s *ListDashboardsResponseBodyDashboards) SetDescription(v string) *ListDashboardsResponseBodyDashboards {
	s.Description = &v
	return s
}

func (s *ListDashboardsResponseBodyDashboards) SetGmtCreate(v int64) *ListDashboardsResponseBodyDashboards {
	s.GmtCreate = &v
	return s
}

func (s *ListDashboardsResponseBodyDashboards) SetGmtModified(v int64) *ListDashboardsResponseBodyDashboards {
	s.GmtModified = &v
	return s
}

func (s *ListDashboardsResponseBodyDashboards) SetLatestVersion(v string) *ListDashboardsResponseBodyDashboards {
	s.LatestVersion = &v
	return s
}

func (s *ListDashboardsResponseBodyDashboards) SetName(v string) *ListDashboardsResponseBodyDashboards {
	s.Name = &v
	return s
}

func (s *ListDashboardsResponseBodyDashboards) SetPermission(v string) *ListDashboardsResponseBodyDashboards {
	s.Permission = &v
	return s
}

func (s *ListDashboardsResponseBodyDashboards) SetPublishedVersion(v string) *ListDashboardsResponseBodyDashboards {
	s.PublishedVersion = &v
	return s
}

func (s *ListDashboardsResponseBodyDashboards) SetRevision(v string) *ListDashboardsResponseBodyDashboards {
	s.Revision = &v
	return s
}

func (s *ListDashboardsResponseBodyDashboards) SetThumbnailUrl(v string) *ListDashboardsResponseBodyDashboards {
	s.ThumbnailUrl = &v
	return s
}

func (s *ListDashboardsResponseBodyDashboards) SetTitle(v string) *ListDashboardsResponseBodyDashboards {
	s.Title = &v
	return s
}

func (s *ListDashboardsResponseBodyDashboards) Validate() error {
	return dara.Validate(s)
}
