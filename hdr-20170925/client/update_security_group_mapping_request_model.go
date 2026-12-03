// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSecurityGroupMappingRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAutoCreateSecurityGroup(v bool) *UpdateSecurityGroupMappingRequest
	GetAutoCreateSecurityGroup() *bool
	SetAutoSyncRule(v bool) *UpdateSecurityGroupMappingRequest
	GetAutoSyncRule() *bool
	SetCreateSecurityGroupName(v string) *UpdateSecurityGroupMappingRequest
	GetCreateSecurityGroupName() *string
	SetDrInfrastructureId(v string) *UpdateSecurityGroupMappingRequest
	GetDrInfrastructureId() *string
	SetPrimarySecurityGroupId(v string) *UpdateSecurityGroupMappingRequest
	GetPrimarySecurityGroupId() *string
	SetProductInfrastructureId(v string) *UpdateSecurityGroupMappingRequest
	GetProductInfrastructureId() *string
	SetSecondarySecurityGroupId(v string) *UpdateSecurityGroupMappingRequest
	GetSecondarySecurityGroupId() *string
	SetSecurityGroupMappingId(v string) *UpdateSecurityGroupMappingRequest
	GetSecurityGroupMappingId() *string
	SetSitePairId(v string) *UpdateSecurityGroupMappingRequest
	GetSitePairId() *string
	SetSiteScopeType(v string) *UpdateSecurityGroupMappingRequest
	GetSiteScopeType() *string
}

type UpdateSecurityGroupMappingRequest struct {
	// Specifies whether to create the disaster recovery site security group by copying the production site security group.
	AutoCreateSecurityGroup *bool `json:"AutoCreateSecurityGroup,omitempty" xml:"AutoCreateSecurityGroup,omitempty"`
	// Specifies whether to automatically synchronize security group rules. If set to true, changes to the rules at the production site are automatically synchronized to the disaster recovery site. Only synchronization from the production site to the disaster recovery site is supported.
	AutoSyncRule *bool `json:"AutoSyncRule,omitempty" xml:"AutoSyncRule,omitempty"`
	// The name specified during the automatic creation of the disaster recovery site security group. If not specified, the name of the production site security group is used.
	//
	// example:
	//
	// newSG
	CreateSecurityGroupName *string `json:"CreateSecurityGroupName,omitempty" xml:"CreateSecurityGroupName,omitempty"`
	// The ID of the disaster recovery site infrastructure. Used for non-cloud disaster recovery.
	//
	// example:
	//
	// is-0005jzh1nb1tnjhhjnt1
	DrInfrastructureId *string `json:"DrInfrastructureId,omitempty" xml:"DrInfrastructureId,omitempty"`
	// The ID of the production site security group.
	//
	// This parameter is required.
	//
	// example:
	//
	// sg-bp11lb79hvf513bp9z
	PrimarySecurityGroupId *string `json:"PrimarySecurityGroupId,omitempty" xml:"PrimarySecurityGroupId,omitempty"`
	// The ID of the production site infrastructure. Used for non-cloud disaster recovery.
	//
	// example:
	//
	// is-000ycsaug4umgcaacgmu
	ProductInfrastructureId *string `json:"ProductInfrastructureId,omitempty" xml:"ProductInfrastructureId,omitempty"`
	// The ID of the disaster recovery site security group.
	//
	// example:
	//
	// sg-j6ccwmiks6qgcem0ka
	SecondarySecurityGroupId *string `json:"SecondarySecurityGroupId,omitempty" xml:"SecondarySecurityGroupId,omitempty"`
	// The ID of the security group mapping.
	//
	// This parameter is required.
	//
	// example:
	//
	// nm-000s6m4oayoga6446ago
	SecurityGroupMappingId *string `json:"SecurityGroupMappingId,omitempty" xml:"SecurityGroupMappingId,omitempty"`
	// The ID of the site pair.
	//
	// This parameter is required.
	//
	// example:
	//
	// s-0007l1j3pd3vpljjlpv3
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
	// The resource mapping type. Valid values:
	//
	// - DR: production to disaster recovery
	//
	// - DRILL: production to drill
	//
	// - PRODUCT: non-cloud to Alibaba Cloud
	//
	// Default value: DR.
	//
	// example:
	//
	// DR
	SiteScopeType *string `json:"SiteScopeType,omitempty" xml:"SiteScopeType,omitempty"`
}

func (s UpdateSecurityGroupMappingRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateSecurityGroupMappingRequest) GoString() string {
	return s.String()
}

func (s *UpdateSecurityGroupMappingRequest) GetAutoCreateSecurityGroup() *bool {
	return s.AutoCreateSecurityGroup
}

func (s *UpdateSecurityGroupMappingRequest) GetAutoSyncRule() *bool {
	return s.AutoSyncRule
}

func (s *UpdateSecurityGroupMappingRequest) GetCreateSecurityGroupName() *string {
	return s.CreateSecurityGroupName
}

func (s *UpdateSecurityGroupMappingRequest) GetDrInfrastructureId() *string {
	return s.DrInfrastructureId
}

func (s *UpdateSecurityGroupMappingRequest) GetPrimarySecurityGroupId() *string {
	return s.PrimarySecurityGroupId
}

func (s *UpdateSecurityGroupMappingRequest) GetProductInfrastructureId() *string {
	return s.ProductInfrastructureId
}

func (s *UpdateSecurityGroupMappingRequest) GetSecondarySecurityGroupId() *string {
	return s.SecondarySecurityGroupId
}

func (s *UpdateSecurityGroupMappingRequest) GetSecurityGroupMappingId() *string {
	return s.SecurityGroupMappingId
}

func (s *UpdateSecurityGroupMappingRequest) GetSitePairId() *string {
	return s.SitePairId
}

func (s *UpdateSecurityGroupMappingRequest) GetSiteScopeType() *string {
	return s.SiteScopeType
}

func (s *UpdateSecurityGroupMappingRequest) SetAutoCreateSecurityGroup(v bool) *UpdateSecurityGroupMappingRequest {
	s.AutoCreateSecurityGroup = &v
	return s
}

func (s *UpdateSecurityGroupMappingRequest) SetAutoSyncRule(v bool) *UpdateSecurityGroupMappingRequest {
	s.AutoSyncRule = &v
	return s
}

func (s *UpdateSecurityGroupMappingRequest) SetCreateSecurityGroupName(v string) *UpdateSecurityGroupMappingRequest {
	s.CreateSecurityGroupName = &v
	return s
}

func (s *UpdateSecurityGroupMappingRequest) SetDrInfrastructureId(v string) *UpdateSecurityGroupMappingRequest {
	s.DrInfrastructureId = &v
	return s
}

func (s *UpdateSecurityGroupMappingRequest) SetPrimarySecurityGroupId(v string) *UpdateSecurityGroupMappingRequest {
	s.PrimarySecurityGroupId = &v
	return s
}

func (s *UpdateSecurityGroupMappingRequest) SetProductInfrastructureId(v string) *UpdateSecurityGroupMappingRequest {
	s.ProductInfrastructureId = &v
	return s
}

func (s *UpdateSecurityGroupMappingRequest) SetSecondarySecurityGroupId(v string) *UpdateSecurityGroupMappingRequest {
	s.SecondarySecurityGroupId = &v
	return s
}

func (s *UpdateSecurityGroupMappingRequest) SetSecurityGroupMappingId(v string) *UpdateSecurityGroupMappingRequest {
	s.SecurityGroupMappingId = &v
	return s
}

func (s *UpdateSecurityGroupMappingRequest) SetSitePairId(v string) *UpdateSecurityGroupMappingRequest {
	s.SitePairId = &v
	return s
}

func (s *UpdateSecurityGroupMappingRequest) SetSiteScopeType(v string) *UpdateSecurityGroupMappingRequest {
	s.SiteScopeType = &v
	return s
}

func (s *UpdateSecurityGroupMappingRequest) Validate() error {
	return dara.Validate(s)
}
