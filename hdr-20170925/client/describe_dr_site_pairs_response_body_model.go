// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDrSitePairsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeDrSitePairsResponseBody
	GetCode() *string
	SetMessage(v string) *DescribeDrSitePairsResponseBody
	GetMessage() *string
	SetPageNumber(v int32) *DescribeDrSitePairsResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeDrSitePairsResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *DescribeDrSitePairsResponseBody
	GetRequestId() *string
	SetSitePairs(v *DescribeDrSitePairsResponseBodySitePairs) *DescribeDrSitePairsResponseBody
	GetSitePairs() *DescribeDrSitePairsResponseBodySitePairs
	SetSuccess(v bool) *DescribeDrSitePairsResponseBody
	GetSuccess() *bool
	SetTotalCount(v int64) *DescribeDrSitePairsResponseBody
	GetTotalCount() *int64
}

type DescribeDrSitePairsResponseBody struct {
	// The return code. A value of 200 indicates success. A value of a numeric string indicates the corresponding error code for a failure.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The return message. A value of successful indicates success. A failure returns an error description.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The current page number for a paging query. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page for a paging query. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID. The ID is generated and passed through by the POP gateway for troubleshooting.
	//
	// example:
	//
	// 01A20C92-85F8-8883-9741-74FFCEA51C9B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The list of site pairs.
	SitePairs *DescribeDrSitePairsResponseBodySitePairs `json:"SitePairs,omitempty" xml:"SitePairs,omitempty" type:"Struct"`
	// Indicates whether the call is successful. If the value is false, the gateway maps the error to an API error based on the Code and Message parameters.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of records that meet the query conditions.
	//
	// example:
	//
	// 21
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeDrSitePairsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeDrSitePairsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeDrSitePairsResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeDrSitePairsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeDrSitePairsResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeDrSitePairsResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeDrSitePairsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeDrSitePairsResponseBody) GetSitePairs() *DescribeDrSitePairsResponseBodySitePairs {
	return s.SitePairs
}

func (s *DescribeDrSitePairsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeDrSitePairsResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *DescribeDrSitePairsResponseBody) SetCode(v string) *DescribeDrSitePairsResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeDrSitePairsResponseBody) SetMessage(v string) *DescribeDrSitePairsResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeDrSitePairsResponseBody) SetPageNumber(v int32) *DescribeDrSitePairsResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribeDrSitePairsResponseBody) SetPageSize(v int32) *DescribeDrSitePairsResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeDrSitePairsResponseBody) SetRequestId(v string) *DescribeDrSitePairsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeDrSitePairsResponseBody) SetSitePairs(v *DescribeDrSitePairsResponseBodySitePairs) *DescribeDrSitePairsResponseBody {
	s.SitePairs = v
	return s
}

func (s *DescribeDrSitePairsResponseBody) SetSuccess(v bool) *DescribeDrSitePairsResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeDrSitePairsResponseBody) SetTotalCount(v int64) *DescribeDrSitePairsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeDrSitePairsResponseBody) Validate() error {
	if s.SitePairs != nil {
		if err := s.SitePairs.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeDrSitePairsResponseBodySitePairs struct {
	// The list of site pairs.
	SitePair []*DescribeDrSitePairsResponseBodySitePairsSitePair `json:"SitePair,omitempty" xml:"SitePair,omitempty" type:"Repeated"`
}

func (s DescribeDrSitePairsResponseBodySitePairs) String() string {
	return dara.Prettify(s)
}

func (s DescribeDrSitePairsResponseBodySitePairs) GoString() string {
	return s.String()
}

func (s *DescribeDrSitePairsResponseBodySitePairs) GetSitePair() []*DescribeDrSitePairsResponseBodySitePairsSitePair {
	return s.SitePair
}

func (s *DescribeDrSitePairsResponseBodySitePairs) SetSitePair(v []*DescribeDrSitePairsResponseBodySitePairsSitePair) *DescribeDrSitePairsResponseBodySitePairs {
	s.SitePair = v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairs) Validate() error {
	if s.SitePair != nil {
		for _, item := range s.SitePair {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeDrSitePairsResponseBodySitePairsSitePair struct {
	// The list of operations that can be performed on the site pair. CreateProtectionGroup is returned only when the site pair has zone mapping, vSwitch mapping, and security group mapping. Otherwise, an empty array is returned.
	AllowActions []*string `json:"AllowActions,omitempty" xml:"AllowActions,omitempty" type:"Repeated"`
	// The creation time in ISO 8601 format.
	//
	// example:
	//
	// 2026-10-15T03:37:11Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The creation timestamp in seconds. The value is a 10-digit UNIX timestamp in UTC.
	//
	// example:
	//
	// 1739155241
	CreatedTime *int64 `json:"CreatedTime,omitempty" xml:"CreatedTime,omitempty"`
	// The organization ID.
	//
	// example:
	//
	// 11
	OrganizationId *string `json:"OrganizationId,omitempty" xml:"OrganizationId,omitempty"`
	// The ID of the production cloud.
	//
	// example:
	//
	// uniq
	PrimaryCloudId *string `json:"PrimaryCloudId,omitempty" xml:"PrimaryCloudId,omitempty"`
	// The region of the production site.
	//
	// example:
	//
	// cn-hangzhou
	PrimaryRegionId *string `json:"PrimaryRegionId,omitempty" xml:"PrimaryRegionId,omitempty"`
	// The brief statistics of the production site. The current site pair list query operation returns a null object.
	PrimarySiteInfo *DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo `json:"PrimarySiteInfo,omitempty" xml:"PrimarySiteInfo,omitempty" type:"Struct"`
	// The name of the production site.
	//
	// example:
	//
	// Product
	PrimarySiteName *string `json:"PrimarySiteName,omitempty" xml:"PrimarySiteName,omitempty"`
	// The type of the production site.
	//
	// example:
	//
	// cloud
	PrimarySiteType *string `json:"PrimarySiteType,omitempty" xml:"PrimarySiteType,omitempty"`
	// The VPC ID of the production site.
	//
	// example:
	//
	// vpc-bp1yi846esc2y08m6ws
	PrimaryVpcId *string `json:"PrimaryVpcId,omitempty" xml:"PrimaryVpcId,omitempty"`
	// The replication technology type. Valid values:
	//
	// - hdr_ebs: Asynchronous cloud disk replication disaster recovery.
	//
	// - hdr_cdp: Continuous replication disaster recovery.
	//
	// example:
	//
	// hdr_ebs
	ReplicationType *string `json:"ReplicationType,omitempty" xml:"ReplicationType,omitempty"`
	// The ID of the resource group to which the site pair belongs.
	//
	// example:
	//
	// 11
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The ID of the disaster recovery cloud.
	//
	// example:
	//
	// uniq
	SecondaryCloudId *string `json:"SecondaryCloudId,omitempty" xml:"SecondaryCloudId,omitempty"`
	// The region of the disaster recovery site.
	//
	// example:
	//
	// cn-shanghai
	SecondaryRegionId *string `json:"SecondaryRegionId,omitempty" xml:"SecondaryRegionId,omitempty"`
	// The brief statistics of the disaster recovery site. The current site pair list query operation returns a null object.
	SecondarySiteInfo *DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo `json:"SecondarySiteInfo,omitempty" xml:"SecondarySiteInfo,omitempty" type:"Struct"`
	// The name of the disaster recovery site.
	//
	// example:
	//
	// DR
	SecondarySiteName *string `json:"SecondarySiteName,omitempty" xml:"SecondarySiteName,omitempty"`
	// The type of the disaster recovery site.
	//
	// example:
	//
	// cloud
	SecondarySiteType *string `json:"SecondarySiteType,omitempty" xml:"SecondarySiteType,omitempty"`
	// The VPC ID of the disaster recovery site.
	//
	// example:
	//
	// vpc-j6c9tjfhp3nd9bjxh73
	SecondaryVpcId *string `json:"SecondaryVpcId,omitempty" xml:"SecondaryVpcId,omitempty"`
	// **[Deprecated]*	- The number of protected instances under the site pair.
	//
	// example:
	//
	// 1
	ServerCount *int32 `json:"ServerCount,omitempty" xml:"ServerCount,omitempty"`
	// The ID of the site pair.
	//
	// example:
	//
	// s-0007l1j3pd3vpljjlpv3
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
	// The disaster recovery type. Valid values:
	//
	// - zone2zone: Cross-zone disaster recovery.
	//
	// - cloud2cloud: Cross-region disaster recovery.
	//
	// - cross2cloud: Cross-cloud disaster recovery.
	//
	// - onpremise2cloud: On-premises to Alibaba Cloud.
	//
	// example:
	//
	// zone2zone
	SitePairType *string `json:"SitePairType,omitempty" xml:"SitePairType,omitempty"`
	// The brief statistics of the site pair.
	Statistics *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics `json:"Statistics,omitempty" xml:"Statistics,omitempty" type:"Struct"`
	// The upgrade status of the site pair. Valid values:
	//
	// - NonUpgradeable: Not upgradeable.
	//
	// - Upgradeable: Upgradeable.
	//
	// - UpgradeError: Upgrade error.
	//
	// - WaitForRestart: Waiting for restart.
	//
	// example:
	//
	// NonUpgradeable
	UpgradeStatus *string `json:"UpgradeStatus,omitempty" xml:"UpgradeStatus,omitempty"`
	// The version of the site pair. The version increments when the site pair is modified.
	//
	// example:
	//
	// 34
	Version *string `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s DescribeDrSitePairsResponseBodySitePairsSitePair) String() string {
	return dara.Prettify(s)
}

func (s DescribeDrSitePairsResponseBodySitePairsSitePair) GoString() string {
	return s.String()
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) GetAllowActions() []*string {
	return s.AllowActions
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) GetCreateTime() *string {
	return s.CreateTime
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) GetCreatedTime() *int64 {
	return s.CreatedTime
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) GetOrganizationId() *string {
	return s.OrganizationId
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) GetPrimaryCloudId() *string {
	return s.PrimaryCloudId
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) GetPrimaryRegionId() *string {
	return s.PrimaryRegionId
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) GetPrimarySiteInfo() *DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo {
	return s.PrimarySiteInfo
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) GetPrimarySiteName() *string {
	return s.PrimarySiteName
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) GetPrimarySiteType() *string {
	return s.PrimarySiteType
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) GetPrimaryVpcId() *string {
	return s.PrimaryVpcId
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) GetReplicationType() *string {
	return s.ReplicationType
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) GetSecondaryCloudId() *string {
	return s.SecondaryCloudId
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) GetSecondaryRegionId() *string {
	return s.SecondaryRegionId
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) GetSecondarySiteInfo() *DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo {
	return s.SecondarySiteInfo
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) GetSecondarySiteName() *string {
	return s.SecondarySiteName
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) GetSecondarySiteType() *string {
	return s.SecondarySiteType
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) GetSecondaryVpcId() *string {
	return s.SecondaryVpcId
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) GetServerCount() *int32 {
	return s.ServerCount
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) GetSitePairId() *string {
	return s.SitePairId
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) GetSitePairType() *string {
	return s.SitePairType
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) GetStatistics() *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics {
	return s.Statistics
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) GetUpgradeStatus() *string {
	return s.UpgradeStatus
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) GetVersion() *string {
	return s.Version
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) SetAllowActions(v []*string) *DescribeDrSitePairsResponseBodySitePairsSitePair {
	s.AllowActions = v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) SetCreateTime(v string) *DescribeDrSitePairsResponseBodySitePairsSitePair {
	s.CreateTime = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) SetCreatedTime(v int64) *DescribeDrSitePairsResponseBodySitePairsSitePair {
	s.CreatedTime = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) SetOrganizationId(v string) *DescribeDrSitePairsResponseBodySitePairsSitePair {
	s.OrganizationId = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) SetPrimaryCloudId(v string) *DescribeDrSitePairsResponseBodySitePairsSitePair {
	s.PrimaryCloudId = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) SetPrimaryRegionId(v string) *DescribeDrSitePairsResponseBodySitePairsSitePair {
	s.PrimaryRegionId = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) SetPrimarySiteInfo(v *DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo) *DescribeDrSitePairsResponseBodySitePairsSitePair {
	s.PrimarySiteInfo = v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) SetPrimarySiteName(v string) *DescribeDrSitePairsResponseBodySitePairsSitePair {
	s.PrimarySiteName = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) SetPrimarySiteType(v string) *DescribeDrSitePairsResponseBodySitePairsSitePair {
	s.PrimarySiteType = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) SetPrimaryVpcId(v string) *DescribeDrSitePairsResponseBodySitePairsSitePair {
	s.PrimaryVpcId = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) SetReplicationType(v string) *DescribeDrSitePairsResponseBodySitePairsSitePair {
	s.ReplicationType = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) SetResourceGroupId(v string) *DescribeDrSitePairsResponseBodySitePairsSitePair {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) SetSecondaryCloudId(v string) *DescribeDrSitePairsResponseBodySitePairsSitePair {
	s.SecondaryCloudId = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) SetSecondaryRegionId(v string) *DescribeDrSitePairsResponseBodySitePairsSitePair {
	s.SecondaryRegionId = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) SetSecondarySiteInfo(v *DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo) *DescribeDrSitePairsResponseBodySitePairsSitePair {
	s.SecondarySiteInfo = v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) SetSecondarySiteName(v string) *DescribeDrSitePairsResponseBodySitePairsSitePair {
	s.SecondarySiteName = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) SetSecondarySiteType(v string) *DescribeDrSitePairsResponseBodySitePairsSitePair {
	s.SecondarySiteType = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) SetSecondaryVpcId(v string) *DescribeDrSitePairsResponseBodySitePairsSitePair {
	s.SecondaryVpcId = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) SetServerCount(v int32) *DescribeDrSitePairsResponseBodySitePairsSitePair {
	s.ServerCount = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) SetSitePairId(v string) *DescribeDrSitePairsResponseBodySitePairsSitePair {
	s.SitePairId = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) SetSitePairType(v string) *DescribeDrSitePairsResponseBodySitePairsSitePair {
	s.SitePairType = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) SetStatistics(v *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics) *DescribeDrSitePairsResponseBodySitePairsSitePair {
	s.Statistics = v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) SetUpgradeStatus(v string) *DescribeDrSitePairsResponseBodySitePairsSitePair {
	s.UpgradeStatus = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) SetVersion(v string) *DescribeDrSitePairsResponseBodySitePairsSitePair {
	s.Version = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePair) Validate() error {
	if s.PrimarySiteInfo != nil {
		if err := s.PrimarySiteInfo.Validate(); err != nil {
			return err
		}
	}
	if s.SecondarySiteInfo != nil {
		if err := s.SecondarySiteInfo.Validate(); err != nil {
			return err
		}
	}
	if s.Statistics != nil {
		if err := s.Statistics.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo struct {
	// The total disk capacity of protected instances in bytes. The current site pair list query operation does not return this statistical field.
	//
	// example:
	//
	// 42949672960
	DiskSizeOfProtectedServers *int64 `json:"DiskSizeOfProtectedServers,omitempty" xml:"DiskSizeOfProtectedServers,omitempty"`
	// The total disk capacity of shadow ECS instances for protected instances in bytes. This field is returned only in continuous replication disaster recovery scenarios.
	//
	// example:
	//
	// 42949672960
	DiskSizeOfShadowServers *int64 `json:"DiskSizeOfShadowServers,omitempty" xml:"DiskSizeOfShadowServers,omitempty"`
	// The number of protected instances under the site pair.
	//
	// example:
	//
	// 1
	NumberOfProtectedServers *int32 `json:"NumberOfProtectedServers,omitempty" xml:"NumberOfProtectedServers,omitempty"`
	// The number of recovery points.
	//
	// example:
	//
	// 10
	NumberOfRecoveryPoints *int32 `json:"NumberOfRecoveryPoints,omitempty" xml:"NumberOfRecoveryPoints,omitempty"`
	// The number of shadow ECS instances for protected instances. This field is returned only in continuous replication disaster recovery scenarios.
	//
	// example:
	//
	// 0
	NumberOfShadowServers *int32 `json:"NumberOfShadowServers,omitempty" xml:"NumberOfShadowServers,omitempty"`
	// The number of unprotected instances under the site pair. Only ECS instances added to the site pair are counted.
	//
	// example:
	//
	// 1
	NumberOfUnProtectedServers *int32 `json:"NumberOfUnProtectedServers,omitempty" xml:"NumberOfUnProtectedServers,omitempty"`
	// The security group ID.
	//
	// example:
	//
	// sg-bp1n7xtv3h1rnpxbvl
	UserSecurityGroupId *string `json:"UserSecurityGroupId,omitempty" xml:"UserSecurityGroupId,omitempty"`
	// The zone ID.
	//
	// example:
	//
	// cn-hangzhou-h
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo) String() string {
	return dara.Prettify(s)
}

func (s DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo) GoString() string {
	return s.String()
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo) GetDiskSizeOfProtectedServers() *int64 {
	return s.DiskSizeOfProtectedServers
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo) GetDiskSizeOfShadowServers() *int64 {
	return s.DiskSizeOfShadowServers
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo) GetNumberOfProtectedServers() *int32 {
	return s.NumberOfProtectedServers
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo) GetNumberOfRecoveryPoints() *int32 {
	return s.NumberOfRecoveryPoints
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo) GetNumberOfShadowServers() *int32 {
	return s.NumberOfShadowServers
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo) GetNumberOfUnProtectedServers() *int32 {
	return s.NumberOfUnProtectedServers
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo) GetUserSecurityGroupId() *string {
	return s.UserSecurityGroupId
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo) GetZoneId() *string {
	return s.ZoneId
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo) SetDiskSizeOfProtectedServers(v int64) *DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo {
	s.DiskSizeOfProtectedServers = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo) SetDiskSizeOfShadowServers(v int64) *DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo {
	s.DiskSizeOfShadowServers = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo) SetNumberOfProtectedServers(v int32) *DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo {
	s.NumberOfProtectedServers = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo) SetNumberOfRecoveryPoints(v int32) *DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo {
	s.NumberOfRecoveryPoints = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo) SetNumberOfShadowServers(v int32) *DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo {
	s.NumberOfShadowServers = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo) SetNumberOfUnProtectedServers(v int32) *DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo {
	s.NumberOfUnProtectedServers = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo) SetUserSecurityGroupId(v string) *DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo {
	s.UserSecurityGroupId = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo) SetZoneId(v string) *DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo {
	s.ZoneId = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairPrimarySiteInfo) Validate() error {
	return dara.Validate(s)
}

type DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo struct {
	// The total disk capacity of protected instances in bytes. The current site pair list query operation does not return this statistical field.
	//
	// example:
	//
	// 42949672960
	DiskSizeOfProtectedServers *int64 `json:"DiskSizeOfProtectedServers,omitempty" xml:"DiskSizeOfProtectedServers,omitempty"`
	// The total disk capacity of shadow ECS instances for protected instances in bytes. This field is returned only in continuous replication disaster recovery scenarios.
	//
	// example:
	//
	// 42949672960
	DiskSizeOfShadowServers *int64 `json:"DiskSizeOfShadowServers,omitempty" xml:"DiskSizeOfShadowServers,omitempty"`
	// The number of protected instances under the site pair.
	//
	// example:
	//
	// 1
	NumberOfProtectedServers *int32 `json:"NumberOfProtectedServers,omitempty" xml:"NumberOfProtectedServers,omitempty"`
	// The number of recovery points.
	//
	// example:
	//
	// 10
	NumberOfRecoveryPoints *int32 `json:"NumberOfRecoveryPoints,omitempty" xml:"NumberOfRecoveryPoints,omitempty"`
	// The number of shadow ECS instances for protected instances. This field is returned only in continuous replication disaster recovery scenarios.
	//
	// example:
	//
	// 0
	NumberOfShadowServers *int32 `json:"NumberOfShadowServers,omitempty" xml:"NumberOfShadowServers,omitempty"`
	// The number of unprotected instances under the site pair. Only ECS instances added to the site pair are counted.
	//
	// example:
	//
	// 1
	NumberOfUnProtectedServers *int32 `json:"NumberOfUnProtectedServers,omitempty" xml:"NumberOfUnProtectedServers,omitempty"`
	// The security group ID.
	//
	// example:
	//
	// sg-bp1n7xtv3h1rnpxbvl
	UserSecurityGroupId *string `json:"UserSecurityGroupId,omitempty" xml:"UserSecurityGroupId,omitempty"`
	// The zone ID.
	//
	// example:
	//
	// cn-hangzhou-h
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo) String() string {
	return dara.Prettify(s)
}

func (s DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo) GoString() string {
	return s.String()
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo) GetDiskSizeOfProtectedServers() *int64 {
	return s.DiskSizeOfProtectedServers
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo) GetDiskSizeOfShadowServers() *int64 {
	return s.DiskSizeOfShadowServers
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo) GetNumberOfProtectedServers() *int32 {
	return s.NumberOfProtectedServers
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo) GetNumberOfRecoveryPoints() *int32 {
	return s.NumberOfRecoveryPoints
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo) GetNumberOfShadowServers() *int32 {
	return s.NumberOfShadowServers
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo) GetNumberOfUnProtectedServers() *int32 {
	return s.NumberOfUnProtectedServers
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo) GetUserSecurityGroupId() *string {
	return s.UserSecurityGroupId
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo) GetZoneId() *string {
	return s.ZoneId
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo) SetDiskSizeOfProtectedServers(v int64) *DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo {
	s.DiskSizeOfProtectedServers = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo) SetDiskSizeOfShadowServers(v int64) *DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo {
	s.DiskSizeOfShadowServers = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo) SetNumberOfProtectedServers(v int32) *DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo {
	s.NumberOfProtectedServers = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo) SetNumberOfRecoveryPoints(v int32) *DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo {
	s.NumberOfRecoveryPoints = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo) SetNumberOfShadowServers(v int32) *DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo {
	s.NumberOfShadowServers = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo) SetNumberOfUnProtectedServers(v int32) *DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo {
	s.NumberOfUnProtectedServers = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo) SetUserSecurityGroupId(v string) *DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo {
	s.UserSecurityGroupId = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo) SetZoneId(v string) *DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo {
	s.ZoneId = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairSecondarySiteInfo) Validate() error {
	return dara.Validate(s)
}

type DescribeDrSitePairsResponseBodySitePairsSitePairStatistics struct {
	// The number of disks of protected instances under the site pair. The current site pair list query operation does not return this statistical field.
	//
	// example:
	//
	// 1
	DiskCountOfProtectedServers *int32 `json:"DiskCountOfProtectedServers,omitempty" xml:"DiskCountOfProtectedServers,omitempty"`
	// The number of disks of unprotected instances under the site pair. The current site pair list query operation does not return this statistical field.
	//
	// example:
	//
	// 1
	DiskCountOfUnprotectedServers *int32 `json:"DiskCountOfUnprotectedServers,omitempty" xml:"DiskCountOfUnprotectedServers,omitempty"`
	// The total disk capacity of protected instances in bytes. The current site pair list query operation does not return this statistical field.
	//
	// example:
	//
	// 42949672960
	DiskSizeOfProtectedServers *int64 `json:"DiskSizeOfProtectedServers,omitempty" xml:"DiskSizeOfProtectedServers,omitempty"`
	// The total disk capacity of shadow ECS instances for protected instances in bytes. This field is returned only in continuous replication disaster recovery scenarios.
	//
	// example:
	//
	// 42949672960
	DiskSizeOfShadowServers *int64 `json:"DiskSizeOfShadowServers,omitempty" xml:"DiskSizeOfShadowServers,omitempty"`
	// The total disk capacity of unprotected instances under the site pair in bytes. The current site pair list query operation does not return this statistical field.
	//
	// example:
	//
	// 42949672960
	DiskSizeOfUnprotectedServers *int64 `json:"DiskSizeOfUnprotectedServers,omitempty" xml:"DiskSizeOfUnprotectedServers,omitempty"`
	// The number of protected instances under the site pair.
	//
	// example:
	//
	// 1
	NumberOfProtectedServers *int32 `json:"NumberOfProtectedServers,omitempty" xml:"NumberOfProtectedServers,omitempty"`
	// The number of protection groups under the site pair. A single site pair supports up to 512 protection groups. The current site pair list query operation does not return this statistical field.
	//
	// example:
	//
	// 1
	NumberOfProtectionGroups *int32 `json:"NumberOfProtectionGroups,omitempty" xml:"NumberOfProtectionGroups,omitempty"`
	// The number of recovery points.
	//
	// example:
	//
	// 10
	NumberOfRecoveryPoints *int32 `json:"NumberOfRecoveryPoints,omitempty" xml:"NumberOfRecoveryPoints,omitempty"`
	// The number of shadow ECS instances for protected instances. This field is returned only in continuous replication disaster recovery scenarios.
	//
	// example:
	//
	// 0
	NumberOfShadowServers *int32 `json:"NumberOfShadowServers,omitempty" xml:"NumberOfShadowServers,omitempty"`
	// The number of unprotected instances under the site pair. Only ECS instances added to the site pair are counted.
	//
	// example:
	//
	// 1
	NumberOfUnProtectedServers *int32 `json:"NumberOfUnProtectedServers,omitempty" xml:"NumberOfUnProtectedServers,omitempty"`
}

func (s DescribeDrSitePairsResponseBodySitePairsSitePairStatistics) String() string {
	return dara.Prettify(s)
}

func (s DescribeDrSitePairsResponseBodySitePairsSitePairStatistics) GoString() string {
	return s.String()
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics) GetDiskCountOfProtectedServers() *int32 {
	return s.DiskCountOfProtectedServers
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics) GetDiskCountOfUnprotectedServers() *int32 {
	return s.DiskCountOfUnprotectedServers
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics) GetDiskSizeOfProtectedServers() *int64 {
	return s.DiskSizeOfProtectedServers
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics) GetDiskSizeOfShadowServers() *int64 {
	return s.DiskSizeOfShadowServers
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics) GetDiskSizeOfUnprotectedServers() *int64 {
	return s.DiskSizeOfUnprotectedServers
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics) GetNumberOfProtectedServers() *int32 {
	return s.NumberOfProtectedServers
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics) GetNumberOfProtectionGroups() *int32 {
	return s.NumberOfProtectionGroups
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics) GetNumberOfRecoveryPoints() *int32 {
	return s.NumberOfRecoveryPoints
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics) GetNumberOfShadowServers() *int32 {
	return s.NumberOfShadowServers
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics) GetNumberOfUnProtectedServers() *int32 {
	return s.NumberOfUnProtectedServers
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics) SetDiskCountOfProtectedServers(v int32) *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics {
	s.DiskCountOfProtectedServers = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics) SetDiskCountOfUnprotectedServers(v int32) *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics {
	s.DiskCountOfUnprotectedServers = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics) SetDiskSizeOfProtectedServers(v int64) *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics {
	s.DiskSizeOfProtectedServers = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics) SetDiskSizeOfShadowServers(v int64) *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics {
	s.DiskSizeOfShadowServers = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics) SetDiskSizeOfUnprotectedServers(v int64) *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics {
	s.DiskSizeOfUnprotectedServers = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics) SetNumberOfProtectedServers(v int32) *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics {
	s.NumberOfProtectedServers = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics) SetNumberOfProtectionGroups(v int32) *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics {
	s.NumberOfProtectionGroups = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics) SetNumberOfRecoveryPoints(v int32) *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics {
	s.NumberOfRecoveryPoints = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics) SetNumberOfShadowServers(v int32) *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics {
	s.NumberOfShadowServers = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics) SetNumberOfUnProtectedServers(v int32) *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics {
	s.NumberOfUnProtectedServers = &v
	return s
}

func (s *DescribeDrSitePairsResponseBodySitePairsSitePairStatistics) Validate() error {
	return dara.Validate(s)
}
