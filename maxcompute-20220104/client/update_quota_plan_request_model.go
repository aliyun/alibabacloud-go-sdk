// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateQuotaPlanRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v string) *UpdateQuotaPlanRequest
	GetBody() *string
	SetRegion(v string) *UpdateQuotaPlanRequest
	GetRegion() *string
	SetTenantId(v string) *UpdateQuotaPlanRequest
	GetTenantId() *string
}

type UpdateQuotaPlanRequest struct {
	// The JSON object that contains the plan name and quota configurations. Each item in quota.subQuotaInfoList must include the nickName of the secondary quota. If the request body contains a tenant ID or region ID, it must match the tenant ID and region ID of the current request. Replace the quota and CU values in the example with the current configurations of the target plan.
	//
	// example:
	//
	// {
	//
	//   "name": "business_hours",
	//
	//   "quota": {
	//
	//     "nickName": "example_compute_p",
	//
	//     "parameter": {
	//
	//       "minCU": 40,
	//
	//       "maxCU": 40
	//
	//     },
	//
	//     "subQuotaInfoList": [
	//
	//       {
	//
	//         "nickName": "example_compute_batch",
	//
	//         "type": "FUXI_ONLINE",
	//
	//         "parameter": {
	//
	//           "minCU": 40,
	//
	//           "maxCU": 40
	//
	//         }
	//
	//       }
	//
	//     ]
	//
	//   }
	//
	// }
	Body *string `json:"body,omitempty" xml:"body,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The tenant ID.
	//
	// example:
	//
	// 478403690625249
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s UpdateQuotaPlanRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateQuotaPlanRequest) GoString() string {
	return s.String()
}

func (s *UpdateQuotaPlanRequest) GetBody() *string {
	return s.Body
}

func (s *UpdateQuotaPlanRequest) GetRegion() *string {
	return s.Region
}

func (s *UpdateQuotaPlanRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *UpdateQuotaPlanRequest) SetBody(v string) *UpdateQuotaPlanRequest {
	s.Body = &v
	return s
}

func (s *UpdateQuotaPlanRequest) SetRegion(v string) *UpdateQuotaPlanRequest {
	s.Region = &v
	return s
}

func (s *UpdateQuotaPlanRequest) SetTenantId(v string) *UpdateQuotaPlanRequest {
	s.TenantId = &v
	return s
}

func (s *UpdateQuotaPlanRequest) Validate() error {
	return dara.Validate(s)
}
