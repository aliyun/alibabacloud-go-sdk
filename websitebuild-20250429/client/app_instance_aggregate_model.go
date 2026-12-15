// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAppInstanceAggregate interface {
	dara.Model
	String() string
	GoString() string
	SetAiStaffList(v []*AppAiStaff) *AppInstanceAggregate
	GetAiStaffList() []*AppAiStaff
	SetAppOperationAddress(v *AppOperationAddress) *AppInstanceAggregate
	GetAppOperationAddress() *AppOperationAddress
	SetAppServiceList(v []*AppServiceAggregate) *AppInstanceAggregate
	GetAppServiceList() []*AppServiceAggregate
	SetAppSubType(v string) *AppInstanceAggregate
	GetAppSubType() *string
	SetAppType(v string) *AppInstanceAggregate
	GetAppType() *string
	SetBizId(v string) *AppInstanceAggregate
	GetBizId() *string
	SetBrandKnowledgeDomainType(v string) *AppInstanceAggregate
	GetBrandKnowledgeDomainType() *string
	SetBuildType(v string) *AppInstanceAggregate
	GetBuildType() *string
	SetConversationInfo(v *AppInstanceAggregateConversationInfo) *AppInstanceAggregate
	GetConversationInfo() *AppInstanceAggregateConversationInfo
	SetCreateTime(v string) *AppInstanceAggregate
	GetCreateTime() *string
	SetDeleted(v int32) *AppInstanceAggregate
	GetDeleted() *int32
	SetDescription(v string) *AppInstanceAggregate
	GetDescription() *string
	SetDesignSpecBizId(v string) *AppInstanceAggregate
	GetDesignSpecBizId() *string
	SetDesignSpecId(v string) *AppInstanceAggregate
	GetDesignSpecId() *string
	SetDomain(v string) *AppInstanceAggregate
	GetDomain() *string
	SetEndTime(v string) *AppInstanceAggregate
	GetEndTime() *string
	SetEspBizId(v string) *AppInstanceAggregate
	GetEspBizId() *string
	SetGmtDelete(v string) *AppInstanceAggregate
	GetGmtDelete() *string
	SetGmtModified(v string) *AppInstanceAggregate
	GetGmtModified() *string
	SetGmtPublish(v string) *AppInstanceAggregate
	GetGmtPublish() *string
	SetIconUrl(v string) *AppInstanceAggregate
	GetIconUrl() *string
	SetName(v string) *AppInstanceAggregate
	GetName() *string
	SetOffline(v bool) *AppInstanceAggregate
	GetOffline() *bool
	SetPartnerDetail(v *AppInstanceAggregatePartnerDetail) *AppInstanceAggregate
	GetPartnerDetail() *AppInstanceAggregatePartnerDetail
	SetProfile(v *AppInstanceProfile) *AppInstanceAggregate
	GetProfile() *AppInstanceProfile
	SetResourceGroupId(v string) *AppInstanceAggregate
	GetResourceGroupId() *string
	SetSiteHost(v string) *AppInstanceAggregate
	GetSiteHost() *string
	SetSlug(v string) *AppInstanceAggregate
	GetSlug() *string
	SetSourceType(v string) *AppInstanceAggregate
	GetSourceType() *string
	SetStartTime(v string) *AppInstanceAggregate
	GetStartTime() *string
	SetStatus(v string) *AppInstanceAggregate
	GetStatus() *string
	SetStatusText(v string) *AppInstanceAggregate
	GetStatusText() *string
	SetTags(v []*AppInstanceAggregateTags) *AppInstanceAggregate
	GetTags() []*AppInstanceAggregateTags
	SetTemplateRecord(v *TemplateRecord) *AppInstanceAggregate
	GetTemplateRecord() *TemplateRecord
	SetThumbnailUrl(v string) *AppInstanceAggregate
	GetThumbnailUrl() *string
	SetUserId(v string) *AppInstanceAggregate
	GetUserId() *string
	SetVersion(v string) *AppInstanceAggregate
	GetVersion() *string
}

type AppInstanceAggregate struct {
	// The list of AI staff associated with the application.
	AiStaffList []*AppAiStaff `json:"AiStaffList,omitempty" xml:"AiStaffList,omitempty" type:"Repeated"`
	// The application operation address.
	AppOperationAddress *AppOperationAddress `json:"AppOperationAddress,omitempty" xml:"AppOperationAddress,omitempty"`
	// The list of service instances associated with the application.
	AppServiceList []*AppServiceAggregate `json:"AppServiceList,omitempty" xml:"AppServiceList,omitempty" type:"Repeated"`
	// The application subtype.
	//
	// example:
	//
	// SEO_CONTENT
	AppSubType *string `json:"AppSubType,omitempty" xml:"AppSubType,omitempty"`
	// The application type.
	//
	// example:
	//
	// WEBSITE
	AppType *string `json:"AppType,omitempty" xml:"AppType,omitempty"`
	// The business ID of the application instance.
	//
	// example:
	//
	// WS20250915163734000001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The domain name type of the Domain field, returned only in the BRAND_KNOWLEDGE query mode. Valid values: CUSTOM and PLATFORM_PREFIX.
	//
	// example:
	//
	// CUSTOM
	BrandKnowledgeDomainType *string `json:"BrandKnowledgeDomainType,omitempty" xml:"BrandKnowledgeDomainType,omitempty"`
	// The build type.
	//
	// example:
	//
	// CLOUD_DREAM_SAAS
	BuildType *string `json:"BuildType,omitempty" xml:"BuildType,omitempty"`
	// The value is null when no conversation is associated.
	ConversationInfo *AppInstanceAggregateConversationInfo `json:"ConversationInfo,omitempty" xml:"ConversationInfo,omitempty" type:"Struct"`
	// The creation time.
	//
	// example:
	//
	// 2025-01-01 00:00:00
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// Specifies whether the instance is deleted.
	//
	// example:
	//
	// 0
	Deleted *int32 `json:"Deleted,omitempty" xml:"Deleted,omitempty"`
	// The application description.
	//
	// example:
	//
	// base
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The business ID of the design specification.
	//
	// example:
	//
	// WS20250801151731000007
	DesignSpecBizId *string `json:"DesignSpecBizId,omitempty" xml:"DesignSpecBizId,omitempty"`
	// The design specification ID.
	//
	// example:
	//
	// DESIGN001
	DesignSpecId *string `json:"DesignSpecId,omitempty" xml:"DesignSpecId,omitempty"`
	// The primary domain name.
	//
	// example:
	//
	// stxycw.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// The end time.
	//
	// example:
	//
	// 2026-01-05T15:59:00Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The ID of the associated delivery order.
	//
	// example:
	//
	// p20202933455
	EspBizId *string `json:"EspBizId,omitempty" xml:"EspBizId,omitempty"`
	// The deletion time.
	//
	// example:
	//
	// 2025-01-01 00:00:00
	GmtDelete *string `json:"GmtDelete,omitempty" xml:"GmtDelete,omitempty"`
	// The modification time.
	//
	// example:
	//
	// 2025-08-28T02:25:41Z
	GmtModified *string `json:"GmtModified,omitempty" xml:"GmtModified,omitempty"`
	// The publish time.
	//
	// example:
	//
	// 2025-01-01 00:00:00
	GmtPublish *string `json:"GmtPublish,omitempty" xml:"GmtPublish,omitempty"`
	// The application icon.
	//
	// example:
	//
	// icon/WS20250626112715000001/thumbnail.jpg
	IconUrl *string `json:"IconUrl,omitempty" xml:"IconUrl,omitempty"`
	// The application name.
	//
	// example:
	//
	// docs
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The current offline status. A value of true indicates that the website is currently offline. A value of false indicates that the website is not offline, and historical offline reasons do not determine the current status. If the current status cannot be determined or a legacy response may not contain this field, the caller must not default an unknown status to online.
	Offline *bool `json:"Offline,omitempty" xml:"Offline,omitempty"`
	// The partner details.
	PartnerDetail *AppInstanceAggregatePartnerDetail `json:"PartnerDetail,omitempty" xml:"PartnerDetail,omitempty" type:"Struct"`
	// The configuration and runtime information of the application instance.
	Profile *AppInstanceProfile `json:"Profile,omitempty" xml:"Profile,omitempty"`
	// The ID of the enterprise resource group to which the instance belongs.
	//
	// example:
	//
	// rg-aek2smovqqpvuly
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The website domain name.
	//
	// example:
	//
	// abcd.scd.wanwang.xin
	SiteHost *string `json:"SiteHost,omitempty" xml:"SiteHost,omitempty"`
	// The application identifier.
	//
	// example:
	//
	// 31104757
	Slug *string `json:"Slug,omitempty" xml:"Slug,omitempty"`
	// The source type.
	//
	// example:
	//
	// MARKET_CLOUD_DREAM
	SourceType *string `json:"SourceType,omitempty" xml:"SourceType,omitempty"`
	// The start time.
	//
	// example:
	//
	// 2023-03-24T10:10Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// trial,draft,live,refunded,expired,released
	//
	// example:
	//
	// live
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The status text.
	//
	// example:
	//
	// Published
	StatusText *string `json:"StatusText,omitempty" xml:"StatusText,omitempty"`
	// The tags.
	Tags []*AppInstanceAggregateTags `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
	// The application template record information.
	TemplateRecord *TemplateRecord `json:"TemplateRecord,omitempty" xml:"TemplateRecord,omitempty"`
	// The application thumbnail.
	//
	// example:
	//
	// thumbnails/WS20250626112715000001/thumbnail.jpg
	ThumbnailUrl *string `json:"ThumbnailUrl,omitempty" xml:"ThumbnailUrl,omitempty"`
	// The user ID.
	//
	// example:
	//
	// 123241414
	UserId *string `json:"UserId,omitempty" xml:"UserId,omitempty"`
	// The version.
	//
	// example:
	//
	// 2019-04-02
	Version *string `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s AppInstanceAggregate) String() string {
	return dara.Prettify(s)
}

func (s AppInstanceAggregate) GoString() string {
	return s.String()
}

func (s *AppInstanceAggregate) GetAiStaffList() []*AppAiStaff {
	return s.AiStaffList
}

func (s *AppInstanceAggregate) GetAppOperationAddress() *AppOperationAddress {
	return s.AppOperationAddress
}

func (s *AppInstanceAggregate) GetAppServiceList() []*AppServiceAggregate {
	return s.AppServiceList
}

func (s *AppInstanceAggregate) GetAppSubType() *string {
	return s.AppSubType
}

func (s *AppInstanceAggregate) GetAppType() *string {
	return s.AppType
}

func (s *AppInstanceAggregate) GetBizId() *string {
	return s.BizId
}

func (s *AppInstanceAggregate) GetBrandKnowledgeDomainType() *string {
	return s.BrandKnowledgeDomainType
}

func (s *AppInstanceAggregate) GetBuildType() *string {
	return s.BuildType
}

func (s *AppInstanceAggregate) GetConversationInfo() *AppInstanceAggregateConversationInfo {
	return s.ConversationInfo
}

func (s *AppInstanceAggregate) GetCreateTime() *string {
	return s.CreateTime
}

func (s *AppInstanceAggregate) GetDeleted() *int32 {
	return s.Deleted
}

func (s *AppInstanceAggregate) GetDescription() *string {
	return s.Description
}

func (s *AppInstanceAggregate) GetDesignSpecBizId() *string {
	return s.DesignSpecBizId
}

func (s *AppInstanceAggregate) GetDesignSpecId() *string {
	return s.DesignSpecId
}

func (s *AppInstanceAggregate) GetDomain() *string {
	return s.Domain
}

func (s *AppInstanceAggregate) GetEndTime() *string {
	return s.EndTime
}

func (s *AppInstanceAggregate) GetEspBizId() *string {
	return s.EspBizId
}

func (s *AppInstanceAggregate) GetGmtDelete() *string {
	return s.GmtDelete
}

func (s *AppInstanceAggregate) GetGmtModified() *string {
	return s.GmtModified
}

func (s *AppInstanceAggregate) GetGmtPublish() *string {
	return s.GmtPublish
}

func (s *AppInstanceAggregate) GetIconUrl() *string {
	return s.IconUrl
}

func (s *AppInstanceAggregate) GetName() *string {
	return s.Name
}

func (s *AppInstanceAggregate) GetOffline() *bool {
	return s.Offline
}

func (s *AppInstanceAggregate) GetPartnerDetail() *AppInstanceAggregatePartnerDetail {
	return s.PartnerDetail
}

func (s *AppInstanceAggregate) GetProfile() *AppInstanceProfile {
	return s.Profile
}

func (s *AppInstanceAggregate) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *AppInstanceAggregate) GetSiteHost() *string {
	return s.SiteHost
}

func (s *AppInstanceAggregate) GetSlug() *string {
	return s.Slug
}

func (s *AppInstanceAggregate) GetSourceType() *string {
	return s.SourceType
}

func (s *AppInstanceAggregate) GetStartTime() *string {
	return s.StartTime
}

func (s *AppInstanceAggregate) GetStatus() *string {
	return s.Status
}

func (s *AppInstanceAggregate) GetStatusText() *string {
	return s.StatusText
}

func (s *AppInstanceAggregate) GetTags() []*AppInstanceAggregateTags {
	return s.Tags
}

func (s *AppInstanceAggregate) GetTemplateRecord() *TemplateRecord {
	return s.TemplateRecord
}

func (s *AppInstanceAggregate) GetThumbnailUrl() *string {
	return s.ThumbnailUrl
}

func (s *AppInstanceAggregate) GetUserId() *string {
	return s.UserId
}

func (s *AppInstanceAggregate) GetVersion() *string {
	return s.Version
}

func (s *AppInstanceAggregate) SetAiStaffList(v []*AppAiStaff) *AppInstanceAggregate {
	s.AiStaffList = v
	return s
}

func (s *AppInstanceAggregate) SetAppOperationAddress(v *AppOperationAddress) *AppInstanceAggregate {
	s.AppOperationAddress = v
	return s
}

func (s *AppInstanceAggregate) SetAppServiceList(v []*AppServiceAggregate) *AppInstanceAggregate {
	s.AppServiceList = v
	return s
}

func (s *AppInstanceAggregate) SetAppSubType(v string) *AppInstanceAggregate {
	s.AppSubType = &v
	return s
}

func (s *AppInstanceAggregate) SetAppType(v string) *AppInstanceAggregate {
	s.AppType = &v
	return s
}

func (s *AppInstanceAggregate) SetBizId(v string) *AppInstanceAggregate {
	s.BizId = &v
	return s
}

func (s *AppInstanceAggregate) SetBrandKnowledgeDomainType(v string) *AppInstanceAggregate {
	s.BrandKnowledgeDomainType = &v
	return s
}

func (s *AppInstanceAggregate) SetBuildType(v string) *AppInstanceAggregate {
	s.BuildType = &v
	return s
}

func (s *AppInstanceAggregate) SetConversationInfo(v *AppInstanceAggregateConversationInfo) *AppInstanceAggregate {
	s.ConversationInfo = v
	return s
}

func (s *AppInstanceAggregate) SetCreateTime(v string) *AppInstanceAggregate {
	s.CreateTime = &v
	return s
}

func (s *AppInstanceAggregate) SetDeleted(v int32) *AppInstanceAggregate {
	s.Deleted = &v
	return s
}

func (s *AppInstanceAggregate) SetDescription(v string) *AppInstanceAggregate {
	s.Description = &v
	return s
}

func (s *AppInstanceAggregate) SetDesignSpecBizId(v string) *AppInstanceAggregate {
	s.DesignSpecBizId = &v
	return s
}

func (s *AppInstanceAggregate) SetDesignSpecId(v string) *AppInstanceAggregate {
	s.DesignSpecId = &v
	return s
}

func (s *AppInstanceAggregate) SetDomain(v string) *AppInstanceAggregate {
	s.Domain = &v
	return s
}

func (s *AppInstanceAggregate) SetEndTime(v string) *AppInstanceAggregate {
	s.EndTime = &v
	return s
}

func (s *AppInstanceAggregate) SetEspBizId(v string) *AppInstanceAggregate {
	s.EspBizId = &v
	return s
}

func (s *AppInstanceAggregate) SetGmtDelete(v string) *AppInstanceAggregate {
	s.GmtDelete = &v
	return s
}

func (s *AppInstanceAggregate) SetGmtModified(v string) *AppInstanceAggregate {
	s.GmtModified = &v
	return s
}

func (s *AppInstanceAggregate) SetGmtPublish(v string) *AppInstanceAggregate {
	s.GmtPublish = &v
	return s
}

func (s *AppInstanceAggregate) SetIconUrl(v string) *AppInstanceAggregate {
	s.IconUrl = &v
	return s
}

func (s *AppInstanceAggregate) SetName(v string) *AppInstanceAggregate {
	s.Name = &v
	return s
}

func (s *AppInstanceAggregate) SetOffline(v bool) *AppInstanceAggregate {
	s.Offline = &v
	return s
}

func (s *AppInstanceAggregate) SetPartnerDetail(v *AppInstanceAggregatePartnerDetail) *AppInstanceAggregate {
	s.PartnerDetail = v
	return s
}

func (s *AppInstanceAggregate) SetProfile(v *AppInstanceProfile) *AppInstanceAggregate {
	s.Profile = v
	return s
}

func (s *AppInstanceAggregate) SetResourceGroupId(v string) *AppInstanceAggregate {
	s.ResourceGroupId = &v
	return s
}

func (s *AppInstanceAggregate) SetSiteHost(v string) *AppInstanceAggregate {
	s.SiteHost = &v
	return s
}

func (s *AppInstanceAggregate) SetSlug(v string) *AppInstanceAggregate {
	s.Slug = &v
	return s
}

func (s *AppInstanceAggregate) SetSourceType(v string) *AppInstanceAggregate {
	s.SourceType = &v
	return s
}

func (s *AppInstanceAggregate) SetStartTime(v string) *AppInstanceAggregate {
	s.StartTime = &v
	return s
}

func (s *AppInstanceAggregate) SetStatus(v string) *AppInstanceAggregate {
	s.Status = &v
	return s
}

func (s *AppInstanceAggregate) SetStatusText(v string) *AppInstanceAggregate {
	s.StatusText = &v
	return s
}

func (s *AppInstanceAggregate) SetTags(v []*AppInstanceAggregateTags) *AppInstanceAggregate {
	s.Tags = v
	return s
}

func (s *AppInstanceAggregate) SetTemplateRecord(v *TemplateRecord) *AppInstanceAggregate {
	s.TemplateRecord = v
	return s
}

func (s *AppInstanceAggregate) SetThumbnailUrl(v string) *AppInstanceAggregate {
	s.ThumbnailUrl = &v
	return s
}

func (s *AppInstanceAggregate) SetUserId(v string) *AppInstanceAggregate {
	s.UserId = &v
	return s
}

func (s *AppInstanceAggregate) SetVersion(v string) *AppInstanceAggregate {
	s.Version = &v
	return s
}

func (s *AppInstanceAggregate) Validate() error {
	if s.AiStaffList != nil {
		for _, item := range s.AiStaffList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.AppOperationAddress != nil {
		if err := s.AppOperationAddress.Validate(); err != nil {
			return err
		}
	}
	if s.AppServiceList != nil {
		for _, item := range s.AppServiceList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ConversationInfo != nil {
		if err := s.ConversationInfo.Validate(); err != nil {
			return err
		}
	}
	if s.PartnerDetail != nil {
		if err := s.PartnerDetail.Validate(); err != nil {
			return err
		}
	}
	if s.Profile != nil {
		if err := s.Profile.Validate(); err != nil {
			return err
		}
	}
	if s.Tags != nil {
		for _, item := range s.Tags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.TemplateRecord != nil {
		if err := s.TemplateRecord.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type AppInstanceAggregateConversationInfo struct {
	// A value of 0 indicates an empty conversation.
	//
	// example:
	//
	// 1
	ChatNum *int64 `json:"ChatNum,omitempty" xml:"ChatNum,omitempty"`
}

func (s AppInstanceAggregateConversationInfo) String() string {
	return dara.Prettify(s)
}

func (s AppInstanceAggregateConversationInfo) GoString() string {
	return s.String()
}

func (s *AppInstanceAggregateConversationInfo) GetChatNum() *int64 {
	return s.ChatNum
}

func (s *AppInstanceAggregateConversationInfo) SetChatNum(v int64) *AppInstanceAggregateConversationInfo {
	s.ChatNum = &v
	return s
}

func (s *AppInstanceAggregateConversationInfo) Validate() error {
	return dara.Validate(s)
}

type AppInstanceAggregatePartnerDetail struct {
	// data
	BindData *AppInstanceAggregatePartnerDetailBindData `json:"BindData,omitempty" xml:"BindData,omitempty" type:"Struct"`
	// The partner ID.
	//
	// example:
	//
	// 10001
	PartnerId *string `json:"PartnerId,omitempty" xml:"PartnerId,omitempty"`
	// The partner binding status. Valid values: BOUND (bound) and UNBOUND (pending binding).
	//
	// example:
	//
	// BOUND
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s AppInstanceAggregatePartnerDetail) String() string {
	return dara.Prettify(s)
}

func (s AppInstanceAggregatePartnerDetail) GoString() string {
	return s.String()
}

func (s *AppInstanceAggregatePartnerDetail) GetBindData() *AppInstanceAggregatePartnerDetailBindData {
	return s.BindData
}

func (s *AppInstanceAggregatePartnerDetail) GetPartnerId() *string {
	return s.PartnerId
}

func (s *AppInstanceAggregatePartnerDetail) GetStatus() *string {
	return s.Status
}

func (s *AppInstanceAggregatePartnerDetail) SetBindData(v *AppInstanceAggregatePartnerDetailBindData) *AppInstanceAggregatePartnerDetail {
	s.BindData = v
	return s
}

func (s *AppInstanceAggregatePartnerDetail) SetPartnerId(v string) *AppInstanceAggregatePartnerDetail {
	s.PartnerId = &v
	return s
}

func (s *AppInstanceAggregatePartnerDetail) SetStatus(v string) *AppInstanceAggregatePartnerDetail {
	s.Status = &v
	return s
}

func (s *AppInstanceAggregatePartnerDetail) Validate() error {
	if s.BindData != nil {
		if err := s.BindData.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type AppInstanceAggregatePartnerDetailBindData struct {
	// The external business ID.
	//
	// example:
	//
	// WS20250801153127000002
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The creation time.
	//
	// example:
	//
	// 1672123722000
	GmtCreate *string `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The modification time.
	//
	// example:
	//
	// Wed Nov 26 10:15:28 CST 2025
	GmtModified *string `json:"GmtModified,omitempty" xml:"GmtModified,omitempty"`
	// The record ID.
	//
	// example:
	//
	// 123456
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The mobile phone number.
	//
	// example:
	//
	// 138****5678
	Mobile *string `json:"Mobile,omitempty" xml:"Mobile,omitempty"`
	// The primary key of the parent record.
	//
	// example:
	//
	// 1123213
	ParentPk *string `json:"ParentPk,omitempty" xml:"ParentPk,omitempty"`
	// The partner ID.
	//
	// example:
	//
	// 10001
	PartnerId *string `json:"PartnerId,omitempty" xml:"PartnerId,omitempty"`
	// The Alibaba Cloud account ID of the bound user.
	//
	// example:
	//
	// 123456789
	UserId *string `json:"UserId,omitempty" xml:"UserId,omitempty"`
}

func (s AppInstanceAggregatePartnerDetailBindData) String() string {
	return dara.Prettify(s)
}

func (s AppInstanceAggregatePartnerDetailBindData) GoString() string {
	return s.String()
}

func (s *AppInstanceAggregatePartnerDetailBindData) GetBizId() *string {
	return s.BizId
}

func (s *AppInstanceAggregatePartnerDetailBindData) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *AppInstanceAggregatePartnerDetailBindData) GetGmtModified() *string {
	return s.GmtModified
}

func (s *AppInstanceAggregatePartnerDetailBindData) GetId() *string {
	return s.Id
}

func (s *AppInstanceAggregatePartnerDetailBindData) GetMobile() *string {
	return s.Mobile
}

func (s *AppInstanceAggregatePartnerDetailBindData) GetParentPk() *string {
	return s.ParentPk
}

func (s *AppInstanceAggregatePartnerDetailBindData) GetPartnerId() *string {
	return s.PartnerId
}

func (s *AppInstanceAggregatePartnerDetailBindData) GetUserId() *string {
	return s.UserId
}

func (s *AppInstanceAggregatePartnerDetailBindData) SetBizId(v string) *AppInstanceAggregatePartnerDetailBindData {
	s.BizId = &v
	return s
}

func (s *AppInstanceAggregatePartnerDetailBindData) SetGmtCreate(v string) *AppInstanceAggregatePartnerDetailBindData {
	s.GmtCreate = &v
	return s
}

func (s *AppInstanceAggregatePartnerDetailBindData) SetGmtModified(v string) *AppInstanceAggregatePartnerDetailBindData {
	s.GmtModified = &v
	return s
}

func (s *AppInstanceAggregatePartnerDetailBindData) SetId(v string) *AppInstanceAggregatePartnerDetailBindData {
	s.Id = &v
	return s
}

func (s *AppInstanceAggregatePartnerDetailBindData) SetMobile(v string) *AppInstanceAggregatePartnerDetailBindData {
	s.Mobile = &v
	return s
}

func (s *AppInstanceAggregatePartnerDetailBindData) SetParentPk(v string) *AppInstanceAggregatePartnerDetailBindData {
	s.ParentPk = &v
	return s
}

func (s *AppInstanceAggregatePartnerDetailBindData) SetPartnerId(v string) *AppInstanceAggregatePartnerDetailBindData {
	s.PartnerId = &v
	return s
}

func (s *AppInstanceAggregatePartnerDetailBindData) SetUserId(v string) *AppInstanceAggregatePartnerDetailBindData {
	s.UserId = &v
	return s
}

func (s *AppInstanceAggregatePartnerDetailBindData) Validate() error {
	return dara.Validate(s)
}

type AppInstanceAggregateTags struct {
	// The tag key of the instance. Valid values of N: **1*	- to **20**. If you specify this parameter, it cannot be an empty string.
	//
	// The tag key can be up to 64 characters in length, and cannot start with `aliyun` or `acs:`. It cannot contain `http://` or `https://`.
	//
	// example:
	//
	// Group
	TagKey *string `json:"TagKey,omitempty" xml:"TagKey,omitempty"`
	// The tag value of the instance. Valid values of N: **1*	- to **20**. If you specify this parameter, it can be an empty string.
	//
	// The tag value can be up to 128 characters in length, and cannot start with `aliyun` or `acs:`. It cannot contain `http://` or `https://`.
	//
	// example:
	//
	// ufo
	TagValue *string `json:"TagValue,omitempty" xml:"TagValue,omitempty"`
}

func (s AppInstanceAggregateTags) String() string {
	return dara.Prettify(s)
}

func (s AppInstanceAggregateTags) GoString() string {
	return s.String()
}

func (s *AppInstanceAggregateTags) GetTagKey() *string {
	return s.TagKey
}

func (s *AppInstanceAggregateTags) GetTagValue() *string {
	return s.TagValue
}

func (s *AppInstanceAggregateTags) SetTagKey(v string) *AppInstanceAggregateTags {
	s.TagKey = &v
	return s
}

func (s *AppInstanceAggregateTags) SetTagValue(v string) *AppInstanceAggregateTags {
	s.TagValue = &v
	return s
}

func (s *AppInstanceAggregateTags) Validate() error {
	return dara.Validate(s)
}
