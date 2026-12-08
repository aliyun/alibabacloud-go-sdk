// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCreditsQuotaResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetQuota(v int64) *GetCreditsQuotaResponseBody
	GetQuota() *int64
	SetRequestId(v string) *GetCreditsQuotaResponseBody
	GetRequestId() *string
}

type GetCreditsQuotaResponseBody struct {
	// The monthly Credits usage quota configuration for the OSS Agent Alibaba Cloud account.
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

func (s GetCreditsQuotaResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetCreditsQuotaResponseBody) GoString() string {
	return s.String()
}

func (s *GetCreditsQuotaResponseBody) GetQuota() *int64 {
	return s.Quota
}

func (s *GetCreditsQuotaResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetCreditsQuotaResponseBody) SetQuota(v int64) *GetCreditsQuotaResponseBody {
	s.Quota = &v
	return s
}

func (s *GetCreditsQuotaResponseBody) SetRequestId(v string) *GetCreditsQuotaResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetCreditsQuotaResponseBody) Validate() error {
	return dara.Validate(s)
}
