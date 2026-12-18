// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateConsumerAuthorizationRulesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAuthorizationRules(v []*CreateConsumerAuthorizationRulesRequestAuthorizationRules) *CreateConsumerAuthorizationRulesRequest
	GetAuthorizationRules() []*CreateConsumerAuthorizationRulesRequestAuthorizationRules
}

type CreateConsumerAuthorizationRulesRequest struct {
	// The consumer authorization rules.
	AuthorizationRules []*CreateConsumerAuthorizationRulesRequestAuthorizationRules `json:"authorizationRules,omitempty" xml:"authorizationRules,omitempty" type:"Repeated"`
}

func (s CreateConsumerAuthorizationRulesRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateConsumerAuthorizationRulesRequest) GoString() string {
	return s.String()
}

func (s *CreateConsumerAuthorizationRulesRequest) GetAuthorizationRules() []*CreateConsumerAuthorizationRulesRequestAuthorizationRules {
	return s.AuthorizationRules
}

func (s *CreateConsumerAuthorizationRulesRequest) SetAuthorizationRules(v []*CreateConsumerAuthorizationRulesRequestAuthorizationRules) *CreateConsumerAuthorizationRulesRequest {
	s.AuthorizationRules = v
	return s
}

func (s *CreateConsumerAuthorizationRulesRequest) Validate() error {
	if s.AuthorizationRules != nil {
		for _, item := range s.AuthorizationRules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateConsumerAuthorizationRulesRequestAuthorizationRules struct {
	// The ID of the consumer group. The ID must have the csg- prefix. This parameter is required when principalType is set to ConsumerGroup.
	//
	// example:
	//
	// csg-8c13d2b4f8a1
	ConsumerGroupId *string `json:"consumerGroupId,omitempty" xml:"consumerGroupId,omitempty"`
	// The ID of the authorized consumer. The ID must have the cs- prefix. Specify either this parameter or consumerGroupId.
	//
	// example:
	//
	// cs-example01
	ConsumerId *string `json:"consumerId,omitempty" xml:"consumerId,omitempty"`
	// The expiration mode. Currently, only LongTerm is supported.
	//
	// example:
	//
	// LongTerm
	ExpireMode *string `json:"expireMode,omitempty" xml:"expireMode,omitempty"`
	// The expiration timestamp. Unit: milliseconds.
	//
	// example:
	//
	// 1741162221
	ExpireTimestamp *int64 `json:"expireTimestamp,omitempty" xml:"expireTimestamp,omitempty"`
	// The type of the authorization principal. Valid values: Consumer and ConsumerGroup. If this parameter is left empty, the default value Consumer is used for compatibility.
	//
	// example:
	//
	// ConsumerGroup
	PrincipalType *string `json:"principalType,omitempty" xml:"principalType,omitempty"`
	// The resource identifier, which is provided to non-standard code sources as a unique identifier for space reuse.
	ResourceIdentifier *CreateConsumerAuthorizationRulesRequestAuthorizationRulesResourceIdentifier `json:"resourceIdentifier,omitempty" xml:"resourceIdentifier,omitempty" type:"Struct"`
	// The type of the target resource to be authorized. This parameter determines the ID type of resourceId in resourceIdentifier.
	//
	// example:
	//
	// HttpApiRoute
	ResourceType *string `json:"resourceType,omitempty" xml:"resourceType,omitempty"`
}

func (s CreateConsumerAuthorizationRulesRequestAuthorizationRules) String() string {
	return dara.Prettify(s)
}

func (s CreateConsumerAuthorizationRulesRequestAuthorizationRules) GoString() string {
	return s.String()
}

func (s *CreateConsumerAuthorizationRulesRequestAuthorizationRules) GetConsumerGroupId() *string {
	return s.ConsumerGroupId
}

func (s *CreateConsumerAuthorizationRulesRequestAuthorizationRules) GetConsumerId() *string {
	return s.ConsumerId
}

func (s *CreateConsumerAuthorizationRulesRequestAuthorizationRules) GetExpireMode() *string {
	return s.ExpireMode
}

func (s *CreateConsumerAuthorizationRulesRequestAuthorizationRules) GetExpireTimestamp() *int64 {
	return s.ExpireTimestamp
}

func (s *CreateConsumerAuthorizationRulesRequestAuthorizationRules) GetPrincipalType() *string {
	return s.PrincipalType
}

func (s *CreateConsumerAuthorizationRulesRequestAuthorizationRules) GetResourceIdentifier() *CreateConsumerAuthorizationRulesRequestAuthorizationRulesResourceIdentifier {
	return s.ResourceIdentifier
}

func (s *CreateConsumerAuthorizationRulesRequestAuthorizationRules) GetResourceType() *string {
	return s.ResourceType
}

func (s *CreateConsumerAuthorizationRulesRequestAuthorizationRules) SetConsumerGroupId(v string) *CreateConsumerAuthorizationRulesRequestAuthorizationRules {
	s.ConsumerGroupId = &v
	return s
}

func (s *CreateConsumerAuthorizationRulesRequestAuthorizationRules) SetConsumerId(v string) *CreateConsumerAuthorizationRulesRequestAuthorizationRules {
	s.ConsumerId = &v
	return s
}

func (s *CreateConsumerAuthorizationRulesRequestAuthorizationRules) SetExpireMode(v string) *CreateConsumerAuthorizationRulesRequestAuthorizationRules {
	s.ExpireMode = &v
	return s
}

func (s *CreateConsumerAuthorizationRulesRequestAuthorizationRules) SetExpireTimestamp(v int64) *CreateConsumerAuthorizationRulesRequestAuthorizationRules {
	s.ExpireTimestamp = &v
	return s
}

func (s *CreateConsumerAuthorizationRulesRequestAuthorizationRules) SetPrincipalType(v string) *CreateConsumerAuthorizationRulesRequestAuthorizationRules {
	s.PrincipalType = &v
	return s
}

func (s *CreateConsumerAuthorizationRulesRequestAuthorizationRules) SetResourceIdentifier(v *CreateConsumerAuthorizationRulesRequestAuthorizationRulesResourceIdentifier) *CreateConsumerAuthorizationRulesRequestAuthorizationRules {
	s.ResourceIdentifier = v
	return s
}

func (s *CreateConsumerAuthorizationRulesRequestAuthorizationRules) SetResourceType(v string) *CreateConsumerAuthorizationRulesRequestAuthorizationRules {
	s.ResourceType = &v
	return s
}

func (s *CreateConsumerAuthorizationRulesRequestAuthorizationRules) Validate() error {
	if s.ResourceIdentifier != nil {
		if err := s.ResourceIdentifier.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateConsumerAuthorizationRulesRequestAuthorizationRulesResourceIdentifier struct {
	// Deprecated
	//
	// The ID of the environment to which the target resource belongs.
	//
	// example:
	//
	// env-d00000000000000000000
	EnvironmentId *string `json:"environmentId,omitempty" xml:"environmentId,omitempty"`
	// The ID of the gateway. If this field is provided, the server verifies the ownership and resolves the unique active default environment of the gateway. If this field and environmentId are provided at the same time, both must belong to the same gateway.
	//
	// example:
	//
	// gw-example01
	GatewayId *string `json:"gatewayId,omitempty" xml:"gatewayId,omitempty"`
	// The ID of the parent resource of the target resource. For example, if resourceType is set to HttpApiRoute, this parameter specifies the ID of the HTTP API to which the route belongs.
	//
	// example:
	//
	// api-example01
	ParentResourceId *string `json:"parentResourceId,omitempty" xml:"parentResourceId,omitempty"`
	// The ID of the target resource to be authorized. The required ID type is determined by resourceType, and the prefix must match.
	//
	// example:
	//
	// ha-cn-li942gy8p03
	ResourceId *string `json:"resourceId,omitempty" xml:"resourceId,omitempty"`
	// The list of resource information attached to the resource identifier.
	Resources []*string `json:"resources,omitempty" xml:"resources,omitempty" type:"Repeated"`
}

func (s CreateConsumerAuthorizationRulesRequestAuthorizationRulesResourceIdentifier) String() string {
	return dara.Prettify(s)
}

func (s CreateConsumerAuthorizationRulesRequestAuthorizationRulesResourceIdentifier) GoString() string {
	return s.String()
}

func (s *CreateConsumerAuthorizationRulesRequestAuthorizationRulesResourceIdentifier) GetEnvironmentId() *string {
	return s.EnvironmentId
}

func (s *CreateConsumerAuthorizationRulesRequestAuthorizationRulesResourceIdentifier) GetGatewayId() *string {
	return s.GatewayId
}

func (s *CreateConsumerAuthorizationRulesRequestAuthorizationRulesResourceIdentifier) GetParentResourceId() *string {
	return s.ParentResourceId
}

func (s *CreateConsumerAuthorizationRulesRequestAuthorizationRulesResourceIdentifier) GetResourceId() *string {
	return s.ResourceId
}

func (s *CreateConsumerAuthorizationRulesRequestAuthorizationRulesResourceIdentifier) GetResources() []*string {
	return s.Resources
}

func (s *CreateConsumerAuthorizationRulesRequestAuthorizationRulesResourceIdentifier) SetEnvironmentId(v string) *CreateConsumerAuthorizationRulesRequestAuthorizationRulesResourceIdentifier {
	s.EnvironmentId = &v
	return s
}

func (s *CreateConsumerAuthorizationRulesRequestAuthorizationRulesResourceIdentifier) SetGatewayId(v string) *CreateConsumerAuthorizationRulesRequestAuthorizationRulesResourceIdentifier {
	s.GatewayId = &v
	return s
}

func (s *CreateConsumerAuthorizationRulesRequestAuthorizationRulesResourceIdentifier) SetParentResourceId(v string) *CreateConsumerAuthorizationRulesRequestAuthorizationRulesResourceIdentifier {
	s.ParentResourceId = &v
	return s
}

func (s *CreateConsumerAuthorizationRulesRequestAuthorizationRulesResourceIdentifier) SetResourceId(v string) *CreateConsumerAuthorizationRulesRequestAuthorizationRulesResourceIdentifier {
	s.ResourceId = &v
	return s
}

func (s *CreateConsumerAuthorizationRulesRequestAuthorizationRulesResourceIdentifier) SetResources(v []*string) *CreateConsumerAuthorizationRulesRequestAuthorizationRulesResourceIdentifier {
	s.Resources = v
	return s
}

func (s *CreateConsumerAuthorizationRulesRequestAuthorizationRulesResourceIdentifier) Validate() error {
	return dara.Validate(s)
}
