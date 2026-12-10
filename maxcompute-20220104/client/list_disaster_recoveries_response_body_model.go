// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDisasterRecoveriesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListDisasterRecoveriesResponseBodyData) *ListDisasterRecoveriesResponseBody
	GetData() *ListDisasterRecoveriesResponseBodyData
	SetErrorCode(v string) *ListDisasterRecoveriesResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListDisasterRecoveriesResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListDisasterRecoveriesResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListDisasterRecoveriesResponseBody
	GetRequestId() *string
}

type ListDisasterRecoveriesResponseBody struct {
	// The paged query results of zone-disaster recovery projects returned by paging.
	Data *ListDisasterRecoveriesResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code. This parameter is empty if the request is successful.
	//
	// example:
	//
	// NO_PERMISSION
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message. This parameter is empty if the request is successful.
	//
	// example:
	//
	// Access denied.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code in the response body. This parameter is empty if the query is successful.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique identifier of the request, which can be used for troubleshooting.
	//
	// example:
	//
	// 4C10A9B2-301D-4D8F-A772-7EC99C000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListDisasterRecoveriesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListDisasterRecoveriesResponseBody) GoString() string {
	return s.String()
}

func (s *ListDisasterRecoveriesResponseBody) GetData() *ListDisasterRecoveriesResponseBodyData {
	return s.Data
}

func (s *ListDisasterRecoveriesResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListDisasterRecoveriesResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListDisasterRecoveriesResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListDisasterRecoveriesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListDisasterRecoveriesResponseBody) SetData(v *ListDisasterRecoveriesResponseBodyData) *ListDisasterRecoveriesResponseBody {
	s.Data = v
	return s
}

func (s *ListDisasterRecoveriesResponseBody) SetErrorCode(v string) *ListDisasterRecoveriesResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListDisasterRecoveriesResponseBody) SetErrorMsg(v string) *ListDisasterRecoveriesResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListDisasterRecoveriesResponseBody) SetHttpCode(v int32) *ListDisasterRecoveriesResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListDisasterRecoveriesResponseBody) SetRequestId(v string) *ListDisasterRecoveriesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListDisasterRecoveriesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListDisasterRecoveriesResponseBodyData struct {
	// The list of projects on the current page, sorted by disaster recovery registration time in descending order. An empty list is returned if no matching registration records exist.
	//
	// example:
	//
	// []
	DisasterRecoveries []*ListDisasterRecoveriesResponseBodyDataDisasterRecoveries `json:"disasterRecoveries,omitempty" xml:"disasterRecoveries,omitempty" type:"Repeated"`
	// The current page number.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The actual number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The total number of disaster recovery registration records that meet the filtering conditions.
	//
	// example:
	//
	// 12
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListDisasterRecoveriesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListDisasterRecoveriesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListDisasterRecoveriesResponseBodyData) GetDisasterRecoveries() []*ListDisasterRecoveriesResponseBodyDataDisasterRecoveries {
	return s.DisasterRecoveries
}

func (s *ListDisasterRecoveriesResponseBodyData) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListDisasterRecoveriesResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListDisasterRecoveriesResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListDisasterRecoveriesResponseBodyData) SetDisasterRecoveries(v []*ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) *ListDisasterRecoveriesResponseBodyData {
	s.DisasterRecoveries = v
	return s
}

func (s *ListDisasterRecoveriesResponseBodyData) SetPageNumber(v int64) *ListDisasterRecoveriesResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListDisasterRecoveriesResponseBodyData) SetPageSize(v int64) *ListDisasterRecoveriesResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListDisasterRecoveriesResponseBodyData) SetTotalCount(v int64) *ListDisasterRecoveriesResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListDisasterRecoveriesResponseBodyData) Validate() error {
	if s.DisasterRecoveries != nil {
		for _, item := range s.DisasterRecoveries {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListDisasterRecoveriesResponseBodyDataDisasterRecoveries struct {
	// The disaster recovery status of each zone. The key is the zone ID, and the value is the corresponding storage and compute disaster recovery status.
	//
	// example:
	//
	// {"cn-hangzhou-h":{"storageAzStatus":"inuse","computeAzStatus":"inuse"}}
	AzStatusDetail map[string]*DataDisasterRecoveriesAzStatusDetailValue `json:"azStatusDetail,omitempty" xml:"azStatusDetail,omitempty"`
	// This field is not returned by the current list API operation.
	//
	// example:
	//
	// 2026-12-04T08:00:00Z
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The amount of data stored in the project.
	//
	// example:
	//
	// 1048576
	DataSize *int64 `json:"dataSize,omitempty" xml:"dataSize,omitempty"`
	// The creation time of the project disaster recovery registration, represented as a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1735689600000
	DrCreateTime *int64 `json:"drCreateTime,omitempty" xml:"drCreateTime,omitempty"`
	// The storage disaster recovery status. Valid values:
	//
	// - preparing: The feature is being enabled.
	//
	// - inuse: The feature is enabled.
	//
	// - shrinking: The feature is being disabled.
	//
	// - normal: Normal storage is restored.
	//
	// - failed: The conversion failed.
	//
	// example:
	//
	// inuse
	DrStatus *string `json:"drStatus,omitempty" xml:"drStatus,omitempty"`
	// This field is not returned by the current list API operation.
	//
	// example:
	//
	// 1
	Id *int64 `json:"id,omitempty" xml:"id,omitempty"`
	// This field is not returned by the current list API operation.
	IsComputeDr *bool `json:"isComputeDr,omitempty" xml:"isComputeDr,omitempty"`
	// This field is not returned by the current list API operation.
	IsResourceDr *bool `json:"isResourceDr,omitempty" xml:"isResourceDr,omitempty"`
	// The time when the default compute quota of the project was last switched to another active zone, represented as a UNIX timestamp in milliseconds. This parameter is empty if there is no available time.
	//
	// example:
	//
	// 1735776000000
	LastSwitchTime *int64 `json:"lastSwitchTime,omitempty" xml:"lastSwitchTime,omitempty"`
	// The project name.
	//
	// example:
	//
	// demo_sales_prod
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// This field is not returned by the current list API operation.
	//
	// example:
	//
	// quota-demo
	QuotaNickname *string `json:"quotaNickname,omitempty" xml:"quotaNickname,omitempty"`
	// This field is not returned by the current list API operation.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// This field is not returned by the current list API operation.
	//
	// example:
	//
	// inuse
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The number of project tables recorded in the disaster recovery metadata.
	//
	// example:
	//
	// 12
	TableCnt *int64 `json:"tableCnt,omitempty" xml:"tableCnt,omitempty"`
}

func (s ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) String() string {
	return dara.Prettify(s)
}

func (s ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) GoString() string {
	return s.String()
}

func (s *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) GetAzStatusDetail() map[string]*DataDisasterRecoveriesAzStatusDetailValue {
	return s.AzStatusDetail
}

func (s *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) GetDataSize() *int64 {
	return s.DataSize
}

func (s *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) GetDrCreateTime() *int64 {
	return s.DrCreateTime
}

func (s *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) GetDrStatus() *string {
	return s.DrStatus
}

func (s *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) GetId() *int64 {
	return s.Id
}

func (s *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) GetIsComputeDr() *bool {
	return s.IsComputeDr
}

func (s *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) GetIsResourceDr() *bool {
	return s.IsResourceDr
}

func (s *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) GetLastSwitchTime() *int64 {
	return s.LastSwitchTime
}

func (s *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) GetProjectName() *string {
	return s.ProjectName
}

func (s *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) GetQuotaNickname() *string {
	return s.QuotaNickname
}

func (s *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) GetRegion() *string {
	return s.Region
}

func (s *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) GetStatus() *string {
	return s.Status
}

func (s *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) GetTableCnt() *int64 {
	return s.TableCnt
}

func (s *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) SetAzStatusDetail(v map[string]*DataDisasterRecoveriesAzStatusDetailValue) *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries {
	s.AzStatusDetail = v
	return s
}

func (s *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) SetCreateTime(v string) *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries {
	s.CreateTime = &v
	return s
}

func (s *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) SetDataSize(v int64) *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries {
	s.DataSize = &v
	return s
}

func (s *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) SetDrCreateTime(v int64) *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries {
	s.DrCreateTime = &v
	return s
}

func (s *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) SetDrStatus(v string) *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries {
	s.DrStatus = &v
	return s
}

func (s *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) SetId(v int64) *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries {
	s.Id = &v
	return s
}

func (s *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) SetIsComputeDr(v bool) *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries {
	s.IsComputeDr = &v
	return s
}

func (s *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) SetIsResourceDr(v bool) *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries {
	s.IsResourceDr = &v
	return s
}

func (s *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) SetLastSwitchTime(v int64) *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries {
	s.LastSwitchTime = &v
	return s
}

func (s *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) SetProjectName(v string) *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries {
	s.ProjectName = &v
	return s
}

func (s *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) SetQuotaNickname(v string) *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries {
	s.QuotaNickname = &v
	return s
}

func (s *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) SetRegion(v string) *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries {
	s.Region = &v
	return s
}

func (s *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) SetStatus(v string) *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries {
	s.Status = &v
	return s
}

func (s *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) SetTableCnt(v int64) *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries {
	s.TableCnt = &v
	return s
}

func (s *ListDisasterRecoveriesResponseBodyDataDisasterRecoveries) Validate() error {
	return dara.Validate(s)
}
