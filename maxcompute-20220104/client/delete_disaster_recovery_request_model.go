// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDisasterRecoveryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetTenantId(v string) *DeleteDisasterRecoveryRequest
	GetTenantId() *string
}

type DeleteDisasterRecoveryRequest struct {
	// This parameter is optional. The server uses the tenant ID associated with the current request identity to verify project ownership. Specifying this parameter does not change the tenant to which the operation belongs.
	//
	// example:
	//
	// 1000000000000000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s DeleteDisasterRecoveryRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteDisasterRecoveryRequest) GoString() string {
	return s.String()
}

func (s *DeleteDisasterRecoveryRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *DeleteDisasterRecoveryRequest) SetTenantId(v string) *DeleteDisasterRecoveryRequest {
	s.TenantId = &v
	return s
}

func (s *DeleteDisasterRecoveryRequest) Validate() error {
	return dara.Validate(s)
}
