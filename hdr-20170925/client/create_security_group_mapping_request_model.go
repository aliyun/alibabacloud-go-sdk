// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSecurityGroupMappingRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAutoCreateSecurityGroup(v bool) *CreateSecurityGroupMappingRequest
	GetAutoCreateSecurityGroup() *bool
	SetAutoSyncRule(v bool) *CreateSecurityGroupMappingRequest
	GetAutoSyncRule() *bool
	SetCreateSecurityGroupName(v string) *CreateSecurityGroupMappingRequest
	GetCreateSecurityGroupName() *string
	SetPrimaryInfrastructureId(v string) *CreateSecurityGroupMappingRequest
	GetPrimaryInfrastructureId() *string
	SetPrimarySecurityGroupId(v string) *CreateSecurityGroupMappingRequest
	GetPrimarySecurityGroupId() *string
	SetSecondaryInfrastructureId(v string) *CreateSecurityGroupMappingRequest
	GetSecondaryInfrastructureId() *string
	SetSecondarySecurityGroupId(v string) *CreateSecurityGroupMappingRequest
	GetSecondarySecurityGroupId() *string
	SetSitePairId(v string) *CreateSecurityGroupMappingRequest
	GetSitePairId() *string
	SetSiteScopeType(v string) *CreateSecurityGroupMappingRequest
	GetSiteScopeType() *string
	SetZoneMappingId(v string) *CreateSecurityGroupMappingRequest
	GetZoneMappingId() *string
}

type CreateSecurityGroupMappingRequest struct {
	// Specifies whether to create a secondary site security group by copying the primary site security group.
	AutoCreateSecurityGroup *bool `json:"AutoCreateSecurityGroup,omitempty" xml:"AutoCreateSecurityGroup,omitempty"`
	// Specifies whether to automatically synchronize security group rules. If set to true, changes to the primary site rules are automatically synchronized to the secondary site. Only synchronization from the primary site to the secondary site is supported.
	AutoSyncRule *bool `json:"AutoSyncRule,omitempty" xml:"AutoSyncRule,omitempty"`
	// The name specified for automatic creation of the secondary site security group. If not specified, the name of the primary site security group is used.
	//
	// example:
	//
	// newSG
	CreateSecurityGroupName *string `json:"CreateSecurityGroupName,omitempty" xml:"CreateSecurityGroupName,omitempty"`
	// The ID of the primary site infrastructure. Used for non-cloud disaster recovery.
	//
	// example:
	//
	// is-000ycsaug4umgcaacgmu
	PrimaryInfrastructureId *string `json:"PrimaryInfrastructureId,omitempty" xml:"PrimaryInfrastructureId,omitempty"`
	// The ID of the primary site security group.
	//
	// This parameter is required.
	//
	// example:
	//
	// sg-bp11lb79hvf513bp9z
	PrimarySecurityGroupId *string `json:"PrimarySecurityGroupId,omitempty" xml:"PrimarySecurityGroupId,omitempty"`
	// The ID of the secondary site infrastructure. Used for non-cloud disaster recovery.
	//
	// example:
	//
	// is-0005jzh1nb1tnjhhjnt1
	SecondaryInfrastructureId *string `json:"SecondaryInfrastructureId,omitempty" xml:"SecondaryInfrastructureId,omitempty"`
	// The ID of the secondary site security group.
	//
	// example:
	//
	// sg-j6ccwmiks6qgcem0ka
	SecondarySecurityGroupId *string `json:"SecondarySecurityGroupId,omitempty" xml:"SecondarySecurityGroupId,omitempty"`
	// The site pair ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// s-0007l1j3pd3vpljjlpv3
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
	// The resource mapping type. Valid values: DR for primary to secondary, DRILL for primary to drill, and PRODUCT for non-cloud to Alibaba Cloud. Default value: DR.
	//
	// example:
	//
	// DR
	SiteScopeType *string `json:"SiteScopeType,omitempty" xml:"SiteScopeType,omitempty"`
	// The zone mapping ID.
	//
	// example:
	//
	// zm-000zdtbvh5vnhdbbdhnv
	ZoneMappingId *string `json:"ZoneMappingId,omitempty" xml:"ZoneMappingId,omitempty"`
}

func (s CreateSecurityGroupMappingRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateSecurityGroupMappingRequest) GoString() string {
	return s.String()
}

func (s *CreateSecurityGroupMappingRequest) GetAutoCreateSecurityGroup() *bool {
	return s.AutoCreateSecurityGroup
}

func (s *CreateSecurityGroupMappingRequest) GetAutoSyncRule() *bool {
	return s.AutoSyncRule
}

func (s *CreateSecurityGroupMappingRequest) GetCreateSecurityGroupName() *string {
	return s.CreateSecurityGroupName
}

func (s *CreateSecurityGroupMappingRequest) GetPrimaryInfrastructureId() *string {
	return s.PrimaryInfrastructureId
}

func (s *CreateSecurityGroupMappingRequest) GetPrimarySecurityGroupId() *string {
	return s.PrimarySecurityGroupId
}

func (s *CreateSecurityGroupMappingRequest) GetSecondaryInfrastructureId() *string {
	return s.SecondaryInfrastructureId
}

func (s *CreateSecurityGroupMappingRequest) GetSecondarySecurityGroupId() *string {
	return s.SecondarySecurityGroupId
}

func (s *CreateSecurityGroupMappingRequest) GetSitePairId() *string {
	return s.SitePairId
}

func (s *CreateSecurityGroupMappingRequest) GetSiteScopeType() *string {
	return s.SiteScopeType
}

func (s *CreateSecurityGroupMappingRequest) GetZoneMappingId() *string {
	return s.ZoneMappingId
}

func (s *CreateSecurityGroupMappingRequest) SetAutoCreateSecurityGroup(v bool) *CreateSecurityGroupMappingRequest {
	s.AutoCreateSecurityGroup = &v
	return s
}

func (s *CreateSecurityGroupMappingRequest) SetAutoSyncRule(v bool) *CreateSecurityGroupMappingRequest {
	s.AutoSyncRule = &v
	return s
}

func (s *CreateSecurityGroupMappingRequest) SetCreateSecurityGroupName(v string) *CreateSecurityGroupMappingRequest {
	s.CreateSecurityGroupName = &v
	return s
}

func (s *CreateSecurityGroupMappingRequest) SetPrimaryInfrastructureId(v string) *CreateSecurityGroupMappingRequest {
	s.PrimaryInfrastructureId = &v
	return s
}

func (s *CreateSecurityGroupMappingRequest) SetPrimarySecurityGroupId(v string) *CreateSecurityGroupMappingRequest {
	s.PrimarySecurityGroupId = &v
	return s
}

func (s *CreateSecurityGroupMappingRequest) SetSecondaryInfrastructureId(v string) *CreateSecurityGroupMappingRequest {
	s.SecondaryInfrastructureId = &v
	return s
}

func (s *CreateSecurityGroupMappingRequest) SetSecondarySecurityGroupId(v string) *CreateSecurityGroupMappingRequest {
	s.SecondarySecurityGroupId = &v
	return s
}

func (s *CreateSecurityGroupMappingRequest) SetSitePairId(v string) *CreateSecurityGroupMappingRequest {
	s.SitePairId = &v
	return s
}

func (s *CreateSecurityGroupMappingRequest) SetSiteScopeType(v string) *CreateSecurityGroupMappingRequest {
	s.SiteScopeType = &v
	return s
}

func (s *CreateSecurityGroupMappingRequest) SetZoneMappingId(v string) *CreateSecurityGroupMappingRequest {
	s.ZoneMappingId = &v
	return s
}

func (s *CreateSecurityGroupMappingRequest) Validate() error {
	return dara.Validate(s)
}
