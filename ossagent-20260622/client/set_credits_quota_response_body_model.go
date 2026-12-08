// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetCreditsQuotaResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetQuota(v int64) *SetCreditsQuotaResponseBody
	GetQuota() *int64
	SetRequestId(v string) *SetCreditsQuotaResponseBody
	GetRequestId() *string
}

type SetCreditsQuotaResponseBody struct {
	// The monthly OSS Agent Credits usage quota configuration for the Alibaba Cloud account.
	//
	// example:
	//
	// 1500
	Quota *int64 `json:"quota,omitempty" xml:"quota,omitempty"`
	// Id of the request
	//
	// example:
	//
	// UUID
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s SetCreditsQuotaResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SetCreditsQuotaResponseBody) GoString() string {
	return s.String()
}

func (s *SetCreditsQuotaResponseBody) GetQuota() *int64 {
	return s.Quota
}

func (s *SetCreditsQuotaResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SetCreditsQuotaResponseBody) SetQuota(v int64) *SetCreditsQuotaResponseBody {
	s.Quota = &v
	return s
}

func (s *SetCreditsQuotaResponseBody) SetRequestId(v string) *SetCreditsQuotaResponseBody {
	s.RequestId = &v
	return s
}

func (s *SetCreditsQuotaResponseBody) Validate() error {
	return dara.Validate(s)
}
