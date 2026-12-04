// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteCrossRegionReplicationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetTenantId(v string) *DeleteCrossRegionReplicationRequest
	GetTenantId() *string
}

type DeleteCrossRegionReplicationRequest struct {
	// Optional. The server determines the tenant based on the caller identity. Specifying this parameter does not change the tenant to which the operation belongs.
	//
	// example:
	//
	// 1000000000000000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s DeleteCrossRegionReplicationRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteCrossRegionReplicationRequest) GoString() string {
	return s.String()
}

func (s *DeleteCrossRegionReplicationRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *DeleteCrossRegionReplicationRequest) SetTenantId(v string) *DeleteCrossRegionReplicationRequest {
	s.TenantId = &v
	return s
}

func (s *DeleteCrossRegionReplicationRequest) Validate() error {
	return dara.Validate(s)
}
