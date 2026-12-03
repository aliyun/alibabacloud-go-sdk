// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetVpcTunnelResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCreateTime(v string) *GetVpcTunnelResponseBody
	GetCreateTime() *string
	SetDescription(v string) *GetVpcTunnelResponseBody
	GetDescription() *string
	SetName(v string) *GetVpcTunnelResponseBody
	GetName() *string
	SetRequestId(v string) *GetVpcTunnelResponseBody
	GetRequestId() *string
	SetRoutes(v []*GetVpcTunnelResponseBodyRoutes) *GetVpcTunnelResponseBody
	GetRoutes() []*GetVpcTunnelResponseBodyRoutes
	SetStatus(v string) *GetVpcTunnelResponseBody
	GetStatus() *string
	SetUpdateTime(v string) *GetVpcTunnelResponseBody
	GetUpdateTime() *string
	SetVpcTunnelId(v int64) *GetVpcTunnelResponseBody
	GetVpcTunnelId() *int64
}

type GetVpcTunnelResponseBody struct {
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
	// Office VPC back-to-origin tunnel
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The VPC tunnel name.
	//
	// example:
	//
	// my-vpc-tunnel
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The request ID.
	//
	// example:
	//
	// A1B2C3D4-1234-5678-9012-E1F2G3H4I5J6
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The list of tunnel routes, including the referenced resources for each route.
	Routes []*GetVpcTunnelResponseBodyRoutes `json:"Routes,omitempty" xml:"Routes,omitempty" type:"Repeated"`
	// The VPC tunnel status.
	//
	// example:
	//
	// active
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The update time in UTC.
	//
	// example:
	//
	// 2025-01-01T00:00:00Z
	UpdateTime *string `json:"UpdateTime,omitempty" xml:"UpdateTime,omitempty"`
	// The VPC tunnel ID.
	//
	// example:
	//
	// 1234567890
	VpcTunnelId *int64 `json:"VpcTunnelId,omitempty" xml:"VpcTunnelId,omitempty"`
}

func (s GetVpcTunnelResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetVpcTunnelResponseBody) GoString() string {
	return s.String()
}

func (s *GetVpcTunnelResponseBody) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetVpcTunnelResponseBody) GetDescription() *string {
	return s.Description
}

func (s *GetVpcTunnelResponseBody) GetName() *string {
	return s.Name
}

func (s *GetVpcTunnelResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetVpcTunnelResponseBody) GetRoutes() []*GetVpcTunnelResponseBodyRoutes {
	return s.Routes
}

func (s *GetVpcTunnelResponseBody) GetStatus() *string {
	return s.Status
}

func (s *GetVpcTunnelResponseBody) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *GetVpcTunnelResponseBody) GetVpcTunnelId() *int64 {
	return s.VpcTunnelId
}

func (s *GetVpcTunnelResponseBody) SetCreateTime(v string) *GetVpcTunnelResponseBody {
	s.CreateTime = &v
	return s
}

func (s *GetVpcTunnelResponseBody) SetDescription(v string) *GetVpcTunnelResponseBody {
	s.Description = &v
	return s
}

func (s *GetVpcTunnelResponseBody) SetName(v string) *GetVpcTunnelResponseBody {
	s.Name = &v
	return s
}

func (s *GetVpcTunnelResponseBody) SetRequestId(v string) *GetVpcTunnelResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetVpcTunnelResponseBody) SetRoutes(v []*GetVpcTunnelResponseBodyRoutes) *GetVpcTunnelResponseBody {
	s.Routes = v
	return s
}

func (s *GetVpcTunnelResponseBody) SetStatus(v string) *GetVpcTunnelResponseBody {
	s.Status = &v
	return s
}

func (s *GetVpcTunnelResponseBody) SetUpdateTime(v string) *GetVpcTunnelResponseBody {
	s.UpdateTime = &v
	return s
}

func (s *GetVpcTunnelResponseBody) SetVpcTunnelId(v int64) *GetVpcTunnelResponseBody {
	s.VpcTunnelId = &v
	return s
}

func (s *GetVpcTunnelResponseBody) Validate() error {
	if s.Routes != nil {
		for _, item := range s.Routes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetVpcTunnelResponseBodyRoutes struct {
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
	// The cloud resource identity. For ECS, ALB, NLB, CLB, and ENI, it is the instance ID. For OSS, it is the bucket name. For IpTarget, it is the destination IP address in the VPC. For VpcDomain, it is the domain name that can be parsed in the VPC. For RDS, it is the RDS internal network connection domain name.
	//
	// example:
	//
	// i-bp1xxxxxxxx
	Endpoint *string `json:"Endpoint,omitempty" xml:"Endpoint,omitempty"`
	// The resources that reference the tunnel route, grouped by site. An empty array is returned if no resources reference the route.
	References []*GetVpcTunnelResponseBodyRoutesReferences `json:"References,omitempty" xml:"References,omitempty" type:"Repeated"`
	// The region where the cloud resource is located.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// The tunnel route status.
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
	// The cloud resource type.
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
	// The instance ID of the VPC-connected instance where the cloud resource resides. This field is empty if not specified.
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

func (s GetVpcTunnelResponseBodyRoutes) String() string {
	return dara.Prettify(s)
}

func (s GetVpcTunnelResponseBodyRoutes) GoString() string {
	return s.String()
}

func (s *GetVpcTunnelResponseBodyRoutes) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetVpcTunnelResponseBodyRoutes) GetDescription() *string {
	return s.Description
}

func (s *GetVpcTunnelResponseBodyRoutes) GetEndpoint() *string {
	return s.Endpoint
}

func (s *GetVpcTunnelResponseBodyRoutes) GetReferences() []*GetVpcTunnelResponseBodyRoutesReferences {
	return s.References
}

func (s *GetVpcTunnelResponseBodyRoutes) GetRegion() *string {
	return s.Region
}

func (s *GetVpcTunnelResponseBodyRoutes) GetStatus() *string {
	return s.Status
}

func (s *GetVpcTunnelResponseBodyRoutes) GetTunnelRouteId() *int64 {
	return s.TunnelRouteId
}

func (s *GetVpcTunnelResponseBodyRoutes) GetType() *string {
	return s.Type
}

func (s *GetVpcTunnelResponseBodyRoutes) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *GetVpcTunnelResponseBodyRoutes) GetVSwitchIds() []*string {
	return s.VSwitchIds
}

func (s *GetVpcTunnelResponseBodyRoutes) GetVpcId() *string {
	return s.VpcId
}

func (s *GetVpcTunnelResponseBodyRoutes) GetVpcTunnelId() *int64 {
	return s.VpcTunnelId
}

func (s *GetVpcTunnelResponseBodyRoutes) SetCreateTime(v string) *GetVpcTunnelResponseBodyRoutes {
	s.CreateTime = &v
	return s
}

func (s *GetVpcTunnelResponseBodyRoutes) SetDescription(v string) *GetVpcTunnelResponseBodyRoutes {
	s.Description = &v
	return s
}

func (s *GetVpcTunnelResponseBodyRoutes) SetEndpoint(v string) *GetVpcTunnelResponseBodyRoutes {
	s.Endpoint = &v
	return s
}

func (s *GetVpcTunnelResponseBodyRoutes) SetReferences(v []*GetVpcTunnelResponseBodyRoutesReferences) *GetVpcTunnelResponseBodyRoutes {
	s.References = v
	return s
}

func (s *GetVpcTunnelResponseBodyRoutes) SetRegion(v string) *GetVpcTunnelResponseBodyRoutes {
	s.Region = &v
	return s
}

func (s *GetVpcTunnelResponseBodyRoutes) SetStatus(v string) *GetVpcTunnelResponseBodyRoutes {
	s.Status = &v
	return s
}

func (s *GetVpcTunnelResponseBodyRoutes) SetTunnelRouteId(v int64) *GetVpcTunnelResponseBodyRoutes {
	s.TunnelRouteId = &v
	return s
}

func (s *GetVpcTunnelResponseBodyRoutes) SetType(v string) *GetVpcTunnelResponseBodyRoutes {
	s.Type = &v
	return s
}

func (s *GetVpcTunnelResponseBodyRoutes) SetUpdateTime(v string) *GetVpcTunnelResponseBodyRoutes {
	s.UpdateTime = &v
	return s
}

func (s *GetVpcTunnelResponseBodyRoutes) SetVSwitchIds(v []*string) *GetVpcTunnelResponseBodyRoutes {
	s.VSwitchIds = v
	return s
}

func (s *GetVpcTunnelResponseBodyRoutes) SetVpcId(v string) *GetVpcTunnelResponseBodyRoutes {
	s.VpcId = &v
	return s
}

func (s *GetVpcTunnelResponseBodyRoutes) SetVpcTunnelId(v int64) *GetVpcTunnelResponseBodyRoutes {
	s.VpcTunnelId = &v
	return s
}

func (s *GetVpcTunnelResponseBodyRoutes) Validate() error {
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

type GetVpcTunnelResponseBodyRoutesReferences struct {
	// The list of origin pools that reference the tunnel route.
	OriginPools []*GetVpcTunnelResponseBodyRoutesReferencesOriginPools `json:"OriginPools,omitempty" xml:"OriginPools,omitempty" type:"Repeated"`
	// The list of DNS records that reference the tunnel route.
	Records []*GetVpcTunnelResponseBodyRoutesReferencesRecords `json:"Records,omitempty" xml:"Records,omitempty" type:"Repeated"`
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

func (s GetVpcTunnelResponseBodyRoutesReferences) String() string {
	return dara.Prettify(s)
}

func (s GetVpcTunnelResponseBodyRoutesReferences) GoString() string {
	return s.String()
}

func (s *GetVpcTunnelResponseBodyRoutesReferences) GetOriginPools() []*GetVpcTunnelResponseBodyRoutesReferencesOriginPools {
	return s.OriginPools
}

func (s *GetVpcTunnelResponseBodyRoutesReferences) GetRecords() []*GetVpcTunnelResponseBodyRoutesReferencesRecords {
	return s.Records
}

func (s *GetVpcTunnelResponseBodyRoutesReferences) GetSiteId() *int64 {
	return s.SiteId
}

func (s *GetVpcTunnelResponseBodyRoutesReferences) GetSiteName() *string {
	return s.SiteName
}

func (s *GetVpcTunnelResponseBodyRoutesReferences) SetOriginPools(v []*GetVpcTunnelResponseBodyRoutesReferencesOriginPools) *GetVpcTunnelResponseBodyRoutesReferences {
	s.OriginPools = v
	return s
}

func (s *GetVpcTunnelResponseBodyRoutesReferences) SetRecords(v []*GetVpcTunnelResponseBodyRoutesReferencesRecords) *GetVpcTunnelResponseBodyRoutesReferences {
	s.Records = v
	return s
}

func (s *GetVpcTunnelResponseBodyRoutesReferences) SetSiteId(v int64) *GetVpcTunnelResponseBodyRoutesReferences {
	s.SiteId = &v
	return s
}

func (s *GetVpcTunnelResponseBodyRoutesReferences) SetSiteName(v string) *GetVpcTunnelResponseBodyRoutesReferences {
	s.SiteName = &v
	return s
}

func (s *GetVpcTunnelResponseBodyRoutesReferences) Validate() error {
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

type GetVpcTunnelResponseBodyRoutesReferencesOriginPools struct {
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

func (s GetVpcTunnelResponseBodyRoutesReferencesOriginPools) String() string {
	return dara.Prettify(s)
}

func (s GetVpcTunnelResponseBodyRoutesReferencesOriginPools) GoString() string {
	return s.String()
}

func (s *GetVpcTunnelResponseBodyRoutesReferencesOriginPools) GetOriginPoolId() *int64 {
	return s.OriginPoolId
}

func (s *GetVpcTunnelResponseBodyRoutesReferencesOriginPools) GetOriginPoolName() *string {
	return s.OriginPoolName
}

func (s *GetVpcTunnelResponseBodyRoutesReferencesOriginPools) SetOriginPoolId(v int64) *GetVpcTunnelResponseBodyRoutesReferencesOriginPools {
	s.OriginPoolId = &v
	return s
}

func (s *GetVpcTunnelResponseBodyRoutesReferencesOriginPools) SetOriginPoolName(v string) *GetVpcTunnelResponseBodyRoutesReferencesOriginPools {
	s.OriginPoolName = &v
	return s
}

func (s *GetVpcTunnelResponseBodyRoutesReferencesOriginPools) Validate() error {
	return dara.Validate(s)
}

type GetVpcTunnelResponseBodyRoutesReferencesRecords struct {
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

func (s GetVpcTunnelResponseBodyRoutesReferencesRecords) String() string {
	return dara.Prettify(s)
}

func (s GetVpcTunnelResponseBodyRoutesReferencesRecords) GoString() string {
	return s.String()
}

func (s *GetVpcTunnelResponseBodyRoutesReferencesRecords) GetRecordId() *int64 {
	return s.RecordId
}

func (s *GetVpcTunnelResponseBodyRoutesReferencesRecords) GetRecordName() *string {
	return s.RecordName
}

func (s *GetVpcTunnelResponseBodyRoutesReferencesRecords) SetRecordId(v int64) *GetVpcTunnelResponseBodyRoutesReferencesRecords {
	s.RecordId = &v
	return s
}

func (s *GetVpcTunnelResponseBodyRoutesReferencesRecords) SetRecordName(v string) *GetVpcTunnelResponseBodyRoutesReferencesRecords {
	s.RecordName = &v
	return s
}

func (s *GetVpcTunnelResponseBodyRoutesReferencesRecords) Validate() error {
	return dara.Validate(s)
}
