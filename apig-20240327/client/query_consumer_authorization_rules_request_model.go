// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryConsumerAuthorizationRulesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetApiNameLike(v string) *QueryConsumerAuthorizationRulesRequest
	GetApiNameLike() *string
	SetConsumerGroupId(v string) *QueryConsumerAuthorizationRulesRequest
	GetConsumerGroupId() *string
	SetConsumerGroupNameLike(v string) *QueryConsumerAuthorizationRulesRequest
	GetConsumerGroupNameLike() *string
	SetConsumerId(v string) *QueryConsumerAuthorizationRulesRequest
	GetConsumerId() *string
	SetConsumerNameLike(v string) *QueryConsumerAuthorizationRulesRequest
	GetConsumerNameLike() *string
	SetEnvironmentId(v string) *QueryConsumerAuthorizationRulesRequest
	GetEnvironmentId() *string
	SetGatewayId(v string) *QueryConsumerAuthorizationRulesRequest
	GetGatewayId() *string
	SetGroupByApi(v bool) *QueryConsumerAuthorizationRulesRequest
	GetGroupByApi() *bool
	SetPageNumber(v int32) *QueryConsumerAuthorizationRulesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *QueryConsumerAuthorizationRulesRequest
	GetPageSize() *int32
	SetParentResourceId(v string) *QueryConsumerAuthorizationRulesRequest
	GetParentResourceId() *string
	SetPrincipalType(v string) *QueryConsumerAuthorizationRulesRequest
	GetPrincipalType() *string
	SetResourceId(v string) *QueryConsumerAuthorizationRulesRequest
	GetResourceId() *string
	SetResourceType(v string) *QueryConsumerAuthorizationRulesRequest
	GetResourceType() *string
	SetResourceTypes(v string) *QueryConsumerAuthorizationRulesRequest
	GetResourceTypes() *string
}

type QueryConsumerAuthorizationRulesRequest struct {
	// The API name.
	//
	// example:
	//
	// api-xx
	ApiNameLike *string `json:"apiNameLike,omitempty" xml:"apiNameLike,omitempty"`
	// The consumer group ID. If specified, the authorization rules of this consumer group are queried. You must specify at least one of the following parameters as a query condition: resourceId, parentResourceId, consumerId, and consumerGroupId.
	//
	// example:
	//
	// csg-8c13d2b4f8a1
	ConsumerGroupId *string `json:"consumerGroupId,omitempty" xml:"consumerGroupId,omitempty"`
	// The consumer group name for fuzzy match.
	//
	// example:
	//
	// team
	ConsumerGroupNameLike *string `json:"consumerGroupNameLike,omitempty" xml:"consumerGroupNameLike,omitempty"`
	// The consumer ID. You must specify at least one of the following parameters as a query condition: resourceId, parentResourceId, consumerId, and consumerGroupId.
	//
	// example:
	//
	// cs-ct21c16m1hkp64hk6qmg
	ConsumerId *string `json:"consumerId,omitempty" xml:"consumerId,omitempty"`
	// The consumer name.
	//
	// example:
	//
	// consumer-xxx
	ConsumerNameLike *string `json:"consumerNameLike,omitempty" xml:"consumerNameLike,omitempty"`
	// Deprecated
	//
	// The environment ID.
	//
	// example:
	//
	// env-cpqnr6tlhtgubc***
	EnvironmentId *string `json:"environmentId,omitempty" xml:"environmentId,omitempty"`
	// The gateway ID. When provided, the server validates ownership and filters by the unique active default environment of this gateway. When provided together with environmentId, both must belong to the same gateway.
	//
	// example:
	//
	// gw-xxxxxxxx
	GatewayId *string `json:"gatewayId,omitempty" xml:"gatewayId,omitempty"`
	// Specifies whether to group by API.
	//
	// example:
	//
	// true
	GroupByApi *bool `json:"groupByApi,omitempty" xml:"groupByApi,omitempty"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The page size.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The parent resource ID. You must specify at least one of the following parameters as a query condition: resourceId, parentResourceId, consumerId, and consumerGroupId.
	//
	// example:
	//
	// ha-cn-li942gy8p01
	ParentResourceId *string `json:"parentResourceId,omitempty" xml:"parentResourceId,omitempty"`
	// The principal type. Valid values: Consumer and ConsumerGroup.
	//
	// example:
	//
	// ConsumerGroup
	PrincipalType *string `json:"principalType,omitempty" xml:"principalType,omitempty"`
	// The resource ID. You must specify at least one of the following parameters as a query condition: resourceId, parentResourceId, consumerId, and consumerGroupId.
	//
	// example:
	//
	// ha-cn-li942gy8p03
	ResourceId *string `json:"resourceId,omitempty" xml:"resourceId,omitempty"`
	// The resource type.
	//
	// example:
	//
	// HttpApiRoute
	ResourceType *string `json:"resourceType,omitempty" xml:"resourceType,omitempty"`
	// The service source type.
	//
	// example:
	//
	// K8S
	ResourceTypes *string `json:"resourceTypes,omitempty" xml:"resourceTypes,omitempty"`
}

func (s QueryConsumerAuthorizationRulesRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryConsumerAuthorizationRulesRequest) GoString() string {
	return s.String()
}

func (s *QueryConsumerAuthorizationRulesRequest) GetApiNameLike() *string {
	return s.ApiNameLike
}

func (s *QueryConsumerAuthorizationRulesRequest) GetConsumerGroupId() *string {
	return s.ConsumerGroupId
}

func (s *QueryConsumerAuthorizationRulesRequest) GetConsumerGroupNameLike() *string {
	return s.ConsumerGroupNameLike
}

func (s *QueryConsumerAuthorizationRulesRequest) GetConsumerId() *string {
	return s.ConsumerId
}

func (s *QueryConsumerAuthorizationRulesRequest) GetConsumerNameLike() *string {
	return s.ConsumerNameLike
}

func (s *QueryConsumerAuthorizationRulesRequest) GetEnvironmentId() *string {
	return s.EnvironmentId
}

func (s *QueryConsumerAuthorizationRulesRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *QueryConsumerAuthorizationRulesRequest) GetGroupByApi() *bool {
	return s.GroupByApi
}

func (s *QueryConsumerAuthorizationRulesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *QueryConsumerAuthorizationRulesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *QueryConsumerAuthorizationRulesRequest) GetParentResourceId() *string {
	return s.ParentResourceId
}

func (s *QueryConsumerAuthorizationRulesRequest) GetPrincipalType() *string {
	return s.PrincipalType
}

func (s *QueryConsumerAuthorizationRulesRequest) GetResourceId() *string {
	return s.ResourceId
}

func (s *QueryConsumerAuthorizationRulesRequest) GetResourceType() *string {
	return s.ResourceType
}

func (s *QueryConsumerAuthorizationRulesRequest) GetResourceTypes() *string {
	return s.ResourceTypes
}

func (s *QueryConsumerAuthorizationRulesRequest) SetApiNameLike(v string) *QueryConsumerAuthorizationRulesRequest {
	s.ApiNameLike = &v
	return s
}

func (s *QueryConsumerAuthorizationRulesRequest) SetConsumerGroupId(v string) *QueryConsumerAuthorizationRulesRequest {
	s.ConsumerGroupId = &v
	return s
}

func (s *QueryConsumerAuthorizationRulesRequest) SetConsumerGroupNameLike(v string) *QueryConsumerAuthorizationRulesRequest {
	s.ConsumerGroupNameLike = &v
	return s
}

func (s *QueryConsumerAuthorizationRulesRequest) SetConsumerId(v string) *QueryConsumerAuthorizationRulesRequest {
	s.ConsumerId = &v
	return s
}

func (s *QueryConsumerAuthorizationRulesRequest) SetConsumerNameLike(v string) *QueryConsumerAuthorizationRulesRequest {
	s.ConsumerNameLike = &v
	return s
}

func (s *QueryConsumerAuthorizationRulesRequest) SetEnvironmentId(v string) *QueryConsumerAuthorizationRulesRequest {
	s.EnvironmentId = &v
	return s
}

func (s *QueryConsumerAuthorizationRulesRequest) SetGatewayId(v string) *QueryConsumerAuthorizationRulesRequest {
	s.GatewayId = &v
	return s
}

func (s *QueryConsumerAuthorizationRulesRequest) SetGroupByApi(v bool) *QueryConsumerAuthorizationRulesRequest {
	s.GroupByApi = &v
	return s
}

func (s *QueryConsumerAuthorizationRulesRequest) SetPageNumber(v int32) *QueryConsumerAuthorizationRulesRequest {
	s.PageNumber = &v
	return s
}

func (s *QueryConsumerAuthorizationRulesRequest) SetPageSize(v int32) *QueryConsumerAuthorizationRulesRequest {
	s.PageSize = &v
	return s
}

func (s *QueryConsumerAuthorizationRulesRequest) SetParentResourceId(v string) *QueryConsumerAuthorizationRulesRequest {
	s.ParentResourceId = &v
	return s
}

func (s *QueryConsumerAuthorizationRulesRequest) SetPrincipalType(v string) *QueryConsumerAuthorizationRulesRequest {
	s.PrincipalType = &v
	return s
}

func (s *QueryConsumerAuthorizationRulesRequest) SetResourceId(v string) *QueryConsumerAuthorizationRulesRequest {
	s.ResourceId = &v
	return s
}

func (s *QueryConsumerAuthorizationRulesRequest) SetResourceType(v string) *QueryConsumerAuthorizationRulesRequest {
	s.ResourceType = &v
	return s
}

func (s *QueryConsumerAuthorizationRulesRequest) SetResourceTypes(v string) *QueryConsumerAuthorizationRulesRequest {
	s.ResourceTypes = &v
	return s
}

func (s *QueryConsumerAuthorizationRulesRequest) Validate() error {
	return dara.Validate(s)
}
