// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckTenantCustomDomainRequest interface {
	dara.Model
	String() string
	GoString() string
}

type CheckTenantCustomDomainRequest struct {
}

func (s CheckTenantCustomDomainRequest) String() string {
	return dara.Prettify(s)
}

func (s CheckTenantCustomDomainRequest) GoString() string {
	return s.String()
}

func (s *CheckTenantCustomDomainRequest) Validate() error {
	return dara.Validate(s)
}
