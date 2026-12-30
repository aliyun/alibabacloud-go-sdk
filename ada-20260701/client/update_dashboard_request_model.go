// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDashboardRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommitMessage(v string) *UpdateDashboardRequest
	GetCommitMessage() *string
	SetDashboardId(v string) *UpdateDashboardRequest
	GetDashboardId() *string
	SetDescription(v string) *UpdateDashboardRequest
	GetDescription() *string
	SetExpectedRevision(v string) *UpdateDashboardRequest
	GetExpectedRevision() *string
	SetFilterValues(v string) *UpdateDashboardRequest
	GetFilterValues() *string
	SetName(v string) *UpdateDashboardRequest
	GetName() *string
	SetPatch(v string) *UpdateDashboardRequest
	GetPatch() *string
	SetSource(v string) *UpdateDashboardRequest
	GetSource() *string
	SetSourceUploadId(v string) *UpdateDashboardRequest
	GetSourceUploadId() *string
	SetThumbnailUploadId(v string) *UpdateDashboardRequest
	GetThumbnailUploadId() *string
	SetThumbnailVersion(v string) *UpdateDashboardRequest
	GetThumbnailVersion() *string
	SetTitle(v string) *UpdateDashboardRequest
	GetTitle() *string
}

type UpdateDashboardRequest struct {
	// The commit message for the version.
	//
	// example:
	//
	// Adjusted the auto-refresh interval to 30 seconds
	CommitMessage *string `json:"CommitMessage,omitempty" xml:"CommitMessage,omitempty"`
	// The ID of the dashboard.
	//
	// This parameter is required.
	//
	// example:
	//
	// dash_0123456789abcdef0123456789abcdef
	DashboardId *string `json:"DashboardId,omitempty" xml:"DashboardId,omitempty"`
	// The new description of the dashboard. The description can be up to 2,000 characters in length. Pass an empty string to clear the description.
	//
	// example:
	//
	// Displays quarterly revenue and year-over-year changes by region
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The current `Revision` of the dashboard, passed as-is for optimistic lock validation. Returns `409 Conflict.ResourceVersion` if the version does not match.
	//
	// This parameter is required.
	//
	// example:
	//
	// dash_0123456789abcdef0123456789abcdef.2
	ExpectedRevision *string `json:"ExpectedRevision,omitempty" xml:"ExpectedRevision,omitempty"`
	// The confirmed filter values JSON string.
	//
	// example:
	//
	// {"region":"cn-hangzhou"}
	FilterValues *string `json:"FilterValues,omitempty" xml:"FilterValues,omitempty"`
	// The URL name.
	//
	// example:
	//
	// revenue-overview
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The partial change patch JSON string.
	//
	// example:
	//
	// {"meta":{"refreshIntervalSeconds":30}}
	Patch *string `json:"Patch,omitempty" xml:"Patch,omitempty"`
	// The inline author source code JSON string.
	//
	// example:
	//
	// {"schemaVersion":2,"changeOrigin":"MANUAL","html":"<!doctype html><html><head><title>Dashboard</title><script src=\"https://cdn.tailwindcss.com\"></script></head><body><main data-ada-node-id=\"root\"><h1>Revenue Overview Dashboard</h1></main></body></html>","descriptor":{"metadata":{"timeZone":"Asia/Shanghai","viewMode":"snapshot"},"theme":{"themeId":"operating-ledger","themeVersion":1,"colorMode":"LIGHT"},"filters":[],"queries":[],"analysis":{"modules":[]},"insightSlots":[]}}
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The `dsu_`-prefixed upload ticket ID returned by `CreateDashboardSourceUpload`. Used to create a new version for large source code. Mutually exclusive with `Source` and `Patch` (choose one of the three).
	//
	// example:
	//
	// dsu_exampleUploadTicketPayload.0123456789abcdef0123456789abcdef0123456789a
	SourceUploadId *string `json:"SourceUploadId,omitempty" xml:"SourceUploadId,omitempty"`
	// The `dsu_`-prefixed upload ticket ID returned by `CreateDashboardSourceUpload` (with `Purpose=THUMBNAIL`). Used to persistently bind a WebP thumbnail to the dashboard. Mutually exclusive with `Source`, `SourceUploadId`, and `Patch`. When passed alone, it requires `EDIT` or `OWNER` permissions and a matching `ExpectedRevision`. It does not increment the `Revision` or create a new version (`ExpectedRevision` only prevents changes to the dashboard body; concurrent double-writes within the same version follow a last-write-wins rule, and cross-version writes do not overwrite each other. If the result is unknown, read back the target version first by calling `GetDashboard(IncludeContent=true, DashboardVersion=...)`). It can be combined with `Name`, `Title`, or `Description` (passing `Name` only increments the `Revision`, while passing `Title` or `Description` creates a new version and increments the `Revision`. If `ThumbnailVersion` is omitted, the former binds to the current latest version, and the latter binds to the newly created version). During the binding phase, the actual object size (≤ 512 KiB) and RIFF/WEBP file header are validated, and the response directly signs the thumbnail bound in this request.
	//
	// example:
	//
	// dsu_exampleThumbnailUploadTicket.0123456789abcdef0123456789abcdef0123456789a
	ThumbnailUploadId *string `json:"ThumbnailUploadId,omitempty" xml:"ThumbnailUploadId,omitempty"`
	// The dashboard version number to which the thumbnail is bound. Valid only when `ThumbnailUploadId` is also passed. If omitted: binding alone or combined with `Name` binds to the current latest version, while combined with `Title` or `Description` binds to the newly created version. If explicitly specified, it must be an existing version of the same tenant and dashboard prior to this update.
	//
	// example:
	//
	// 2
	ThumbnailVersion *string `json:"ThumbnailVersion,omitempty" xml:"ThumbnailVersion,omitempty"`
	// The new display title of the dashboard. The title must be 1 to 128 characters in length and cannot contain only whitespace characters.
	//
	// example:
	//
	// Revenue Overview Dashboard (Quarterly)
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s UpdateDashboardRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateDashboardRequest) GoString() string {
	return s.String()
}

func (s *UpdateDashboardRequest) GetCommitMessage() *string {
	return s.CommitMessage
}

func (s *UpdateDashboardRequest) GetDashboardId() *string {
	return s.DashboardId
}

func (s *UpdateDashboardRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateDashboardRequest) GetExpectedRevision() *string {
	return s.ExpectedRevision
}

func (s *UpdateDashboardRequest) GetFilterValues() *string {
	return s.FilterValues
}

func (s *UpdateDashboardRequest) GetName() *string {
	return s.Name
}

func (s *UpdateDashboardRequest) GetPatch() *string {
	return s.Patch
}

func (s *UpdateDashboardRequest) GetSource() *string {
	return s.Source
}

func (s *UpdateDashboardRequest) GetSourceUploadId() *string {
	return s.SourceUploadId
}

func (s *UpdateDashboardRequest) GetThumbnailUploadId() *string {
	return s.ThumbnailUploadId
}

func (s *UpdateDashboardRequest) GetThumbnailVersion() *string {
	return s.ThumbnailVersion
}

func (s *UpdateDashboardRequest) GetTitle() *string {
	return s.Title
}

func (s *UpdateDashboardRequest) SetCommitMessage(v string) *UpdateDashboardRequest {
	s.CommitMessage = &v
	return s
}

func (s *UpdateDashboardRequest) SetDashboardId(v string) *UpdateDashboardRequest {
	s.DashboardId = &v
	return s
}

func (s *UpdateDashboardRequest) SetDescription(v string) *UpdateDashboardRequest {
	s.Description = &v
	return s
}

func (s *UpdateDashboardRequest) SetExpectedRevision(v string) *UpdateDashboardRequest {
	s.ExpectedRevision = &v
	return s
}

func (s *UpdateDashboardRequest) SetFilterValues(v string) *UpdateDashboardRequest {
	s.FilterValues = &v
	return s
}

func (s *UpdateDashboardRequest) SetName(v string) *UpdateDashboardRequest {
	s.Name = &v
	return s
}

func (s *UpdateDashboardRequest) SetPatch(v string) *UpdateDashboardRequest {
	s.Patch = &v
	return s
}

func (s *UpdateDashboardRequest) SetSource(v string) *UpdateDashboardRequest {
	s.Source = &v
	return s
}

func (s *UpdateDashboardRequest) SetSourceUploadId(v string) *UpdateDashboardRequest {
	s.SourceUploadId = &v
	return s
}

func (s *UpdateDashboardRequest) SetThumbnailUploadId(v string) *UpdateDashboardRequest {
	s.ThumbnailUploadId = &v
	return s
}

func (s *UpdateDashboardRequest) SetThumbnailVersion(v string) *UpdateDashboardRequest {
	s.ThumbnailVersion = &v
	return s
}

func (s *UpdateDashboardRequest) SetTitle(v string) *UpdateDashboardRequest {
	s.Title = &v
	return s
}

func (s *UpdateDashboardRequest) Validate() error {
	return dara.Validate(s)
}
