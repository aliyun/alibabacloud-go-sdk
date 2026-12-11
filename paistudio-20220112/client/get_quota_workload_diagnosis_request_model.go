// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetQuotaWorkloadDiagnosisRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetQuotaWorkloadDiagnosisRequest struct {
}

func (s GetQuotaWorkloadDiagnosisRequest) String() string {
	return dara.Prettify(s)
}

func (s GetQuotaWorkloadDiagnosisRequest) GoString() string {
	return s.String()
}

func (s *GetQuotaWorkloadDiagnosisRequest) Validate() error {
	return dara.Validate(s)
}
