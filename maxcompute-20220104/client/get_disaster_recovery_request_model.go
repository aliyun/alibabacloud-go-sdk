// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDisasterRecoveryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetTenantId(v string) *GetDisasterRecoveryRequest
	GetTenantId() *string
}

type GetDisasterRecoveryRequest struct {
	// You do not need to specify this parameter. The server determines the tenant based on the current caller identity. Passing this parameter does not change the query scope.
	//
	// example:
	//
	// 1234567890123456
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetDisasterRecoveryRequest) String() string {
	return dara.Prettify(s)
}

func (s GetDisasterRecoveryRequest) GoString() string {
	return s.String()
}

func (s *GetDisasterRecoveryRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetDisasterRecoveryRequest) SetTenantId(v string) *GetDisasterRecoveryRequest {
	s.TenantId = &v
	return s
}

func (s *GetDisasterRecoveryRequest) Validate() error {
	return dara.Validate(s)
}
