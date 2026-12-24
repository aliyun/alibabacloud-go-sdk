// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateBackupPolicyShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetName(v string) *CreateBackupPolicyShrinkRequest
	GetName() *string
	SetPolicyShrink(v string) *CreateBackupPolicyShrinkRequest
	GetPolicyShrink() *string
	SetPolicyRegionId(v string) *CreateBackupPolicyShrinkRequest
	GetPolicyRegionId() *string
	SetPolicyVersion(v string) *CreateBackupPolicyShrinkRequest
	GetPolicyVersion() *string
	SetResourceDirectoryAccountId(v int64) *CreateBackupPolicyShrinkRequest
	GetResourceDirectoryAccountId() *int64
	SetSelectType(v string) *CreateBackupPolicyShrinkRequest
	GetSelectType() *string
	SetServerType(v string) *CreateBackupPolicyShrinkRequest
	GetServerType() *string
	SetUuidList(v []*string) *CreateBackupPolicyShrinkRequest
	GetUuidList() []*string
}

type CreateBackupPolicyShrinkRequest struct {
	// The name of the anti-ransomware policy to create.
	//
	// This parameter is required.
	//
	// example:
	//
	// ServerBackUpPolicy01
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// - **IsDefault**: The type of the anti-ransomware policy to create. Valid values:
	//
	//     - **1**: recommended policy
	//
	//     - **0**: custom policy
	//
	// - **Include**: The file types to protect. To protect all file types, set this parameter to [].
	//
	// - **Source**: The server directories to protect. To protect all directories, set this parameter to [].
	//
	// - **ExcludeSystemPath**: Specifies whether to exclude the specified directories. To exclude the directories, set this parameter to **true**. If you do not want to exclude the directories, you do not need to set this parameter.
	//
	// - **Exclude**: The specified directories for protection. If you do not specify directories, set this parameter to [].
	//
	// - **Schedule**: The execution time and interval of the data backup task. We recommend that you specify a time during off-peak hours and avoid exact hours. Examples:
	//
	//     - Example 1: I|1583216092|P21D indicates that the data backup starts at 14:14:52 on March 3, 2020, and the execution interval of the backup policy is 3 weeks.
	//
	//     - Example 2: I|1583216092|PT24H indicates that the data backup starts at 14:14:52 on March 3, 2020, and the execution interval of the backup policy is 24 hours.
	//
	// - **Retention**: The retention period of the backup data. Unit: days. A value of 7 indicates 1 week, 365 indicates 1 year, and -1 indicates permanent retention.
	//
	// - **SpeedLimiter**: The bandwidth limit for the backup network. Example: 0:24:30720 indicates that the bandwidth limit for the backup network is 30 MByte/s from 00:00 to 24:00.
	//
	// - **UseVss**: Specifies whether to enable the Volume Shadow Copy Service (VSS) feature for Windows. Valid values:
	//
	//     - **true**: enabled
	//
	//     - **false**: disabled
	//
	// > The VSS feature is available only for Windows. Enabling this feature effectively reduces backup failures caused by file occupation by processes. We recommend that you enable this feature. After you enable this feature, file backup is not supported for disks in exFAT or FAT32 format.
	//
	// This parameter is required.
	//
	// example:
	//
	// "{"IsDefault":1,"Include":[],"Source":[],"Schedule":"I|1648061040|PT24H","Retention":7,"SpeedLimiter":"","ExcludeSystemPath":true,"Exclude":["/bin/","/usr/bin/","/sbin/","/boot/","/proc/","/sys/","/srv/","/lib/","/selinux/","/usr/sbin/","/run/","/lib32/","/lib64/","/lost+found/","/var/lib/kubelet/","/var/lib/ntp/proc","/var/lib/container","Windows","Python27","Program Files (x86)","Program Files","Boot","$RECYCLE.BIN","System Volume Information","Users\Administrator\NTUSER.DAT*","ProgramData","pagefile.sys","Users\Default\NTUSER.DAT*","Users\Administrator\ntuser.*"],"UseVss":true}"
	PolicyShrink *string `json:"Policy,omitempty" xml:"Policy,omitempty"`
	// The region ID of the server that is not deployed on Alibaba Cloud.
	//
	// > You can call the [DescribeSupportRegion](~~DescribeSupportRegion~~) operation to query the regions supported by the anti-ransomware feature, and then select a supported region that is closest to the region where your non-Alibaba Cloud server is deployed.
	//
	// This parameter is required when the ServerType parameter is set to OUT_CLOUD.
	//
	// example:
	//
	// ch-hangzhou
	PolicyRegionId *string `json:"PolicyRegionId,omitempty" xml:"PolicyRegionId,omitempty"`
	// The version of the anti-ransomware policy. Set the value to **2.0.0**.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2.0.0
	PolicyVersion *string `json:"PolicyVersion,omitempty" xml:"PolicyVersion,omitempty"`
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The asset selection method. Valid values:
	//
	// - **ALL_MACHINE**: all assets
	//
	// > If you want to protect all assets of the specified server type, set this parameter to **ALL_MACHINE**. In this case, the **UuidList*	- parameter does not take effect. You can create only one policy that covers all assets of the same server type.
	//
	// example:
	//
	// ALL_MACHINE
	SelectType *string `json:"SelectType,omitempty" xml:"SelectType,omitempty"`
	// The server type. Valid values:
	//
	// - **ALIYUN**: Alibaba Cloud server
	//
	// - **OUT_CLOUD**: server that is not deployed on Alibaba Cloud
	//
	// - **TRIPARTITE**: simple application server
	//
	// example:
	//
	// ALIYUN
	ServerType *string `json:"ServerType,omitempty" xml:"ServerType,omitempty"`
	// Specifies the UUIDs of the servers to protect.
	UuidList []*string `json:"UuidList,omitempty" xml:"UuidList,omitempty" type:"Repeated"`
}

func (s CreateBackupPolicyShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateBackupPolicyShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateBackupPolicyShrinkRequest) GetName() *string {
	return s.Name
}

func (s *CreateBackupPolicyShrinkRequest) GetPolicyShrink() *string {
	return s.PolicyShrink
}

func (s *CreateBackupPolicyShrinkRequest) GetPolicyRegionId() *string {
	return s.PolicyRegionId
}

func (s *CreateBackupPolicyShrinkRequest) GetPolicyVersion() *string {
	return s.PolicyVersion
}

func (s *CreateBackupPolicyShrinkRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CreateBackupPolicyShrinkRequest) GetSelectType() *string {
	return s.SelectType
}

func (s *CreateBackupPolicyShrinkRequest) GetServerType() *string {
	return s.ServerType
}

func (s *CreateBackupPolicyShrinkRequest) GetUuidList() []*string {
	return s.UuidList
}

func (s *CreateBackupPolicyShrinkRequest) SetName(v string) *CreateBackupPolicyShrinkRequest {
	s.Name = &v
	return s
}

func (s *CreateBackupPolicyShrinkRequest) SetPolicyShrink(v string) *CreateBackupPolicyShrinkRequest {
	s.PolicyShrink = &v
	return s
}

func (s *CreateBackupPolicyShrinkRequest) SetPolicyRegionId(v string) *CreateBackupPolicyShrinkRequest {
	s.PolicyRegionId = &v
	return s
}

func (s *CreateBackupPolicyShrinkRequest) SetPolicyVersion(v string) *CreateBackupPolicyShrinkRequest {
	s.PolicyVersion = &v
	return s
}

func (s *CreateBackupPolicyShrinkRequest) SetResourceDirectoryAccountId(v int64) *CreateBackupPolicyShrinkRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CreateBackupPolicyShrinkRequest) SetSelectType(v string) *CreateBackupPolicyShrinkRequest {
	s.SelectType = &v
	return s
}

func (s *CreateBackupPolicyShrinkRequest) SetServerType(v string) *CreateBackupPolicyShrinkRequest {
	s.ServerType = &v
	return s
}

func (s *CreateBackupPolicyShrinkRequest) SetUuidList(v []*string) *CreateBackupPolicyShrinkRequest {
	s.UuidList = v
	return s
}

func (s *CreateBackupPolicyShrinkRequest) Validate() error {
	return dara.Validate(s)
}
