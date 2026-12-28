// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyCenRouteMapRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAsPathMatchMode(v string) *ModifyCenRouteMapRequest
	GetAsPathMatchMode() *string
	SetCenId(v string) *ModifyCenRouteMapRequest
	GetCenId() *string
	SetCenRegionId(v string) *ModifyCenRouteMapRequest
	GetCenRegionId() *string
	SetCidrMatchMode(v string) *ModifyCenRouteMapRequest
	GetCidrMatchMode() *string
	SetCommunityMatchMode(v string) *ModifyCenRouteMapRequest
	GetCommunityMatchMode() *string
	SetCommunityOperateMode(v string) *ModifyCenRouteMapRequest
	GetCommunityOperateMode() *string
	SetDescription(v string) *ModifyCenRouteMapRequest
	GetDescription() *string
	SetDestinationChildInstanceTypes(v []*string) *ModifyCenRouteMapRequest
	GetDestinationChildInstanceTypes() []*string
	SetDestinationCidrBlocks(v []*string) *ModifyCenRouteMapRequest
	GetDestinationCidrBlocks() []*string
	SetDestinationInstanceIds(v []*string) *ModifyCenRouteMapRequest
	GetDestinationInstanceIds() []*string
	SetDestinationInstanceIdsReverseMatch(v bool) *ModifyCenRouteMapRequest
	GetDestinationInstanceIdsReverseMatch() *bool
	SetDestinationRegionIds(v []*string) *ModifyCenRouteMapRequest
	GetDestinationRegionIds() []*string
	SetDestinationRouteTableIds(v []*string) *ModifyCenRouteMapRequest
	GetDestinationRouteTableIds() []*string
	SetMapResult(v string) *ModifyCenRouteMapRequest
	GetMapResult() *string
	SetMatchAddressType(v string) *ModifyCenRouteMapRequest
	GetMatchAddressType() *string
	SetMatchAsns(v []*int32) *ModifyCenRouteMapRequest
	GetMatchAsns() []*int32
	SetMatchCommunitySet(v []*string) *ModifyCenRouteMapRequest
	GetMatchCommunitySet() []*string
	SetNextPriority(v int32) *ModifyCenRouteMapRequest
	GetNextPriority() *int32
	SetOperateCommunitySet(v []*string) *ModifyCenRouteMapRequest
	GetOperateCommunitySet() []*string
	SetOwnerAccount(v string) *ModifyCenRouteMapRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *ModifyCenRouteMapRequest
	GetOwnerId() *int64
	SetPreference(v int32) *ModifyCenRouteMapRequest
	GetPreference() *int32
	SetPrependAsPath(v []*int64) *ModifyCenRouteMapRequest
	GetPrependAsPath() []*int64
	SetPriority(v int32) *ModifyCenRouteMapRequest
	GetPriority() *int32
	SetResourceOwnerAccount(v string) *ModifyCenRouteMapRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *ModifyCenRouteMapRequest
	GetResourceOwnerId() *int64
	SetRouteMapId(v string) *ModifyCenRouteMapRequest
	GetRouteMapId() *string
	SetRouteTypes(v []*string) *ModifyCenRouteMapRequest
	GetRouteTypes() []*string
	SetSourceChildInstanceTypes(v []*string) *ModifyCenRouteMapRequest
	GetSourceChildInstanceTypes() []*string
	SetSourceInstanceIds(v []*string) *ModifyCenRouteMapRequest
	GetSourceInstanceIds() []*string
	SetSourceInstanceIdsReverseMatch(v bool) *ModifyCenRouteMapRequest
	GetSourceInstanceIdsReverseMatch() *bool
	SetSourceRegionIds(v []*string) *ModifyCenRouteMapRequest
	GetSourceRegionIds() []*string
	SetSourceRouteTableIds(v []*string) *ModifyCenRouteMapRequest
	GetSourceRouteTableIds() []*string
}

type ModifyCenRouteMapRequest struct {
	// The match mode of the AS path list. Valid values:
	//
	// - **Include**: fuzzy match. A route matches the condition if the AS path in the match condition overlaps with the AS path of the evaluated route.
	//
	// - **Complete**: exact match. A route matches the condition only if the AS path in the match condition is exactly the same as the AS path of the evaluated route.
	//
	// example:
	//
	// Include
	AsPathMatchMode *string `json:"AsPathMatchMode,omitempty" xml:"AsPathMatchMode,omitempty"`
	// The Cloud Enterprise Network (CEN) instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cen-7qthudw0ll6jmc****
	CenId *string `json:"CenId,omitempty" xml:"CenId,omitempty"`
	// The ID of the region where the route map is applied.
	//
	// You can call the [DescribeChildInstanceRegions](https://help.aliyun.com/document_detail/132080.html) operation to query region IDs.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	CenRegionId *string `json:"CenRegionId,omitempty" xml:"CenRegionId,omitempty"`
	// The match mode of the prefix list. Valid values:
	//
	// - **Include**: fuzzy match. A route matches the condition if the route prefix in the match condition contains the route prefix of the evaluated route.
	//
	//  For example, if the match condition specifies 10.10.0.0/16, a route with the prefix 10.10.1.0/24 matches the condition.
	//
	// - **Complete**: exact match. A route matches the condition only if the route prefix in the match condition is exactly the same as the route prefix of the evaluated route.
	//
	//  For example, if the match condition specifies 10.10.0.0/16, only a route with the prefix 10.10.0.0/16 matches the condition.
	//
	// example:
	//
	// Include
	CidrMatchMode *string `json:"CidrMatchMode,omitempty" xml:"CidrMatchMode,omitempty"`
	// The match mode of the community. Valid values:
	//
	// - **Include**: fuzzy match. A route matches the condition if the community in the match condition overlaps with the community of the evaluated route.
	//
	// - **Complete**: exact match. A route matches the condition only if the community in the match condition is exactly the same as the community of the evaluated route.
	//
	// - **Contain**: inclusive match. A route matches the condition only if the community of the evaluated route contains all communities specified in the match condition.
	//
	// example:
	//
	// Include
	CommunityMatchMode *string `json:"CommunityMatchMode,omitempty" xml:"CommunityMatchMode,omitempty"`
	// The action that is performed on the community of a route that meets the match conditions. Valid values:
	//
	// - **Additive**: adds a community to the route.
	//
	// - **Replace**: replaces the existing community of the route.
	//
	// example:
	//
	// Additive
	CommunityOperateMode *string `json:"CommunityOperateMode,omitempty" xml:"CommunityOperateMode,omitempty"`
	// The description of the route map.
	//
	// The description can be empty or 1 to 256 characters in length. It cannot start with `http://` or `https://`.
	//
	// example:
	//
	// desctest
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The types of the destination instances to be matched. Valid values:
	//
	// - **VPC**: VPC
	//
	// - **VBR**: VBR
	//
	// - **CCN**: CCN
	//
	// - **VPN**: IPsec-VPN connection
	//
	//     > If an IPsec-VPN connection or SSL server is associated with a VPN gateway, and the VPN gateway is connected to a transit router through its associated VPC, this parameter does not take effect. This parameter takes effect only when an IPsec-VPN connection is directly associated with a transit router.
	//
	// The destination instance type list takes effect only when the transmission direction of the route map is set to outbound from the regional gateway and the destination instances are deployed in the local region.
	//
	// example:
	//
	// ["VPC"]
	DestinationChildInstanceTypes []*string `json:"DestinationChildInstanceTypes,omitempty" xml:"DestinationChildInstanceTypes,omitempty" type:"Repeated"`
	// The prefix list to be matched.
	//
	// The CIDR blocks in the prefix list must be in CIDR format. You can enter up to 64 CIDR blocks.
	//
	// example:
	//
	// ["10.10.10.0/24"]
	DestinationCidrBlocks []*string `json:"DestinationCidrBlocks,omitempty" xml:"DestinationCidrBlocks,omitempty" type:"Repeated"`
	// The IDs of the destination instances to be matched. You can enter the IDs of the following types of instances:
	//
	// - Virtual private cloud (VPC)
	//
	// - Virtual border router (VBR)
	//
	// - Cloud Connect Network (CCN)
	//
	// - Smart Access Gateway (SAG)
	//
	// - IPsec-VPN connection
	//
	// You can enter up to 64 instance IDs.
	//
	// > The destination instance ID list takes effect only when the transmission direction of the route map is set to outbound from the regional gateway and the destination instances are deployed in the local region.
	//
	// example:
	//
	// ["vpc-avcdsg34ds****"]
	DestinationInstanceIds []*string `json:"DestinationInstanceIds,omitempty" xml:"DestinationInstanceIds,omitempty" type:"Repeated"`
	// Specifies whether to enable the reverse match mode for the destination instance ID list. Valid values:
	//
	// - **false*	- (default): disables the reverse match mode. A route matches the condition if its destination instance ID is in the **DestinationInstanceIds.N*	- list.
	//
	// - **true**: enables the reverse match mode. A route matches the condition if its destination instance ID is not in the **DestinationInstanceIds.N*	- list.
	//
	// example:
	//
	// false
	DestinationInstanceIdsReverseMatch *bool `json:"DestinationInstanceIdsReverseMatch,omitempty" xml:"DestinationInstanceIdsReverseMatch,omitempty"`
	// The IDs of the destination regions to be matched. You can enter up to 64 region IDs.
	DestinationRegionIds []*string `json:"DestinationRegionIds,omitempty" xml:"DestinationRegionIds,omitempty" type:"Repeated"`
	// The IDs of the destination route tables to be matched. You can enter up to 64 route table IDs.
	//
	// > The destination route table ID list takes effect only when the transmission direction of the route map is set to outbound from the regional gateway and the destination route tables belong to network instances in the local region.
	//
	// example:
	//
	// ["vtb-adfg53c322v****"]
	DestinationRouteTableIds []*string `json:"DestinationRouteTableIds,omitempty" xml:"DestinationRouteTableIds,omitempty" type:"Repeated"`
	// The action that is performed when a route meets all match conditions. Valid values:
	//
	// - **Permit**: Permits the matched route.
	//
	// - **Deny**: Denies the matched route.
	//
	// This parameter is required.
	//
	// example:
	//
	// Permit
	MapResult *string `json:"MapResult,omitempty" xml:"MapResult,omitempty"`
	// The IP address family of the route to be matched. Valid values:
	//
	// - **IPv4**: matches only IPv4 routes.
	//
	// - **IPv6**: matches only IPv6 routes.
	//
	// If this parameter is left empty, all types of routes are matched.
	//
	// example:
	//
	// IPv4
	MatchAddressType *string `json:"MatchAddressType,omitempty" xml:"MatchAddressType,omitempty"`
	// The AS path list to be matched.
	//
	// > Only AS SEQUENCE is supported. AS SET, AS CONFED SEQUENCE, and AS CONFED SET are not supported. You can specify only a list of AS numbers. Sets and sublists are not supported.
	//
	// example:
	//
	// [65501]
	MatchAsns []*int32 `json:"MatchAsns,omitempty" xml:"MatchAsns,omitempty" type:"Repeated"`
	// The community set to be matched.
	//
	// Each community must be in the `n:m` format, where `n` and `m` are integers from **1*	- to **65535**. Communities must comply with RFC 1997. Large communities defined in RFC 8092 are not supported.
	//
	// You can enter up to 64 communities.
	//
	// > Incorrect community configurations may prevent routes from being advertised to the on-premises data center.
	//
	// example:
	//
	// ["65501:1"]
	MatchCommunitySet []*string `json:"MatchCommunitySet,omitempty" xml:"MatchCommunitySet,omitempty" type:"Repeated"`
	// Policy priority of the next route map to be associated.
	//
	// - You can set policy priority of the associated route map only when **MapResult*	- is set to **Permit**. Only permitted routes are evaluated against the next associated route map.
	//
	// - The next route map to be associated must be applied in the same region and transmission direction as the current route map.
	//
	// - Policy priority of the next associated route map must be lower (policy priority value must be greater) than that of the current route map.
	//
	// example:
	//
	// 20
	NextPriority *int32 `json:"NextPriority,omitempty" xml:"NextPriority,omitempty"`
	// The community set to be operated on.
	//
	// Each community must be in the `n:m` format, where `n` and `m` are integers from **1*	- to **65535**. Communities must comply with RFC 1997. Large communities defined in RFC 8092 are not supported.
	//
	// You can enter up to 32 communities.
	//
	// > Incorrect community configurations may prevent routes from being advertised to the on-premises data center.
	//
	// example:
	//
	// ["65501:1"]
	OperateCommunitySet []*string `json:"OperateCommunitySet,omitempty" xml:"OperateCommunitySet,omitempty" type:"Repeated"`
	OwnerAccount        *string   `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId             *int64    `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The priority of the route. This action is performed when a route meets the match conditions.
	//
	// Valid values: **1*	- to **100**. The default value is **50**. A smaller value indicates a higher priority.
	//
	// example:
	//
	// 22
	Preference *int32 `json:"Preference,omitempty" xml:"Preference,omitempty"`
	// The AS path to be prepended when the regional gateway accepts a route or performs a publish route entry.
	//
	// The requirements for prepending an AS path vary based on the application direction of the routing policy:
	//
	// - When configuring an additional AS path in the inbound direction to the regional gateway, the match conditions must include the source instance ID list and source region, and the source region must be the same as the region where the routing policy is applied.
	//
	// - When configuring an additional AS path in the outbound direction from the regional gateway, the match conditions must include the destination instance ID list.
	//
	// This parameter indicates the operation to execute after the routing passes the match conditions.
	//
	// example:
	//
	// [65501]
	PrependAsPath []*int64 `json:"PrependAsPath,omitempty" xml:"PrependAsPath,omitempty" type:"Repeated"`
	// The policy priority. Valid values: **1*	- to **100**. A smaller value indicates a higher priority.
	//
	// > The policy priority of each route map applied in the same region and transmission direction must be unique. When the system executes a route map, it starts matching conditional statements from the route map with the smallest policy priority value. Therefore, when specifying the policy priority of a route map, ensure it meets the expected matching order of statements.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10
	Priority             *int32  `json:"Priority,omitempty" xml:"Priority,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The ID of the route map.
	//
	// This parameter is required.
	//
	// example:
	//
	// cenrmap-abcdedfghij****
	RouteMapId *string `json:"RouteMapId,omitempty" xml:"RouteMapId,omitempty"`
	// The types of the routes to be matched. Valid values:
	//
	// - **System**: system route, which is automatically generated by the system.
	//
	// - **Custom**: custom route, which is manually added by users.
	//
	// - **BGP**: BGP route, which is propagated through the BGP routing protocol.
	//
	// example:
	//
	// ["System"]
	RouteTypes []*string `json:"RouteTypes,omitempty" xml:"RouteTypes,omitempty" type:"Repeated"`
	// The types of the source instances to be matched. Valid values:
	//
	// - **VPC**: VPC
	//
	// - **VBR**: border router instance.
	//
	// - **CCN**: CCN
	//
	// - **VPN**: VPN gateway instance or IPsec-VPN connection
	//
	//
	//
	//     - If an IPsec-VPN connection or SSL server is attached to a VPN gateway instance, the VPC associated with the VPN gateway instance must be connected to a forward router instance, and the VPN gateway instance must run the BGP dynamic routing protocol for this parameter to take effect.
	//
	//     - If an IPsec-VPN connection is directly attached to a forward router instance, this parameter takes effect.
	//
	// example:
	//
	// ["VPC"]
	SourceChildInstanceTypes []*string `json:"SourceChildInstanceTypes,omitempty" xml:"SourceChildInstanceTypes,omitempty" type:"Repeated"`
	// The IDs of the source instances to be matched. You can enter the IDs of the following types of instances:
	//
	// - Virtual private cloud (VPC)
	//
	// - Virtual border router (VBR)
	//
	// - Cloud Connect Network (CCN)
	//
	// - Smart Access Gateway (SAG)
	//
	// - IPsec-VPN connection
	//
	// You can enter up to 64 instance IDs.
	//
	// example:
	//
	// ["vpc-afsfdf5435vcvc****"]
	SourceInstanceIds []*string `json:"SourceInstanceIds,omitempty" xml:"SourceInstanceIds,omitempty" type:"Repeated"`
	// Specifies whether to enable the reverse match mode for the source instance ID list. Valid values:
	//
	// - **false*	- (default): disables the reverse match mode. A route matches the condition if its source instance ID is in the **SourceInstanceIds.N*	- list.
	//
	// - **true**: enables the reverse match mode. A route matches the condition if its source instance ID is not in the **SourceInstanceIds.N*	- list.
	//
	// example:
	//
	// false
	SourceInstanceIdsReverseMatch *bool `json:"SourceInstanceIdsReverseMatch,omitempty" xml:"SourceInstanceIdsReverseMatch,omitempty"`
	// The IDs of the source regions to be matched. You can enter up to 64 region IDs.
	//
	// You can call the [DescribeChildInstanceRegions](https://help.aliyun.com/document_detail/132080.html) operation to query region IDs.
	//
	// example:
	//
	// ["cn-beijing"]
	SourceRegionIds []*string `json:"SourceRegionIds,omitempty" xml:"SourceRegionIds,omitempty" type:"Repeated"`
	// The IDs of the source route tables to be matched. You can enter up to 64 route table IDs.
	//
	// example:
	//
	// ["vtb-acdbvtbr342cd****"]
	SourceRouteTableIds []*string `json:"SourceRouteTableIds,omitempty" xml:"SourceRouteTableIds,omitempty" type:"Repeated"`
}

func (s ModifyCenRouteMapRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyCenRouteMapRequest) GoString() string {
	return s.String()
}

func (s *ModifyCenRouteMapRequest) GetAsPathMatchMode() *string {
	return s.AsPathMatchMode
}

func (s *ModifyCenRouteMapRequest) GetCenId() *string {
	return s.CenId
}

func (s *ModifyCenRouteMapRequest) GetCenRegionId() *string {
	return s.CenRegionId
}

func (s *ModifyCenRouteMapRequest) GetCidrMatchMode() *string {
	return s.CidrMatchMode
}

func (s *ModifyCenRouteMapRequest) GetCommunityMatchMode() *string {
	return s.CommunityMatchMode
}

func (s *ModifyCenRouteMapRequest) GetCommunityOperateMode() *string {
	return s.CommunityOperateMode
}

func (s *ModifyCenRouteMapRequest) GetDescription() *string {
	return s.Description
}

func (s *ModifyCenRouteMapRequest) GetDestinationChildInstanceTypes() []*string {
	return s.DestinationChildInstanceTypes
}

func (s *ModifyCenRouteMapRequest) GetDestinationCidrBlocks() []*string {
	return s.DestinationCidrBlocks
}

func (s *ModifyCenRouteMapRequest) GetDestinationInstanceIds() []*string {
	return s.DestinationInstanceIds
}

func (s *ModifyCenRouteMapRequest) GetDestinationInstanceIdsReverseMatch() *bool {
	return s.DestinationInstanceIdsReverseMatch
}

func (s *ModifyCenRouteMapRequest) GetDestinationRegionIds() []*string {
	return s.DestinationRegionIds
}

func (s *ModifyCenRouteMapRequest) GetDestinationRouteTableIds() []*string {
	return s.DestinationRouteTableIds
}

func (s *ModifyCenRouteMapRequest) GetMapResult() *string {
	return s.MapResult
}

func (s *ModifyCenRouteMapRequest) GetMatchAddressType() *string {
	return s.MatchAddressType
}

func (s *ModifyCenRouteMapRequest) GetMatchAsns() []*int32 {
	return s.MatchAsns
}

func (s *ModifyCenRouteMapRequest) GetMatchCommunitySet() []*string {
	return s.MatchCommunitySet
}

func (s *ModifyCenRouteMapRequest) GetNextPriority() *int32 {
	return s.NextPriority
}

func (s *ModifyCenRouteMapRequest) GetOperateCommunitySet() []*string {
	return s.OperateCommunitySet
}

func (s *ModifyCenRouteMapRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *ModifyCenRouteMapRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *ModifyCenRouteMapRequest) GetPreference() *int32 {
	return s.Preference
}

func (s *ModifyCenRouteMapRequest) GetPrependAsPath() []*int64 {
	return s.PrependAsPath
}

func (s *ModifyCenRouteMapRequest) GetPriority() *int32 {
	return s.Priority
}

func (s *ModifyCenRouteMapRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *ModifyCenRouteMapRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *ModifyCenRouteMapRequest) GetRouteMapId() *string {
	return s.RouteMapId
}

func (s *ModifyCenRouteMapRequest) GetRouteTypes() []*string {
	return s.RouteTypes
}

func (s *ModifyCenRouteMapRequest) GetSourceChildInstanceTypes() []*string {
	return s.SourceChildInstanceTypes
}

func (s *ModifyCenRouteMapRequest) GetSourceInstanceIds() []*string {
	return s.SourceInstanceIds
}

func (s *ModifyCenRouteMapRequest) GetSourceInstanceIdsReverseMatch() *bool {
	return s.SourceInstanceIdsReverseMatch
}

func (s *ModifyCenRouteMapRequest) GetSourceRegionIds() []*string {
	return s.SourceRegionIds
}

func (s *ModifyCenRouteMapRequest) GetSourceRouteTableIds() []*string {
	return s.SourceRouteTableIds
}

func (s *ModifyCenRouteMapRequest) SetAsPathMatchMode(v string) *ModifyCenRouteMapRequest {
	s.AsPathMatchMode = &v
	return s
}

func (s *ModifyCenRouteMapRequest) SetCenId(v string) *ModifyCenRouteMapRequest {
	s.CenId = &v
	return s
}

func (s *ModifyCenRouteMapRequest) SetCenRegionId(v string) *ModifyCenRouteMapRequest {
	s.CenRegionId = &v
	return s
}

func (s *ModifyCenRouteMapRequest) SetCidrMatchMode(v string) *ModifyCenRouteMapRequest {
	s.CidrMatchMode = &v
	return s
}

func (s *ModifyCenRouteMapRequest) SetCommunityMatchMode(v string) *ModifyCenRouteMapRequest {
	s.CommunityMatchMode = &v
	return s
}

func (s *ModifyCenRouteMapRequest) SetCommunityOperateMode(v string) *ModifyCenRouteMapRequest {
	s.CommunityOperateMode = &v
	return s
}

func (s *ModifyCenRouteMapRequest) SetDescription(v string) *ModifyCenRouteMapRequest {
	s.Description = &v
	return s
}

func (s *ModifyCenRouteMapRequest) SetDestinationChildInstanceTypes(v []*string) *ModifyCenRouteMapRequest {
	s.DestinationChildInstanceTypes = v
	return s
}

func (s *ModifyCenRouteMapRequest) SetDestinationCidrBlocks(v []*string) *ModifyCenRouteMapRequest {
	s.DestinationCidrBlocks = v
	return s
}

func (s *ModifyCenRouteMapRequest) SetDestinationInstanceIds(v []*string) *ModifyCenRouteMapRequest {
	s.DestinationInstanceIds = v
	return s
}

func (s *ModifyCenRouteMapRequest) SetDestinationInstanceIdsReverseMatch(v bool) *ModifyCenRouteMapRequest {
	s.DestinationInstanceIdsReverseMatch = &v
	return s
}

func (s *ModifyCenRouteMapRequest) SetDestinationRegionIds(v []*string) *ModifyCenRouteMapRequest {
	s.DestinationRegionIds = v
	return s
}

func (s *ModifyCenRouteMapRequest) SetDestinationRouteTableIds(v []*string) *ModifyCenRouteMapRequest {
	s.DestinationRouteTableIds = v
	return s
}

func (s *ModifyCenRouteMapRequest) SetMapResult(v string) *ModifyCenRouteMapRequest {
	s.MapResult = &v
	return s
}

func (s *ModifyCenRouteMapRequest) SetMatchAddressType(v string) *ModifyCenRouteMapRequest {
	s.MatchAddressType = &v
	return s
}

func (s *ModifyCenRouteMapRequest) SetMatchAsns(v []*int32) *ModifyCenRouteMapRequest {
	s.MatchAsns = v
	return s
}

func (s *ModifyCenRouteMapRequest) SetMatchCommunitySet(v []*string) *ModifyCenRouteMapRequest {
	s.MatchCommunitySet = v
	return s
}

func (s *ModifyCenRouteMapRequest) SetNextPriority(v int32) *ModifyCenRouteMapRequest {
	s.NextPriority = &v
	return s
}

func (s *ModifyCenRouteMapRequest) SetOperateCommunitySet(v []*string) *ModifyCenRouteMapRequest {
	s.OperateCommunitySet = v
	return s
}

func (s *ModifyCenRouteMapRequest) SetOwnerAccount(v string) *ModifyCenRouteMapRequest {
	s.OwnerAccount = &v
	return s
}

func (s *ModifyCenRouteMapRequest) SetOwnerId(v int64) *ModifyCenRouteMapRequest {
	s.OwnerId = &v
	return s
}

func (s *ModifyCenRouteMapRequest) SetPreference(v int32) *ModifyCenRouteMapRequest {
	s.Preference = &v
	return s
}

func (s *ModifyCenRouteMapRequest) SetPrependAsPath(v []*int64) *ModifyCenRouteMapRequest {
	s.PrependAsPath = v
	return s
}

func (s *ModifyCenRouteMapRequest) SetPriority(v int32) *ModifyCenRouteMapRequest {
	s.Priority = &v
	return s
}

func (s *ModifyCenRouteMapRequest) SetResourceOwnerAccount(v string) *ModifyCenRouteMapRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *ModifyCenRouteMapRequest) SetResourceOwnerId(v int64) *ModifyCenRouteMapRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *ModifyCenRouteMapRequest) SetRouteMapId(v string) *ModifyCenRouteMapRequest {
	s.RouteMapId = &v
	return s
}

func (s *ModifyCenRouteMapRequest) SetRouteTypes(v []*string) *ModifyCenRouteMapRequest {
	s.RouteTypes = v
	return s
}

func (s *ModifyCenRouteMapRequest) SetSourceChildInstanceTypes(v []*string) *ModifyCenRouteMapRequest {
	s.SourceChildInstanceTypes = v
	return s
}

func (s *ModifyCenRouteMapRequest) SetSourceInstanceIds(v []*string) *ModifyCenRouteMapRequest {
	s.SourceInstanceIds = v
	return s
}

func (s *ModifyCenRouteMapRequest) SetSourceInstanceIdsReverseMatch(v bool) *ModifyCenRouteMapRequest {
	s.SourceInstanceIdsReverseMatch = &v
	return s
}

func (s *ModifyCenRouteMapRequest) SetSourceRegionIds(v []*string) *ModifyCenRouteMapRequest {
	s.SourceRegionIds = v
	return s
}

func (s *ModifyCenRouteMapRequest) SetSourceRouteTableIds(v []*string) *ModifyCenRouteMapRequest {
	s.SourceRouteTableIds = v
	return s
}

func (s *ModifyCenRouteMapRequest) Validate() error {
	return dara.Validate(s)
}
