// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateCaasmAssetStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessSystem(v string) *UpdateCaasmAssetStatusRequest
	GetBusinessSystem() *string
	SetCategory(v int32) *UpdateCaasmAssetStatusRequest
	GetCategory() *int32
	SetCriteria(v string) *UpdateCaasmAssetStatusRequest
	GetCriteria() *string
	SetExclusionReason(v string) *UpdateCaasmAssetStatusRequest
	GetExclusionReason() *string
	SetHandleRelated(v bool) *UpdateCaasmAssetStatusRequest
	GetHandleRelated() *bool
	SetIdList(v []*int64) *UpdateCaasmAssetStatusRequest
	GetIdList() []*int64
	SetLang(v string) *UpdateCaasmAssetStatusRequest
	GetLang() *string
	SetOwnerDepartment(v string) *UpdateCaasmAssetStatusRequest
	GetOwnerDepartment() *string
	SetRelatedIpAssetIdList(v []*int64) *UpdateCaasmAssetStatusRequest
	GetRelatedIpAssetIdList() []*int64
	SetStatus(v string) *UpdateCaasmAssetStatusRequest
	GetStatus() *string
}

type UpdateCaasmAssetStatusRequest struct {
	// The name of the business system to which the asset belongs. This parameter takes effect only for domain names (Category=0). Maximum length: 256 characters. If you do not specify this parameter, the value is not modified. If you specify an empty string, the value is cleared.
	//
	// example:
	//
	// E-commerce business system
	BusinessSystem *string `json:"BusinessSystem,omitempty" xml:"BusinessSystem,omitempty"`
	// The asset category. This parameter is required. Valid values:
	//
	// - **0**: domain name.
	//
	// - **1**: IP address.
	//
	// - **2**: certificate.
	//
	// If you specify other values, an invalid parameter error is returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	Category *int32 `json:"Category,omitempty" xml:"Category,omitempty"`
	// The filter condition. The value is a JSON array string in the format of [{"name":"filter key","logicalExp":"AND or OR","value":"filter value"}]. Filter keys include rootDomain, subDomain, relatedIp, ip, port, status, license, createTime, expireTime, and tagIdList. The default value of logicalExp is OR. An empty array **[]*	- indicates that all matching assets of the current tenant are selected. This parameter is ignored if IdList is specified. Batch status changes filtered by tag (tagIdList) are not supported.
	//
	// example:
	//
	// []
	Criteria *string `json:"Criteria,omitempty" xml:"Criteria,omitempty"`
	// The description of the exclusion reason. This parameter takes effect only for domain names (Category=0) and is required when you set the asset to an excluded status such as IGNORED or NOT_OWNED. Maximum length: 256 characters. If you do not specify this parameter, the value is not modified. If you specify an empty string, the value is cleared.
	//
	// example:
	//
	// Third-party hosted domain name, not owned by the company
	ExclusionReason *string `json:"ExclusionReason,omitempty" xml:"ExclusionReason,omitempty"`
	// Specifies whether to handle associated assets in a coordinated manner. Default value: false. Domain names are handled along with their associated IP addresses. IP addresses are handled along with their associated domain names. Certificates are handled along with their associated domain names. Coordinated handling is not performed for domain names whose Status is IGNORED or NOT_OWNED. If RelatedIpAssetIdList is explicitly specified, the coordinated handling is performed based on the exact selection.
	HandleRelated *bool `json:"HandleRelated,omitempty" xml:"HandleRelated,omitempty"`
	// The list of asset record IDs to be processed. A maximum of 100 IDs are supported. If IdList is specified, the Criteria filter condition is ignored. If IdList is not specified, assets are selected based on Criteria. Batch processing automatically skips assets from cloud synchronization sources.
	IdList []*int64 `json:"IdList,omitempty" xml:"IdList,omitempty" type:"Repeated"`
	// The language of the asset profile report that is asynchronously generated after the ownership is submitted. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// If you do not specify this parameter, the user\"s preferred language is used.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The name of the department to which the asset belongs. This parameter takes effect only for domain names (Category=0). Maximum length: 256 characters. If you do not specify this parameter, the value is not modified. If you specify an empty string, the value is cleared.
	//
	// example:
	//
	// Security O&M Department
	OwnerDepartment *string `json:"OwnerDepartment,omitempty" xml:"OwnerDepartment,omitempty"`
	// The list of associated IP asset IDs whose ownership needs to be synchronously updated. A maximum of 100 IDs are supported. This parameter is supported only for single domain name operations. You must specify Status and exactly one domain name in IdList. You can only select IP assets that are directly resolved from the domain name. An empty array indicates that no associated assets are synchronously processed. If you do not specify this parameter and HandleRelated is set to true, all recommended IP addresses are synchronously processed.
	RelatedIpAssetIdList []*int64 `json:"RelatedIpAssetIdList,omitempty" xml:"RelatedIpAssetIdList,omitempty" type:"Repeated"`
	// The target asset status. Valid values:
	//
	// - **ASSIGNED**: assigned. The Attack Surface Management feature must be enabled. Otherwise, an unsupported operation error is returned.
	//
	// - **UNCONFIRMED**: unconfirmed.
	//
	// - **UNDER_INVESTIGATION**: under investigation.
	//
	// - **IGNORED**: ignored.
	//
	// - **NOT_OWNED**: not owned by the company. This value is supported only for domain names (Category=0).
	//
	// When the status is IGNORED or NOT_OWNED, the ownership of associated IP addresses is not synchronously modified. For domain names, you can leave Status empty to update only the ownership information.
	//
	// example:
	//
	// ASSIGNED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s UpdateCaasmAssetStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateCaasmAssetStatusRequest) GoString() string {
	return s.String()
}

func (s *UpdateCaasmAssetStatusRequest) GetBusinessSystem() *string {
	return s.BusinessSystem
}

func (s *UpdateCaasmAssetStatusRequest) GetCategory() *int32 {
	return s.Category
}

func (s *UpdateCaasmAssetStatusRequest) GetCriteria() *string {
	return s.Criteria
}

func (s *UpdateCaasmAssetStatusRequest) GetExclusionReason() *string {
	return s.ExclusionReason
}

func (s *UpdateCaasmAssetStatusRequest) GetHandleRelated() *bool {
	return s.HandleRelated
}

func (s *UpdateCaasmAssetStatusRequest) GetIdList() []*int64 {
	return s.IdList
}

func (s *UpdateCaasmAssetStatusRequest) GetLang() *string {
	return s.Lang
}

func (s *UpdateCaasmAssetStatusRequest) GetOwnerDepartment() *string {
	return s.OwnerDepartment
}

func (s *UpdateCaasmAssetStatusRequest) GetRelatedIpAssetIdList() []*int64 {
	return s.RelatedIpAssetIdList
}

func (s *UpdateCaasmAssetStatusRequest) GetStatus() *string {
	return s.Status
}

func (s *UpdateCaasmAssetStatusRequest) SetBusinessSystem(v string) *UpdateCaasmAssetStatusRequest {
	s.BusinessSystem = &v
	return s
}

func (s *UpdateCaasmAssetStatusRequest) SetCategory(v int32) *UpdateCaasmAssetStatusRequest {
	s.Category = &v
	return s
}

func (s *UpdateCaasmAssetStatusRequest) SetCriteria(v string) *UpdateCaasmAssetStatusRequest {
	s.Criteria = &v
	return s
}

func (s *UpdateCaasmAssetStatusRequest) SetExclusionReason(v string) *UpdateCaasmAssetStatusRequest {
	s.ExclusionReason = &v
	return s
}

func (s *UpdateCaasmAssetStatusRequest) SetHandleRelated(v bool) *UpdateCaasmAssetStatusRequest {
	s.HandleRelated = &v
	return s
}

func (s *UpdateCaasmAssetStatusRequest) SetIdList(v []*int64) *UpdateCaasmAssetStatusRequest {
	s.IdList = v
	return s
}

func (s *UpdateCaasmAssetStatusRequest) SetLang(v string) *UpdateCaasmAssetStatusRequest {
	s.Lang = &v
	return s
}

func (s *UpdateCaasmAssetStatusRequest) SetOwnerDepartment(v string) *UpdateCaasmAssetStatusRequest {
	s.OwnerDepartment = &v
	return s
}

func (s *UpdateCaasmAssetStatusRequest) SetRelatedIpAssetIdList(v []*int64) *UpdateCaasmAssetStatusRequest {
	s.RelatedIpAssetIdList = v
	return s
}

func (s *UpdateCaasmAssetStatusRequest) SetStatus(v string) *UpdateCaasmAssetStatusRequest {
	s.Status = &v
	return s
}

func (s *UpdateCaasmAssetStatusRequest) Validate() error {
	return dara.Validate(s)
}
