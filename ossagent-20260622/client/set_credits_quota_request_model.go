// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetCreditsQuotaRequest interface {
	dara.Model
	String() string
	GoString() string
	SetQuota(v int64) *SetCreditsQuotaRequest
	GetQuota() *int64
}

type SetCreditsQuotaRequest struct {
	// The monthly OSS Agent Credits usage quota configuration for the Alibaba Cloud account.
	//
	// example:
	//
	// 1500
	Quota *int64 `json:"quota,omitempty" xml:"quota,omitempty"`
}

func (s SetCreditsQuotaRequest) String() string {
	return dara.Prettify(s)
}

func (s SetCreditsQuotaRequest) GoString() string {
	return s.String()
}

func (s *SetCreditsQuotaRequest) GetQuota() *int64 {
	return s.Quota
}

func (s *SetCreditsQuotaRequest) SetQuota(v int64) *SetCreditsQuotaRequest {
	s.Quota = &v
	return s
}

func (s *SetCreditsQuotaRequest) Validate() error {
	return dara.Validate(s)
}
