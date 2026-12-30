// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDashboardResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetChangeOrigin(v string) *GetDashboardResponseBody
	GetChangeOrigin() *string
	SetCommitMessage(v string) *GetDashboardResponseBody
	GetCommitMessage() *string
	SetContent(v string) *GetDashboardResponseBody
	GetContent() *string
	SetDashboard(v *GetDashboardResponseBodyDashboard) *GetDashboardResponseBody
	GetDashboard() *GetDashboardResponseBodyDashboard
	SetDataUpdateTime(v int64) *GetDashboardResponseBody
	GetDataUpdateTime() *int64
	SetFilterValues(v string) *GetDashboardResponseBody
	GetFilterValues() *string
	SetFilters(v string) *GetDashboardResponseBody
	GetFilters() *string
	SetGmtCreate(v int64) *GetDashboardResponseBody
	GetGmtCreate() *int64
	SetHasUnpublishedChanges(v bool) *GetDashboardResponseBody
	GetHasUnpublishedChanges() *bool
	SetInsightSlots(v string) *GetDashboardResponseBody
	GetInsightSlots() *string
	SetPermission(v string) *GetDashboardResponseBody
	GetPermission() *string
	SetPublishedVersion(v string) *GetDashboardResponseBody
	GetPublishedVersion() *string
	SetQueries(v []*GetDashboardResponseBodyQueries) *GetDashboardResponseBody
	GetQueries() []*GetDashboardResponseBodyQueries
	SetRefreshIntervalSeconds(v int32) *GetDashboardResponseBody
	GetRefreshIntervalSeconds() *int32
	SetRefreshPolicy(v string) *GetDashboardResponseBody
	GetRefreshPolicy() *string
	SetRequestId(v string) *GetDashboardResponseBody
	GetRequestId() *string
	SetRestoredFromVersion(v string) *GetDashboardResponseBody
	GetRestoredFromVersion() *string
	SetSource(v string) *GetDashboardResponseBody
	GetSource() *string
	SetTimeZone(v string) *GetDashboardResponseBody
	GetTimeZone() *string
	SetVersion(v string) *GetDashboardResponseBody
	GetVersion() *string
	SetViewMode(v string) *GetDashboardResponseBody
	GetViewMode() *string
}

type GetDashboardResponseBody struct {
	// The change source.
	//
	// example:
	//
	// MANUAL
	ChangeOrigin *string `json:"ChangeOrigin,omitempty" xml:"ChangeOrigin,omitempty"`
	// The commit message for the version.
	//
	// example:
	//
	// Initialize revenue dashboard
	CommitMessage *string `json:"CommitMessage,omitempty" xml:"CommitMessage,omitempty"`
	// The secure runtime payload compiled by the server, which is returned when IncludeContent=true. It includes the htmlSource object, validated insight snippets, and contentHash. For the specific structure, refer to the supplementary description of response parameters.
	//
	// example:
	//
	// {"protocolVersion":1,"contentHash":"0123456789abcdef","htmlSource":{"html":"<!doctype html><html><head><title>Dashboard</title><script src=\"https://cdn.tailwindcss.com\"></script></head><body><main data-ada-node-id=\"root\"><h1>Revenue Overview Dashboard</h1></main></body></html>","queries":{"q_revenue_daily":{"queryId":"q_revenue_daily","allowedFields":["dt","revenue"]}}}}
	Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
	// The dashboard metadata object, including the current permission and the concurrency control revision Revision.
	//
	// example:
	//
	// {"DashboardId":"dash_0123456789abcdef0123456789abcdef","Name":"revenue-dashboard","Title":"Revenue Overview Dashboard","Description":"Displays daily revenue and order trends for core channels.","LatestVersion":"2","PublishedVersion":"1","Permission":"OWNER","Revision":"dash_0123456789abcdef0123456789abcdef.2","GmtCreate":1795140000000,"GmtModified":1795140300000}
	Dashboard *GetDashboardResponseBodyDashboard `json:"Dashboard,omitempty" xml:"Dashboard,omitempty" type:"Struct"`
	// The data update time.
	//
	// example:
	//
	// 1795140360000
	DataUpdateTime *int64 `json:"DataUpdateTime,omitempty" xml:"DataUpdateTime,omitempty"`
	// The JSON string for the confirmed filter values.
	//
	// example:
	//
	// {}
	FilterValues *string `json:"FilterValues,omitempty" xml:"FilterValues,omitempty"`
	// The JSON string for the global filter definition.
	//
	// example:
	//
	// {}
	Filters *string `json:"Filters,omitempty" xml:"Filters,omitempty"`
	// The time when the version was created.
	//
	// example:
	//
	// 1795140000000
	GmtCreate *int64 `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// Indicates whether unpublished changes exist.
	//
	// example:
	//
	// true
	HasUnpublishedChanges *bool `json:"HasUnpublishedChanges,omitempty" xml:"HasUnpublishedChanges,omitempty"`
	// The JSON string for the insight slot configuration.
	//
	// example:
	//
	// []
	InsightSlots *string `json:"InsightSlots,omitempty" xml:"InsightSlots,omitempty"`
	// The current permission.
	//
	// example:
	//
	// OWNER
	Permission *string `json:"Permission,omitempty" xml:"Permission,omitempty"`
	// The current published version number.
	//
	// example:
	//
	// 1
	PublishedVersion *string `json:"PublishedVersion,omitempty" xml:"PublishedVersion,omitempty"`
	// The list of query configurations and pinned references.
	//
	// example:
	//
	// [{"QueryId":"q_revenue_daily","FilterBindings":[{"filterId":"region","paramName":"region"}],"OutputContract":{"mode":"STRICT","columns":[{"name":"revenue","physicalType":"DECIMAL","nullable":false,"role":"MEASURE"}]},"PinnedExecutionId":"dqe_exampleOpaqueExecutionToken01","PinnedFinishedAt":1795140270000,"DataUpdateTime":1795140360000}]
	Queries []*GetDashboardResponseBodyQueries `json:"Queries,omitempty" xml:"Queries,omitempty" type:"Repeated"`
	// The refresh interval in seconds.
	//
	// example:
	//
	// 10
	RefreshIntervalSeconds *int32 `json:"RefreshIntervalSeconds,omitempty" xml:"RefreshIntervalSeconds,omitempty"`
	// The refresh policy.
	//
	// example:
	//
	// INTERVAL
	RefreshPolicy *string `json:"RefreshPolicy,omitempty" xml:"RefreshPolicy,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 0A1B2C3D-4E5F-6789-ABCD-EF0123456789
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The source version number for the restoration.
	//
	// example:
	//
	// 1
	RestoredFromVersion *string `json:"RestoredFromVersion,omitempty" xml:"RestoredFromVersion,omitempty"`
	// The JSON string for the author source code.
	//
	// example:
	//
	// {"schemaVersion":2,"changeOrigin":"MANUAL","html":"<!doctype html><html><head><title>Dashboard</title><script src=\"https://cdn.tailwindcss.com\"></script></head><body><main data-ada-node-id=\"root\"><h1>Revenue Overview Dashboard</h1></main></body></html>","descriptor":{"metadata":{"timeZone":"Asia/Shanghai","viewMode":"snapshot"},"theme":{"themeId":"operating-ledger","themeVersion":1,"colorMode":"LIGHT"},"filters":[],"queries":[],"analysis":{"modules":[]},"insightSlots":[]}}
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The time zone.
	//
	// example:
	//
	// Asia/Shanghai
	TimeZone *string `json:"TimeZone,omitempty" xml:"TimeZone,omitempty"`
	// The actual returned version number.
	//
	// example:
	//
	// 2
	Version *string `json:"Version,omitempty" xml:"Version,omitempty"`
	// The view mode.
	//
	// example:
	//
	// SNAPSHOT
	ViewMode *string `json:"ViewMode,omitempty" xml:"ViewMode,omitempty"`
}

func (s GetDashboardResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetDashboardResponseBody) GoString() string {
	return s.String()
}

func (s *GetDashboardResponseBody) GetChangeOrigin() *string {
	return s.ChangeOrigin
}

func (s *GetDashboardResponseBody) GetCommitMessage() *string {
	return s.CommitMessage
}

func (s *GetDashboardResponseBody) GetContent() *string {
	return s.Content
}

func (s *GetDashboardResponseBody) GetDashboard() *GetDashboardResponseBodyDashboard {
	return s.Dashboard
}

func (s *GetDashboardResponseBody) GetDataUpdateTime() *int64 {
	return s.DataUpdateTime
}

func (s *GetDashboardResponseBody) GetFilterValues() *string {
	return s.FilterValues
}

func (s *GetDashboardResponseBody) GetFilters() *string {
	return s.Filters
}

func (s *GetDashboardResponseBody) GetGmtCreate() *int64 {
	return s.GmtCreate
}

func (s *GetDashboardResponseBody) GetHasUnpublishedChanges() *bool {
	return s.HasUnpublishedChanges
}

func (s *GetDashboardResponseBody) GetInsightSlots() *string {
	return s.InsightSlots
}

func (s *GetDashboardResponseBody) GetPermission() *string {
	return s.Permission
}

func (s *GetDashboardResponseBody) GetPublishedVersion() *string {
	return s.PublishedVersion
}

func (s *GetDashboardResponseBody) GetQueries() []*GetDashboardResponseBodyQueries {
	return s.Queries
}

func (s *GetDashboardResponseBody) GetRefreshIntervalSeconds() *int32 {
	return s.RefreshIntervalSeconds
}

func (s *GetDashboardResponseBody) GetRefreshPolicy() *string {
	return s.RefreshPolicy
}

func (s *GetDashboardResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetDashboardResponseBody) GetRestoredFromVersion() *string {
	return s.RestoredFromVersion
}

func (s *GetDashboardResponseBody) GetSource() *string {
	return s.Source
}

func (s *GetDashboardResponseBody) GetTimeZone() *string {
	return s.TimeZone
}

func (s *GetDashboardResponseBody) GetVersion() *string {
	return s.Version
}

func (s *GetDashboardResponseBody) GetViewMode() *string {
	return s.ViewMode
}

func (s *GetDashboardResponseBody) SetChangeOrigin(v string) *GetDashboardResponseBody {
	s.ChangeOrigin = &v
	return s
}

func (s *GetDashboardResponseBody) SetCommitMessage(v string) *GetDashboardResponseBody {
	s.CommitMessage = &v
	return s
}

func (s *GetDashboardResponseBody) SetContent(v string) *GetDashboardResponseBody {
	s.Content = &v
	return s
}

func (s *GetDashboardResponseBody) SetDashboard(v *GetDashboardResponseBodyDashboard) *GetDashboardResponseBody {
	s.Dashboard = v
	return s
}

func (s *GetDashboardResponseBody) SetDataUpdateTime(v int64) *GetDashboardResponseBody {
	s.DataUpdateTime = &v
	return s
}

func (s *GetDashboardResponseBody) SetFilterValues(v string) *GetDashboardResponseBody {
	s.FilterValues = &v
	return s
}

func (s *GetDashboardResponseBody) SetFilters(v string) *GetDashboardResponseBody {
	s.Filters = &v
	return s
}

func (s *GetDashboardResponseBody) SetGmtCreate(v int64) *GetDashboardResponseBody {
	s.GmtCreate = &v
	return s
}

func (s *GetDashboardResponseBody) SetHasUnpublishedChanges(v bool) *GetDashboardResponseBody {
	s.HasUnpublishedChanges = &v
	return s
}

func (s *GetDashboardResponseBody) SetInsightSlots(v string) *GetDashboardResponseBody {
	s.InsightSlots = &v
	return s
}

func (s *GetDashboardResponseBody) SetPermission(v string) *GetDashboardResponseBody {
	s.Permission = &v
	return s
}

func (s *GetDashboardResponseBody) SetPublishedVersion(v string) *GetDashboardResponseBody {
	s.PublishedVersion = &v
	return s
}

func (s *GetDashboardResponseBody) SetQueries(v []*GetDashboardResponseBodyQueries) *GetDashboardResponseBody {
	s.Queries = v
	return s
}

func (s *GetDashboardResponseBody) SetRefreshIntervalSeconds(v int32) *GetDashboardResponseBody {
	s.RefreshIntervalSeconds = &v
	return s
}

func (s *GetDashboardResponseBody) SetRefreshPolicy(v string) *GetDashboardResponseBody {
	s.RefreshPolicy = &v
	return s
}

func (s *GetDashboardResponseBody) SetRequestId(v string) *GetDashboardResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetDashboardResponseBody) SetRestoredFromVersion(v string) *GetDashboardResponseBody {
	s.RestoredFromVersion = &v
	return s
}

func (s *GetDashboardResponseBody) SetSource(v string) *GetDashboardResponseBody {
	s.Source = &v
	return s
}

func (s *GetDashboardResponseBody) SetTimeZone(v string) *GetDashboardResponseBody {
	s.TimeZone = &v
	return s
}

func (s *GetDashboardResponseBody) SetVersion(v string) *GetDashboardResponseBody {
	s.Version = &v
	return s
}

func (s *GetDashboardResponseBody) SetViewMode(v string) *GetDashboardResponseBody {
	s.ViewMode = &v
	return s
}

func (s *GetDashboardResponseBody) Validate() error {
	if s.Dashboard != nil {
		if err := s.Dashboard.Validate(); err != nil {
			return err
		}
	}
	if s.Queries != nil {
		for _, item := range s.Queries {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetDashboardResponseBodyDashboard struct {
	// The unique identifier of the dashboard.
	//
	// example:
	//
	// dash_0123456789abcdef0123456789abcdef
	DashboardId *string `json:"DashboardId,omitempty" xml:"DashboardId,omitempty"`
	// The description of the dashboard. It can be up to 2,000 characters in length. If not set, an empty string is returned.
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
	// The latest saved version number of the dashboard, which monotonically increases starting from 1.
	//
	// example:
	//
	// 2
	LatestVersion *string `json:"LatestVersion,omitempty" xml:"LatestVersion,omitempty"`
	// The URL name of the dashboard. It must be unique within the same tenant, contain only lowercase letters, digits, underscores, and hyphens, and be 1 to 128 characters in length.
	//
	// example:
	//
	// revenue-dashboard
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The permission level of the current caller for the dashboard. Valid values: OWNER (owner, including the override permission of the primary account administrator), EDIT (editable), and READ (read-only).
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
	// The concurrency control revision of the dashboard, which is an opaque string. You must pass this value as is to ExpectedRevision when performing subsequent write operations.
	//
	// example:
	//
	// dash_0123456789abcdef0123456789abcdef.2
	Revision *string `json:"Revision,omitempty" xml:"Revision,omitempty"`
	// The temporary signed access URL for the dashboard thumbnail (WebP image, recommended size 1200×630, no pixel size limit on the server). This field is not returned if the thumbnail has not been generated. In standard metadata and list queries, the `READ` role only reads the published version, while the `OWNER` or `EDIT` role prioritizes the latest version and falls back to the published version if the image is missing. When `DashboardVersion` is specified in `GetDashboard(IncludeContent=true)`, only the target snapshot is signed (no fallback if the image is missing, and the `READ` role can only read the published version). When a thumbnail is bound in the `UpdateDashboard` response, the bound thumbnail is directly signed.
	//
	// example:
	//
	// https://example-bucket.oss-cn-hangzhou.aliyuncs.com/snapshot-thumbnail/demo.webp
	ThumbnailUrl *string `json:"ThumbnailUrl,omitempty" xml:"ThumbnailUrl,omitempty"`
	// The display title of the dashboard, which is 1 to 128 characters in length.
	//
	// example:
	//
	// Revenue Overview Dashboard
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s GetDashboardResponseBodyDashboard) String() string {
	return dara.Prettify(s)
}

func (s GetDashboardResponseBodyDashboard) GoString() string {
	return s.String()
}

func (s *GetDashboardResponseBodyDashboard) GetDashboardId() *string {
	return s.DashboardId
}

func (s *GetDashboardResponseBodyDashboard) GetDescription() *string {
	return s.Description
}

func (s *GetDashboardResponseBodyDashboard) GetGmtCreate() *int64 {
	return s.GmtCreate
}

func (s *GetDashboardResponseBodyDashboard) GetGmtModified() *int64 {
	return s.GmtModified
}

func (s *GetDashboardResponseBodyDashboard) GetLatestVersion() *string {
	return s.LatestVersion
}

func (s *GetDashboardResponseBodyDashboard) GetName() *string {
	return s.Name
}

func (s *GetDashboardResponseBodyDashboard) GetPermission() *string {
	return s.Permission
}

func (s *GetDashboardResponseBodyDashboard) GetPublishedVersion() *string {
	return s.PublishedVersion
}

func (s *GetDashboardResponseBodyDashboard) GetRevision() *string {
	return s.Revision
}

func (s *GetDashboardResponseBodyDashboard) GetThumbnailUrl() *string {
	return s.ThumbnailUrl
}

func (s *GetDashboardResponseBodyDashboard) GetTitle() *string {
	return s.Title
}

func (s *GetDashboardResponseBodyDashboard) SetDashboardId(v string) *GetDashboardResponseBodyDashboard {
	s.DashboardId = &v
	return s
}

func (s *GetDashboardResponseBodyDashboard) SetDescription(v string) *GetDashboardResponseBodyDashboard {
	s.Description = &v
	return s
}

func (s *GetDashboardResponseBodyDashboard) SetGmtCreate(v int64) *GetDashboardResponseBodyDashboard {
	s.GmtCreate = &v
	return s
}

func (s *GetDashboardResponseBodyDashboard) SetGmtModified(v int64) *GetDashboardResponseBodyDashboard {
	s.GmtModified = &v
	return s
}

func (s *GetDashboardResponseBodyDashboard) SetLatestVersion(v string) *GetDashboardResponseBodyDashboard {
	s.LatestVersion = &v
	return s
}

func (s *GetDashboardResponseBodyDashboard) SetName(v string) *GetDashboardResponseBodyDashboard {
	s.Name = &v
	return s
}

func (s *GetDashboardResponseBodyDashboard) SetPermission(v string) *GetDashboardResponseBodyDashboard {
	s.Permission = &v
	return s
}

func (s *GetDashboardResponseBodyDashboard) SetPublishedVersion(v string) *GetDashboardResponseBodyDashboard {
	s.PublishedVersion = &v
	return s
}

func (s *GetDashboardResponseBodyDashboard) SetRevision(v string) *GetDashboardResponseBodyDashboard {
	s.Revision = &v
	return s
}

func (s *GetDashboardResponseBodyDashboard) SetThumbnailUrl(v string) *GetDashboardResponseBodyDashboard {
	s.ThumbnailUrl = &v
	return s
}

func (s *GetDashboardResponseBodyDashboard) SetTitle(v string) *GetDashboardResponseBodyDashboard {
	s.Title = &v
	return s
}

func (s *GetDashboardResponseBodyDashboard) Validate() error {
	return dara.Validate(s)
}

type GetDashboardResponseBodyQueries struct {
	// The data source connector ID.
	//
	// example:
	//
	// conn_0123456789abcdef
	ConnectorId *string `json:"ConnectorId,omitempty" xml:"ConnectorId,omitempty"`
	// The data update time.
	//
	// example:
	//
	// 1795140360000
	DataUpdateTime *int64 `json:"DataUpdateTime,omitempty" xml:"DataUpdateTime,omitempty"`
	// The SQL dialect.
	//
	// example:
	//
	// MYSQL
	Dialect *string `json:"Dialect,omitempty" xml:"Dialect,omitempty"`
	// The JSON string for the execution configuration.
	//
	// example:
	//
	// {"params":[],"variables":[{"name":"region","type":"STRING"}],"filterBindings":[{"filterId":"region","paramName":"region"}],"outputContract":{"mode":"STRICT","columns":[{"name":"revenue","physicalType":"DECIMAL","nullable":false,"role":"MEASURE"}]}}
	ExecutionConfig *string `json:"ExecutionConfig,omitempty" xml:"ExecutionConfig,omitempty"`
	// The list of filter bindings.
	//
	// example:
	//
	// [{"filterId":"region","paramName":"region"}]
	FilterBindings interface{} `json:"FilterBindings,omitempty" xml:"FilterBindings,omitempty"`
	// The output contract.
	//
	// example:
	//
	// {"mode":"STRICT","columns":[{"name":"revenue","physicalType":"DECIMAL","nullable":false,"role":"MEASURE"}]}
	OutputContract interface{} `json:"OutputContract,omitempty" xml:"OutputContract,omitempty"`
	// The pinned execution ID.
	//
	// example:
	//
	// dqe_exampleOpaqueExecutionToken01
	PinnedExecutionId *string `json:"PinnedExecutionId,omitempty" xml:"PinnedExecutionId,omitempty"`
	// The completion time of the pinned execution.
	//
	// example:
	//
	// 1795140270000
	PinnedFinishedAt *int64 `json:"PinnedFinishedAt,omitempty" xml:"PinnedFinishedAt,omitempty"`
	// The query ID.
	//
	// example:
	//
	// q_revenue_daily
	QueryId *string `json:"QueryId,omitempty" xml:"QueryId,omitempty"`
	// The SQL template for the query.
	//
	// example:
	//
	// SELECT dt, revenue FROM daily_revenue ORDER BY dt DESC LIMIT 30
	Sql *string `json:"Sql,omitempty" xml:"Sql,omitempty"`
}

func (s GetDashboardResponseBodyQueries) String() string {
	return dara.Prettify(s)
}

func (s GetDashboardResponseBodyQueries) GoString() string {
	return s.String()
}

func (s *GetDashboardResponseBodyQueries) GetConnectorId() *string {
	return s.ConnectorId
}

func (s *GetDashboardResponseBodyQueries) GetDataUpdateTime() *int64 {
	return s.DataUpdateTime
}

func (s *GetDashboardResponseBodyQueries) GetDialect() *string {
	return s.Dialect
}

func (s *GetDashboardResponseBodyQueries) GetExecutionConfig() *string {
	return s.ExecutionConfig
}

func (s *GetDashboardResponseBodyQueries) GetFilterBindings() interface{} {
	return s.FilterBindings
}

func (s *GetDashboardResponseBodyQueries) GetOutputContract() interface{} {
	return s.OutputContract
}

func (s *GetDashboardResponseBodyQueries) GetPinnedExecutionId() *string {
	return s.PinnedExecutionId
}

func (s *GetDashboardResponseBodyQueries) GetPinnedFinishedAt() *int64 {
	return s.PinnedFinishedAt
}

func (s *GetDashboardResponseBodyQueries) GetQueryId() *string {
	return s.QueryId
}

func (s *GetDashboardResponseBodyQueries) GetSql() *string {
	return s.Sql
}

func (s *GetDashboardResponseBodyQueries) SetConnectorId(v string) *GetDashboardResponseBodyQueries {
	s.ConnectorId = &v
	return s
}

func (s *GetDashboardResponseBodyQueries) SetDataUpdateTime(v int64) *GetDashboardResponseBodyQueries {
	s.DataUpdateTime = &v
	return s
}

func (s *GetDashboardResponseBodyQueries) SetDialect(v string) *GetDashboardResponseBodyQueries {
	s.Dialect = &v
	return s
}

func (s *GetDashboardResponseBodyQueries) SetExecutionConfig(v string) *GetDashboardResponseBodyQueries {
	s.ExecutionConfig = &v
	return s
}

func (s *GetDashboardResponseBodyQueries) SetFilterBindings(v interface{}) *GetDashboardResponseBodyQueries {
	s.FilterBindings = v
	return s
}

func (s *GetDashboardResponseBodyQueries) SetOutputContract(v interface{}) *GetDashboardResponseBodyQueries {
	s.OutputContract = v
	return s
}

func (s *GetDashboardResponseBodyQueries) SetPinnedExecutionId(v string) *GetDashboardResponseBodyQueries {
	s.PinnedExecutionId = &v
	return s
}

func (s *GetDashboardResponseBodyQueries) SetPinnedFinishedAt(v int64) *GetDashboardResponseBodyQueries {
	s.PinnedFinishedAt = &v
	return s
}

func (s *GetDashboardResponseBodyQueries) SetQueryId(v string) *GetDashboardResponseBodyQueries {
	s.QueryId = &v
	return s
}

func (s *GetDashboardResponseBodyQueries) SetSql(v string) *GetDashboardResponseBodyQueries {
	s.Sql = &v
	return s
}

func (s *GetDashboardResponseBodyQueries) Validate() error {
	return dara.Validate(s)
}
