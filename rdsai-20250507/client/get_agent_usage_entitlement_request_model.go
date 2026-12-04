// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAgentUsageEntitlementRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetAgentUsageEntitlementRequest struct {
}

func (s GetAgentUsageEntitlementRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAgentUsageEntitlementRequest) GoString() string {
	return s.String()
}

func (s *GetAgentUsageEntitlementRequest) Validate() error {
	return dara.Validate(s)
}
