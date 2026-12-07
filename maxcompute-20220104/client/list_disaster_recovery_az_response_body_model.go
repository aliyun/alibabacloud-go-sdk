// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDisasterRecoveryAzResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListDisasterRecoveryAzResponseBodyData) *ListDisasterRecoveryAzResponseBody
	GetData() *ListDisasterRecoveryAzResponseBodyData
	SetErrorCode(v string) *ListDisasterRecoveryAzResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListDisasterRecoveryAzResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListDisasterRecoveryAzResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListDisasterRecoveryAzResponseBody
	GetRequestId() *string
}

type ListDisasterRecoveryAzResponseBody struct {
	// The query result of the zone-disaster recovery zones for the project.
	Data *ListDisasterRecoveryAzResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s ListDisasterRecoveryAzResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListDisasterRecoveryAzResponseBody) GoString() string {
	return s.String()
}

func (s *ListDisasterRecoveryAzResponseBody) GetData() *ListDisasterRecoveryAzResponseBodyData {
	return s.Data
}

func (s *ListDisasterRecoveryAzResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListDisasterRecoveryAzResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListDisasterRecoveryAzResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListDisasterRecoveryAzResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListDisasterRecoveryAzResponseBody) SetData(v *ListDisasterRecoveryAzResponseBodyData) *ListDisasterRecoveryAzResponseBody {
	s.Data = v
	return s
}

func (s *ListDisasterRecoveryAzResponseBody) SetErrorCode(v string) *ListDisasterRecoveryAzResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListDisasterRecoveryAzResponseBody) SetErrorMsg(v string) *ListDisasterRecoveryAzResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListDisasterRecoveryAzResponseBody) SetHttpCode(v int32) *ListDisasterRecoveryAzResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListDisasterRecoveryAzResponseBody) SetRequestId(v string) *ListDisasterRecoveryAzResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListDisasterRecoveryAzResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListDisasterRecoveryAzResponseBodyData struct {
	// The list of zone-disaster recovery zones configured for the project. Each element corresponds to a zone. This field is omitted in the response if the project has no disaster recovery registration records or if no compute disaster recovery quota is matched.
	DisasterRecoveriesAvailableZones []*ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones `json:"disasterRecoveriesAvailableZones,omitempty" xml:"disasterRecoveriesAvailableZones,omitempty" type:"Repeated"`
}

func (s ListDisasterRecoveryAzResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListDisasterRecoveryAzResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListDisasterRecoveryAzResponseBodyData) GetDisasterRecoveriesAvailableZones() []*ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones {
	return s.DisasterRecoveriesAvailableZones
}

func (s *ListDisasterRecoveryAzResponseBodyData) SetDisasterRecoveriesAvailableZones(v []*ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones) *ListDisasterRecoveryAzResponseBodyData {
	s.DisasterRecoveriesAvailableZones = v
	return s
}

func (s *ListDisasterRecoveryAzResponseBodyData) Validate() error {
	if s.DisasterRecoveriesAvailableZones != nil {
		for _, item := range s.DisasterRecoveriesAvailableZones {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones struct {
	// The ID of the zone corresponding to this entry.
	//
	// example:
	//
	// cn-hangzhou-h
	AvailableZone *string `json:"availableZone,omitempty" xml:"availableZone,omitempty"`
	// The amount of data stored in the project. Entries for different zones of the same project return the same project statistics.
	//
	// example:
	//
	// 1048576
	DataSize *int64 `json:"dataSize,omitempty" xml:"dataSize,omitempty"`
	// This field is not returned by the current API operation.
	//
	// example:
	//
	// 1
	Id *int64 `json:"id,omitempty" xml:"id,omitempty"`
	// The name of the project.
	//
	// example:
	//
	// demo_project
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The minimum number of compute units (CUs) for this compute quota.
	//
	// example:
	//
	// 16
	Quota *int64 `json:"quota,omitempty" xml:"quota,omitempty"`
	// The name of the parent quota to which the default compute quota of the project belongs.
	//
	// example:
	//
	// demo_parent_quota
	QuotaName *string `json:"quotaName,omitempty" xml:"quotaName,omitempty"`
	// The alias of the default compute quota for the project.
	//
	// example:
	//
	// demo_quota
	QuotaNickname *string `json:"quotaNickname,omitempty" xml:"quotaNickname,omitempty"`
	// The region. This field is not returned by the current API operation.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The name of the source compute cluster.
	//
	// example:
	//
	// demo_cluster
	SrcCluster *string `json:"srcCluster,omitempty" xml:"srcCluster,omitempty"`
	// The status of the disaster recovery zone.
	Status *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZonesStatus `json:"status,omitempty" xml:"status,omitempty" type:"Struct"`
	// The time when the server generated the status entry for this zone. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1735689600000
	StatusModifiedTime *int64 `json:"statusModifiedTime,omitempty" xml:"statusModifiedTime,omitempty"`
	// The number of project tables recorded in the disaster recovery metadata. Entries for different zones of the same project return the same project statistics.
	//
	// example:
	//
	// 12
	TableCnt *int64 `json:"tableCnt,omitempty" xml:"tableCnt,omitempty"`
}

func (s ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones) String() string {
	return dara.Prettify(s)
}

func (s ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones) GoString() string {
	return s.String()
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones) GetAvailableZone() *string {
	return s.AvailableZone
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones) GetDataSize() *int64 {
	return s.DataSize
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones) GetId() *int64 {
	return s.Id
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones) GetProjectName() *string {
	return s.ProjectName
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones) GetQuota() *int64 {
	return s.Quota
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones) GetQuotaName() *string {
	return s.QuotaName
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones) GetQuotaNickname() *string {
	return s.QuotaNickname
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones) GetRegion() *string {
	return s.Region
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones) GetSrcCluster() *string {
	return s.SrcCluster
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones) GetStatus() *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZonesStatus {
	return s.Status
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones) GetStatusModifiedTime() *int64 {
	return s.StatusModifiedTime
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones) GetTableCnt() *int64 {
	return s.TableCnt
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones) SetAvailableZone(v string) *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones {
	s.AvailableZone = &v
	return s
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones) SetDataSize(v int64) *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones {
	s.DataSize = &v
	return s
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones) SetId(v int64) *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones {
	s.Id = &v
	return s
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones) SetProjectName(v string) *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones {
	s.ProjectName = &v
	return s
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones) SetQuota(v int64) *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones {
	s.Quota = &v
	return s
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones) SetQuotaName(v string) *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones {
	s.QuotaName = &v
	return s
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones) SetQuotaNickname(v string) *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones {
	s.QuotaNickname = &v
	return s
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones) SetRegion(v string) *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones {
	s.Region = &v
	return s
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones) SetSrcCluster(v string) *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones {
	s.SrcCluster = &v
	return s
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones) SetStatus(v *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZonesStatus) *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones {
	s.Status = v
	return s
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones) SetStatusModifiedTime(v int64) *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones {
	s.StatusModifiedTime = &v
	return s
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones) SetTableCnt(v int64) *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones {
	s.TableCnt = &v
	return s
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZones) Validate() error {
	if s.Status != nil {
		if err := s.Status.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZonesStatus struct {
	// The compute disaster recovery status. A value of inuse is returned for the zone where the source cluster resides, and a value of reserved is returned for the zone where the disaster recovery cluster resides. This value is not set for other zones.
	//
	// example:
	//
	// inuse
	ComputeAzStatus *string `json:"computeAzStatus,omitempty" xml:"computeAzStatus,omitempty"`
	// The storage disaster recovery status. preparing indicates that preparation is in progress, and ready indicates that the zone is ready.
	//
	// example:
	//
	// ready
	StorageAzStatus *string `json:"storageAzStatus,omitempty" xml:"storageAzStatus,omitempty"`
}

func (s ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZonesStatus) String() string {
	return dara.Prettify(s)
}

func (s ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZonesStatus) GoString() string {
	return s.String()
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZonesStatus) GetComputeAzStatus() *string {
	return s.ComputeAzStatus
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZonesStatus) GetStorageAzStatus() *string {
	return s.StorageAzStatus
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZonesStatus) SetComputeAzStatus(v string) *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZonesStatus {
	s.ComputeAzStatus = &v
	return s
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZonesStatus) SetStorageAzStatus(v string) *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZonesStatus {
	s.StorageAzStatus = &v
	return s
}

func (s *ListDisasterRecoveryAzResponseBodyDataDisasterRecoveriesAvailableZonesStatus) Validate() error {
	return dara.Validate(s)
}
