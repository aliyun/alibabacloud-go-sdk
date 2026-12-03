// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDrSitePairRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAutoCreateDrVpc(v bool) *CreateDrSitePairRequest
	GetAutoCreateDrVpc() *bool
	SetPrimarySiteCloudId(v string) *CreateDrSitePairRequest
	GetPrimarySiteCloudId() *string
	SetPrimarySiteName(v string) *CreateDrSitePairRequest
	GetPrimarySiteName() *string
	SetPrimarySiteRegionId(v string) *CreateDrSitePairRequest
	GetPrimarySiteRegionId() *string
	SetPrimarySiteType(v string) *CreateDrSitePairRequest
	GetPrimarySiteType() *string
	SetPrimarySiteVpcId(v string) *CreateDrSitePairRequest
	GetPrimarySiteVpcId() *string
	SetPrimarySiteZoneId(v string) *CreateDrSitePairRequest
	GetPrimarySiteZoneId() *string
	SetReplicationType(v string) *CreateDrSitePairRequest
	GetReplicationType() *string
	SetSecondarySiteCloudId(v string) *CreateDrSitePairRequest
	GetSecondarySiteCloudId() *string
	SetSecondarySiteName(v string) *CreateDrSitePairRequest
	GetSecondarySiteName() *string
	SetSecondarySiteRegionId(v string) *CreateDrSitePairRequest
	GetSecondarySiteRegionId() *string
	SetSecondarySiteType(v string) *CreateDrSitePairRequest
	GetSecondarySiteType() *string
	SetSecondarySiteVpcId(v string) *CreateDrSitePairRequest
	GetSecondarySiteVpcId() *string
	SetSecondarySiteZoneId(v string) *CreateDrSitePairRequest
	GetSecondarySiteZoneId() *string
	SetSitePairType(v string) *CreateDrSitePairRequest
	GetSitePairType() *string
}

type CreateDrSitePairRequest struct {
	// Specifies whether to automatically create a VPC. This feature is not yet available.
	AutoCreateDrVpc *bool `json:"AutoCreateDrVpc,omitempty" xml:"AutoCreateDrVpc,omitempty"`
	// The ID of the primary cloud.
	//
	// example:
	//
	// uniq
	PrimarySiteCloudId *string `json:"PrimarySiteCloudId,omitempty" xml:"PrimarySiteCloudId,omitempty"`
	// The name of the primary site.
	//
	// This parameter is required.
	//
	// example:
	//
	// Product
	PrimarySiteName *string `json:"PrimarySiteName,omitempty" xml:"PrimarySiteName,omitempty"`
	// The region of the primary site.
	//
	// example:
	//
	// cn-hangzhou
	PrimarySiteRegionId *string `json:"PrimarySiteRegionId,omitempty" xml:"PrimarySiteRegionId,omitempty"`
	// The type of the primary site. Valid values:
	//
	// - cloud: Cloud.
	//
	// - on_premise: On-premises data center.
	//
	// This parameter is required.
	//
	// example:
	//
	// cloud
	PrimarySiteType *string `json:"PrimarySiteType,omitempty" xml:"PrimarySiteType,omitempty"`
	// The VPC ID of the primary site.
	//
	// example:
	//
	// vpc-bp1yi846esc2y08m6ws
	PrimarySiteVpcId *string `json:"PrimarySiteVpcId,omitempty" xml:"PrimarySiteVpcId,omitempty"`
	// The zone ID of the primary site.
	//
	// example:
	//
	// cn-hangzhou-h
	PrimarySiteZoneId *string `json:"PrimarySiteZoneId,omitempty" xml:"PrimarySiteZoneId,omitempty"`
	// The replication technology type. Valid values:
	//
	// - hdr_ebs: Cloud disk asynchronous replication disaster recovery.
	//
	// - hdr_cdp: Continuous replication disaster recovery.
	//
	// This parameter is required.
	//
	// example:
	//
	// hdr_ebs
	ReplicationType *string `json:"ReplicationType,omitempty" xml:"ReplicationType,omitempty"`
	// The ID of the secondary cloud.
	//
	// example:
	//
	// uniq
	SecondarySiteCloudId *string `json:"SecondarySiteCloudId,omitempty" xml:"SecondarySiteCloudId,omitempty"`
	// The name of the secondary site.
	//
	// This parameter is required.
	//
	// example:
	//
	// DR
	SecondarySiteName *string `json:"SecondarySiteName,omitempty" xml:"SecondarySiteName,omitempty"`
	// The region of the secondary site.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-shanghai
	SecondarySiteRegionId *string `json:"SecondarySiteRegionId,omitempty" xml:"SecondarySiteRegionId,omitempty"`
	// The type of the secondary site. Valid values:
	//
	// - cloud: Cloud.
	//
	// - on_premise: On-premises data center.
	//
	// example:
	//
	// cloud
	SecondarySiteType *string `json:"SecondarySiteType,omitempty" xml:"SecondarySiteType,omitempty"`
	// The VPC ID of the secondary site.
	//
	// example:
	//
	// vpc-j6c9tjfhp3nd9bjxh73
	SecondarySiteVpcId *string `json:"SecondarySiteVpcId,omitempty" xml:"SecondarySiteVpcId,omitempty"`
	// The zone ID of the secondary site.
	//
	// example:
	//
	// cn-shanghai-b
	SecondarySiteZoneId *string `json:"SecondarySiteZoneId,omitempty" xml:"SecondarySiteZoneId,omitempty"`
	// The disaster recovery type. Valid values:
	//
	// - zone2zone: Cross-zone disaster recovery.
	//
	// - cloud2cloud: Cross-region disaster recovery.
	//
	// - cross2cloud: Cross-cloud disaster recovery.
	//
	// - onpremise2cloud: On-premises to Alibaba Cloud disaster recovery.
	//
	// This parameter is required.
	//
	// example:
	//
	// zone2zone
	SitePairType *string `json:"SitePairType,omitempty" xml:"SitePairType,omitempty"`
}

func (s CreateDrSitePairRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDrSitePairRequest) GoString() string {
	return s.String()
}

func (s *CreateDrSitePairRequest) GetAutoCreateDrVpc() *bool {
	return s.AutoCreateDrVpc
}

func (s *CreateDrSitePairRequest) GetPrimarySiteCloudId() *string {
	return s.PrimarySiteCloudId
}

func (s *CreateDrSitePairRequest) GetPrimarySiteName() *string {
	return s.PrimarySiteName
}

func (s *CreateDrSitePairRequest) GetPrimarySiteRegionId() *string {
	return s.PrimarySiteRegionId
}

func (s *CreateDrSitePairRequest) GetPrimarySiteType() *string {
	return s.PrimarySiteType
}

func (s *CreateDrSitePairRequest) GetPrimarySiteVpcId() *string {
	return s.PrimarySiteVpcId
}

func (s *CreateDrSitePairRequest) GetPrimarySiteZoneId() *string {
	return s.PrimarySiteZoneId
}

func (s *CreateDrSitePairRequest) GetReplicationType() *string {
	return s.ReplicationType
}

func (s *CreateDrSitePairRequest) GetSecondarySiteCloudId() *string {
	return s.SecondarySiteCloudId
}

func (s *CreateDrSitePairRequest) GetSecondarySiteName() *string {
	return s.SecondarySiteName
}

func (s *CreateDrSitePairRequest) GetSecondarySiteRegionId() *string {
	return s.SecondarySiteRegionId
}

func (s *CreateDrSitePairRequest) GetSecondarySiteType() *string {
	return s.SecondarySiteType
}

func (s *CreateDrSitePairRequest) GetSecondarySiteVpcId() *string {
	return s.SecondarySiteVpcId
}

func (s *CreateDrSitePairRequest) GetSecondarySiteZoneId() *string {
	return s.SecondarySiteZoneId
}

func (s *CreateDrSitePairRequest) GetSitePairType() *string {
	return s.SitePairType
}

func (s *CreateDrSitePairRequest) SetAutoCreateDrVpc(v bool) *CreateDrSitePairRequest {
	s.AutoCreateDrVpc = &v
	return s
}

func (s *CreateDrSitePairRequest) SetPrimarySiteCloudId(v string) *CreateDrSitePairRequest {
	s.PrimarySiteCloudId = &v
	return s
}

func (s *CreateDrSitePairRequest) SetPrimarySiteName(v string) *CreateDrSitePairRequest {
	s.PrimarySiteName = &v
	return s
}

func (s *CreateDrSitePairRequest) SetPrimarySiteRegionId(v string) *CreateDrSitePairRequest {
	s.PrimarySiteRegionId = &v
	return s
}

func (s *CreateDrSitePairRequest) SetPrimarySiteType(v string) *CreateDrSitePairRequest {
	s.PrimarySiteType = &v
	return s
}

func (s *CreateDrSitePairRequest) SetPrimarySiteVpcId(v string) *CreateDrSitePairRequest {
	s.PrimarySiteVpcId = &v
	return s
}

func (s *CreateDrSitePairRequest) SetPrimarySiteZoneId(v string) *CreateDrSitePairRequest {
	s.PrimarySiteZoneId = &v
	return s
}

func (s *CreateDrSitePairRequest) SetReplicationType(v string) *CreateDrSitePairRequest {
	s.ReplicationType = &v
	return s
}

func (s *CreateDrSitePairRequest) SetSecondarySiteCloudId(v string) *CreateDrSitePairRequest {
	s.SecondarySiteCloudId = &v
	return s
}

func (s *CreateDrSitePairRequest) SetSecondarySiteName(v string) *CreateDrSitePairRequest {
	s.SecondarySiteName = &v
	return s
}

func (s *CreateDrSitePairRequest) SetSecondarySiteRegionId(v string) *CreateDrSitePairRequest {
	s.SecondarySiteRegionId = &v
	return s
}

func (s *CreateDrSitePairRequest) SetSecondarySiteType(v string) *CreateDrSitePairRequest {
	s.SecondarySiteType = &v
	return s
}

func (s *CreateDrSitePairRequest) SetSecondarySiteVpcId(v string) *CreateDrSitePairRequest {
	s.SecondarySiteVpcId = &v
	return s
}

func (s *CreateDrSitePairRequest) SetSecondarySiteZoneId(v string) *CreateDrSitePairRequest {
	s.SecondarySiteZoneId = &v
	return s
}

func (s *CreateDrSitePairRequest) SetSitePairType(v string) *CreateDrSitePairRequest {
	s.SitePairType = &v
	return s
}

func (s *CreateDrSitePairRequest) Validate() error {
	return dara.Validate(s)
}
