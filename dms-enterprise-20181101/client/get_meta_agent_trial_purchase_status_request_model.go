// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMetaAgentTrialPurchaseStatusRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetMetaAgentTrialPurchaseStatusRequest struct {
}

func (s GetMetaAgentTrialPurchaseStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s GetMetaAgentTrialPurchaseStatusRequest) GoString() string {
	return s.String()
}

func (s *GetMetaAgentTrialPurchaseStatusRequest) Validate() error {
	return dara.Validate(s)
}
