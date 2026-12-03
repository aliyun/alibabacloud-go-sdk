// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTunnelRoutesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *ListTunnelRoutesResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *ListTunnelRoutesResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *ListTunnelRoutesResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListTunnelRoutesResponseBody
	GetTotalCount() *int32
	SetTotalPage(v int32) *ListTunnelRoutesResponseBody
	GetTotalPage() *int32
	SetTunnelRoutes(v []*ListTunnelRoutesResponseBodyTunnelRoutes) *ListTunnelRoutesResponseBody
	GetTunnelRoutes() []*ListTunnelRoutesResponseBodyTunnelRoutes
}

type ListTunnelRoutesResponseBody struct {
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
	// 20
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
	// 10
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
	// The total number of pages.
	//
	// example:
	//
	// 1
	TotalPage *int32 `json:"TotalPage,omitempty" xml:"TotalPage,omitempty"`
	// The tunnel routes.
	TunnelRoutes []*ListTunnelRoutesResponseBodyTunnelRoutes `json:"TunnelRoutes,omitempty" xml:"TunnelRoutes,omitempty" type:"Repeated"`
}

func (s ListTunnelRoutesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListTunnelRoutesResponseBody) GoString() string {
	return s.String()
}

func (s *ListTunnelRoutesResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListTunnelRoutesResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListTunnelRoutesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListTunnelRoutesResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListTunnelRoutesResponseBody) GetTotalPage() *int32 {
	return s.TotalPage
}

func (s *ListTunnelRoutesResponseBody) GetTunnelRoutes() []*ListTunnelRoutesResponseBodyTunnelRoutes {
	return s.TunnelRoutes
}

func (s *ListTunnelRoutesResponseBody) SetPageNumber(v int32) *ListTunnelRoutesResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListTunnelRoutesResponseBody) SetPageSize(v int32) *ListTunnelRoutesResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListTunnelRoutesResponseBody) SetRequestId(v string) *ListTunnelRoutesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListTunnelRoutesResponseBody) SetTotalCount(v int32) *ListTunnelRoutesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListTunnelRoutesResponseBody) SetTotalPage(v int32) *ListTunnelRoutesResponseBody {
	s.TotalPage = &v
	return s
}

func (s *ListTunnelRoutesResponseBody) SetTunnelRoutes(v []*ListTunnelRoutesResponseBodyTunnelRoutes) *ListTunnelRoutesResponseBody {
	s.TunnelRoutes = v
	return s
}

func (s *ListTunnelRoutesResponseBody) Validate() error {
	if s.TunnelRoutes != nil {
		for _, item := range s.TunnelRoutes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListTunnelRoutesResponseBodyTunnelRoutes struct {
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
	// The cloud resource identity. For ECS, ALB, NLB, CLB, and ENI, this is the instance ID. For OSS, this is the bucket name. For IpTarget, this is the destination IP address in the VPC. For VpcDomain, this is the domain name that can be parsed in the VPC. For RDS, this is the internal network connection domain name of the RDS instance.
	//
	// example:
	//
	// i-bp1xxxxxxxx
	Endpoint *string `json:"Endpoint,omitempty" xml:"Endpoint,omitempty"`
	// The resources that reference the tunnel route, grouped by site. An empty array is returned if no resources reference the route.
	References []*ListTunnelRoutesResponseBodyTunnelRoutesReferences `json:"References,omitempty" xml:"References,omitempty" type:"Repeated"`
	// The region where the cloud resource resides.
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
	// The instance ID of the VPC-connected instance where the cloud resource resides. This parameter is empty if not specified.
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

func (s ListTunnelRoutesResponseBodyTunnelRoutes) String() string {
	return dara.Prettify(s)
}

func (s ListTunnelRoutesResponseBodyTunnelRoutes) GoString() string {
	return s.String()
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutes) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutes) GetDescription() *string {
	return s.Description
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutes) GetEndpoint() *string {
	return s.Endpoint
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutes) GetReferences() []*ListTunnelRoutesResponseBodyTunnelRoutesReferences {
	return s.References
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutes) GetRegion() *string {
	return s.Region
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutes) GetStatus() *string {
	return s.Status
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutes) GetTunnelRouteId() *int64 {
	return s.TunnelRouteId
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutes) GetType() *string {
	return s.Type
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutes) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutes) GetVSwitchIds() []*string {
	return s.VSwitchIds
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutes) GetVpcId() *string {
	return s.VpcId
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutes) GetVpcTunnelId() *int64 {
	return s.VpcTunnelId
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutes) SetCreateTime(v string) *ListTunnelRoutesResponseBodyTunnelRoutes {
	s.CreateTime = &v
	return s
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutes) SetDescription(v string) *ListTunnelRoutesResponseBodyTunnelRoutes {
	s.Description = &v
	return s
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutes) SetEndpoint(v string) *ListTunnelRoutesResponseBodyTunnelRoutes {
	s.Endpoint = &v
	return s
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutes) SetReferences(v []*ListTunnelRoutesResponseBodyTunnelRoutesReferences) *ListTunnelRoutesResponseBodyTunnelRoutes {
	s.References = v
	return s
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutes) SetRegion(v string) *ListTunnelRoutesResponseBodyTunnelRoutes {
	s.Region = &v
	return s
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutes) SetStatus(v string) *ListTunnelRoutesResponseBodyTunnelRoutes {
	s.Status = &v
	return s
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutes) SetTunnelRouteId(v int64) *ListTunnelRoutesResponseBodyTunnelRoutes {
	s.TunnelRouteId = &v
	return s
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutes) SetType(v string) *ListTunnelRoutesResponseBodyTunnelRoutes {
	s.Type = &v
	return s
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutes) SetUpdateTime(v string) *ListTunnelRoutesResponseBodyTunnelRoutes {
	s.UpdateTime = &v
	return s
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutes) SetVSwitchIds(v []*string) *ListTunnelRoutesResponseBodyTunnelRoutes {
	s.VSwitchIds = v
	return s
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutes) SetVpcId(v string) *ListTunnelRoutesResponseBodyTunnelRoutes {
	s.VpcId = &v
	return s
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutes) SetVpcTunnelId(v int64) *ListTunnelRoutesResponseBodyTunnelRoutes {
	s.VpcTunnelId = &v
	return s
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutes) Validate() error {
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

type ListTunnelRoutesResponseBodyTunnelRoutesReferences struct {
	// The list of origin pools that reference the tunnel route.
	OriginPools []*ListTunnelRoutesResponseBodyTunnelRoutesReferencesOriginPools `json:"OriginPools,omitempty" xml:"OriginPools,omitempty" type:"Repeated"`
	// The list of DNS records that reference the tunnel route.
	Records []*ListTunnelRoutesResponseBodyTunnelRoutesReferencesRecords `json:"Records,omitempty" xml:"Records,omitempty" type:"Repeated"`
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

func (s ListTunnelRoutesResponseBodyTunnelRoutesReferences) String() string {
	return dara.Prettify(s)
}

func (s ListTunnelRoutesResponseBodyTunnelRoutesReferences) GoString() string {
	return s.String()
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutesReferences) GetOriginPools() []*ListTunnelRoutesResponseBodyTunnelRoutesReferencesOriginPools {
	return s.OriginPools
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutesReferences) GetRecords() []*ListTunnelRoutesResponseBodyTunnelRoutesReferencesRecords {
	return s.Records
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutesReferences) GetSiteId() *int64 {
	return s.SiteId
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutesReferences) GetSiteName() *string {
	return s.SiteName
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutesReferences) SetOriginPools(v []*ListTunnelRoutesResponseBodyTunnelRoutesReferencesOriginPools) *ListTunnelRoutesResponseBodyTunnelRoutesReferences {
	s.OriginPools = v
	return s
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutesReferences) SetRecords(v []*ListTunnelRoutesResponseBodyTunnelRoutesReferencesRecords) *ListTunnelRoutesResponseBodyTunnelRoutesReferences {
	s.Records = v
	return s
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutesReferences) SetSiteId(v int64) *ListTunnelRoutesResponseBodyTunnelRoutesReferences {
	s.SiteId = &v
	return s
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutesReferences) SetSiteName(v string) *ListTunnelRoutesResponseBodyTunnelRoutesReferences {
	s.SiteName = &v
	return s
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutesReferences) Validate() error {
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

type ListTunnelRoutesResponseBodyTunnelRoutesReferencesOriginPools struct {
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

func (s ListTunnelRoutesResponseBodyTunnelRoutesReferencesOriginPools) String() string {
	return dara.Prettify(s)
}

func (s ListTunnelRoutesResponseBodyTunnelRoutesReferencesOriginPools) GoString() string {
	return s.String()
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutesReferencesOriginPools) GetOriginPoolId() *int64 {
	return s.OriginPoolId
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutesReferencesOriginPools) GetOriginPoolName() *string {
	return s.OriginPoolName
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutesReferencesOriginPools) SetOriginPoolId(v int64) *ListTunnelRoutesResponseBodyTunnelRoutesReferencesOriginPools {
	s.OriginPoolId = &v
	return s
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutesReferencesOriginPools) SetOriginPoolName(v string) *ListTunnelRoutesResponseBodyTunnelRoutesReferencesOriginPools {
	s.OriginPoolName = &v
	return s
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutesReferencesOriginPools) Validate() error {
	return dara.Validate(s)
}

type ListTunnelRoutesResponseBodyTunnelRoutesReferencesRecords struct {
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

func (s ListTunnelRoutesResponseBodyTunnelRoutesReferencesRecords) String() string {
	return dara.Prettify(s)
}

func (s ListTunnelRoutesResponseBodyTunnelRoutesReferencesRecords) GoString() string {
	return s.String()
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutesReferencesRecords) GetRecordId() *int64 {
	return s.RecordId
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutesReferencesRecords) GetRecordName() *string {
	return s.RecordName
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutesReferencesRecords) SetRecordId(v int64) *ListTunnelRoutesResponseBodyTunnelRoutesReferencesRecords {
	s.RecordId = &v
	return s
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutesReferencesRecords) SetRecordName(v string) *ListTunnelRoutesResponseBodyTunnelRoutesReferencesRecords {
	s.RecordName = &v
	return s
}

func (s *ListTunnelRoutesResponseBodyTunnelRoutesReferencesRecords) Validate() error {
	return dara.Validate(s)
}
