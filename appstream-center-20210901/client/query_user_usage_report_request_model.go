// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryUserUsageReportRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppInstanceGroupId(v string) *QueryUserUsageReportRequest
	GetAppInstanceGroupId() *string
	SetBizRegionId(v string) *QueryUserUsageReportRequest
	GetBizRegionId() *string
	SetConnectionStatus(v string) *QueryUserUsageReportRequest
	GetConnectionStatus() *string
	SetEndDate(v string) *QueryUserUsageReportRequest
	GetEndDate() *string
	SetPageNumber(v int32) *QueryUserUsageReportRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *QueryUserUsageReportRequest
	GetPageSize() *int32
	SetProductType(v string) *QueryUserUsageReportRequest
	GetProductType() *string
	SetStartDate(v string) *QueryUserUsageReportRequest
	GetStartDate() *string
	SetUserId(v string) *QueryUserUsageReportRequest
	GetUserId() *string
}

type QueryUserUsageReportRequest struct {
	// The ID of the app instance group, which is used to filter data for a specified app instance group. You can call the [ListAppInstanceGroup](~~ListAppInstanceGroup~~) operation to obtain the ID. If you do not specify this parameter, data is not filtered by app instance group. To skip this filter, omit the parameter. An empty string is different from an omitted parameter and is used as a filter value in the query.
	//
	// example:
	//
	// aig-9ciijz60n4xsv****
	AppInstanceGroupId *string `json:"AppInstanceGroupId,omitempty" xml:"AppInstanceGroupId,omitempty"`
	// The ID of the business region, which is used to filter report data. You can call the [ListRegions](~~ListRegions~~) operation to obtain the ID. To skip this filter, omit the parameter. An empty string is different from an omitted parameter and is used as a filter value in the query.
	//
	// example:
	//
	// cn-hangzhou
	BizRegionId *string `json:"BizRegionId,omitempty" xml:"BizRegionId,omitempty"`
	// The filter condition for the user connection status. The value is not case-sensitive. An unrecognized value is equivalent to not filtering by connection status.
	//
	// Valid values:
	//
	// - `Connected`: At least one currently connected session exists.
	//
	// - `Disconnected`: The session binding is retained, but no currently connected session exists.
	//
	// - `Unbound`: No session binding exists.
	//
	// example:
	//
	// Connected
	ConnectionStatus *string `json:"ConnectionStatus,omitempty" xml:"ConnectionStatus,omitempty"`
	// The end time of the statistics. **This parameter is required. You must specify both `StartDate` and `EndDate`**. Format: `yyyy-MM-dd HH:mm:ss`. The time must be in Beijing time (UTC+8). Specify the time in Beijing time without appending `Z` or a time zone offset. The API filters natural day data based on the calendar dates provided and does not perform time zone conversion. The hours, minutes, and seconds are not involved in day-level filtering.
	//
	// The interval between the start and end times calculated by full months must not exceed 60 months. We recommend that you ensure `EndDate` is not earlier than `StartDate`. The current API does not independently verify the chronological order of the times. A reversed date range may return empty data. Do not rely on parameter errors to identify this situation.
	//
	// If either time parameter is missing, the format is incorrect, or the range exceeds the limit, `InvalidParameter.StartDate/EndDate` (HTTP status code: 400) is returned.
	//
	// example:
	//
	// 2026-09-02 00:00:00
	EndDate *string `json:"EndDate,omitempty" xml:"EndDate,omitempty"`
	// The page number to query. We recommend that you explicitly specify a value starting from `1`. If you do not specify this parameter, the service processes the request as the first page, but the response may echo `0`.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of records per page. Default value: `200`. If the value is greater than `1500`, the actual query processes it as `1500`. We recommend that you specify a value from 1 to 1,500. The `PageSize` field in the response returns the echo request value, which does not necessarily mean that this value was adopted or that this exact number of records was returned.
	//
	// example:
	//
	// 100
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The product type. **This parameter must be explicitly specified**. The value is not case-sensitive. If this parameter is not provided or an unrecognized type is specified, `InvalidParameter.ProductType` (HTTP status code: 400) is returned.
	//
	// Valid values:
	//
	// - `CloudGame`: Cloud gaming.
	//
	// - `CloudApp`: Wuying Cloud App.
	//
	// - `CloudBrowser`: Cloud browser.
	//
	// - `CloudDesktop`: Cloud desktop.
	//
	// - `ImageBuilder`: Image builder.
	//
	// - `ImageValidate`: Image validation.
	//
	// - `AndroidCloud`: Cloud phone.
	//
	// - `GpuRender`: GPU rendering.
	//
	// - `AndroidGpuRender`: Cloud phone GPU rendering.
	//
	// - `WuyingServer`: Enterprise workstation.
	//
	// - `GpuProxy`: GPU remote rendering proxy.
	//
	// - `GpuCache`: GPU remote rendering cache.
	//
	// - `AIAgent`: AI agent service.
	//
	// - `HostedDesktop`: Hosted computer.
	//
	// - `WuyingWorkstation`: Personal container workstation.
	//
	// - `WuyingWorkstationBusiness`: Business container workstation.
	//
	// - `WuyingWorkstationTeam`: Team container workstation.
	//
	// The query returns only existing statistical records for the current account within the specified product and time range. Specifying a recognized type does not guarantee that report data is available.
	//
	// example:
	//
	// CloudApp
	ProductType *string `json:"ProductType,omitempty" xml:"ProductType,omitempty"`
	// The start time of the statistics. **This parameter is required. You must specify both `StartDate` and `EndDate`**. Format: `yyyy-MM-dd HH:mm:ss`. The time must be in Beijing time (UTC+8). Specify the time in Beijing time without appending `Z` or a time zone offset. The API filters natural day data based on the calendar dates provided and does not perform time zone conversion. The hours, minutes, and seconds are not involved in day-level filtering.
	//
	// The interval between the start and end times calculated by full months must not exceed 60 months. We recommend that you ensure `EndDate` is not earlier than `StartDate`. The current API does not independently verify the chronological order of the times. A reversed date range may return empty data. Do not rely on parameter errors to identify this situation.
	//
	// If either time parameter is missing, the format is incorrect, or the range exceeds the limit, `InvalidParameter.StartDate/EndDate` (HTTP status code: 400) is returned.
	//
	// example:
	//
	// 2026-09-01 00:00:00
	StartDate *string `json:"StartDate,omitempty" xml:"StartDate,omitempty"`
	// The ID of the end user, which is used to precisely filter users. If you do not specify this parameter, data is not filtered by user. To skip this filter, omit the parameter. An empty string is different from an omitted parameter and is used as a filter value in the query.
	//
	// example:
	//
	// user01
	UserId *string `json:"UserId,omitempty" xml:"UserId,omitempty"`
}

func (s QueryUserUsageReportRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryUserUsageReportRequest) GoString() string {
	return s.String()
}

func (s *QueryUserUsageReportRequest) GetAppInstanceGroupId() *string {
	return s.AppInstanceGroupId
}

func (s *QueryUserUsageReportRequest) GetBizRegionId() *string {
	return s.BizRegionId
}

func (s *QueryUserUsageReportRequest) GetConnectionStatus() *string {
	return s.ConnectionStatus
}

func (s *QueryUserUsageReportRequest) GetEndDate() *string {
	return s.EndDate
}

func (s *QueryUserUsageReportRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *QueryUserUsageReportRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *QueryUserUsageReportRequest) GetProductType() *string {
	return s.ProductType
}

func (s *QueryUserUsageReportRequest) GetStartDate() *string {
	return s.StartDate
}

func (s *QueryUserUsageReportRequest) GetUserId() *string {
	return s.UserId
}

func (s *QueryUserUsageReportRequest) SetAppInstanceGroupId(v string) *QueryUserUsageReportRequest {
	s.AppInstanceGroupId = &v
	return s
}

func (s *QueryUserUsageReportRequest) SetBizRegionId(v string) *QueryUserUsageReportRequest {
	s.BizRegionId = &v
	return s
}

func (s *QueryUserUsageReportRequest) SetConnectionStatus(v string) *QueryUserUsageReportRequest {
	s.ConnectionStatus = &v
	return s
}

func (s *QueryUserUsageReportRequest) SetEndDate(v string) *QueryUserUsageReportRequest {
	s.EndDate = &v
	return s
}

func (s *QueryUserUsageReportRequest) SetPageNumber(v int32) *QueryUserUsageReportRequest {
	s.PageNumber = &v
	return s
}

func (s *QueryUserUsageReportRequest) SetPageSize(v int32) *QueryUserUsageReportRequest {
	s.PageSize = &v
	return s
}

func (s *QueryUserUsageReportRequest) SetProductType(v string) *QueryUserUsageReportRequest {
	s.ProductType = &v
	return s
}

func (s *QueryUserUsageReportRequest) SetStartDate(v string) *QueryUserUsageReportRequest {
	s.StartDate = &v
	return s
}

func (s *QueryUserUsageReportRequest) SetUserId(v string) *QueryUserUsageReportRequest {
	s.UserId = &v
	return s
}

func (s *QueryUserUsageReportRequest) Validate() error {
	return dara.Validate(s)
}
