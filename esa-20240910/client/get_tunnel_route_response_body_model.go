// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTunnelRouteResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCreateTime(v string) *GetTunnelRouteResponseBody
	GetCreateTime() *string
	SetDescription(v string) *GetTunnelRouteResponseBody
	GetDescription() *string
	SetEndpoint(v string) *GetTunnelRouteResponseBody
	GetEndpoint() *string
	SetReferences(v []*GetTunnelRouteResponseBodyReferences) *GetTunnelRouteResponseBody
	GetReferences() []*GetTunnelRouteResponseBodyReferences
	SetRegion(v string) *GetTunnelRouteResponseBody
	GetRegion() *string
	SetRequestId(v string) *GetTunnelRouteResponseBody
	GetRequestId() *string
	SetStatus(v string) *GetTunnelRouteResponseBody
	GetStatus() *string
	SetTunnelRouteId(v int64) *GetTunnelRouteResponseBody
	GetTunnelRouteId() *int64
	SetType(v string) *GetTunnelRouteResponseBody
	GetType() *string
	SetUpdateTime(v string) *GetTunnelRouteResponseBody
	GetUpdateTime() *string
	SetVSwitchIds(v []*string) *GetTunnelRouteResponseBody
	GetVSwitchIds() []*string
	SetVpcId(v string) *GetTunnelRouteResponseBody
	GetVpcId() *string
	SetVpcTunnelId(v int64) *GetTunnelRouteResponseBody
	GetVpcTunnelId() *int64
}

type GetTunnelRouteResponseBody struct {
	// The creation time in UTC.
	//
	// example:
	//
	// 2025-01-01T00:00:00Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The description.
	//
	// example:
	//
	// Production cluster
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The cloud resource identity. For ECS, ALB, NLB, CLB, and ENI, the value is the instance ID. For OSS, the value is the bucket name. For IpTarget, the value is the destination IP address in the VPC. For VpcDomain, the value is the domain name to parse in the VPC. For RDS, the value is the internal network connection domain name of the ApsaraDB RDS instance.
	//
	// example:
	//
	// i-bp1xxxxxxxx
	Endpoint *string `json:"Endpoint,omitempty" xml:"Endpoint,omitempty"`
	// The resources that reference the tunnel route, grouped by site. If no resources reference the route, an empty array is returned.
	References []*GetTunnelRouteResponseBodyReferences `json:"References,omitempty" xml:"References,omitempty" type:"Repeated"`
	// The region where the cloud resource is located.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// The request ID.
	//
	// example:
	//
	// A1B2C3D4-1234-5678-9012-E1F2G3H4I5J6
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The status of the tunnel route.
	//
	// example:
	//
	// active
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The tunnel route ID.
	//
	// example:
	//
	// 1234567891
	TunnelRouteId *int64 `json:"TunnelRouteId,omitempty" xml:"TunnelRouteId,omitempty"`
	// The type of the cloud resource.
	//
	// example:
	//
	// ECS
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The update time in UTC.
	//
	// example:
	//
	// 2025-01-01T00:00:00Z
	UpdateTime *string `json:"UpdateTime,omitempty" xml:"UpdateTime,omitempty"`
	// The list of vSwitch IDs.
	//
	// example:
	//
	// ["vsw-bp1xxxxxxxx"]
	VSwitchIds []*string `json:"VSwitchIds,omitempty" xml:"VSwitchIds,omitempty" type:"Repeated"`
	// The instance ID of the VPC-connected instance where the cloud resource is located. This parameter is empty if not specified.
	//
	// example:
	//
	// vpc-bp1xxxxxxxx
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
	// The parent VPC tunnel ID.
	//
	// example:
	//
	// 1234567890
	VpcTunnelId *int64 `json:"VpcTunnelId,omitempty" xml:"VpcTunnelId,omitempty"`
}

func (s GetTunnelRouteResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetTunnelRouteResponseBody) GoString() string {
	return s.String()
}

func (s *GetTunnelRouteResponseBody) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetTunnelRouteResponseBody) GetDescription() *string {
	return s.Description
}

func (s *GetTunnelRouteResponseBody) GetEndpoint() *string {
	return s.Endpoint
}

func (s *GetTunnelRouteResponseBody) GetReferences() []*GetTunnelRouteResponseBodyReferences {
	return s.References
}

func (s *GetTunnelRouteResponseBody) GetRegion() *string {
	return s.Region
}

func (s *GetTunnelRouteResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetTunnelRouteResponseBody) GetStatus() *string {
	return s.Status
}

func (s *GetTunnelRouteResponseBody) GetTunnelRouteId() *int64 {
	return s.TunnelRouteId
}

func (s *GetTunnelRouteResponseBody) GetType() *string {
	return s.Type
}

func (s *GetTunnelRouteResponseBody) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *GetTunnelRouteResponseBody) GetVSwitchIds() []*string {
	return s.VSwitchIds
}

func (s *GetTunnelRouteResponseBody) GetVpcId() *string {
	return s.VpcId
}

func (s *GetTunnelRouteResponseBody) GetVpcTunnelId() *int64 {
	return s.VpcTunnelId
}

func (s *GetTunnelRouteResponseBody) SetCreateTime(v string) *GetTunnelRouteResponseBody {
	s.CreateTime = &v
	return s
}

func (s *GetTunnelRouteResponseBody) SetDescription(v string) *GetTunnelRouteResponseBody {
	s.Description = &v
	return s
}

func (s *GetTunnelRouteResponseBody) SetEndpoint(v string) *GetTunnelRouteResponseBody {
	s.Endpoint = &v
	return s
}

func (s *GetTunnelRouteResponseBody) SetReferences(v []*GetTunnelRouteResponseBodyReferences) *GetTunnelRouteResponseBody {
	s.References = v
	return s
}

func (s *GetTunnelRouteResponseBody) SetRegion(v string) *GetTunnelRouteResponseBody {
	s.Region = &v
	return s
}

func (s *GetTunnelRouteResponseBody) SetRequestId(v string) *GetTunnelRouteResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetTunnelRouteResponseBody) SetStatus(v string) *GetTunnelRouteResponseBody {
	s.Status = &v
	return s
}

func (s *GetTunnelRouteResponseBody) SetTunnelRouteId(v int64) *GetTunnelRouteResponseBody {
	s.TunnelRouteId = &v
	return s
}

func (s *GetTunnelRouteResponseBody) SetType(v string) *GetTunnelRouteResponseBody {
	s.Type = &v
	return s
}

func (s *GetTunnelRouteResponseBody) SetUpdateTime(v string) *GetTunnelRouteResponseBody {
	s.UpdateTime = &v
	return s
}

func (s *GetTunnelRouteResponseBody) SetVSwitchIds(v []*string) *GetTunnelRouteResponseBody {
	s.VSwitchIds = v
	return s
}

func (s *GetTunnelRouteResponseBody) SetVpcId(v string) *GetTunnelRouteResponseBody {
	s.VpcId = &v
	return s
}

func (s *GetTunnelRouteResponseBody) SetVpcTunnelId(v int64) *GetTunnelRouteResponseBody {
	s.VpcTunnelId = &v
	return s
}

func (s *GetTunnelRouteResponseBody) Validate() error {
	if s.References != nil {
		for _, item := range s.References {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetTunnelRouteResponseBodyReferences struct {
	// The list of origin pools that reference the tunnel route.
	OriginPools []*GetTunnelRouteResponseBodyReferencesOriginPools `json:"OriginPools,omitempty" xml:"OriginPools,omitempty" type:"Repeated"`
	// The list of DNS records that reference the tunnel route.
	Records []*GetTunnelRouteResponseBodyReferencesRecords `json:"Records,omitempty" xml:"Records,omitempty" type:"Repeated"`
	// The site ID.
	//
	// example:
	//
	// 1234567894
	SiteId *int64 `json:"SiteId,omitempty" xml:"SiteId,omitempty"`
	// The site name.
	//
	// example:
	//
	// example.com
	SiteName *string `json:"SiteName,omitempty" xml:"SiteName,omitempty"`
}

func (s GetTunnelRouteResponseBodyReferences) String() string {
	return dara.Prettify(s)
}

func (s GetTunnelRouteResponseBodyReferences) GoString() string {
	return s.String()
}

func (s *GetTunnelRouteResponseBodyReferences) GetOriginPools() []*GetTunnelRouteResponseBodyReferencesOriginPools {
	return s.OriginPools
}

func (s *GetTunnelRouteResponseBodyReferences) GetRecords() []*GetTunnelRouteResponseBodyReferencesRecords {
	return s.Records
}

func (s *GetTunnelRouteResponseBodyReferences) GetSiteId() *int64 {
	return s.SiteId
}

func (s *GetTunnelRouteResponseBodyReferences) GetSiteName() *string {
	return s.SiteName
}

func (s *GetTunnelRouteResponseBodyReferences) SetOriginPools(v []*GetTunnelRouteResponseBodyReferencesOriginPools) *GetTunnelRouteResponseBodyReferences {
	s.OriginPools = v
	return s
}

func (s *GetTunnelRouteResponseBodyReferences) SetRecords(v []*GetTunnelRouteResponseBodyReferencesRecords) *GetTunnelRouteResponseBodyReferences {
	s.Records = v
	return s
}

func (s *GetTunnelRouteResponseBodyReferences) SetSiteId(v int64) *GetTunnelRouteResponseBodyReferences {
	s.SiteId = &v
	return s
}

func (s *GetTunnelRouteResponseBodyReferences) SetSiteName(v string) *GetTunnelRouteResponseBodyReferences {
	s.SiteName = &v
	return s
}

func (s *GetTunnelRouteResponseBodyReferences) Validate() error {
	if s.OriginPools != nil {
		for _, item := range s.OriginPools {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Records != nil {
		for _, item := range s.Records {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetTunnelRouteResponseBodyReferencesOriginPools struct {
	// The origin pool ID.
	//
	// example:
	//
	// 1234567893
	OriginPoolId *int64 `json:"OriginPoolId,omitempty" xml:"OriginPoolId,omitempty"`
	// The origin pool name.
	//
	// example:
	//
	// pool-1
	OriginPoolName *string `json:"OriginPoolName,omitempty" xml:"OriginPoolName,omitempty"`
}

func (s GetTunnelRouteResponseBodyReferencesOriginPools) String() string {
	return dara.Prettify(s)
}

func (s GetTunnelRouteResponseBodyReferencesOriginPools) GoString() string {
	return s.String()
}

func (s *GetTunnelRouteResponseBodyReferencesOriginPools) GetOriginPoolId() *int64 {
	return s.OriginPoolId
}

func (s *GetTunnelRouteResponseBodyReferencesOriginPools) GetOriginPoolName() *string {
	return s.OriginPoolName
}

func (s *GetTunnelRouteResponseBodyReferencesOriginPools) SetOriginPoolId(v int64) *GetTunnelRouteResponseBodyReferencesOriginPools {
	s.OriginPoolId = &v
	return s
}

func (s *GetTunnelRouteResponseBodyReferencesOriginPools) SetOriginPoolName(v string) *GetTunnelRouteResponseBodyReferencesOriginPools {
	s.OriginPoolName = &v
	return s
}

func (s *GetTunnelRouteResponseBodyReferencesOriginPools) Validate() error {
	return dara.Validate(s)
}

type GetTunnelRouteResponseBodyReferencesRecords struct {
	// The record ID.
	//
	// example:
	//
	// 1234567892
	RecordId *int64 `json:"RecordId,omitempty" xml:"RecordId,omitempty"`
	// The record name.
	//
	// example:
	//
	// www.example.com
	RecordName *string `json:"RecordName,omitempty" xml:"RecordName,omitempty"`
}

func (s GetTunnelRouteResponseBodyReferencesRecords) String() string {
	return dara.Prettify(s)
}

func (s GetTunnelRouteResponseBodyReferencesRecords) GoString() string {
	return s.String()
}

func (s *GetTunnelRouteResponseBodyReferencesRecords) GetRecordId() *int64 {
	return s.RecordId
}

func (s *GetTunnelRouteResponseBodyReferencesRecords) GetRecordName() *string {
	return s.RecordName
}

func (s *GetTunnelRouteResponseBodyReferencesRecords) SetRecordId(v int64) *GetTunnelRouteResponseBodyReferencesRecords {
	s.RecordId = &v
	return s
}

func (s *GetTunnelRouteResponseBodyReferencesRecords) SetRecordName(v string) *GetTunnelRouteResponseBodyReferencesRecords {
	s.RecordName = &v
	return s
}

func (s *GetTunnelRouteResponseBodyReferencesRecords) Validate() error {
	return dara.Validate(s)
}
