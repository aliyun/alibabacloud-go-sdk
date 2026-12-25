// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddPoolEndpointServiceWhitelistUidsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndpointServiceWhitelistUids(v []*string) *AddPoolEndpointServiceWhitelistUidsRequest
	GetEndpointServiceWhitelistUids() []*string
	SetPoolId(v string) *AddPoolEndpointServiceWhitelistUidsRequest
	GetPoolId() *string
	SetRegionId(v string) *AddPoolEndpointServiceWhitelistUidsRequest
	GetRegionId() *string
}

type AddPoolEndpointServiceWhitelistUidsRequest struct {
	// The list of user account UIDs to add to the endpoint service whitelist. You can specify up to 19 UIDs, and the total number of UIDs in the whitelist cannot exceed 19 after you deduplicate and merge them. This operation uses append semantics (not overwrite): UIDs that are already in the whitelist are idempotently skipped. For cross-account access, add the UID of the target computing account. After the configuration takes effect, the user account can create an endpoint for this pool. The acceptance is returned via synchronization, and the actual effect converges through asynchronous orchestration.
	//
	// This parameter is required.
	EndpointServiceWhitelistUids []*string `json:"EndpointServiceWhitelistUids,omitempty" xml:"EndpointServiceWhitelistUids,omitempty" type:"Repeated"`
	// The ID of the pool to which you want to add the whitelist.
	//
	// This parameter is required.
	//
	// example:
	//
	// kvcs-pool-xxx
	PoolId *string `json:"PoolId,omitempty" xml:"PoolId,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s AddPoolEndpointServiceWhitelistUidsRequest) String() string {
	return dara.Prettify(s)
}

func (s AddPoolEndpointServiceWhitelistUidsRequest) GoString() string {
	return s.String()
}

func (s *AddPoolEndpointServiceWhitelistUidsRequest) GetEndpointServiceWhitelistUids() []*string {
	return s.EndpointServiceWhitelistUids
}

func (s *AddPoolEndpointServiceWhitelistUidsRequest) GetPoolId() *string {
	return s.PoolId
}

func (s *AddPoolEndpointServiceWhitelistUidsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *AddPoolEndpointServiceWhitelistUidsRequest) SetEndpointServiceWhitelistUids(v []*string) *AddPoolEndpointServiceWhitelistUidsRequest {
	s.EndpointServiceWhitelistUids = v
	return s
}

func (s *AddPoolEndpointServiceWhitelistUidsRequest) SetPoolId(v string) *AddPoolEndpointServiceWhitelistUidsRequest {
	s.PoolId = &v
	return s
}

func (s *AddPoolEndpointServiceWhitelistUidsRequest) SetRegionId(v string) *AddPoolEndpointServiceWhitelistUidsRequest {
	s.RegionId = &v
	return s
}

func (s *AddPoolEndpointServiceWhitelistUidsRequest) Validate() error {
	return dara.Validate(s)
}
