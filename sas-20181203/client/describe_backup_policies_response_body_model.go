// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeBackupPoliciesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPageInfo(v *DescribeBackupPoliciesResponseBodyPageInfo) *DescribeBackupPoliciesResponseBody
	GetPageInfo() *DescribeBackupPoliciesResponseBodyPageInfo
	SetPolicies(v []*DescribeBackupPoliciesResponseBodyPolicies) *DescribeBackupPoliciesResponseBody
	GetPolicies() []*DescribeBackupPoliciesResponseBodyPolicies
	SetRequestId(v string) *DescribeBackupPoliciesResponseBody
	GetRequestId() *string
}

type DescribeBackupPoliciesResponseBody struct {
	// The pagination information.
	PageInfo *DescribeBackupPoliciesResponseBodyPageInfo `json:"PageInfo,omitempty" xml:"PageInfo,omitempty" type:"Struct"`
	// The details of the mitigation policy.
	Policies []*DescribeBackupPoliciesResponseBodyPolicies `json:"Policies,omitempty" xml:"Policies,omitempty" type:"Repeated"`
	// The ID of the request.
	//
	// example:
	//
	// BE120DAB-F4E7-4C53-ADC3-A97578ABF384
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeBackupPoliciesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeBackupPoliciesResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeBackupPoliciesResponseBody) GetPageInfo() *DescribeBackupPoliciesResponseBodyPageInfo {
	return s.PageInfo
}

func (s *DescribeBackupPoliciesResponseBody) GetPolicies() []*DescribeBackupPoliciesResponseBodyPolicies {
	return s.Policies
}

func (s *DescribeBackupPoliciesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeBackupPoliciesResponseBody) SetPageInfo(v *DescribeBackupPoliciesResponseBodyPageInfo) *DescribeBackupPoliciesResponseBody {
	s.PageInfo = v
	return s
}

func (s *DescribeBackupPoliciesResponseBody) SetPolicies(v []*DescribeBackupPoliciesResponseBodyPolicies) *DescribeBackupPoliciesResponseBody {
	s.Policies = v
	return s
}

func (s *DescribeBackupPoliciesResponseBody) SetRequestId(v string) *DescribeBackupPoliciesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeBackupPoliciesResponseBody) Validate() error {
	if s.PageInfo != nil {
		if err := s.PageInfo.Validate(); err != nil {
			return err
		}
	}
	if s.Policies != nil {
		for _, item := range s.Policies {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeBackupPoliciesResponseBodyPageInfo struct {
	// The number of data entries displayed on the current page during paged query paging.
	//
	// example:
	//
	// 3
	Count *int32 `json:"Count,omitempty" xml:"Count,omitempty"`
	// The page number of the returned page.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The number of backup policy items returned per page during paged queries. Default value: 10, which indicates that 10 backup policy items are returned on each page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of backup policies returned.
	//
	// example:
	//
	// 30
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeBackupPoliciesResponseBodyPageInfo) String() string {
	return dara.Prettify(s)
}

func (s DescribeBackupPoliciesResponseBodyPageInfo) GoString() string {
	return s.String()
}

func (s *DescribeBackupPoliciesResponseBodyPageInfo) GetCount() *int32 {
	return s.Count
}

func (s *DescribeBackupPoliciesResponseBodyPageInfo) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeBackupPoliciesResponseBodyPageInfo) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeBackupPoliciesResponseBodyPageInfo) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeBackupPoliciesResponseBodyPageInfo) SetCount(v int32) *DescribeBackupPoliciesResponseBodyPageInfo {
	s.Count = &v
	return s
}

func (s *DescribeBackupPoliciesResponseBodyPageInfo) SetCurrentPage(v int32) *DescribeBackupPoliciesResponseBodyPageInfo {
	s.CurrentPage = &v
	return s
}

func (s *DescribeBackupPoliciesResponseBodyPageInfo) SetPageSize(v int32) *DescribeBackupPoliciesResponseBodyPageInfo {
	s.PageSize = &v
	return s
}

func (s *DescribeBackupPoliciesResponseBodyPageInfo) SetTotalCount(v int32) *DescribeBackupPoliciesResponseBodyPageInfo {
	s.TotalCount = &v
	return s
}

func (s *DescribeBackupPoliciesResponseBodyPageInfo) Validate() error {
	return dara.Validate(s)
}

type DescribeBackupPoliciesResponseBodyPolicies struct {
	// The number of errors reported by the anti-ransomware client.
	//
	// example:
	//
	// 2
	ClientErrorCount *int32 `json:"ClientErrorCount,omitempty" xml:"ClientErrorCount,omitempty"`
	// The UUIDs of the clients in the **abnormal*	- state.
	ClientErrorUuidList []*string `json:"ClientErrorUuidList,omitempty" xml:"ClientErrorUuidList,omitempty" type:"Repeated"`
	// The status of the anti-ransomware client. Valid values:
	//
	// - **running**: normal
	//
	// - **exception**: abnormal
	//
	// example:
	//
	// running
	ClientStatus *string `json:"ClientStatus,omitempty" xml:"ClientStatus,omitempty"`
	// The number of clients in the normal state.
	//
	// example:
	//
	// 2
	HealthClientCount *int32 `json:"HealthClientCount,omitempty" xml:"HealthClientCount,omitempty"`
	// The UUIDs of the clients in the **healthy*	- state.
	HealthClientUuidList []*string `json:"HealthClientUuidList,omitempty" xml:"HealthClientUuidList,omitempty" type:"Repeated"`
	// The ID of the anti-ransomware mitigation policies.
	//
	// example:
	//
	// 11
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The latest update time of the status of the anti-ransomware mitigation policies. Unit: milliseconds.
	//
	// example:
	//
	// 1719488535027
	LastStatusSyncTime *int64 `json:"LastStatusSyncTime,omitempty" xml:"LastStatusSyncTime,omitempty"`
	// The name of the anti-ransomware mitigation policies.
	//
	// example:
	//
	// SecurityStrategy-20200303
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The content of the anti-ransomware protection policy. This parameter is in JSON format. The fields are described as follows:
	//
	// - **IsDefault**: The type of the protection policy. Valid values:
	//
	//     - **1**: Recommended policy.
	//
	//     - **0**: Custom policy.
	//
	// - **Include**: The file types to protect. To protect all file types, set this parameter to [].
	//
	// - **Source**: The server directories to protect. To protect all directories, set this parameter to [].
	//
	// - **ExcludeSystemPath**: Specifies whether to exclude specified directories. Set this parameter to **true*	- to exclude the directories. If you do not want to exclude the directories, you do not need to configure this parameter.
	//
	// - **Exclude**: The directories to exclude from protection. If no directories are specified for exclusion, set this parameter to [].
	//
	// - **Schedule**: The execution time and interval of the data backup task. We recommend that you schedule the task during off-peak hours and avoid exact hours. Examples:
	//
	//     - Example 1: I|1583216092|P21D indicates that the data backup starts at 14:14:52 on March 3, 2020, and the backup interval is 3 weeks.
	//
	//     - Example 2: I|1583216092|PT24H indicates that the data backup starts at 14:14:52 on March 3, 2020, and the backup interval is 24 hours.
	//
	// - **Retention**: The retention period of the backup data, in days. A value of 7 indicates 1 week, 365 indicates 1 year, and -1 indicates permanent retention.
	//
	// - **SpeedLimiter**: The bandwidth limit for backup network traffic. For example, 0:24:30720 indicates that the bandwidth limit for backup network traffic is 30 MByte/s from 00:00 to 24:00.
	//
	// - **UseVss**: Specifies whether to enable the Volume Shadow Copy Service (VSS) feature for Windows. Valid values:
	//
	//     - **true**: Enabled.
	//
	//     - **false**: Disabled.
	//
	// > The VSS feature is available only for Windows systems. Enabling this feature effectively reduces backup failures caused by file occupation by processes. We recommend that you enable this feature. After you enable this feature, file backup is not supported for disks formatted in exFAT or FAT32.
	//
	// example:
	//
	// {"Exclude":["/bin/","/usr/bin/","/sbin/","/boot/","/proc/","/sys/","/srv/","/lib/","/selinux/","/usr/sbin/","/run/","/lib32/","/lib64/","/lost+found/","/var/lib/kubelet/","/var/lib/ntp/proc","/var/lib/container","Windows\\","Python27\\","Program Files (x86)\\","Program Files\\","Boot\\","$RECYCLE.BIN","System Volume Information\\","Users\\Administrator\\NTUSER.DAT*","ProgramData\\","pagefile.sys","Users\\Default\\NTUSER.DAT*","Users\\Administrator\\ntuser.*"],"ExcludeSystemPath":true,"Include":[],"IsDefault":1,"Retention":7,"Schedule":"I|1630689360|PT24H","Source":[],"SpeedLimiter":"","UseVss":true}
	Policy *string `json:"Policy,omitempty" xml:"Policy,omitempty"`
	// The region ID of the backup service selected when the anti-ransomware client is installed on a server that is not provided by Alibaba Cloud.
	//
	// example:
	//
	// ch-hangzhou
	PolicyRegionId *string `json:"PolicyRegionId,omitempty" xml:"PolicyRegionId,omitempty"`
	// The version of the mitigation policies. Valid values:
	//
	// - 1.0.0
	//
	// - 2.0.0
	//
	// example:
	//
	// 2.0.0
	PolicyVersion *string `json:"PolicyVersion,omitempty" xml:"PolicyVersion,omitempty"`
	// The previous status of the anti-ransomware mitigation policies. Valid values:
	//
	// - **enabled**: The mitigation policy is manually enabled.
	//
	// - **disabled**: The mitigation policy is manually disabled. After the mitigation policy is disabled, running backup nodes are stopped.
	//
	// - **closed**: The mitigation policy is disabled by the system because the anti-ransomware capacity is exceeded.
	//
	// example:
	//
	// disabled
	PreStatus *string `json:"PreStatus,omitempty" xml:"PreStatus,omitempty"`
	// The UUIDs of the servers returned after the MachineRemark request parameter is used for retrieval.
	RemarkedUuidList []*string `json:"RemarkedUuidList,omitempty" xml:"RemarkedUuidList,omitempty" type:"Repeated"`
	// The method used to cover assets. Valid values:
	//
	// - **ALL_MACHINE**: all assets
	//
	// > If the policy applies to **all assets**, the value of this parameter is **ALL_MACHINE**.
	//
	// example:
	//
	// ALL_MACHINE
	SelectType *string `json:"SelectType,omitempty" xml:"SelectType,omitempty"`
	// The server type. Valid values:
	//
	// - **OUT_CLOUD**: server that is not provided by Alibaba Cloud
	//
	// - **ALIYUN**: Alibaba Cloud server
	//
	// - **TRIPARTITE**: Simple Application Server
	//
	// example:
	//
	// OUT_CLOUD
	ServerType *string `json:"ServerType,omitempty" xml:"ServerType,omitempty"`
	// The number of servers on which data backup is abnormal.
	//
	// example:
	//
	// 2
	ServiceErrorCount *int32 `json:"ServiceErrorCount,omitempty" xml:"ServiceErrorCount,omitempty"`
	// The UUIDs of the servers on which data backup is abnormal.
	ServiceErrorUuidList []*string `json:"ServiceErrorUuidList,omitempty" xml:"ServiceErrorUuidList,omitempty" type:"Repeated"`
	// The status of the anti-ransomware mitigation policies. Valid values:
	//
	// - **enabled**: The mitigation policy is manually enabled.
	//
	// - **disabled**: The mitigation policy is manually disabled. After the mitigation policy is disabled, running backup nodes are stopped.
	//
	// - **closed**: The mitigation policy is disabled by the system because the anti-ransomware capacity is exceeded.
	//
	// example:
	//
	// enabled
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The upgrade status of the policy. Valid values:
	//
	// - **NotUpgraded**: not upgraded
	//
	// - **Upgrading**: upgrading
	//
	// - **UpgradeFailed**: upgrade failed
	//
	// - **UpgradeSuccess**: upgrade succeeded
	//
	// example:
	//
	// Upgrading
	UpgradeStatus *string `json:"UpgradeStatus,omitempty" xml:"UpgradeStatus,omitempty"`
	// The UUIDs of the servers protected by the anti-ransomware mitigation policies.
	UuidList []*string `json:"UuidList,omitempty" xml:"UuidList,omitempty" type:"Repeated"`
}

func (s DescribeBackupPoliciesResponseBodyPolicies) String() string {
	return dara.Prettify(s)
}

func (s DescribeBackupPoliciesResponseBodyPolicies) GoString() string {
	return s.String()
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) GetClientErrorCount() *int32 {
	return s.ClientErrorCount
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) GetClientErrorUuidList() []*string {
	return s.ClientErrorUuidList
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) GetClientStatus() *string {
	return s.ClientStatus
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) GetHealthClientCount() *int32 {
	return s.HealthClientCount
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) GetHealthClientUuidList() []*string {
	return s.HealthClientUuidList
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) GetId() *int64 {
	return s.Id
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) GetLastStatusSyncTime() *int64 {
	return s.LastStatusSyncTime
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) GetName() *string {
	return s.Name
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) GetPolicy() *string {
	return s.Policy
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) GetPolicyRegionId() *string {
	return s.PolicyRegionId
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) GetPolicyVersion() *string {
	return s.PolicyVersion
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) GetPreStatus() *string {
	return s.PreStatus
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) GetRemarkedUuidList() []*string {
	return s.RemarkedUuidList
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) GetSelectType() *string {
	return s.SelectType
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) GetServerType() *string {
	return s.ServerType
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) GetServiceErrorCount() *int32 {
	return s.ServiceErrorCount
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) GetServiceErrorUuidList() []*string {
	return s.ServiceErrorUuidList
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) GetStatus() *string {
	return s.Status
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) GetUpgradeStatus() *string {
	return s.UpgradeStatus
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) GetUuidList() []*string {
	return s.UuidList
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) SetClientErrorCount(v int32) *DescribeBackupPoliciesResponseBodyPolicies {
	s.ClientErrorCount = &v
	return s
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) SetClientErrorUuidList(v []*string) *DescribeBackupPoliciesResponseBodyPolicies {
	s.ClientErrorUuidList = v
	return s
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) SetClientStatus(v string) *DescribeBackupPoliciesResponseBodyPolicies {
	s.ClientStatus = &v
	return s
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) SetHealthClientCount(v int32) *DescribeBackupPoliciesResponseBodyPolicies {
	s.HealthClientCount = &v
	return s
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) SetHealthClientUuidList(v []*string) *DescribeBackupPoliciesResponseBodyPolicies {
	s.HealthClientUuidList = v
	return s
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) SetId(v int64) *DescribeBackupPoliciesResponseBodyPolicies {
	s.Id = &v
	return s
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) SetLastStatusSyncTime(v int64) *DescribeBackupPoliciesResponseBodyPolicies {
	s.LastStatusSyncTime = &v
	return s
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) SetName(v string) *DescribeBackupPoliciesResponseBodyPolicies {
	s.Name = &v
	return s
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) SetPolicy(v string) *DescribeBackupPoliciesResponseBodyPolicies {
	s.Policy = &v
	return s
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) SetPolicyRegionId(v string) *DescribeBackupPoliciesResponseBodyPolicies {
	s.PolicyRegionId = &v
	return s
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) SetPolicyVersion(v string) *DescribeBackupPoliciesResponseBodyPolicies {
	s.PolicyVersion = &v
	return s
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) SetPreStatus(v string) *DescribeBackupPoliciesResponseBodyPolicies {
	s.PreStatus = &v
	return s
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) SetRemarkedUuidList(v []*string) *DescribeBackupPoliciesResponseBodyPolicies {
	s.RemarkedUuidList = v
	return s
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) SetSelectType(v string) *DescribeBackupPoliciesResponseBodyPolicies {
	s.SelectType = &v
	return s
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) SetServerType(v string) *DescribeBackupPoliciesResponseBodyPolicies {
	s.ServerType = &v
	return s
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) SetServiceErrorCount(v int32) *DescribeBackupPoliciesResponseBodyPolicies {
	s.ServiceErrorCount = &v
	return s
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) SetServiceErrorUuidList(v []*string) *DescribeBackupPoliciesResponseBodyPolicies {
	s.ServiceErrorUuidList = v
	return s
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) SetStatus(v string) *DescribeBackupPoliciesResponseBodyPolicies {
	s.Status = &v
	return s
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) SetUpgradeStatus(v string) *DescribeBackupPoliciesResponseBodyPolicies {
	s.UpgradeStatus = &v
	return s
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) SetUuidList(v []*string) *DescribeBackupPoliciesResponseBodyPolicies {
	s.UuidList = v
	return s
}

func (s *DescribeBackupPoliciesResponseBodyPolicies) Validate() error {
	return dara.Validate(s)
}
