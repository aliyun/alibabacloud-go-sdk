// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDisasterRecoveryResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetDisasterRecoveryResponseBodyData) *GetDisasterRecoveryResponseBody
	GetData() *GetDisasterRecoveryResponseBodyData
	SetErrorCode(v string) *GetDisasterRecoveryResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetDisasterRecoveryResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetDisasterRecoveryResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetDisasterRecoveryResponseBody
	GetRequestId() *string
}

type GetDisasterRecoveryResponseBody struct {
	// The disaster recovery details of the specified project. This parameter is empty if no disaster recovery registration record exists.
	Data *GetDisasterRecoveryResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code. This parameter is empty if the query is successful.
	//
	// example:
	//
	// NO_PERMISSION
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message. This parameter is empty if the query is successful.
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

func (s GetDisasterRecoveryResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetDisasterRecoveryResponseBody) GoString() string {
	return s.String()
}

func (s *GetDisasterRecoveryResponseBody) GetData() *GetDisasterRecoveryResponseBodyData {
	return s.Data
}

func (s *GetDisasterRecoveryResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetDisasterRecoveryResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetDisasterRecoveryResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetDisasterRecoveryResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetDisasterRecoveryResponseBody) SetData(v *GetDisasterRecoveryResponseBodyData) *GetDisasterRecoveryResponseBody {
	s.Data = v
	return s
}

func (s *GetDisasterRecoveryResponseBody) SetErrorCode(v string) *GetDisasterRecoveryResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetDisasterRecoveryResponseBody) SetErrorMsg(v string) *GetDisasterRecoveryResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetDisasterRecoveryResponseBody) SetHttpCode(v int32) *GetDisasterRecoveryResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetDisasterRecoveryResponseBody) SetRequestId(v string) *GetDisasterRecoveryResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetDisasterRecoveryResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetDisasterRecoveryResponseBodyData struct {
	// The disaster recovery status of each zone. The key is the zone identifier, and the value is the status object of the zone.
	//
	// example:
	//
	// {"cn-hangzhou-h":{"storageAzStatus":"inuse","computeAzStatus":"inuse"}}
	AzStatusDetail map[string]*DataAzStatusDetailValue `json:"azStatusDetail,omitempty" xml:"azStatusDetail,omitempty"`
	// The time when disaster recovery was created. This field is not returned by the current API operation.
	//
	// example:
	//
	// 2026-12-04T08:00:00Z
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The volume of data stored in the project.
	//
	// example:
	//
	// 1048576
	DataSize *int64 `json:"dataSize,omitempty" xml:"dataSize,omitempty"`
	// The creation time of the disaster recovery registration for the project, represented as a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1735689600000
	DrCreateTime *int64 `json:"drCreateTime,omitempty" xml:"drCreateTime,omitempty"`
	// The storage disaster recovery status of the project. Valid values:
	//
	// - preparing: Disaster recovery is being enabled.
	//
	// - inuse: Disaster recovery is enabled.
	//
	// - shrinking: Disaster recovery is being disabled.
	//
	// - normal: Storage is restored to normal.
	//
	// - failed: Status transition failed.
	//
	// example:
	//
	// inuse
	DrStatus *string `json:"drStatus,omitempty" xml:"drStatus,omitempty"`
	// This field is not returned by the current API operation.
	//
	// example:
	//
	// 1
	Id *int64 `json:"id,omitempty" xml:"id,omitempty"`
	// Indicates whether disaster recovery is enabled for compute.
	IsComputeDr *bool `json:"isComputeDr,omitempty" xml:"isComputeDr,omitempty"`
	// Indicates whether disaster recovery is enabled for resources.
	IsResourceDr *bool `json:"isResourceDr,omitempty" xml:"isResourceDr,omitempty"`
	// The time when the default compute quota of the project last switched zones, represented as a UNIX timestamp in milliseconds. This field is empty if no switch time is available.
	//
	// example:
	//
	// 1735776000000
	LastSwitchTime *int64 `json:"lastSwitchTime,omitempty" xml:"lastSwitchTime,omitempty"`
	// The name of the project.
	//
	// example:
	//
	// demo_project
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The quota name. This field is not returned by the current API operation.
	//
	// example:
	//
	// quota-demo
	QuotaNickname *string `json:"quotaNickname,omitempty" xml:"quotaNickname,omitempty"`
	// The region. This field is not returned by the current API operation.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The running status. This field is not returned by the current API operation.
	//
	// example:
	//
	// inuse
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The number of tables recorded in the disaster recovery metadata.
	//
	// example:
	//
	// 12
	TableCnt *int64 `json:"tableCnt,omitempty" xml:"tableCnt,omitempty"`
}

func (s GetDisasterRecoveryResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetDisasterRecoveryResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetDisasterRecoveryResponseBodyData) GetAzStatusDetail() map[string]*DataAzStatusDetailValue {
	return s.AzStatusDetail
}

func (s *GetDisasterRecoveryResponseBodyData) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetDisasterRecoveryResponseBodyData) GetDataSize() *int64 {
	return s.DataSize
}

func (s *GetDisasterRecoveryResponseBodyData) GetDrCreateTime() *int64 {
	return s.DrCreateTime
}

func (s *GetDisasterRecoveryResponseBodyData) GetDrStatus() *string {
	return s.DrStatus
}

func (s *GetDisasterRecoveryResponseBodyData) GetId() *int64 {
	return s.Id
}

func (s *GetDisasterRecoveryResponseBodyData) GetIsComputeDr() *bool {
	return s.IsComputeDr
}

func (s *GetDisasterRecoveryResponseBodyData) GetIsResourceDr() *bool {
	return s.IsResourceDr
}

func (s *GetDisasterRecoveryResponseBodyData) GetLastSwitchTime() *int64 {
	return s.LastSwitchTime
}

func (s *GetDisasterRecoveryResponseBodyData) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetDisasterRecoveryResponseBodyData) GetQuotaNickname() *string {
	return s.QuotaNickname
}

func (s *GetDisasterRecoveryResponseBodyData) GetRegion() *string {
	return s.Region
}

func (s *GetDisasterRecoveryResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetDisasterRecoveryResponseBodyData) GetTableCnt() *int64 {
	return s.TableCnt
}

func (s *GetDisasterRecoveryResponseBodyData) SetAzStatusDetail(v map[string]*DataAzStatusDetailValue) *GetDisasterRecoveryResponseBodyData {
	s.AzStatusDetail = v
	return s
}

func (s *GetDisasterRecoveryResponseBodyData) SetCreateTime(v string) *GetDisasterRecoveryResponseBodyData {
	s.CreateTime = &v
	return s
}

func (s *GetDisasterRecoveryResponseBodyData) SetDataSize(v int64) *GetDisasterRecoveryResponseBodyData {
	s.DataSize = &v
	return s
}

func (s *GetDisasterRecoveryResponseBodyData) SetDrCreateTime(v int64) *GetDisasterRecoveryResponseBodyData {
	s.DrCreateTime = &v
	return s
}

func (s *GetDisasterRecoveryResponseBodyData) SetDrStatus(v string) *GetDisasterRecoveryResponseBodyData {
	s.DrStatus = &v
	return s
}

func (s *GetDisasterRecoveryResponseBodyData) SetId(v int64) *GetDisasterRecoveryResponseBodyData {
	s.Id = &v
	return s
}

func (s *GetDisasterRecoveryResponseBodyData) SetIsComputeDr(v bool) *GetDisasterRecoveryResponseBodyData {
	s.IsComputeDr = &v
	return s
}

func (s *GetDisasterRecoveryResponseBodyData) SetIsResourceDr(v bool) *GetDisasterRecoveryResponseBodyData {
	s.IsResourceDr = &v
	return s
}

func (s *GetDisasterRecoveryResponseBodyData) SetLastSwitchTime(v int64) *GetDisasterRecoveryResponseBodyData {
	s.LastSwitchTime = &v
	return s
}

func (s *GetDisasterRecoveryResponseBodyData) SetProjectName(v string) *GetDisasterRecoveryResponseBodyData {
	s.ProjectName = &v
	return s
}

func (s *GetDisasterRecoveryResponseBodyData) SetQuotaNickname(v string) *GetDisasterRecoveryResponseBodyData {
	s.QuotaNickname = &v
	return s
}

func (s *GetDisasterRecoveryResponseBodyData) SetRegion(v string) *GetDisasterRecoveryResponseBodyData {
	s.Region = &v
	return s
}

func (s *GetDisasterRecoveryResponseBodyData) SetStatus(v string) *GetDisasterRecoveryResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetDisasterRecoveryResponseBodyData) SetTableCnt(v int64) *GetDisasterRecoveryResponseBodyData {
	s.TableCnt = &v
	return s
}

func (s *GetDisasterRecoveryResponseBodyData) Validate() error {
	return dara.Validate(s)
}
