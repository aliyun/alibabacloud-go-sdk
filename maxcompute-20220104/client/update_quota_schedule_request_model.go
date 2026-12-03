// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateQuotaScheduleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v string) *UpdateQuotaScheduleRequest
	GetBody() *string
	SetRegion(v string) *UpdateQuotaScheduleRequest
	GetRegion() *string
	SetTenantId(v string) *UpdateQuotaScheduleRequest
	GetTenantId() *string
}

type UpdateQuotaScheduleRequest struct {
	// A JSON array. For daily schedule items, specify type=daily, plan, condition.at, and timezone. Both condition.at and the optional condition.after use the 24-hour HH:mm format. The timezone defaults to UTC+8. To manually trigger an execution, send a separate item with type=once and plan. A maximum of one once item is allowed per request.
	//
	// example:
	//
	// [
	//
	//   {
	//
	//     "id": "business_hours",
	//
	//     "type": "daily",
	//
	//     "condition": {
	//
	//       "at": "08:30"
	//
	//     },
	//
	//     "plan": "business_hours",
	//
	//     "timezone": "UTC+8"
	//
	//   }
	//
	// ]
	Body *string `json:"body,omitempty" xml:"body,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-chengdu
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The tenant ID.
	//
	// example:
	//
	// 478403690625249
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s UpdateQuotaScheduleRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateQuotaScheduleRequest) GoString() string {
	return s.String()
}

func (s *UpdateQuotaScheduleRequest) GetBody() *string {
	return s.Body
}

func (s *UpdateQuotaScheduleRequest) GetRegion() *string {
	return s.Region
}

func (s *UpdateQuotaScheduleRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *UpdateQuotaScheduleRequest) SetBody(v string) *UpdateQuotaScheduleRequest {
	s.Body = &v
	return s
}

func (s *UpdateQuotaScheduleRequest) SetRegion(v string) *UpdateQuotaScheduleRequest {
	s.Region = &v
	return s
}

func (s *UpdateQuotaScheduleRequest) SetTenantId(v string) *UpdateQuotaScheduleRequest {
	s.TenantId = &v
	return s
}

func (s *UpdateQuotaScheduleRequest) Validate() error {
	return dara.Validate(s)
}
