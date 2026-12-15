// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFindingResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetFinding(v *GetFindingResponseBodyFinding) *GetFindingResponseBody
	GetFinding() *GetFindingResponseBodyFinding
	SetRequestId(v string) *GetFindingResponseBody
	GetRequestId() *string
}

type GetFindingResponseBody struct {
	// The finding information.
	Finding *GetFindingResponseBodyFinding `json:"Finding,omitempty" xml:"Finding,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// example:
	//
	// DF8CE4A2-E2E8-57B5-B675-2E30416E9385
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetFindingResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBody) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBody) GetFinding() *GetFindingResponseBodyFinding {
	return s.Finding
}

func (s *GetFindingResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetFindingResponseBody) SetFinding(v *GetFindingResponseBodyFinding) *GetFindingResponseBody {
	s.Finding = v
	return s
}

func (s *GetFindingResponseBody) SetRequestId(v string) *GetFindingResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetFindingResponseBody) Validate() error {
	if s.Finding != nil {
		if err := s.Finding.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFindingResponseBodyFinding struct {
	// The time when the resource was last analyzed. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2026-05-18T10:35:36Z
	AnalyzedTime *string `json:"AnalyzedTime,omitempty" xml:"AnalyzedTime,omitempty"`
	// The time when the finding for the resource was created. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2026-05-18T10:35:36Z
	CreatedTime *string `json:"CreatedTime,omitempty" xml:"CreatedTime,omitempty"`
	// The error message during the analysis process. The value is null if no error occurs.
	//
	// example:
	//
	// ACCESS_DENIED
	Error *string `json:"Error,omitempty" xml:"Error,omitempty"`
	// The finding details.
	FindingDetail *GetFindingResponseBodyFindingFindingDetail `json:"FindingDetail,omitempty" xml:"FindingDetail,omitempty" type:"Struct"`
	// The type of the finding.
	//
	// example:
	//
	// PrivilegeEscalationUser
	FindingType *string `json:"FindingType,omitempty" xml:"FindingType,omitempty"`
	// Finding Id
	//
	// example:
	//
	// da167948-446e-4df8-b8cb-159a3930f148
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ARN of the resource.
	//
	// example:
	//
	// acs:ram::1234567890123:user/user-example
	ResourceArn *string `json:"ResourceArn,omitempty" xml:"ResourceArn,omitempty"`
	// The ID of the account that owns the resource analyzed by the finding.
	//
	// example:
	//
	// 1234567890123
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	// The type of the resource, formatted as the unified identifier definition for Alibaba Cloud resources.
	//
	// example:
	//
	// ACS::RAM::User
	ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
	// The status of the finding.
	//
	// example:
	//
	// Active
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The time when the finding for the resource was updated. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2026-05-19T02:25:51Z
	UpdatedTime *string `json:"UpdatedTime,omitempty" xml:"UpdatedTime,omitempty"`
}

func (s GetFindingResponseBodyFinding) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFinding) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFinding) GetAnalyzedTime() *string {
	return s.AnalyzedTime
}

func (s *GetFindingResponseBodyFinding) GetCreatedTime() *string {
	return s.CreatedTime
}

func (s *GetFindingResponseBodyFinding) GetError() *string {
	return s.Error
}

func (s *GetFindingResponseBodyFinding) GetFindingDetail() *GetFindingResponseBodyFindingFindingDetail {
	return s.FindingDetail
}

func (s *GetFindingResponseBodyFinding) GetFindingType() *string {
	return s.FindingType
}

func (s *GetFindingResponseBodyFinding) GetId() *string {
	return s.Id
}

func (s *GetFindingResponseBodyFinding) GetResourceArn() *string {
	return s.ResourceArn
}

func (s *GetFindingResponseBodyFinding) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *GetFindingResponseBodyFinding) GetResourceType() *string {
	return s.ResourceType
}

func (s *GetFindingResponseBodyFinding) GetStatus() *string {
	return s.Status
}

func (s *GetFindingResponseBodyFinding) GetUpdatedTime() *string {
	return s.UpdatedTime
}

func (s *GetFindingResponseBodyFinding) SetAnalyzedTime(v string) *GetFindingResponseBodyFinding {
	s.AnalyzedTime = &v
	return s
}

func (s *GetFindingResponseBodyFinding) SetCreatedTime(v string) *GetFindingResponseBodyFinding {
	s.CreatedTime = &v
	return s
}

func (s *GetFindingResponseBodyFinding) SetError(v string) *GetFindingResponseBodyFinding {
	s.Error = &v
	return s
}

func (s *GetFindingResponseBodyFinding) SetFindingDetail(v *GetFindingResponseBodyFindingFindingDetail) *GetFindingResponseBodyFinding {
	s.FindingDetail = v
	return s
}

func (s *GetFindingResponseBodyFinding) SetFindingType(v string) *GetFindingResponseBodyFinding {
	s.FindingType = &v
	return s
}

func (s *GetFindingResponseBodyFinding) SetId(v string) *GetFindingResponseBodyFinding {
	s.Id = &v
	return s
}

func (s *GetFindingResponseBodyFinding) SetResourceArn(v string) *GetFindingResponseBodyFinding {
	s.ResourceArn = &v
	return s
}

func (s *GetFindingResponseBodyFinding) SetResourceOwnerAccount(v string) *GetFindingResponseBodyFinding {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *GetFindingResponseBodyFinding) SetResourceType(v string) *GetFindingResponseBodyFinding {
	s.ResourceType = &v
	return s
}

func (s *GetFindingResponseBodyFinding) SetStatus(v string) *GetFindingResponseBodyFinding {
	s.Status = &v
	return s
}

func (s *GetFindingResponseBodyFinding) SetUpdatedTime(v string) *GetFindingResponseBodyFinding {
	s.UpdatedTime = &v
	return s
}

func (s *GetFindingResponseBodyFinding) Validate() error {
	if s.FindingDetail != nil {
		if err := s.FindingDetail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFindingResponseBodyFindingFindingDetail struct {
	// The details of the external access analysis type.
	ExternalAccessDetail *GetFindingResponseBodyFindingFindingDetailExternalAccessDetail `json:"ExternalAccessDetail,omitempty" xml:"ExternalAccessDetail,omitempty" type:"Struct"`
	// The details of the inactive role type.
	InactiveRoleDetail *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetail `json:"InactiveRoleDetail,omitempty" xml:"InactiveRoleDetail,omitempty" type:"Struct"`
	// The details of the inactive user type.
	InactiveUserDetail *GetFindingResponseBodyFindingFindingDetailInactiveUserDetail `json:"InactiveUserDetail,omitempty" xml:"InactiveUserDetail,omitempty" type:"Struct"`
	// The details of the over-privileged role type.
	OverPrivilegedRoleDetail *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetail `json:"OverPrivilegedRoleDetail,omitempty" xml:"OverPrivilegedRoleDetail,omitempty" type:"Struct"`
	// The details of the over-authorization user type.
	OverPrivilegedUserDetail *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetail `json:"OverPrivilegedUserDetail,omitempty" xml:"OverPrivilegedUserDetail,omitempty" type:"Struct"`
	// The details of the privilege escalation role type.
	PrivilegeEscalationRoleDetail *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetail `json:"PrivilegeEscalationRoleDetail,omitempty" xml:"PrivilegeEscalationRoleDetail,omitempty" type:"Struct"`
	// The details of the privilege escalation user type.
	PrivilegeEscalationUserDetail *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetail `json:"PrivilegeEscalationUserDetail,omitempty" xml:"PrivilegeEscalationUserDetail,omitempty" type:"Struct"`
	// The details of the super administrator role type.
	SuperRoleDetail *GetFindingResponseBodyFindingFindingDetailSuperRoleDetail `json:"SuperRoleDetail,omitempty" xml:"SuperRoleDetail,omitempty" type:"Struct"`
	// The details of the super administrator user type.
	SuperUserDetail *GetFindingResponseBodyFindingFindingDetailSuperUserDetail `json:"SuperUserDetail,omitempty" xml:"SuperUserDetail,omitempty" type:"Struct"`
}

func (s GetFindingResponseBodyFindingFindingDetail) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetail) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetail) GetExternalAccessDetail() *GetFindingResponseBodyFindingFindingDetailExternalAccessDetail {
	return s.ExternalAccessDetail
}

func (s *GetFindingResponseBodyFindingFindingDetail) GetInactiveRoleDetail() *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetail {
	return s.InactiveRoleDetail
}

func (s *GetFindingResponseBodyFindingFindingDetail) GetInactiveUserDetail() *GetFindingResponseBodyFindingFindingDetailInactiveUserDetail {
	return s.InactiveUserDetail
}

func (s *GetFindingResponseBodyFindingFindingDetail) GetOverPrivilegedRoleDetail() *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetail {
	return s.OverPrivilegedRoleDetail
}

func (s *GetFindingResponseBodyFindingFindingDetail) GetOverPrivilegedUserDetail() *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetail {
	return s.OverPrivilegedUserDetail
}

func (s *GetFindingResponseBodyFindingFindingDetail) GetPrivilegeEscalationRoleDetail() *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetail {
	return s.PrivilegeEscalationRoleDetail
}

func (s *GetFindingResponseBodyFindingFindingDetail) GetPrivilegeEscalationUserDetail() *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetail {
	return s.PrivilegeEscalationUserDetail
}

func (s *GetFindingResponseBodyFindingFindingDetail) GetSuperRoleDetail() *GetFindingResponseBodyFindingFindingDetailSuperRoleDetail {
	return s.SuperRoleDetail
}

func (s *GetFindingResponseBodyFindingFindingDetail) GetSuperUserDetail() *GetFindingResponseBodyFindingFindingDetailSuperUserDetail {
	return s.SuperUserDetail
}

func (s *GetFindingResponseBodyFindingFindingDetail) SetExternalAccessDetail(v *GetFindingResponseBodyFindingFindingDetailExternalAccessDetail) *GetFindingResponseBodyFindingFindingDetail {
	s.ExternalAccessDetail = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetail) SetInactiveRoleDetail(v *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetail) *GetFindingResponseBodyFindingFindingDetail {
	s.InactiveRoleDetail = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetail) SetInactiveUserDetail(v *GetFindingResponseBodyFindingFindingDetailInactiveUserDetail) *GetFindingResponseBodyFindingFindingDetail {
	s.InactiveUserDetail = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetail) SetOverPrivilegedRoleDetail(v *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetail) *GetFindingResponseBodyFindingFindingDetail {
	s.OverPrivilegedRoleDetail = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetail) SetOverPrivilegedUserDetail(v *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetail) *GetFindingResponseBodyFindingFindingDetail {
	s.OverPrivilegedUserDetail = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetail) SetPrivilegeEscalationRoleDetail(v *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetail) *GetFindingResponseBodyFindingFindingDetail {
	s.PrivilegeEscalationRoleDetail = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetail) SetPrivilegeEscalationUserDetail(v *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetail) *GetFindingResponseBodyFindingFindingDetail {
	s.PrivilegeEscalationUserDetail = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetail) SetSuperRoleDetail(v *GetFindingResponseBodyFindingFindingDetailSuperRoleDetail) *GetFindingResponseBodyFindingFindingDetail {
	s.SuperRoleDetail = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetail) SetSuperUserDetail(v *GetFindingResponseBodyFindingFindingDetailSuperUserDetail) *GetFindingResponseBodyFindingFindingDetail {
	s.SuperUserDetail = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetail) Validate() error {
	if s.ExternalAccessDetail != nil {
		if err := s.ExternalAccessDetail.Validate(); err != nil {
			return err
		}
	}
	if s.InactiveRoleDetail != nil {
		if err := s.InactiveRoleDetail.Validate(); err != nil {
			return err
		}
	}
	if s.InactiveUserDetail != nil {
		if err := s.InactiveUserDetail.Validate(); err != nil {
			return err
		}
	}
	if s.OverPrivilegedRoleDetail != nil {
		if err := s.OverPrivilegedRoleDetail.Validate(); err != nil {
			return err
		}
	}
	if s.OverPrivilegedUserDetail != nil {
		if err := s.OverPrivilegedUserDetail.Validate(); err != nil {
			return err
		}
	}
	if s.PrivilegeEscalationRoleDetail != nil {
		if err := s.PrivilegeEscalationRoleDetail.Validate(); err != nil {
			return err
		}
	}
	if s.PrivilegeEscalationUserDetail != nil {
		if err := s.PrivilegeEscalationUserDetail.Validate(); err != nil {
			return err
		}
	}
	if s.SuperRoleDetail != nil {
		if err := s.SuperRoleDetail.Validate(); err != nil {
			return err
		}
	}
	if s.SuperUserDetail != nil {
		if err := s.SuperUserDetail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFindingResponseBodyFindingFindingDetailExternalAccessDetail struct {
	// The list of actions that external principals are allowed to perform.
	Action []*string `json:"Action,omitempty" xml:"Action,omitempty" type:"Repeated"`
	// The condition key-value pairs that restrict the actions external principals are allowed to perform.
	//
	// example:
	//
	// {"acs:SourceIp":"127.0.0.1/24"}
	Condition map[string]*string `json:"Condition,omitempty" xml:"Condition,omitempty"`
	// Indicates whether the resource is publicly accessible.
	//
	// example:
	//
	// true
	IsPublic *bool `json:"IsPublic,omitempty" xml:"IsPublic,omitempty"`
	// The information about the authorized external principals.
	//
	// example:
	//
	// {"RAM":"*"}
	Principal map[string]*string `json:"Principal,omitempty" xml:"Principal,omitempty"`
	// The list of details about the sharing sources that allow external access.
	Sources []*GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSources `json:"Sources,omitempty" xml:"Sources,omitempty" type:"Repeated"`
}

func (s GetFindingResponseBodyFindingFindingDetailExternalAccessDetail) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailExternalAccessDetail) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailExternalAccessDetail) GetAction() []*string {
	return s.Action
}

func (s *GetFindingResponseBodyFindingFindingDetailExternalAccessDetail) GetCondition() map[string]*string {
	return s.Condition
}

func (s *GetFindingResponseBodyFindingFindingDetailExternalAccessDetail) GetIsPublic() *bool {
	return s.IsPublic
}

func (s *GetFindingResponseBodyFindingFindingDetailExternalAccessDetail) GetPrincipal() map[string]*string {
	return s.Principal
}

func (s *GetFindingResponseBodyFindingFindingDetailExternalAccessDetail) GetSources() []*GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSources {
	return s.Sources
}

func (s *GetFindingResponseBodyFindingFindingDetailExternalAccessDetail) SetAction(v []*string) *GetFindingResponseBodyFindingFindingDetailExternalAccessDetail {
	s.Action = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailExternalAccessDetail) SetCondition(v map[string]*string) *GetFindingResponseBodyFindingFindingDetailExternalAccessDetail {
	s.Condition = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailExternalAccessDetail) SetIsPublic(v bool) *GetFindingResponseBodyFindingFindingDetailExternalAccessDetail {
	s.IsPublic = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailExternalAccessDetail) SetPrincipal(v map[string]*string) *GetFindingResponseBodyFindingFindingDetailExternalAccessDetail {
	s.Principal = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailExternalAccessDetail) SetSources(v []*GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSources) *GetFindingResponseBodyFindingFindingDetailExternalAccessDetail {
	s.Sources = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailExternalAccessDetail) Validate() error {
	if s.Sources != nil {
		for _, item := range s.Sources {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSources struct {
	// The details of the external access source.
	Detail *GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSourcesDetail `json:"Detail,omitempty" xml:"Detail,omitempty" type:"Struct"`
	// The type of the external access source.
	//
	// example:
	//
	// BUCKET_ACL
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSources) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSources) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSources) GetDetail() *GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSourcesDetail {
	return s.Detail
}

func (s *GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSources) GetType() *string {
	return s.Type
}

func (s *GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSources) SetDetail(v *GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSourcesDetail) *GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSources {
	s.Detail = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSources) SetType(v string) *GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSources {
	s.Type = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSources) Validate() error {
	if s.Detail != nil {
		if err := s.Detail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSourcesDetail struct {
	// The details of the Object Storage Service (OSS) access point.
	AccessPointDetail *GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSourcesDetailAccessPointDetail `json:"AccessPointDetail,omitempty" xml:"AccessPointDetail,omitempty" type:"Struct"`
	// The ACL type. This field is populated when Type is set to BUCKET_ACL.
	//
	// example:
	//
	// PUBLIC_READ
	AclDetail *string `json:"AclDetail,omitempty" xml:"AclDetail,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSourcesDetail) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSourcesDetail) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSourcesDetail) GetAccessPointDetail() *GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSourcesDetailAccessPointDetail {
	return s.AccessPointDetail
}

func (s *GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSourcesDetail) GetAclDetail() *string {
	return s.AclDetail
}

func (s *GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSourcesDetail) SetAccessPointDetail(v *GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSourcesDetailAccessPointDetail) *GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSourcesDetail {
	s.AccessPointDetail = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSourcesDetail) SetAclDetail(v string) *GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSourcesDetail {
	s.AclDetail = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSourcesDetail) Validate() error {
	if s.AccessPointDetail != nil {
		if err := s.AccessPointDetail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSourcesDetailAccessPointDetail struct {
	// The ARN of the OSS access point. This field is populated when Type is set to ACCESS_POINT.
	//
	// example:
	//
	// acs:oss:oss-cn-hangzhou:1234567890:accesspoint/my-ap
	AccessPointArn *string `json:"AccessPointArn,omitempty" xml:"AccessPointArn,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSourcesDetailAccessPointDetail) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSourcesDetailAccessPointDetail) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSourcesDetailAccessPointDetail) GetAccessPointArn() *string {
	return s.AccessPointArn
}

func (s *GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSourcesDetailAccessPointDetail) SetAccessPointArn(v string) *GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSourcesDetailAccessPointDetail {
	s.AccessPointArn = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailExternalAccessDetailSourcesDetailAccessPointDetail) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailInactiveRoleDetail struct {
	// The identity details.
	IdentityDetail *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailIdentityDetail `json:"IdentityDetail,omitempty" xml:"IdentityDetail,omitempty" type:"Struct"`
	// The list of details about the services accessible to the RAM identity.
	ServiceDetails []*GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetails `json:"ServiceDetails,omitempty" xml:"ServiceDetails,omitempty" type:"Repeated"`
	// The number of services accessible to and accessed by the RAM identity.
	ServiceSummary *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceSummary `json:"ServiceSummary,omitempty" xml:"ServiceSummary,omitempty" type:"Struct"`
}

func (s GetFindingResponseBodyFindingFindingDetailInactiveRoleDetail) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailInactiveRoleDetail) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetail) GetIdentityDetail() *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailIdentityDetail {
	return s.IdentityDetail
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetail) GetServiceDetails() []*GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetails {
	return s.ServiceDetails
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetail) GetServiceSummary() *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceSummary {
	return s.ServiceSummary
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetail) SetIdentityDetail(v *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailIdentityDetail) *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetail {
	s.IdentityDetail = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetail) SetServiceDetails(v []*GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetails) *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetail {
	s.ServiceDetails = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetail) SetServiceSummary(v *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceSummary) *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetail {
	s.ServiceSummary = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetail) Validate() error {
	if s.IdentityDetail != nil {
		if err := s.IdentityDetail.Validate(); err != nil {
			return err
		}
	}
	if s.ServiceDetails != nil {
		for _, item := range s.ServiceDetails {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ServiceSummary != nil {
		if err := s.ServiceSummary.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailIdentityDetail struct {
	// The time when the identity (RAM user or role) was created. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2023-06-01T10:00:00Z
	CreatedTime *string `json:"CreatedTime,omitempty" xml:"CreatedTime,omitempty"`
	// The unique ID of the identity.
	//
	// example:
	//
	// 28877424550******
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The time when the identity was last active. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2024-01-20T15:30:00Z
	LastActiveTime *string `json:"LastActiveTime,omitempty" xml:"LastActiveTime,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailIdentityDetail) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailIdentityDetail) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailIdentityDetail) GetCreatedTime() *string {
	return s.CreatedTime
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailIdentityDetail) GetId() *string {
	return s.Id
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailIdentityDetail) GetLastActiveTime() *string {
	return s.LastActiveTime
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailIdentityDetail) SetCreatedTime(v string) *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailIdentityDetail {
	s.CreatedTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailIdentityDetail) SetId(v string) *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailIdentityDetail {
	s.Id = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailIdentityDetail) SetLastActiveTime(v string) *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailIdentityDetail {
	s.LastActiveTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailIdentityDetail) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetails struct {
	// The list of details about the actions accessible to the RAM identity under the service.
	ActionDetails []*GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetailsActionDetails `json:"ActionDetails,omitempty" xml:"ActionDetails,omitempty" type:"Repeated"`
	// The number of actions accessible to and accessed by the RAM identity under the service.
	ActionSummary *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetailsActionSummary `json:"ActionSummary,omitempty" xml:"ActionSummary,omitempty" type:"Struct"`
	// The date and time when the RAM identity last attempted to access the service. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2024-01-15T12:00:00Z
	LastAccessedTime *string `json:"LastAccessedTime,omitempty" xml:"LastAccessedTime,omitempty"`
	// The RAM code of the cloud service.
	//
	// example:
	//
	// ram
	RAMCode *string `json:"RAMCode,omitempty" xml:"RAMCode,omitempty"`
	// The list of associated cloud service codes.
	ServiceCodes []*string `json:"ServiceCodes,omitempty" xml:"ServiceCodes,omitempty" type:"Repeated"`
}

func (s GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetails) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetails) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetails) GetActionDetails() []*GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetailsActionDetails {
	return s.ActionDetails
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetails) GetActionSummary() *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetailsActionSummary {
	return s.ActionSummary
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetails) GetLastAccessedTime() *string {
	return s.LastAccessedTime
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetails) GetRAMCode() *string {
	return s.RAMCode
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetails) GetServiceCodes() []*string {
	return s.ServiceCodes
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetails) SetActionDetails(v []*GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetailsActionDetails) *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetails {
	s.ActionDetails = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetails) SetActionSummary(v *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetailsActionSummary) *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetails {
	s.ActionSummary = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetails) SetLastAccessedTime(v string) *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetails {
	s.LastAccessedTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetails) SetRAMCode(v string) *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetails {
	s.RAMCode = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetails) SetServiceCodes(v []*string) *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetails {
	s.ServiceCodes = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetails) Validate() error {
	if s.ActionDetails != nil {
		for _, item := range s.ActionDetails {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ActionSummary != nil {
		if err := s.ActionSummary.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetailsActionDetails struct {
	// The action information of the cloud service.
	//
	// example:
	//
	// oss:GetObject
	ActionName *string `json:"ActionName,omitempty" xml:"ActionName,omitempty"`
	// Indicates whether the action is a privileged action.
	//
	// example:
	//
	// true
	IsPrivilege *bool `json:"IsPrivilege,omitempty" xml:"IsPrivilege,omitempty"`
	// The date and time when the RAM identity last attempted to access the action. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2024-01-10T09:00:00Z
	LastAccessedTime *string `json:"LastAccessedTime,omitempty" xml:"LastAccessedTime,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetailsActionDetails) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetailsActionDetails) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetailsActionDetails) GetActionName() *string {
	return s.ActionName
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetailsActionDetails) GetIsPrivilege() *bool {
	return s.IsPrivilege
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetailsActionDetails) GetLastAccessedTime() *string {
	return s.LastAccessedTime
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetailsActionDetails) SetActionName(v string) *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetailsActionDetails {
	s.ActionName = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetailsActionDetails) SetIsPrivilege(v bool) *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetailsActionDetails {
	s.IsPrivilege = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetailsActionDetails) SetLastAccessedTime(v string) *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetailsActionDetails {
	s.LastAccessedTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetailsActionDetails) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetailsActionSummary struct {
	// The number of actions accessed by the RAM identity under the service within the calculation period.
	//
	// example:
	//
	// 5
	Accessed *int32 `json:"Accessed,omitempty" xml:"Accessed,omitempty"`
	// The number of actions accessible to the RAM identity under the service.
	//
	// example:
	//
	// 20
	Granted *int32 `json:"Granted,omitempty" xml:"Granted,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetailsActionSummary) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetailsActionSummary) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetailsActionSummary) GetAccessed() *int32 {
	return s.Accessed
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetailsActionSummary) GetGranted() *int32 {
	return s.Granted
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetailsActionSummary) SetAccessed(v int32) *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetailsActionSummary {
	s.Accessed = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetailsActionSummary) SetGranted(v int32) *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetailsActionSummary {
	s.Granted = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceDetailsActionSummary) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceSummary struct {
	// The number of cloud services accessed by the RAM identity within the calculation period.
	//
	// example:
	//
	// 3
	Accessed *int32 `json:"Accessed,omitempty" xml:"Accessed,omitempty"`
	// The number of cloud services accessible to the RAM identity.
	//
	// example:
	//
	// 10
	Granted *int32 `json:"Granted,omitempty" xml:"Granted,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceSummary) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceSummary) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceSummary) GetAccessed() *int32 {
	return s.Accessed
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceSummary) GetGranted() *int32 {
	return s.Granted
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceSummary) SetAccessed(v int32) *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceSummary {
	s.Accessed = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceSummary) SetGranted(v int32) *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceSummary {
	s.Granted = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveRoleDetailServiceSummary) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailInactiveUserDetail struct {
	// The identity details.
	IdentityDetail *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailIdentityDetail `json:"IdentityDetail,omitempty" xml:"IdentityDetail,omitempty" type:"Struct"`
	// The list of details about the services accessible to the RAM identity.
	ServiceDetails []*GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetails `json:"ServiceDetails,omitempty" xml:"ServiceDetails,omitempty" type:"Repeated"`
	// The number of services accessible to and accessed by the RAM identity.
	ServiceSummary *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceSummary `json:"ServiceSummary,omitempty" xml:"ServiceSummary,omitempty" type:"Struct"`
}

func (s GetFindingResponseBodyFindingFindingDetailInactiveUserDetail) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailInactiveUserDetail) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetail) GetIdentityDetail() *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailIdentityDetail {
	return s.IdentityDetail
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetail) GetServiceDetails() []*GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetails {
	return s.ServiceDetails
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetail) GetServiceSummary() *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceSummary {
	return s.ServiceSummary
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetail) SetIdentityDetail(v *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailIdentityDetail) *GetFindingResponseBodyFindingFindingDetailInactiveUserDetail {
	s.IdentityDetail = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetail) SetServiceDetails(v []*GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetails) *GetFindingResponseBodyFindingFindingDetailInactiveUserDetail {
	s.ServiceDetails = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetail) SetServiceSummary(v *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceSummary) *GetFindingResponseBodyFindingFindingDetailInactiveUserDetail {
	s.ServiceSummary = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetail) Validate() error {
	if s.IdentityDetail != nil {
		if err := s.IdentityDetail.Validate(); err != nil {
			return err
		}
	}
	if s.ServiceDetails != nil {
		for _, item := range s.ServiceDetails {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ServiceSummary != nil {
		if err := s.ServiceSummary.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFindingResponseBodyFindingFindingDetailInactiveUserDetailIdentityDetail struct {
	// The time when the identity (RAM user or role) was created. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2023-06-01T10:00:00Z
	CreatedTime *string `json:"CreatedTime,omitempty" xml:"CreatedTime,omitempty"`
	// The unique ID of the identity.
	//
	// example:
	//
	// 28877424550****
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The time when the identity was last active. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2024-01-20T15:30:00Z
	LastActiveTime *string `json:"LastActiveTime,omitempty" xml:"LastActiveTime,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailInactiveUserDetailIdentityDetail) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailInactiveUserDetailIdentityDetail) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailIdentityDetail) GetCreatedTime() *string {
	return s.CreatedTime
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailIdentityDetail) GetId() *string {
	return s.Id
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailIdentityDetail) GetLastActiveTime() *string {
	return s.LastActiveTime
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailIdentityDetail) SetCreatedTime(v string) *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailIdentityDetail {
	s.CreatedTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailIdentityDetail) SetId(v string) *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailIdentityDetail {
	s.Id = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailIdentityDetail) SetLastActiveTime(v string) *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailIdentityDetail {
	s.LastActiveTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailIdentityDetail) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetails struct {
	// The list of details about the actions accessible to the RAM identity under the service.
	ActionDetails []*GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetailsActionDetails `json:"ActionDetails,omitempty" xml:"ActionDetails,omitempty" type:"Repeated"`
	// The number of actions accessible to and accessed by the RAM identity under the service.
	ActionSummary *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetailsActionSummary `json:"ActionSummary,omitempty" xml:"ActionSummary,omitempty" type:"Struct"`
	// The date and time when the RAM identity last attempted to access the service. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2024-01-15T12:00:00Z
	LastAccessedTime *string `json:"LastAccessedTime,omitempty" xml:"LastAccessedTime,omitempty"`
	// The RAM code of the cloud service.
	//
	// example:
	//
	// ram
	RAMCode *string `json:"RAMCode,omitempty" xml:"RAMCode,omitempty"`
	// The list of associated cloud service codes.
	ServiceCodes []*string `json:"ServiceCodes,omitempty" xml:"ServiceCodes,omitempty" type:"Repeated"`
}

func (s GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetails) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetails) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetails) GetActionDetails() []*GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetailsActionDetails {
	return s.ActionDetails
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetails) GetActionSummary() *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetailsActionSummary {
	return s.ActionSummary
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetails) GetLastAccessedTime() *string {
	return s.LastAccessedTime
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetails) GetRAMCode() *string {
	return s.RAMCode
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetails) GetServiceCodes() []*string {
	return s.ServiceCodes
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetails) SetActionDetails(v []*GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetailsActionDetails) *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetails {
	s.ActionDetails = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetails) SetActionSummary(v *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetailsActionSummary) *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetails {
	s.ActionSummary = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetails) SetLastAccessedTime(v string) *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetails {
	s.LastAccessedTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetails) SetRAMCode(v string) *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetails {
	s.RAMCode = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetails) SetServiceCodes(v []*string) *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetails {
	s.ServiceCodes = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetails) Validate() error {
	if s.ActionDetails != nil {
		for _, item := range s.ActionDetails {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ActionSummary != nil {
		if err := s.ActionSummary.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetailsActionDetails struct {
	// The action information of the cloud service.
	//
	// example:
	//
	// oss:GetObject
	ActionName *string `json:"ActionName,omitempty" xml:"ActionName,omitempty"`
	// Indicates whether the action is a privileged action.
	//
	// example:
	//
	// true
	IsPrivilege *bool `json:"IsPrivilege,omitempty" xml:"IsPrivilege,omitempty"`
	// The date and time when the RAM identity last attempted to access the action. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2024-01-10T09:00:00Z
	LastAccessedTime *string `json:"LastAccessedTime,omitempty" xml:"LastAccessedTime,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetailsActionDetails) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetailsActionDetails) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetailsActionDetails) GetActionName() *string {
	return s.ActionName
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetailsActionDetails) GetIsPrivilege() *bool {
	return s.IsPrivilege
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetailsActionDetails) GetLastAccessedTime() *string {
	return s.LastAccessedTime
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetailsActionDetails) SetActionName(v string) *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetailsActionDetails {
	s.ActionName = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetailsActionDetails) SetIsPrivilege(v bool) *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetailsActionDetails {
	s.IsPrivilege = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetailsActionDetails) SetLastAccessedTime(v string) *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetailsActionDetails {
	s.LastAccessedTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetailsActionDetails) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetailsActionSummary struct {
	// The number of actions accessed by the RAM identity under the service within the calculation period.
	//
	// example:
	//
	// 5
	Accessed *int32 `json:"Accessed,omitempty" xml:"Accessed,omitempty"`
	// The number of actions accessible to the RAM identity under the service.
	//
	// example:
	//
	// 20
	Granted *int32 `json:"Granted,omitempty" xml:"Granted,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetailsActionSummary) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetailsActionSummary) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetailsActionSummary) GetAccessed() *int32 {
	return s.Accessed
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetailsActionSummary) GetGranted() *int32 {
	return s.Granted
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetailsActionSummary) SetAccessed(v int32) *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetailsActionSummary {
	s.Accessed = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetailsActionSummary) SetGranted(v int32) *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetailsActionSummary {
	s.Granted = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceDetailsActionSummary) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceSummary struct {
	// The number of cloud services accessed by the RAM identity within the calculation period.
	//
	// example:
	//
	// 3
	Accessed *int32 `json:"Accessed,omitempty" xml:"Accessed,omitempty"`
	// The number of cloud services accessible to the RAM identity.
	//
	// example:
	//
	// 10
	Granted *int32 `json:"Granted,omitempty" xml:"Granted,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceSummary) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceSummary) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceSummary) GetAccessed() *int32 {
	return s.Accessed
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceSummary) GetGranted() *int32 {
	return s.Granted
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceSummary) SetAccessed(v int32) *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceSummary {
	s.Accessed = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceSummary) SetGranted(v int32) *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceSummary {
	s.Granted = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailInactiveUserDetailServiceSummary) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetail struct {
	// The identity details.
	IdentityDetail *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailIdentityDetail `json:"IdentityDetail,omitempty" xml:"IdentityDetail,omitempty" type:"Struct"`
	// The list of details about the services accessible to the RAM identity.
	ServiceDetails []*GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetails `json:"ServiceDetails,omitempty" xml:"ServiceDetails,omitempty" type:"Repeated"`
	// The number of services accessible to and accessed by the RAM identity.
	ServiceSummary *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceSummary `json:"ServiceSummary,omitempty" xml:"ServiceSummary,omitempty" type:"Struct"`
}

func (s GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetail) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetail) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetail) GetIdentityDetail() *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailIdentityDetail {
	return s.IdentityDetail
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetail) GetServiceDetails() []*GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetails {
	return s.ServiceDetails
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetail) GetServiceSummary() *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceSummary {
	return s.ServiceSummary
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetail) SetIdentityDetail(v *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailIdentityDetail) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetail {
	s.IdentityDetail = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetail) SetServiceDetails(v []*GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetails) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetail {
	s.ServiceDetails = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetail) SetServiceSummary(v *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceSummary) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetail {
	s.ServiceSummary = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetail) Validate() error {
	if s.IdentityDetail != nil {
		if err := s.IdentityDetail.Validate(); err != nil {
			return err
		}
	}
	if s.ServiceDetails != nil {
		for _, item := range s.ServiceDetails {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ServiceSummary != nil {
		if err := s.ServiceSummary.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailIdentityDetail struct {
	// The time when the identity (RAM user or role) was created. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2023-06-01T10:00:00Z
	CreatedTime *string `json:"CreatedTime,omitempty" xml:"CreatedTime,omitempty"`
	// The unique ID of the identity.
	//
	// example:
	//
	// 28877424550****
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The time when the identity was last active. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2024-01-20T15:30:00Z
	LastActiveTime *string `json:"LastActiveTime,omitempty" xml:"LastActiveTime,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailIdentityDetail) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailIdentityDetail) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailIdentityDetail) GetCreatedTime() *string {
	return s.CreatedTime
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailIdentityDetail) GetId() *string {
	return s.Id
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailIdentityDetail) GetLastActiveTime() *string {
	return s.LastActiveTime
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailIdentityDetail) SetCreatedTime(v string) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailIdentityDetail {
	s.CreatedTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailIdentityDetail) SetId(v string) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailIdentityDetail {
	s.Id = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailIdentityDetail) SetLastActiveTime(v string) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailIdentityDetail {
	s.LastActiveTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailIdentityDetail) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetails struct {
	// The list of details about the actions accessible to the RAM identity under the service.
	ActionDetails []*GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetailsActionDetails `json:"ActionDetails,omitempty" xml:"ActionDetails,omitempty" type:"Repeated"`
	// The number of actions accessible to and accessed by the RAM identity under the service.
	ActionSummary *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetailsActionSummary `json:"ActionSummary,omitempty" xml:"ActionSummary,omitempty" type:"Struct"`
	// The date and time when the RAM identity last attempted to access the service. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2024-01-15T12:00:00Z
	LastAccessedTime *string `json:"LastAccessedTime,omitempty" xml:"LastAccessedTime,omitempty"`
	// The RAM code of the cloud service.
	//
	// example:
	//
	// ram
	RAMCode *string `json:"RAMCode,omitempty" xml:"RAMCode,omitempty"`
	// The list of associated cloud service codes.
	ServiceCodes []*string `json:"ServiceCodes,omitempty" xml:"ServiceCodes,omitempty" type:"Repeated"`
}

func (s GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetails) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetails) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetails) GetActionDetails() []*GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetailsActionDetails {
	return s.ActionDetails
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetails) GetActionSummary() *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetailsActionSummary {
	return s.ActionSummary
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetails) GetLastAccessedTime() *string {
	return s.LastAccessedTime
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetails) GetRAMCode() *string {
	return s.RAMCode
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetails) GetServiceCodes() []*string {
	return s.ServiceCodes
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetails) SetActionDetails(v []*GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetailsActionDetails) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetails {
	s.ActionDetails = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetails) SetActionSummary(v *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetailsActionSummary) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetails {
	s.ActionSummary = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetails) SetLastAccessedTime(v string) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetails {
	s.LastAccessedTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetails) SetRAMCode(v string) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetails {
	s.RAMCode = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetails) SetServiceCodes(v []*string) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetails {
	s.ServiceCodes = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetails) Validate() error {
	if s.ActionDetails != nil {
		for _, item := range s.ActionDetails {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ActionSummary != nil {
		if err := s.ActionSummary.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetailsActionDetails struct {
	// The action information of the cloud service.
	//
	// example:
	//
	// oss:GetObject
	ActionName *string `json:"ActionName,omitempty" xml:"ActionName,omitempty"`
	// Indicates whether the action is a privileged action.
	//
	// example:
	//
	// true
	IsPrivilege *bool `json:"IsPrivilege,omitempty" xml:"IsPrivilege,omitempty"`
	// The date and time when the RAM identity last attempted to access the action. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2024-01-10T09:00:00Z
	LastAccessedTime *string `json:"LastAccessedTime,omitempty" xml:"LastAccessedTime,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetailsActionDetails) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetailsActionDetails) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetailsActionDetails) GetActionName() *string {
	return s.ActionName
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetailsActionDetails) GetIsPrivilege() *bool {
	return s.IsPrivilege
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetailsActionDetails) GetLastAccessedTime() *string {
	return s.LastAccessedTime
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetailsActionDetails) SetActionName(v string) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetailsActionDetails {
	s.ActionName = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetailsActionDetails) SetIsPrivilege(v bool) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetailsActionDetails {
	s.IsPrivilege = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetailsActionDetails) SetLastAccessedTime(v string) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetailsActionDetails {
	s.LastAccessedTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetailsActionDetails) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetailsActionSummary struct {
	// The number of actions accessed by the RAM identity under the service within the calculation period.
	//
	// example:
	//
	// 5
	Accessed *int32 `json:"Accessed,omitempty" xml:"Accessed,omitempty"`
	// The number of actions accessible to the RAM identity under the service.
	//
	// example:
	//
	// 20
	Granted *int32 `json:"Granted,omitempty" xml:"Granted,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetailsActionSummary) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetailsActionSummary) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetailsActionSummary) GetAccessed() *int32 {
	return s.Accessed
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetailsActionSummary) GetGranted() *int32 {
	return s.Granted
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetailsActionSummary) SetAccessed(v int32) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetailsActionSummary {
	s.Accessed = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetailsActionSummary) SetGranted(v int32) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetailsActionSummary {
	s.Granted = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceDetailsActionSummary) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceSummary struct {
	// The number of cloud services accessed by the RAM identity within the calculation period.
	//
	// example:
	//
	// 3
	Accessed *int32 `json:"Accessed,omitempty" xml:"Accessed,omitempty"`
	// The number of cloud services accessible to the RAM identity.
	//
	// example:
	//
	// 10
	Granted *int32 `json:"Granted,omitempty" xml:"Granted,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceSummary) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceSummary) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceSummary) GetAccessed() *int32 {
	return s.Accessed
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceSummary) GetGranted() *int32 {
	return s.Granted
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceSummary) SetAccessed(v int32) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceSummary {
	s.Accessed = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceSummary) SetGranted(v int32) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceSummary {
	s.Granted = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedRoleDetailServiceSummary) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetail struct {
	// The identity details.
	IdentityDetail *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailIdentityDetail `json:"IdentityDetail,omitempty" xml:"IdentityDetail,omitempty" type:"Struct"`
	// The list of details about the services accessible to the RAM identity.
	ServiceDetails []*GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetails `json:"ServiceDetails,omitempty" xml:"ServiceDetails,omitempty" type:"Repeated"`
	// The number of services accessible to and accessed by the RAM identity.
	ServiceSummary *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceSummary `json:"ServiceSummary,omitempty" xml:"ServiceSummary,omitempty" type:"Struct"`
}

func (s GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetail) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetail) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetail) GetIdentityDetail() *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailIdentityDetail {
	return s.IdentityDetail
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetail) GetServiceDetails() []*GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetails {
	return s.ServiceDetails
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetail) GetServiceSummary() *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceSummary {
	return s.ServiceSummary
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetail) SetIdentityDetail(v *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailIdentityDetail) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetail {
	s.IdentityDetail = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetail) SetServiceDetails(v []*GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetails) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetail {
	s.ServiceDetails = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetail) SetServiceSummary(v *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceSummary) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetail {
	s.ServiceSummary = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetail) Validate() error {
	if s.IdentityDetail != nil {
		if err := s.IdentityDetail.Validate(); err != nil {
			return err
		}
	}
	if s.ServiceDetails != nil {
		for _, item := range s.ServiceDetails {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ServiceSummary != nil {
		if err := s.ServiceSummary.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailIdentityDetail struct {
	// The time when the identity (RAM user or role) was created. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2023-06-01T10:00:00Z
	CreatedTime *string `json:"CreatedTime,omitempty" xml:"CreatedTime,omitempty"`
	// The unique ID of the identity.
	//
	// example:
	//
	// 28877424550****
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The time when the identity was last active. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2024-01-20T15:30:00Z
	LastActiveTime *string `json:"LastActiveTime,omitempty" xml:"LastActiveTime,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailIdentityDetail) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailIdentityDetail) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailIdentityDetail) GetCreatedTime() *string {
	return s.CreatedTime
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailIdentityDetail) GetId() *string {
	return s.Id
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailIdentityDetail) GetLastActiveTime() *string {
	return s.LastActiveTime
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailIdentityDetail) SetCreatedTime(v string) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailIdentityDetail {
	s.CreatedTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailIdentityDetail) SetId(v string) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailIdentityDetail {
	s.Id = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailIdentityDetail) SetLastActiveTime(v string) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailIdentityDetail {
	s.LastActiveTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailIdentityDetail) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetails struct {
	// The list of details about the actions accessible to the RAM identity under the service.
	ActionDetails []*GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetailsActionDetails `json:"ActionDetails,omitempty" xml:"ActionDetails,omitempty" type:"Repeated"`
	// The number of actions accessible to and accessed by the RAM identity under the service.
	ActionSummary *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetailsActionSummary `json:"ActionSummary,omitempty" xml:"ActionSummary,omitempty" type:"Struct"`
	// The date and time when the RAM identity last attempted to access the service. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2024-01-15T12:00:00Z
	LastAccessedTime *string `json:"LastAccessedTime,omitempty" xml:"LastAccessedTime,omitempty"`
	// The RAM code of the cloud service.
	//
	// example:
	//
	// ram
	RAMCode *string `json:"RAMCode,omitempty" xml:"RAMCode,omitempty"`
	// The list of associated cloud service codes.
	ServiceCodes []*string `json:"ServiceCodes,omitempty" xml:"ServiceCodes,omitempty" type:"Repeated"`
}

func (s GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetails) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetails) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetails) GetActionDetails() []*GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetailsActionDetails {
	return s.ActionDetails
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetails) GetActionSummary() *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetailsActionSummary {
	return s.ActionSummary
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetails) GetLastAccessedTime() *string {
	return s.LastAccessedTime
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetails) GetRAMCode() *string {
	return s.RAMCode
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetails) GetServiceCodes() []*string {
	return s.ServiceCodes
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetails) SetActionDetails(v []*GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetailsActionDetails) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetails {
	s.ActionDetails = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetails) SetActionSummary(v *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetailsActionSummary) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetails {
	s.ActionSummary = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetails) SetLastAccessedTime(v string) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetails {
	s.LastAccessedTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetails) SetRAMCode(v string) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetails {
	s.RAMCode = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetails) SetServiceCodes(v []*string) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetails {
	s.ServiceCodes = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetails) Validate() error {
	if s.ActionDetails != nil {
		for _, item := range s.ActionDetails {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ActionSummary != nil {
		if err := s.ActionSummary.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetailsActionDetails struct {
	// The action information of the cloud service.
	//
	// example:
	//
	// oss:GetObject
	ActionName *string `json:"ActionName,omitempty" xml:"ActionName,omitempty"`
	// Indicates whether the action is a privileged action.
	//
	// example:
	//
	// true
	IsPrivilege *bool `json:"IsPrivilege,omitempty" xml:"IsPrivilege,omitempty"`
	// The date and time when the RAM identity last attempted to access the action. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2024-01-10T09:00:00Z
	LastAccessedTime *string `json:"LastAccessedTime,omitempty" xml:"LastAccessedTime,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetailsActionDetails) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetailsActionDetails) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetailsActionDetails) GetActionName() *string {
	return s.ActionName
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetailsActionDetails) GetIsPrivilege() *bool {
	return s.IsPrivilege
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetailsActionDetails) GetLastAccessedTime() *string {
	return s.LastAccessedTime
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetailsActionDetails) SetActionName(v string) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetailsActionDetails {
	s.ActionName = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetailsActionDetails) SetIsPrivilege(v bool) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetailsActionDetails {
	s.IsPrivilege = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetailsActionDetails) SetLastAccessedTime(v string) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetailsActionDetails {
	s.LastAccessedTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetailsActionDetails) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetailsActionSummary struct {
	// The number of actions accessed by the RAM identity under the service within the calculation period.
	//
	// example:
	//
	// 5
	Accessed *int32 `json:"Accessed,omitempty" xml:"Accessed,omitempty"`
	// The operations that the RAM identity can access under this service.
	//
	// example:
	//
	// 20
	Granted *int32 `json:"Granted,omitempty" xml:"Granted,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetailsActionSummary) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetailsActionSummary) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetailsActionSummary) GetAccessed() *int32 {
	return s.Accessed
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetailsActionSummary) GetGranted() *int32 {
	return s.Granted
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetailsActionSummary) SetAccessed(v int32) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetailsActionSummary {
	s.Accessed = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetailsActionSummary) SetGranted(v int32) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetailsActionSummary {
	s.Granted = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceDetailsActionSummary) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceSummary struct {
	// The number of cloud services accessed by the RAM identity within the calculation period.
	//
	// example:
	//
	// 3
	Accessed *int32 `json:"Accessed,omitempty" xml:"Accessed,omitempty"`
	// The number of cloud services accessible to the RAM identity.
	//
	// example:
	//
	// 10
	Granted *int32 `json:"Granted,omitempty" xml:"Granted,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceSummary) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceSummary) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceSummary) GetAccessed() *int32 {
	return s.Accessed
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceSummary) GetGranted() *int32 {
	return s.Granted
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceSummary) SetAccessed(v int32) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceSummary {
	s.Accessed = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceSummary) SetGranted(v int32) *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceSummary {
	s.Granted = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailOverPrivilegedUserDetailServiceSummary) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetail struct {
	// The identity details.
	IdentityDetail *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailIdentityDetail `json:"IdentityDetail,omitempty" xml:"IdentityDetail,omitempty" type:"Struct"`
	// The list of details about the services accessible to the RAM identity.
	ServiceDetails []*GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetails `json:"ServiceDetails,omitempty" xml:"ServiceDetails,omitempty" type:"Repeated"`
	// The number of services accessible to and accessed by the RAM identity.
	ServiceSummary *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceSummary `json:"ServiceSummary,omitempty" xml:"ServiceSummary,omitempty" type:"Struct"`
}

func (s GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetail) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetail) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetail) GetIdentityDetail() *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailIdentityDetail {
	return s.IdentityDetail
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetail) GetServiceDetails() []*GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetails {
	return s.ServiceDetails
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetail) GetServiceSummary() *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceSummary {
	return s.ServiceSummary
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetail) SetIdentityDetail(v *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailIdentityDetail) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetail {
	s.IdentityDetail = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetail) SetServiceDetails(v []*GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetails) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetail {
	s.ServiceDetails = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetail) SetServiceSummary(v *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceSummary) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetail {
	s.ServiceSummary = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetail) Validate() error {
	if s.IdentityDetail != nil {
		if err := s.IdentityDetail.Validate(); err != nil {
			return err
		}
	}
	if s.ServiceDetails != nil {
		for _, item := range s.ServiceDetails {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ServiceSummary != nil {
		if err := s.ServiceSummary.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailIdentityDetail struct {
	// The time when the identity (RAM user or role) was created. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2023-06-01T10:00:00Z
	CreatedTime *string `json:"CreatedTime,omitempty" xml:"CreatedTime,omitempty"`
	// The unique ID of the identity.
	//
	// example:
	//
	// 28877424550****
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The time when the identity was last active. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2024-01-20T15:30:00Z
	LastActiveTime *string `json:"LastActiveTime,omitempty" xml:"LastActiveTime,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailIdentityDetail) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailIdentityDetail) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailIdentityDetail) GetCreatedTime() *string {
	return s.CreatedTime
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailIdentityDetail) GetId() *string {
	return s.Id
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailIdentityDetail) GetLastActiveTime() *string {
	return s.LastActiveTime
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailIdentityDetail) SetCreatedTime(v string) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailIdentityDetail {
	s.CreatedTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailIdentityDetail) SetId(v string) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailIdentityDetail {
	s.Id = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailIdentityDetail) SetLastActiveTime(v string) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailIdentityDetail {
	s.LastActiveTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailIdentityDetail) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetails struct {
	// The list of details about the actions accessible to the RAM identity under the service.
	ActionDetails []*GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetailsActionDetails `json:"ActionDetails,omitempty" xml:"ActionDetails,omitempty" type:"Repeated"`
	// The number of actions accessible to and accessed by the RAM identity under the service.
	ActionSummary *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetailsActionSummary `json:"ActionSummary,omitempty" xml:"ActionSummary,omitempty" type:"Struct"`
	// The date and time when the RAM identity last attempted to access the service. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2024-01-15T12:00:00Z
	LastAccessedTime *string `json:"LastAccessedTime,omitempty" xml:"LastAccessedTime,omitempty"`
	// The RAM code of the cloud service.
	//
	// example:
	//
	// ram
	RAMCode *string `json:"RAMCode,omitempty" xml:"RAMCode,omitempty"`
	// The list of associated cloud service codes.
	ServiceCodes []*string `json:"ServiceCodes,omitempty" xml:"ServiceCodes,omitempty" type:"Repeated"`
}

func (s GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetails) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetails) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetails) GetActionDetails() []*GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetailsActionDetails {
	return s.ActionDetails
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetails) GetActionSummary() *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetailsActionSummary {
	return s.ActionSummary
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetails) GetLastAccessedTime() *string {
	return s.LastAccessedTime
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetails) GetRAMCode() *string {
	return s.RAMCode
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetails) GetServiceCodes() []*string {
	return s.ServiceCodes
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetails) SetActionDetails(v []*GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetailsActionDetails) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetails {
	s.ActionDetails = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetails) SetActionSummary(v *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetailsActionSummary) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetails {
	s.ActionSummary = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetails) SetLastAccessedTime(v string) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetails {
	s.LastAccessedTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetails) SetRAMCode(v string) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetails {
	s.RAMCode = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetails) SetServiceCodes(v []*string) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetails {
	s.ServiceCodes = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetails) Validate() error {
	if s.ActionDetails != nil {
		for _, item := range s.ActionDetails {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ActionSummary != nil {
		if err := s.ActionSummary.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetailsActionDetails struct {
	// The action information of the cloud service.
	//
	// example:
	//
	// oss:GetObject
	ActionName *string `json:"ActionName,omitempty" xml:"ActionName,omitempty"`
	// Indicates whether the action is a privileged action.
	//
	// example:
	//
	// true
	IsPrivilege *bool `json:"IsPrivilege,omitempty" xml:"IsPrivilege,omitempty"`
	// The date and time when the RAM identity last attempted to access the action. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2024-01-10T09:00:00Z
	LastAccessedTime *string `json:"LastAccessedTime,omitempty" xml:"LastAccessedTime,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetailsActionDetails) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetailsActionDetails) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetailsActionDetails) GetActionName() *string {
	return s.ActionName
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetailsActionDetails) GetIsPrivilege() *bool {
	return s.IsPrivilege
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetailsActionDetails) GetLastAccessedTime() *string {
	return s.LastAccessedTime
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetailsActionDetails) SetActionName(v string) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetailsActionDetails {
	s.ActionName = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetailsActionDetails) SetIsPrivilege(v bool) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetailsActionDetails {
	s.IsPrivilege = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetailsActionDetails) SetLastAccessedTime(v string) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetailsActionDetails {
	s.LastAccessedTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetailsActionDetails) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetailsActionSummary struct {
	// The number of actions accessed by the RAM identity under the service within the calculation period.
	//
	// example:
	//
	// 5
	Accessed *int32 `json:"Accessed,omitempty" xml:"Accessed,omitempty"`
	// The operations that the RAM identity can access under this service.
	//
	// example:
	//
	// 20
	Granted *int32 `json:"Granted,omitempty" xml:"Granted,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetailsActionSummary) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetailsActionSummary) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetailsActionSummary) GetAccessed() *int32 {
	return s.Accessed
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetailsActionSummary) GetGranted() *int32 {
	return s.Granted
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetailsActionSummary) SetAccessed(v int32) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetailsActionSummary {
	s.Accessed = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetailsActionSummary) SetGranted(v int32) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetailsActionSummary {
	s.Granted = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceDetailsActionSummary) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceSummary struct {
	// The number of cloud services accessed by the RAM identity within the calculation period.
	//
	// example:
	//
	// 3
	Accessed *int32 `json:"Accessed,omitempty" xml:"Accessed,omitempty"`
	// The number of cloud services accessible to the RAM identity.
	//
	// example:
	//
	// 10
	Granted *int32 `json:"Granted,omitempty" xml:"Granted,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceSummary) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceSummary) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceSummary) GetAccessed() *int32 {
	return s.Accessed
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceSummary) GetGranted() *int32 {
	return s.Granted
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceSummary) SetAccessed(v int32) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceSummary {
	s.Accessed = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceSummary) SetGranted(v int32) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceSummary {
	s.Granted = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationRoleDetailServiceSummary) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetail struct {
	// The identity details.
	IdentityDetail *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailIdentityDetail `json:"IdentityDetail,omitempty" xml:"IdentityDetail,omitempty" type:"Struct"`
	// The list of details about the services accessible to the RAM identity.
	ServiceDetails []*GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetails `json:"ServiceDetails,omitempty" xml:"ServiceDetails,omitempty" type:"Repeated"`
	// The number of services accessible to and accessed by the RAM identity.
	ServiceSummary *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceSummary `json:"ServiceSummary,omitempty" xml:"ServiceSummary,omitempty" type:"Struct"`
}

func (s GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetail) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetail) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetail) GetIdentityDetail() *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailIdentityDetail {
	return s.IdentityDetail
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetail) GetServiceDetails() []*GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetails {
	return s.ServiceDetails
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetail) GetServiceSummary() *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceSummary {
	return s.ServiceSummary
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetail) SetIdentityDetail(v *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailIdentityDetail) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetail {
	s.IdentityDetail = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetail) SetServiceDetails(v []*GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetails) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetail {
	s.ServiceDetails = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetail) SetServiceSummary(v *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceSummary) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetail {
	s.ServiceSummary = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetail) Validate() error {
	if s.IdentityDetail != nil {
		if err := s.IdentityDetail.Validate(); err != nil {
			return err
		}
	}
	if s.ServiceDetails != nil {
		for _, item := range s.ServiceDetails {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ServiceSummary != nil {
		if err := s.ServiceSummary.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailIdentityDetail struct {
	// The time when the identity (RAM user or role) was created. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2023-06-01T10:00:00Z
	CreatedTime *string `json:"CreatedTime,omitempty" xml:"CreatedTime,omitempty"`
	// The unique ID of the identity.
	//
	// example:
	//
	// 28877424550****
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The time when the identity was last active. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2024-01-20T15:30:00Z
	LastActiveTime *string `json:"LastActiveTime,omitempty" xml:"LastActiveTime,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailIdentityDetail) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailIdentityDetail) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailIdentityDetail) GetCreatedTime() *string {
	return s.CreatedTime
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailIdentityDetail) GetId() *string {
	return s.Id
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailIdentityDetail) GetLastActiveTime() *string {
	return s.LastActiveTime
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailIdentityDetail) SetCreatedTime(v string) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailIdentityDetail {
	s.CreatedTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailIdentityDetail) SetId(v string) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailIdentityDetail {
	s.Id = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailIdentityDetail) SetLastActiveTime(v string) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailIdentityDetail {
	s.LastActiveTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailIdentityDetail) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetails struct {
	// The list of details about the actions accessible to the RAM identity under the service.
	ActionDetails []*GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetailsActionDetails `json:"ActionDetails,omitempty" xml:"ActionDetails,omitempty" type:"Repeated"`
	// The number of actions accessible to and accessed by the RAM identity under the service.
	ActionSummary *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetailsActionSummary `json:"ActionSummary,omitempty" xml:"ActionSummary,omitempty" type:"Struct"`
	// The date and time when the RAM identity last attempted to access the service. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2024-01-15T12:00:00Z
	LastAccessedTime *string `json:"LastAccessedTime,omitempty" xml:"LastAccessedTime,omitempty"`
	// The RAM code of the cloud service.
	//
	// example:
	//
	// ram
	RAMCode *string `json:"RAMCode,omitempty" xml:"RAMCode,omitempty"`
	// The list of associated cloud service codes.
	ServiceCodes []*string `json:"ServiceCodes,omitempty" xml:"ServiceCodes,omitempty" type:"Repeated"`
}

func (s GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetails) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetails) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetails) GetActionDetails() []*GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetailsActionDetails {
	return s.ActionDetails
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetails) GetActionSummary() *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetailsActionSummary {
	return s.ActionSummary
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetails) GetLastAccessedTime() *string {
	return s.LastAccessedTime
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetails) GetRAMCode() *string {
	return s.RAMCode
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetails) GetServiceCodes() []*string {
	return s.ServiceCodes
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetails) SetActionDetails(v []*GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetailsActionDetails) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetails {
	s.ActionDetails = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetails) SetActionSummary(v *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetailsActionSummary) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetails {
	s.ActionSummary = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetails) SetLastAccessedTime(v string) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetails {
	s.LastAccessedTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetails) SetRAMCode(v string) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetails {
	s.RAMCode = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetails) SetServiceCodes(v []*string) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetails {
	s.ServiceCodes = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetails) Validate() error {
	if s.ActionDetails != nil {
		for _, item := range s.ActionDetails {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ActionSummary != nil {
		if err := s.ActionSummary.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetailsActionDetails struct {
	// The action information of the cloud service.
	//
	// example:
	//
	// oss:GetObject
	ActionName *string `json:"ActionName,omitempty" xml:"ActionName,omitempty"`
	// Indicates whether the action is a privileged action.
	//
	// example:
	//
	// true
	IsPrivilege *bool `json:"IsPrivilege,omitempty" xml:"IsPrivilege,omitempty"`
	// The date and time when the RAM identity last attempted to access the action. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2024-01-10T09:00:00Z
	LastAccessedTime *string `json:"LastAccessedTime,omitempty" xml:"LastAccessedTime,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetailsActionDetails) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetailsActionDetails) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetailsActionDetails) GetActionName() *string {
	return s.ActionName
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetailsActionDetails) GetIsPrivilege() *bool {
	return s.IsPrivilege
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetailsActionDetails) GetLastAccessedTime() *string {
	return s.LastAccessedTime
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetailsActionDetails) SetActionName(v string) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetailsActionDetails {
	s.ActionName = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetailsActionDetails) SetIsPrivilege(v bool) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetailsActionDetails {
	s.IsPrivilege = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetailsActionDetails) SetLastAccessedTime(v string) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetailsActionDetails {
	s.LastAccessedTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetailsActionDetails) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetailsActionSummary struct {
	// The number of actions accessed by the RAM identity under the service within the calculation period.
	//
	// example:
	//
	// 5
	Accessed *int32 `json:"Accessed,omitempty" xml:"Accessed,omitempty"`
	// The operations that the RAM identity can access under this service.
	//
	// example:
	//
	// 20
	Granted *int32 `json:"Granted,omitempty" xml:"Granted,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetailsActionSummary) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetailsActionSummary) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetailsActionSummary) GetAccessed() *int32 {
	return s.Accessed
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetailsActionSummary) GetGranted() *int32 {
	return s.Granted
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetailsActionSummary) SetAccessed(v int32) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetailsActionSummary {
	s.Accessed = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetailsActionSummary) SetGranted(v int32) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetailsActionSummary {
	s.Granted = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceDetailsActionSummary) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceSummary struct {
	// The number of cloud services accessed by the RAM identity within the calculation period.
	//
	// example:
	//
	// 3
	Accessed *int32 `json:"Accessed,omitempty" xml:"Accessed,omitempty"`
	// The number of cloud services accessible to the RAM identity.
	//
	// example:
	//
	// 10
	Granted *int32 `json:"Granted,omitempty" xml:"Granted,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceSummary) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceSummary) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceSummary) GetAccessed() *int32 {
	return s.Accessed
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceSummary) GetGranted() *int32 {
	return s.Granted
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceSummary) SetAccessed(v int32) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceSummary {
	s.Accessed = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceSummary) SetGranted(v int32) *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceSummary {
	s.Granted = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailPrivilegeEscalationUserDetailServiceSummary) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailSuperRoleDetail struct {
	// The identity details.
	IdentityDetail *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailIdentityDetail `json:"IdentityDetail,omitempty" xml:"IdentityDetail,omitempty" type:"Struct"`
	// The list of details about the services accessible to the RAM identity.
	ServiceDetails []*GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetails `json:"ServiceDetails,omitempty" xml:"ServiceDetails,omitempty" type:"Repeated"`
	// The number of services accessible to and accessed by the RAM identity.
	ServiceSummary *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceSummary `json:"ServiceSummary,omitempty" xml:"ServiceSummary,omitempty" type:"Struct"`
}

func (s GetFindingResponseBodyFindingFindingDetailSuperRoleDetail) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailSuperRoleDetail) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetail) GetIdentityDetail() *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailIdentityDetail {
	return s.IdentityDetail
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetail) GetServiceDetails() []*GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetails {
	return s.ServiceDetails
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetail) GetServiceSummary() *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceSummary {
	return s.ServiceSummary
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetail) SetIdentityDetail(v *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailIdentityDetail) *GetFindingResponseBodyFindingFindingDetailSuperRoleDetail {
	s.IdentityDetail = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetail) SetServiceDetails(v []*GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetails) *GetFindingResponseBodyFindingFindingDetailSuperRoleDetail {
	s.ServiceDetails = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetail) SetServiceSummary(v *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceSummary) *GetFindingResponseBodyFindingFindingDetailSuperRoleDetail {
	s.ServiceSummary = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetail) Validate() error {
	if s.IdentityDetail != nil {
		if err := s.IdentityDetail.Validate(); err != nil {
			return err
		}
	}
	if s.ServiceDetails != nil {
		for _, item := range s.ServiceDetails {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ServiceSummary != nil {
		if err := s.ServiceSummary.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFindingResponseBodyFindingFindingDetailSuperRoleDetailIdentityDetail struct {
	// The time when the identity (RAM user or role) was created. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2023-06-01T10:00:00Z
	CreatedTime *string `json:"CreatedTime,omitempty" xml:"CreatedTime,omitempty"`
	// The unique ID of the identity.
	//
	// example:
	//
	// 28877424550****
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The time when the identity was last active. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2024-01-20T15:30:00Z
	LastActiveTime *string `json:"LastActiveTime,omitempty" xml:"LastActiveTime,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailSuperRoleDetailIdentityDetail) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailSuperRoleDetailIdentityDetail) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailIdentityDetail) GetCreatedTime() *string {
	return s.CreatedTime
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailIdentityDetail) GetId() *string {
	return s.Id
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailIdentityDetail) GetLastActiveTime() *string {
	return s.LastActiveTime
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailIdentityDetail) SetCreatedTime(v string) *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailIdentityDetail {
	s.CreatedTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailIdentityDetail) SetId(v string) *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailIdentityDetail {
	s.Id = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailIdentityDetail) SetLastActiveTime(v string) *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailIdentityDetail {
	s.LastActiveTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailIdentityDetail) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetails struct {
	// The list of details about the actions accessible to the RAM identity under the service.
	ActionDetails []*GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetailsActionDetails `json:"ActionDetails,omitempty" xml:"ActionDetails,omitempty" type:"Repeated"`
	// The number of actions accessible to and accessed by the RAM identity under the service.
	ActionSummary *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetailsActionSummary `json:"ActionSummary,omitempty" xml:"ActionSummary,omitempty" type:"Struct"`
	// The date and time when the RAM identity last attempted to access the service. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2024-01-15T12:00:00Z
	LastAccessedTime *string `json:"LastAccessedTime,omitempty" xml:"LastAccessedTime,omitempty"`
	// The RAM code of the cloud service.
	//
	// example:
	//
	// ram
	RAMCode *string `json:"RAMCode,omitempty" xml:"RAMCode,omitempty"`
	// The list of associated cloud service codes.
	ServiceCodes []*string `json:"ServiceCodes,omitempty" xml:"ServiceCodes,omitempty" type:"Repeated"`
}

func (s GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetails) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetails) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetails) GetActionDetails() []*GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetailsActionDetails {
	return s.ActionDetails
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetails) GetActionSummary() *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetailsActionSummary {
	return s.ActionSummary
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetails) GetLastAccessedTime() *string {
	return s.LastAccessedTime
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetails) GetRAMCode() *string {
	return s.RAMCode
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetails) GetServiceCodes() []*string {
	return s.ServiceCodes
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetails) SetActionDetails(v []*GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetailsActionDetails) *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetails {
	s.ActionDetails = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetails) SetActionSummary(v *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetailsActionSummary) *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetails {
	s.ActionSummary = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetails) SetLastAccessedTime(v string) *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetails {
	s.LastAccessedTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetails) SetRAMCode(v string) *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetails {
	s.RAMCode = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetails) SetServiceCodes(v []*string) *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetails {
	s.ServiceCodes = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetails) Validate() error {
	if s.ActionDetails != nil {
		for _, item := range s.ActionDetails {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ActionSummary != nil {
		if err := s.ActionSummary.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetailsActionDetails struct {
	// The action information of the cloud service.
	//
	// example:
	//
	// oss:GetObject
	ActionName *string `json:"ActionName,omitempty" xml:"ActionName,omitempty"`
	// Indicates whether the action is a privileged action.
	//
	// example:
	//
	// true
	IsPrivilege *bool `json:"IsPrivilege,omitempty" xml:"IsPrivilege,omitempty"`
	// The date and time when the RAM identity last attempted to access the action. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2024-01-10T09:00:00Z
	LastAccessedTime *string `json:"LastAccessedTime,omitempty" xml:"LastAccessedTime,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetailsActionDetails) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetailsActionDetails) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetailsActionDetails) GetActionName() *string {
	return s.ActionName
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetailsActionDetails) GetIsPrivilege() *bool {
	return s.IsPrivilege
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetailsActionDetails) GetLastAccessedTime() *string {
	return s.LastAccessedTime
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetailsActionDetails) SetActionName(v string) *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetailsActionDetails {
	s.ActionName = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetailsActionDetails) SetIsPrivilege(v bool) *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetailsActionDetails {
	s.IsPrivilege = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetailsActionDetails) SetLastAccessedTime(v string) *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetailsActionDetails {
	s.LastAccessedTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetailsActionDetails) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetailsActionSummary struct {
	// The number of actions accessed by the RAM identity under the service within the calculation period.
	//
	// example:
	//
	// 5
	Accessed *int32 `json:"Accessed,omitempty" xml:"Accessed,omitempty"`
	// The operations that the RAM identity can access under this service.
	//
	// example:
	//
	// 20
	Granted *int32 `json:"Granted,omitempty" xml:"Granted,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetailsActionSummary) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetailsActionSummary) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetailsActionSummary) GetAccessed() *int32 {
	return s.Accessed
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetailsActionSummary) GetGranted() *int32 {
	return s.Granted
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetailsActionSummary) SetAccessed(v int32) *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetailsActionSummary {
	s.Accessed = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetailsActionSummary) SetGranted(v int32) *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetailsActionSummary {
	s.Granted = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceDetailsActionSummary) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceSummary struct {
	// The number of cloud services accessed by the RAM identity within the calculation period.
	//
	// example:
	//
	// 3
	Accessed *int32 `json:"Accessed,omitempty" xml:"Accessed,omitempty"`
	// The number of cloud services accessible to the RAM identity.
	//
	// example:
	//
	// 10
	Granted *int32 `json:"Granted,omitempty" xml:"Granted,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceSummary) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceSummary) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceSummary) GetAccessed() *int32 {
	return s.Accessed
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceSummary) GetGranted() *int32 {
	return s.Granted
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceSummary) SetAccessed(v int32) *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceSummary {
	s.Accessed = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceSummary) SetGranted(v int32) *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceSummary {
	s.Granted = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperRoleDetailServiceSummary) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailSuperUserDetail struct {
	// The identity details.
	IdentityDetail *GetFindingResponseBodyFindingFindingDetailSuperUserDetailIdentityDetail `json:"IdentityDetail,omitempty" xml:"IdentityDetail,omitempty" type:"Struct"`
	// The list of details about the services accessible to the RAM identity.
	ServiceDetails []*GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetails `json:"ServiceDetails,omitempty" xml:"ServiceDetails,omitempty" type:"Repeated"`
	// The number of services accessible to and accessed by the RAM identity.
	ServiceSummary *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceSummary `json:"ServiceSummary,omitempty" xml:"ServiceSummary,omitempty" type:"Struct"`
}

func (s GetFindingResponseBodyFindingFindingDetailSuperUserDetail) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailSuperUserDetail) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetail) GetIdentityDetail() *GetFindingResponseBodyFindingFindingDetailSuperUserDetailIdentityDetail {
	return s.IdentityDetail
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetail) GetServiceDetails() []*GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetails {
	return s.ServiceDetails
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetail) GetServiceSummary() *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceSummary {
	return s.ServiceSummary
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetail) SetIdentityDetail(v *GetFindingResponseBodyFindingFindingDetailSuperUserDetailIdentityDetail) *GetFindingResponseBodyFindingFindingDetailSuperUserDetail {
	s.IdentityDetail = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetail) SetServiceDetails(v []*GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetails) *GetFindingResponseBodyFindingFindingDetailSuperUserDetail {
	s.ServiceDetails = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetail) SetServiceSummary(v *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceSummary) *GetFindingResponseBodyFindingFindingDetailSuperUserDetail {
	s.ServiceSummary = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetail) Validate() error {
	if s.IdentityDetail != nil {
		if err := s.IdentityDetail.Validate(); err != nil {
			return err
		}
	}
	if s.ServiceDetails != nil {
		for _, item := range s.ServiceDetails {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ServiceSummary != nil {
		if err := s.ServiceSummary.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFindingResponseBodyFindingFindingDetailSuperUserDetailIdentityDetail struct {
	// The time when the identity (RAM user or role) was created. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2023-06-01T10:00:00Z
	CreatedTime *string `json:"CreatedTime,omitempty" xml:"CreatedTime,omitempty"`
	// The unique ID of the identity.
	//
	// example:
	//
	// 28877424550******
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The time when the identity was last active. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2024-01-20T15:30:00Z
	LastActiveTime *string `json:"LastActiveTime,omitempty" xml:"LastActiveTime,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailSuperUserDetailIdentityDetail) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailSuperUserDetailIdentityDetail) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailIdentityDetail) GetCreatedTime() *string {
	return s.CreatedTime
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailIdentityDetail) GetId() *string {
	return s.Id
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailIdentityDetail) GetLastActiveTime() *string {
	return s.LastActiveTime
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailIdentityDetail) SetCreatedTime(v string) *GetFindingResponseBodyFindingFindingDetailSuperUserDetailIdentityDetail {
	s.CreatedTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailIdentityDetail) SetId(v string) *GetFindingResponseBodyFindingFindingDetailSuperUserDetailIdentityDetail {
	s.Id = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailIdentityDetail) SetLastActiveTime(v string) *GetFindingResponseBodyFindingFindingDetailSuperUserDetailIdentityDetail {
	s.LastActiveTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailIdentityDetail) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetails struct {
	// The list of details about the actions accessible to the RAM identity under the service.
	ActionDetails []*GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetailsActionDetails `json:"ActionDetails,omitempty" xml:"ActionDetails,omitempty" type:"Repeated"`
	// The number of actions accessible to and accessed by the RAM identity under the service.
	ActionSummary *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetailsActionSummary `json:"ActionSummary,omitempty" xml:"ActionSummary,omitempty" type:"Struct"`
	// The date and time when the RAM identity last attempted to access the service. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2024-01-15T12:00:00Z
	LastAccessedTime *string `json:"LastAccessedTime,omitempty" xml:"LastAccessedTime,omitempty"`
	// The RAM code of the cloud service.
	//
	// example:
	//
	// ram
	RAMCode *string `json:"RAMCode,omitempty" xml:"RAMCode,omitempty"`
	// The list of associated cloud service codes.
	ServiceCodes []*string `json:"ServiceCodes,omitempty" xml:"ServiceCodes,omitempty" type:"Repeated"`
}

func (s GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetails) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetails) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetails) GetActionDetails() []*GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetailsActionDetails {
	return s.ActionDetails
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetails) GetActionSummary() *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetailsActionSummary {
	return s.ActionSummary
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetails) GetLastAccessedTime() *string {
	return s.LastAccessedTime
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetails) GetRAMCode() *string {
	return s.RAMCode
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetails) GetServiceCodes() []*string {
	return s.ServiceCodes
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetails) SetActionDetails(v []*GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetailsActionDetails) *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetails {
	s.ActionDetails = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetails) SetActionSummary(v *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetailsActionSummary) *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetails {
	s.ActionSummary = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetails) SetLastAccessedTime(v string) *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetails {
	s.LastAccessedTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetails) SetRAMCode(v string) *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetails {
	s.RAMCode = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetails) SetServiceCodes(v []*string) *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetails {
	s.ServiceCodes = v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetails) Validate() error {
	if s.ActionDetails != nil {
		for _, item := range s.ActionDetails {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ActionSummary != nil {
		if err := s.ActionSummary.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetailsActionDetails struct {
	// The action information of the cloud service.
	//
	// example:
	//
	// oss:GetObject
	ActionName *string `json:"ActionName,omitempty" xml:"ActionName,omitempty"`
	// Indicates whether the action is a privileged action.
	//
	// example:
	//
	// true
	IsPrivilege *bool `json:"IsPrivilege,omitempty" xml:"IsPrivilege,omitempty"`
	// The date and time when the RAM identity last attempted to access the action. The time is in ISO 8601 format and the UTC time zone.
	//
	// example:
	//
	// 2024-01-10T09:00:00Z
	LastAccessedTime *string `json:"LastAccessedTime,omitempty" xml:"LastAccessedTime,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetailsActionDetails) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetailsActionDetails) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetailsActionDetails) GetActionName() *string {
	return s.ActionName
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetailsActionDetails) GetIsPrivilege() *bool {
	return s.IsPrivilege
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetailsActionDetails) GetLastAccessedTime() *string {
	return s.LastAccessedTime
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetailsActionDetails) SetActionName(v string) *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetailsActionDetails {
	s.ActionName = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetailsActionDetails) SetIsPrivilege(v bool) *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetailsActionDetails {
	s.IsPrivilege = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetailsActionDetails) SetLastAccessedTime(v string) *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetailsActionDetails {
	s.LastAccessedTime = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetailsActionDetails) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetailsActionSummary struct {
	// The number of actions accessed by the RAM identity under the service within the calculation period.
	//
	// example:
	//
	// 5
	Accessed *int32 `json:"Accessed,omitempty" xml:"Accessed,omitempty"`
	// The operations that the RAM identity can access under this service.
	//
	// example:
	//
	// 20
	Granted *int32 `json:"Granted,omitempty" xml:"Granted,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetailsActionSummary) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetailsActionSummary) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetailsActionSummary) GetAccessed() *int32 {
	return s.Accessed
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetailsActionSummary) GetGranted() *int32 {
	return s.Granted
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetailsActionSummary) SetAccessed(v int32) *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetailsActionSummary {
	s.Accessed = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetailsActionSummary) SetGranted(v int32) *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetailsActionSummary {
	s.Granted = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceDetailsActionSummary) Validate() error {
	return dara.Validate(s)
}

type GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceSummary struct {
	// The number of cloud services accessed by the RAM identity within the calculation period.
	//
	// example:
	//
	// 3
	Accessed *int32 `json:"Accessed,omitempty" xml:"Accessed,omitempty"`
	// The number of cloud services accessible to the RAM identity.
	//
	// example:
	//
	// 10
	Granted *int32 `json:"Granted,omitempty" xml:"Granted,omitempty"`
}

func (s GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceSummary) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceSummary) GoString() string {
	return s.String()
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceSummary) GetAccessed() *int32 {
	return s.Accessed
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceSummary) GetGranted() *int32 {
	return s.Granted
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceSummary) SetAccessed(v int32) *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceSummary {
	s.Accessed = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceSummary) SetGranted(v int32) *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceSummary {
	s.Granted = &v
	return s
}

func (s *GetFindingResponseBodyFindingFindingDetailSuperUserDetailServiceSummary) Validate() error {
	return dara.Validate(s)
}
