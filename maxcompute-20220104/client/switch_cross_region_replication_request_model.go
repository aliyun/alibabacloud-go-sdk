// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSwitchCrossRegionReplicationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetTenantId(v string) *SwitchCrossRegionReplicationRequest
	GetTenantId() *string
}

type SwitchCrossRegionReplicationRequest struct {
	// This parameter is optional. The server uses the tenant ID associated with the current request identity to verify project ownership. Specifying this parameter does not change the tenant that performs the operation.
	//
	// example:
	//
	// 1000000000000000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s SwitchCrossRegionReplicationRequest) String() string {
	return dara.Prettify(s)
}

func (s SwitchCrossRegionReplicationRequest) GoString() string {
	return s.String()
}

func (s *SwitchCrossRegionReplicationRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *SwitchCrossRegionReplicationRequest) SetTenantId(v string) *SwitchCrossRegionReplicationRequest {
	s.TenantId = &v
	return s
}

func (s *SwitchCrossRegionReplicationRequest) Validate() error {
	return dara.Validate(s)
}
