// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCheckItemResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCheckItems(v []*ListCheckItemResponseBodyCheckItems) *ListCheckItemResponseBody
	GetCheckItems() []*ListCheckItemResponseBodyCheckItems
	SetPageInfo(v *ListCheckItemResponseBodyPageInfo) *ListCheckItemResponseBody
	GetPageInfo() *ListCheckItemResponseBodyPageInfo
	SetRequestId(v string) *ListCheckItemResponseBody
	GetRequestId() *string
}

type ListCheckItemResponseBody struct {
	// The list of check items.
	CheckItems []*ListCheckItemResponseBodyCheckItems `json:"CheckItems,omitempty" xml:"CheckItems,omitempty" type:"Repeated"`
	// The page information for a paged query.
	PageInfo *ListCheckItemResponseBodyPageInfo `json:"PageInfo,omitempty" xml:"PageInfo,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// example:
	//
	// 9F4E6157-9600-5588-86B9-38F09067****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListCheckItemResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListCheckItemResponseBody) GoString() string {
	return s.String()
}

func (s *ListCheckItemResponseBody) GetCheckItems() []*ListCheckItemResponseBodyCheckItems {
	return s.CheckItems
}

func (s *ListCheckItemResponseBody) GetPageInfo() *ListCheckItemResponseBodyPageInfo {
	return s.PageInfo
}

func (s *ListCheckItemResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListCheckItemResponseBody) SetCheckItems(v []*ListCheckItemResponseBodyCheckItems) *ListCheckItemResponseBody {
	s.CheckItems = v
	return s
}

func (s *ListCheckItemResponseBody) SetPageInfo(v *ListCheckItemResponseBodyPageInfo) *ListCheckItemResponseBody {
	s.PageInfo = v
	return s
}

func (s *ListCheckItemResponseBody) SetRequestId(v string) *ListCheckItemResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListCheckItemResponseBody) Validate() error {
	if s.CheckItems != nil {
		for _, item := range s.CheckItems {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PageInfo != nil {
		if err := s.PageInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListCheckItemResponseBodyCheckItems struct {
	// The ID of the check item.
	//
	// example:
	//
	// 21
	CheckId *int64 `json:"CheckId,omitempty" xml:"CheckId,omitempty"`
	// The name of the check item.
	//
	// example:
	//
	// IPv4 Access Control
	CheckShowName *string `json:"CheckShowName,omitempty" xml:"CheckShowName,omitempty"`
	// The source type of the Threat Detection Service check item. Valid values:
	//
	//  - **CUSTOM**: Custom
	//
	//  - **SYSTEM**: Predefined by the Threat Detection Service platform
	//
	// example:
	//
	// SYSTEM
	CheckType *string `json:"CheckType,omitempty" xml:"CheckType,omitempty"`
	// The list of custom check configurations.
	CustomConfigs []*ListCheckItemResponseBodyCheckItemsCustomConfigs `json:"CustomConfigs,omitempty" xml:"CustomConfigs,omitempty" type:"Repeated"`
	// The description of the check item.
	Description *ListCheckItemResponseBodyCheckItemsDescription `json:"Description,omitempty" xml:"Description,omitempty" type:"Struct"`
	// The estimated number of authorizations to be consumed by the check item.
	//
	// example:
	//
	// 30
	EstimatedCount *int32 `json:"EstimatedCount,omitempty" xml:"EstimatedCount,omitempty"`
	// The estimated number of instances affected by the check item.
	//
	// example:
	//
	// 0
	InstanceEstimatedCount *int32 `json:"InstanceEstimatedCount,omitempty" xml:"InstanceEstimatedCount,omitempty"`
	// The asset subtype of the cloud service. Valid values:
	//
	// - If **InstanceType*	- is set to **ECS**, valid values are:
	//
	//     - **INSTANCE**
	//
	//     - **DISK**
	//
	//     - **SECURITY_GROUP**
	//
	// - If **InstanceType*	- is set to **ACR**, valid values are:
	//
	//     - **REPOSITORY_ENTERPRISE**
	//
	//     - **REPOSITORY_PERSON**
	//
	// - If **InstanceType*	- is set to **RAM**, valid values are:
	//
	//     - **ALIAS**
	//
	//     - **USER**
	//
	//     - **POLICY**
	//
	//     - **GROUP**
	//
	// - If **InstanceType*	- is set to **WAF**, valid values are:
	//
	//     - **DOMAIN**
	//
	// - If **InstanceType*	- is set to other values, valid values are:
	//
	//     - **INSTANCE**
	//
	// example:
	//
	// INSTANCE
	InstanceSubType *string `json:"InstanceSubType,omitempty" xml:"InstanceSubType,omitempty"`
	// The asset type of the cloud service. Valid values:
	//
	// - **ECS**: cloud server
	//
	// - **SLB**: Server Load Balancer (SLB)
	//
	// - **RDS**: ApsaraDB RDS database
	//
	// - **MONGODB**: ApsaraDB for MongoDB database
	//
	// - **KVSTORE**: ApsaraDB for Redis database
	//
	// - **ACR**: Container Registry
	//
	// - **CSK**: CSK
	//
	// - **VPC**: Virtual Private Cloud (VPC)
	//
	// - **ACTIONTRAIL**: ActionTrail
	//
	// - **CDN**: Content Delivery Network (CDN)
	//
	// - **CAS**: Certificate Management Service
	//
	// - **RDC**: Apsara DevOps
	//
	// - **RAM**: Resource Access Management (RAM)
	//
	// - **DDOS**: Distributed Denial of Service (DDoS)
	//
	// - **WAF**: Web Application Firewall (WAF)
	//
	// - **OSS**: Object Storage Service (OSS)
	//
	// - **POLARDB**: PolarDB
	//
	// - **POSTGRESQL**: PostgreSQL
	//
	// - **MSE**: Microservices Engine (MSE)
	//
	// - **NAS**: File Storage NAS
	//
	// - **SDDP**: Sensitive Data Discovery and Protection (SDDP)
	//
	// - **EIP**: Elastic IP Address (EIP)
	//
	// example:
	//
	// API_GATEWAY
	InstanceType *string `json:"InstanceType,omitempty" xml:"InstanceType,omitempty"`
	// The risk level of the check item. Valid values:
	//
	// - **HIGH**: High
	//
	// - **MEDIUM**: Medium
	//
	// - **LOW**: Low
	//
	// example:
	//
	// HIGH
	RiskLevel *string `json:"RiskLevel,omitempty" xml:"RiskLevel,omitempty"`
	// The list of sections associated with the check item.
	SectionIds []*int64 `json:"SectionIds,omitempty" xml:"SectionIds,omitempty" type:"Repeated"`
	// The vendor of the cloud asset. Valid values:
	//
	// - **0**: Alibaba Cloud asset
	//
	// - **1**: Non-cloud asset
	//
	// - **2**: IDC asset
	//
	// - **3**, **4**, **5**, and **7**: Assets of other cloud providers
	//
	// - **8**: Simple Application Server
	//
	// example:
	//
	// 0
	Vendor *string `json:"Vendor,omitempty" xml:"Vendor,omitempty"`
}

func (s ListCheckItemResponseBodyCheckItems) String() string {
	return dara.Prettify(s)
}

func (s ListCheckItemResponseBodyCheckItems) GoString() string {
	return s.String()
}

func (s *ListCheckItemResponseBodyCheckItems) GetCheckId() *int64 {
	return s.CheckId
}

func (s *ListCheckItemResponseBodyCheckItems) GetCheckShowName() *string {
	return s.CheckShowName
}

func (s *ListCheckItemResponseBodyCheckItems) GetCheckType() *string {
	return s.CheckType
}

func (s *ListCheckItemResponseBodyCheckItems) GetCustomConfigs() []*ListCheckItemResponseBodyCheckItemsCustomConfigs {
	return s.CustomConfigs
}

func (s *ListCheckItemResponseBodyCheckItems) GetDescription() *ListCheckItemResponseBodyCheckItemsDescription {
	return s.Description
}

func (s *ListCheckItemResponseBodyCheckItems) GetEstimatedCount() *int32 {
	return s.EstimatedCount
}

func (s *ListCheckItemResponseBodyCheckItems) GetInstanceEstimatedCount() *int32 {
	return s.InstanceEstimatedCount
}

func (s *ListCheckItemResponseBodyCheckItems) GetInstanceSubType() *string {
	return s.InstanceSubType
}

func (s *ListCheckItemResponseBodyCheckItems) GetInstanceType() *string {
	return s.InstanceType
}

func (s *ListCheckItemResponseBodyCheckItems) GetRiskLevel() *string {
	return s.RiskLevel
}

func (s *ListCheckItemResponseBodyCheckItems) GetSectionIds() []*int64 {
	return s.SectionIds
}

func (s *ListCheckItemResponseBodyCheckItems) GetVendor() *string {
	return s.Vendor
}

func (s *ListCheckItemResponseBodyCheckItems) SetCheckId(v int64) *ListCheckItemResponseBodyCheckItems {
	s.CheckId = &v
	return s
}

func (s *ListCheckItemResponseBodyCheckItems) SetCheckShowName(v string) *ListCheckItemResponseBodyCheckItems {
	s.CheckShowName = &v
	return s
}

func (s *ListCheckItemResponseBodyCheckItems) SetCheckType(v string) *ListCheckItemResponseBodyCheckItems {
	s.CheckType = &v
	return s
}

func (s *ListCheckItemResponseBodyCheckItems) SetCustomConfigs(v []*ListCheckItemResponseBodyCheckItemsCustomConfigs) *ListCheckItemResponseBodyCheckItems {
	s.CustomConfigs = v
	return s
}

func (s *ListCheckItemResponseBodyCheckItems) SetDescription(v *ListCheckItemResponseBodyCheckItemsDescription) *ListCheckItemResponseBodyCheckItems {
	s.Description = v
	return s
}

func (s *ListCheckItemResponseBodyCheckItems) SetEstimatedCount(v int32) *ListCheckItemResponseBodyCheckItems {
	s.EstimatedCount = &v
	return s
}

func (s *ListCheckItemResponseBodyCheckItems) SetInstanceEstimatedCount(v int32) *ListCheckItemResponseBodyCheckItems {
	s.InstanceEstimatedCount = &v
	return s
}

func (s *ListCheckItemResponseBodyCheckItems) SetInstanceSubType(v string) *ListCheckItemResponseBodyCheckItems {
	s.InstanceSubType = &v
	return s
}

func (s *ListCheckItemResponseBodyCheckItems) SetInstanceType(v string) *ListCheckItemResponseBodyCheckItems {
	s.InstanceType = &v
	return s
}

func (s *ListCheckItemResponseBodyCheckItems) SetRiskLevel(v string) *ListCheckItemResponseBodyCheckItems {
	s.RiskLevel = &v
	return s
}

func (s *ListCheckItemResponseBodyCheckItems) SetSectionIds(v []*int64) *ListCheckItemResponseBodyCheckItems {
	s.SectionIds = v
	return s
}

func (s *ListCheckItemResponseBodyCheckItems) SetVendor(v string) *ListCheckItemResponseBodyCheckItems {
	s.Vendor = &v
	return s
}

func (s *ListCheckItemResponseBodyCheckItems) Validate() error {
	if s.CustomConfigs != nil {
		for _, item := range s.CustomConfigs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Description != nil {
		if err := s.Description.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListCheckItemResponseBodyCheckItemsCustomConfigs struct {
	// The default value of the custom configuration item.
	//
	// example:
	//
	// 0
	DefaultValue *string `json:"DefaultValue,omitempty" xml:"DefaultValue,omitempty"`
	// The name of the custom check configuration.
	//
	// example:
	//
	// IPList
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The display name of the custom check configuration.
	//
	// example:
	//
	// IP list
	ShowName *string `json:"ShowName,omitempty" xml:"ShowName,omitempty"`
	// The JSON string that defines the type of the custom configuration item.
	//
	// example:
	//
	// {\"type\":\"LIST\",\"range\":[1,512],\"listType\":{\"type\":\"STRING\",\"range\":[0,22]}}
	TypeDefine *string `json:"TypeDefine,omitempty" xml:"TypeDefine,omitempty"`
	// The user-configured value of the custom configuration item.
	//
	// example:
	//
	// 1
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s ListCheckItemResponseBodyCheckItemsCustomConfigs) String() string {
	return dara.Prettify(s)
}

func (s ListCheckItemResponseBodyCheckItemsCustomConfigs) GoString() string {
	return s.String()
}

func (s *ListCheckItemResponseBodyCheckItemsCustomConfigs) GetDefaultValue() *string {
	return s.DefaultValue
}

func (s *ListCheckItemResponseBodyCheckItemsCustomConfigs) GetName() *string {
	return s.Name
}

func (s *ListCheckItemResponseBodyCheckItemsCustomConfigs) GetShowName() *string {
	return s.ShowName
}

func (s *ListCheckItemResponseBodyCheckItemsCustomConfigs) GetTypeDefine() *string {
	return s.TypeDefine
}

func (s *ListCheckItemResponseBodyCheckItemsCustomConfigs) GetValue() *string {
	return s.Value
}

func (s *ListCheckItemResponseBodyCheckItemsCustomConfigs) SetDefaultValue(v string) *ListCheckItemResponseBodyCheckItemsCustomConfigs {
	s.DefaultValue = &v
	return s
}

func (s *ListCheckItemResponseBodyCheckItemsCustomConfigs) SetName(v string) *ListCheckItemResponseBodyCheckItemsCustomConfigs {
	s.Name = &v
	return s
}

func (s *ListCheckItemResponseBodyCheckItemsCustomConfigs) SetShowName(v string) *ListCheckItemResponseBodyCheckItemsCustomConfigs {
	s.ShowName = &v
	return s
}

func (s *ListCheckItemResponseBodyCheckItemsCustomConfigs) SetTypeDefine(v string) *ListCheckItemResponseBodyCheckItemsCustomConfigs {
	s.TypeDefine = &v
	return s
}

func (s *ListCheckItemResponseBodyCheckItemsCustomConfigs) SetValue(v string) *ListCheckItemResponseBodyCheckItemsCustomConfigs {
	s.Value = &v
	return s
}

func (s *ListCheckItemResponseBodyCheckItemsCustomConfigs) Validate() error {
	return dara.Validate(s)
}

type ListCheckItemResponseBodyCheckItemsDescription struct {
	// The type of the check item description. Valid values:
	//
	// - **text**: Text
	//
	// example:
	//
	// text
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The text content of the check item risk description when the description type is text.
	//
	// example:
	//
	// Checks whether strict access control policies are configured. Requirements: 1. If no blacklists and whitelist are configured, configure a whitelist first. 2. If a blacklist is configured, find the blacklist in the list of access control policies. We recommend that you do not configure an empty blacklist. 3. If a whitelist is configured, find the whitelist in the list of access control policies. We recommend that you do not configure an empty whitelist. Make sure that the whitelist does not contain 0.0.0.0. You can add the following IP addresses to the whitelist: ${IPList}.
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s ListCheckItemResponseBodyCheckItemsDescription) String() string {
	return dara.Prettify(s)
}

func (s ListCheckItemResponseBodyCheckItemsDescription) GoString() string {
	return s.String()
}

func (s *ListCheckItemResponseBodyCheckItemsDescription) GetType() *string {
	return s.Type
}

func (s *ListCheckItemResponseBodyCheckItemsDescription) GetValue() *string {
	return s.Value
}

func (s *ListCheckItemResponseBodyCheckItemsDescription) SetType(v string) *ListCheckItemResponseBodyCheckItemsDescription {
	s.Type = &v
	return s
}

func (s *ListCheckItemResponseBodyCheckItemsDescription) SetValue(v string) *ListCheckItemResponseBodyCheckItemsDescription {
	s.Value = &v
	return s
}

func (s *ListCheckItemResponseBodyCheckItemsDescription) Validate() error {
	return dara.Validate(s)
}

type ListCheckItemResponseBodyPageInfo struct {
	// The number of entries displayed on the current page in a paged query.
	//
	// example:
	//
	// 10
	Count *int32 `json:"Count,omitempty" xml:"Count,omitempty"`
	// The current page number displayed in a paged query.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of returned entries.
	//
	// example:
	//
	// 149
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListCheckItemResponseBodyPageInfo) String() string {
	return dara.Prettify(s)
}

func (s ListCheckItemResponseBodyPageInfo) GoString() string {
	return s.String()
}

func (s *ListCheckItemResponseBodyPageInfo) GetCount() *int32 {
	return s.Count
}

func (s *ListCheckItemResponseBodyPageInfo) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListCheckItemResponseBodyPageInfo) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListCheckItemResponseBodyPageInfo) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListCheckItemResponseBodyPageInfo) SetCount(v int32) *ListCheckItemResponseBodyPageInfo {
	s.Count = &v
	return s
}

func (s *ListCheckItemResponseBodyPageInfo) SetCurrentPage(v int32) *ListCheckItemResponseBodyPageInfo {
	s.CurrentPage = &v
	return s
}

func (s *ListCheckItemResponseBodyPageInfo) SetPageSize(v int32) *ListCheckItemResponseBodyPageInfo {
	s.PageSize = &v
	return s
}

func (s *ListCheckItemResponseBodyPageInfo) SetTotalCount(v int32) *ListCheckItemResponseBodyPageInfo {
	s.TotalCount = &v
	return s
}

func (s *ListCheckItemResponseBodyPageInfo) Validate() error {
	return dara.Validate(s)
}
