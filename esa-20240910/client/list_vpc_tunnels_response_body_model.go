// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListVpcTunnelsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *ListVpcTunnelsResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *ListVpcTunnelsResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *ListVpcTunnelsResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListVpcTunnelsResponseBody
	GetTotalCount() *int32
	SetTotalPage(v int32) *ListVpcTunnelsResponseBody
	GetTotalPage() *int32
	SetVpcTunnels(v []*ListVpcTunnelsResponseBodyVpcTunnels) *ListVpcTunnelsResponseBody
	GetVpcTunnels() []*ListVpcTunnelsResponseBodyVpcTunnels
}

type ListVpcTunnelsResponseBody struct {
	// The current page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 100
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// A1B2C3D4-1234-5678-9012-E1F2G3H4I5J6
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 50
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
	// The total number of pages.
	//
	// example:
	//
	// 1
	TotalPage *int32 `json:"TotalPage,omitempty" xml:"TotalPage,omitempty"`
	// The VPC tunnel list.
	VpcTunnels []*ListVpcTunnelsResponseBodyVpcTunnels `json:"VpcTunnels,omitempty" xml:"VpcTunnels,omitempty" type:"Repeated"`
}

func (s ListVpcTunnelsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListVpcTunnelsResponseBody) GoString() string {
	return s.String()
}

func (s *ListVpcTunnelsResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListVpcTunnelsResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListVpcTunnelsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListVpcTunnelsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListVpcTunnelsResponseBody) GetTotalPage() *int32 {
	return s.TotalPage
}

func (s *ListVpcTunnelsResponseBody) GetVpcTunnels() []*ListVpcTunnelsResponseBodyVpcTunnels {
	return s.VpcTunnels
}

func (s *ListVpcTunnelsResponseBody) SetPageNumber(v int32) *ListVpcTunnelsResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListVpcTunnelsResponseBody) SetPageSize(v int32) *ListVpcTunnelsResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListVpcTunnelsResponseBody) SetRequestId(v string) *ListVpcTunnelsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListVpcTunnelsResponseBody) SetTotalCount(v int32) *ListVpcTunnelsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListVpcTunnelsResponseBody) SetTotalPage(v int32) *ListVpcTunnelsResponseBody {
	s.TotalPage = &v
	return s
}

func (s *ListVpcTunnelsResponseBody) SetVpcTunnels(v []*ListVpcTunnelsResponseBodyVpcTunnels) *ListVpcTunnelsResponseBody {
	s.VpcTunnels = v
	return s
}

func (s *ListVpcTunnelsResponseBody) Validate() error {
	if s.VpcTunnels != nil {
		for _, item := range s.VpcTunnels {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListVpcTunnelsResponseBodyVpcTunnels struct {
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
	// The list of tunnel routes, where each route contains referenced resources.
	Routes []*ListVpcTunnelsResponseBodyVpcTunnelsRoutes `json:"Routes,omitempty" xml:"Routes,omitempty" type:"Repeated"`
	// The status of the VPC tunnel.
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

func (s ListVpcTunnelsResponseBodyVpcTunnels) String() string {
	return dara.Prettify(s)
}

func (s ListVpcTunnelsResponseBodyVpcTunnels) GoString() string {
	return s.String()
}

func (s *ListVpcTunnelsResponseBodyVpcTunnels) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListVpcTunnelsResponseBodyVpcTunnels) GetDescription() *string {
	return s.Description
}

func (s *ListVpcTunnelsResponseBodyVpcTunnels) GetName() *string {
	return s.Name
}

func (s *ListVpcTunnelsResponseBodyVpcTunnels) GetRoutes() []*ListVpcTunnelsResponseBodyVpcTunnelsRoutes {
	return s.Routes
}

func (s *ListVpcTunnelsResponseBodyVpcTunnels) GetStatus() *string {
	return s.Status
}

func (s *ListVpcTunnelsResponseBodyVpcTunnels) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *ListVpcTunnelsResponseBodyVpcTunnels) GetVpcTunnelId() *int64 {
	return s.VpcTunnelId
}

func (s *ListVpcTunnelsResponseBodyVpcTunnels) SetCreateTime(v string) *ListVpcTunnelsResponseBodyVpcTunnels {
	s.CreateTime = &v
	return s
}

func (s *ListVpcTunnelsResponseBodyVpcTunnels) SetDescription(v string) *ListVpcTunnelsResponseBodyVpcTunnels {
	s.Description = &v
	return s
}

func (s *ListVpcTunnelsResponseBodyVpcTunnels) SetName(v string) *ListVpcTunnelsResponseBodyVpcTunnels {
	s.Name = &v
	return s
}

func (s *ListVpcTunnelsResponseBodyVpcTunnels) SetRoutes(v []*ListVpcTunnelsResponseBodyVpcTunnelsRoutes) *ListVpcTunnelsResponseBodyVpcTunnels {
	s.Routes = v
	return s
}

func (s *ListVpcTunnelsResponseBodyVpcTunnels) SetStatus(v string) *ListVpcTunnelsResponseBodyVpcTunnels {
	s.Status = &v
	return s
}

func (s *ListVpcTunnelsResponseBodyVpcTunnels) SetUpdateTime(v string) *ListVpcTunnelsResponseBodyVpcTunnels {
	s.UpdateTime = &v
	return s
}

func (s *ListVpcTunnelsResponseBodyVpcTunnels) SetVpcTunnelId(v int64) *ListVpcTunnelsResponseBodyVpcTunnels {
	s.VpcTunnelId = &v
	return s
}

func (s *ListVpcTunnelsResponseBodyVpcTunnels) Validate() error {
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

type ListVpcTunnelsResponseBodyVpcTunnelsRoutes struct {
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
	// The cloud resource identity. For ECS, ALB, NLB, CLB, and ENI, the value is the instance ID. For OSS, the value is the bucket name. For IpTarget, the value is the destination IP address in the VPC. For VpcDomain, the value is the domain name that can be parsed in the VPC. For RDS, the value is the internal network connection domain name of the RDS instance.
	//
	// example:
	//
	// i-bp1xxxxxxxx
	Endpoint *string `json:"Endpoint,omitempty" xml:"Endpoint,omitempty"`
	// The resources that reference the tunnel route, grouped by site. An empty array is returned if no resources reference the route.
	References []*ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferences `json:"References,omitempty" xml:"References,omitempty" type:"Repeated"`
	// The region where the cloud resource is located.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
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
	// The instance ID of the VPC where the cloud resource is located. This parameter is empty if not specified.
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

func (s ListVpcTunnelsResponseBodyVpcTunnelsRoutes) String() string {
	return dara.Prettify(s)
}

func (s ListVpcTunnelsResponseBodyVpcTunnelsRoutes) GoString() string {
	return s.String()
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutes) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutes) GetDescription() *string {
	return s.Description
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutes) GetEndpoint() *string {
	return s.Endpoint
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutes) GetReferences() []*ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferences {
	return s.References
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutes) GetRegion() *string {
	return s.Region
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutes) GetStatus() *string {
	return s.Status
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutes) GetTunnelRouteId() *int64 {
	return s.TunnelRouteId
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutes) GetType() *string {
	return s.Type
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutes) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutes) GetVSwitchIds() []*string {
	return s.VSwitchIds
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutes) GetVpcId() *string {
	return s.VpcId
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutes) GetVpcTunnelId() *int64 {
	return s.VpcTunnelId
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutes) SetCreateTime(v string) *ListVpcTunnelsResponseBodyVpcTunnelsRoutes {
	s.CreateTime = &v
	return s
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutes) SetDescription(v string) *ListVpcTunnelsResponseBodyVpcTunnelsRoutes {
	s.Description = &v
	return s
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutes) SetEndpoint(v string) *ListVpcTunnelsResponseBodyVpcTunnelsRoutes {
	s.Endpoint = &v
	return s
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutes) SetReferences(v []*ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferences) *ListVpcTunnelsResponseBodyVpcTunnelsRoutes {
	s.References = v
	return s
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutes) SetRegion(v string) *ListVpcTunnelsResponseBodyVpcTunnelsRoutes {
	s.Region = &v
	return s
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutes) SetStatus(v string) *ListVpcTunnelsResponseBodyVpcTunnelsRoutes {
	s.Status = &v
	return s
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutes) SetTunnelRouteId(v int64) *ListVpcTunnelsResponseBodyVpcTunnelsRoutes {
	s.TunnelRouteId = &v
	return s
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutes) SetType(v string) *ListVpcTunnelsResponseBodyVpcTunnelsRoutes {
	s.Type = &v
	return s
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutes) SetUpdateTime(v string) *ListVpcTunnelsResponseBodyVpcTunnelsRoutes {
	s.UpdateTime = &v
	return s
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutes) SetVSwitchIds(v []*string) *ListVpcTunnelsResponseBodyVpcTunnelsRoutes {
	s.VSwitchIds = v
	return s
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutes) SetVpcId(v string) *ListVpcTunnelsResponseBodyVpcTunnelsRoutes {
	s.VpcId = &v
	return s
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutes) SetVpcTunnelId(v int64) *ListVpcTunnelsResponseBodyVpcTunnelsRoutes {
	s.VpcTunnelId = &v
	return s
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutes) Validate() error {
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

type ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferences struct {
	// The list of origin pools that reference the tunnel route.
	OriginPools []*ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferencesOriginPools `json:"OriginPools,omitempty" xml:"OriginPools,omitempty" type:"Repeated"`
	// The list of DNS records that reference the tunnel route.
	Records []*ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferencesRecords `json:"Records,omitempty" xml:"Records,omitempty" type:"Repeated"`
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

func (s ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferences) String() string {
	return dara.Prettify(s)
}

func (s ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferences) GoString() string {
	return s.String()
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferences) GetOriginPools() []*ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferencesOriginPools {
	return s.OriginPools
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferences) GetRecords() []*ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferencesRecords {
	return s.Records
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferences) GetSiteId() *int64 {
	return s.SiteId
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferences) GetSiteName() *string {
	return s.SiteName
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferences) SetOriginPools(v []*ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferencesOriginPools) *ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferences {
	s.OriginPools = v
	return s
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferences) SetRecords(v []*ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferencesRecords) *ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferences {
	s.Records = v
	return s
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferences) SetSiteId(v int64) *ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferences {
	s.SiteId = &v
	return s
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferences) SetSiteName(v string) *ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferences {
	s.SiteName = &v
	return s
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferences) Validate() error {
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

type ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferencesOriginPools struct {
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

func (s ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferencesOriginPools) String() string {
	return dara.Prettify(s)
}

func (s ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferencesOriginPools) GoString() string {
	return s.String()
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferencesOriginPools) GetOriginPoolId() *int64 {
	return s.OriginPoolId
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferencesOriginPools) GetOriginPoolName() *string {
	return s.OriginPoolName
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferencesOriginPools) SetOriginPoolId(v int64) *ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferencesOriginPools {
	s.OriginPoolId = &v
	return s
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferencesOriginPools) SetOriginPoolName(v string) *ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferencesOriginPools {
	s.OriginPoolName = &v
	return s
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferencesOriginPools) Validate() error {
	return dara.Validate(s)
}

type ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferencesRecords struct {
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

func (s ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferencesRecords) String() string {
	return dara.Prettify(s)
}

func (s ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferencesRecords) GoString() string {
	return s.String()
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferencesRecords) GetRecordId() *int64 {
	return s.RecordId
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferencesRecords) GetRecordName() *string {
	return s.RecordName
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferencesRecords) SetRecordId(v int64) *ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferencesRecords {
	s.RecordId = &v
	return s
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferencesRecords) SetRecordName(v string) *ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferencesRecords {
	s.RecordName = &v
	return s
}

func (s *ListVpcTunnelsResponseBodyVpcTunnelsRoutesReferencesRecords) Validate() error {
	return dara.Validate(s)
}
