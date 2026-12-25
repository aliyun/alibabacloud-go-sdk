// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUniBackupRecordResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPageInfo(v *ListUniBackupRecordResponseBodyPageInfo) *ListUniBackupRecordResponseBody
	GetPageInfo() *ListUniBackupRecordResponseBodyPageInfo
	SetRequestId(v string) *ListUniBackupRecordResponseBody
	GetRequestId() *string
	SetUniBackupRecordList(v []*ListUniBackupRecordResponseBodyUniBackupRecordList) *ListUniBackupRecordResponseBody
	GetUniBackupRecordList() []*ListUniBackupRecordResponseBodyUniBackupRecordList
}

type ListUniBackupRecordResponseBody struct {
	// The page information during paging in a paged query.
	PageInfo *ListUniBackupRecordResponseBodyPageInfo `json:"PageInfo,omitempty" xml:"PageInfo,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// example:
	//
	// 09969D2C-4FAD-429E-BFBF-9A60DEF8****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The list of database backup records.
	//
	// > If the list is empty, it indicates that the current account has no anti-ransomware database backup records. Backup records are queried by Security Center from the Hybrid Backup Recovery (HBR) service. If the anti-ransomware feature is not activated or no database backups are created for the server, this field returns an empty array.
	UniBackupRecordList []*ListUniBackupRecordResponseBodyUniBackupRecordList `json:"UniBackupRecordList,omitempty" xml:"UniBackupRecordList,omitempty" type:"Repeated"`
}

func (s ListUniBackupRecordResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListUniBackupRecordResponseBody) GoString() string {
	return s.String()
}

func (s *ListUniBackupRecordResponseBody) GetPageInfo() *ListUniBackupRecordResponseBodyPageInfo {
	return s.PageInfo
}

func (s *ListUniBackupRecordResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListUniBackupRecordResponseBody) GetUniBackupRecordList() []*ListUniBackupRecordResponseBodyUniBackupRecordList {
	return s.UniBackupRecordList
}

func (s *ListUniBackupRecordResponseBody) SetPageInfo(v *ListUniBackupRecordResponseBodyPageInfo) *ListUniBackupRecordResponseBody {
	s.PageInfo = v
	return s
}

func (s *ListUniBackupRecordResponseBody) SetRequestId(v string) *ListUniBackupRecordResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListUniBackupRecordResponseBody) SetUniBackupRecordList(v []*ListUniBackupRecordResponseBodyUniBackupRecordList) *ListUniBackupRecordResponseBody {
	s.UniBackupRecordList = v
	return s
}

func (s *ListUniBackupRecordResponseBody) Validate() error {
	if s.PageInfo != nil {
		if err := s.PageInfo.Validate(); err != nil {
			return err
		}
	}
	if s.UniBackupRecordList != nil {
		for _, item := range s.UniBackupRecordList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListUniBackupRecordResponseBodyPageInfo struct {
	// The number of entries displayed on the current page during paging in a paged query.
	//
	// example:
	//
	// 10
	Count *int32 `json:"Count,omitempty" xml:"Count,omitempty"`
	// The page number of the current page displayed during paging in a paged query.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The amount of statistics information displayed per page during paging in a paged query.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of returned entries.
	//
	// example:
	//
	// 10
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListUniBackupRecordResponseBodyPageInfo) String() string {
	return dara.Prettify(s)
}

func (s ListUniBackupRecordResponseBodyPageInfo) GoString() string {
	return s.String()
}

func (s *ListUniBackupRecordResponseBodyPageInfo) GetCount() *int32 {
	return s.Count
}

func (s *ListUniBackupRecordResponseBodyPageInfo) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListUniBackupRecordResponseBodyPageInfo) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListUniBackupRecordResponseBodyPageInfo) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListUniBackupRecordResponseBodyPageInfo) SetCount(v int32) *ListUniBackupRecordResponseBodyPageInfo {
	s.Count = &v
	return s
}

func (s *ListUniBackupRecordResponseBodyPageInfo) SetCurrentPage(v int32) *ListUniBackupRecordResponseBodyPageInfo {
	s.CurrentPage = &v
	return s
}

func (s *ListUniBackupRecordResponseBodyPageInfo) SetPageSize(v int32) *ListUniBackupRecordResponseBodyPageInfo {
	s.PageSize = &v
	return s
}

func (s *ListUniBackupRecordResponseBodyPageInfo) SetTotalCount(v int32) *ListUniBackupRecordResponseBodyPageInfo {
	s.TotalCount = &v
	return s
}

func (s *ListUniBackupRecordResponseBodyPageInfo) Validate() error {
	return dara.Validate(s)
}

type ListUniBackupRecordResponseBodyUniBackupRecordList struct {
	// The end time of the backup. The value is a timestamp in milliseconds.
	//
	// example:
	//
	// 1729071307
	BackupEndTime *int64 `json:"BackupEndTime,omitempty" xml:"BackupEndTime,omitempty"`
	// The start time of the backup. The value is a timestamp in milliseconds.
	//
	// example:
	//
	// 1729071306
	BackupStartTime *int64 `json:"BackupStartTime,omitempty" xml:"BackupStartTime,omitempty"`
	// The name of the database.
	//
	// example:
	//
	// test_MySQL11
	DatabaseName *string `json:"DatabaseName,omitempty" xml:"DatabaseName,omitempty"`
	// The database type. Valid values:
	//
	// - **MYSQL**
	//
	// - **ORACLE**
	//
	// - **MSSQL**
	//
	// example:
	//
	// MYSQL
	DatabaseType *string `json:"DatabaseType,omitempty" xml:"DatabaseType,omitempty"`
	// The list of backup error messages.
	ErrorMessageList []*string `json:"ErrorMessageList,omitempty" xml:"ErrorMessageList,omitempty" type:"Repeated"`
	// The instance ID of the server.
	//
	// example:
	//
	// i-2zee6ru2t8xbzix6****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The name of the server.
	//
	// example:
	//
	// launch-advisor-20190410
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The unique ID of the database instance on the server.
	//
	// example:
	//
	// 18d04f2a496811ef800000163e13****
	InstanceUuid *string `json:"InstanceUuid,omitempty" xml:"InstanceUuid,omitempty"`
	// The public IP address of the server.
	//
	// example:
	//
	// 1.1.1.1
	InternetIp *string `json:"InternetIp,omitempty" xml:"InternetIp,omitempty"`
	// The private IP address of the server.
	//
	// example:
	//
	// 192.168.1.1
	IntranetIp *string `json:"IntranetIp,omitempty" xml:"IntranetIp,omitempty"`
	// The IP address of the server.
	//
	// > If a public IP address exists, this value is the public IP address. If no public IP address exists but a private IP address exists, this value is the private IP address.
	//
	// example:
	//
	// 1.1.1.1
	Ip *string `json:"Ip,omitempty" xml:"Ip,omitempty"`
	// The region ID of the instance.
	//
	// example:
	//
	// cn-shanghai
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The backup status. Valid values:
	//
	// - **completed**: Successful.
	//
	// - **error**: Failed.
	//
	// - **canceled**: Canceled.
	//
	// example:
	//
	// completed
	State *string `json:"State,omitempty" xml:"State,omitempty"`
	// The backup type. Valid values:
	//
	// - *full*: Full backup.
	//
	// - *incremental*: Incremental backup.
	//
	// example:
	//
	// full
	Subtype *string `json:"Subtype,omitempty" xml:"Subtype,omitempty"`
	// The UUID of the server.
	//
	// example:
	//
	// 5d13e7cf-8074-4ffe-ab3b-1046565a****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s ListUniBackupRecordResponseBodyUniBackupRecordList) String() string {
	return dara.Prettify(s)
}

func (s ListUniBackupRecordResponseBodyUniBackupRecordList) GoString() string {
	return s.String()
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) GetBackupEndTime() *int64 {
	return s.BackupEndTime
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) GetBackupStartTime() *int64 {
	return s.BackupStartTime
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) GetDatabaseName() *string {
	return s.DatabaseName
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) GetDatabaseType() *string {
	return s.DatabaseType
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) GetErrorMessageList() []*string {
	return s.ErrorMessageList
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) GetInstanceName() *string {
	return s.InstanceName
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) GetInstanceUuid() *string {
	return s.InstanceUuid
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) GetInternetIp() *string {
	return s.InternetIp
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) GetIntranetIp() *string {
	return s.IntranetIp
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) GetIp() *string {
	return s.Ip
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) GetRegionId() *string {
	return s.RegionId
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) GetState() *string {
	return s.State
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) GetSubtype() *string {
	return s.Subtype
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) GetUuid() *string {
	return s.Uuid
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) SetBackupEndTime(v int64) *ListUniBackupRecordResponseBodyUniBackupRecordList {
	s.BackupEndTime = &v
	return s
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) SetBackupStartTime(v int64) *ListUniBackupRecordResponseBodyUniBackupRecordList {
	s.BackupStartTime = &v
	return s
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) SetDatabaseName(v string) *ListUniBackupRecordResponseBodyUniBackupRecordList {
	s.DatabaseName = &v
	return s
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) SetDatabaseType(v string) *ListUniBackupRecordResponseBodyUniBackupRecordList {
	s.DatabaseType = &v
	return s
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) SetErrorMessageList(v []*string) *ListUniBackupRecordResponseBodyUniBackupRecordList {
	s.ErrorMessageList = v
	return s
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) SetInstanceId(v string) *ListUniBackupRecordResponseBodyUniBackupRecordList {
	s.InstanceId = &v
	return s
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) SetInstanceName(v string) *ListUniBackupRecordResponseBodyUniBackupRecordList {
	s.InstanceName = &v
	return s
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) SetInstanceUuid(v string) *ListUniBackupRecordResponseBodyUniBackupRecordList {
	s.InstanceUuid = &v
	return s
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) SetInternetIp(v string) *ListUniBackupRecordResponseBodyUniBackupRecordList {
	s.InternetIp = &v
	return s
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) SetIntranetIp(v string) *ListUniBackupRecordResponseBodyUniBackupRecordList {
	s.IntranetIp = &v
	return s
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) SetIp(v string) *ListUniBackupRecordResponseBodyUniBackupRecordList {
	s.Ip = &v
	return s
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) SetRegionId(v string) *ListUniBackupRecordResponseBodyUniBackupRecordList {
	s.RegionId = &v
	return s
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) SetState(v string) *ListUniBackupRecordResponseBodyUniBackupRecordList {
	s.State = &v
	return s
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) SetSubtype(v string) *ListUniBackupRecordResponseBodyUniBackupRecordList {
	s.Subtype = &v
	return s
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) SetUuid(v string) *ListUniBackupRecordResponseBodyUniBackupRecordList {
	s.Uuid = &v
	return s
}

func (s *ListUniBackupRecordResponseBodyUniBackupRecordList) Validate() error {
	return dara.Validate(s)
}
