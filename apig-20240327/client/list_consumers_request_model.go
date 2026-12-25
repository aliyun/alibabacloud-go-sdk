// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListConsumersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescriptionLike(v string) *ListConsumersRequest
	GetDescriptionLike() *string
	SetExpireStatus(v string) *ListConsumersRequest
	GetExpireStatus() *string
	SetGatewayType(v string) *ListConsumersRequest
	GetGatewayType() *string
	SetIncludeExpirationSummary(v bool) *ListConsumersRequest
	GetIncludeExpirationSummary() *bool
	SetNameLike(v string) *ListConsumersRequest
	GetNameLike() *string
	SetPageNumber(v int32) *ListConsumersRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListConsumersRequest
	GetPageSize() *int32
	SetStatus(v string) *ListConsumersRequest
	GetStatus() *string
}

type ListConsumersRequest struct {
	// Searches for continuous text in the consumer description. Leading and trailing spaces and letter cases are ignored. If this parameter is not specified or is empty, the description is not filtered. This condition is intersected with the name, display status, and expiration status filters.
	//
	// example:
	//
	// Order service
	DescriptionLike *string `json:"descriptionLike,omitempty" xml:"descriptionLike,omitempty"`
	// The expiration status filter. Valid values: Permanent, InEffect, AboutToExpire, and Expired. You can specify multiple values separated by commas to form a union. If you do not specify this parameter, all consumers are queried. This condition is intersected with the name, description, and display status filters.
	//
	// example:
	//
	// Expired,AboutToExpire
	ExpireStatus *string `json:"expireStatus,omitempty" xml:"expireStatus,omitempty"`
	// The gateway type filter. Valid values: **AI*	- and **API**.
	//
	// example:
	//
	// AI
	GatewayType *string `json:"gatewayType,omitempty" xml:"gatewayType,omitempty"`
	// Specifies whether to return the total count of expiration reminders. Default value: false. The statistics scope is limited only by the current account and the gatewayType parameter.
	//
	// example:
	//
	// true
	IncludeExpirationSummary *bool `json:"includeExpirationSummary,omitempty" xml:"includeExpirationSummary,omitempty"`
	// Performs a fuzzy search by name.
	//
	// example:
	//
	// UI-test
	NameLike *string `json:"nameLike,omitempty" xml:"nameLike,omitempty"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of entries per page. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The display status filter. Valid values:
	//
	// - Enabled: Enabled and not expired.
	//
	// - Disabled: Disabled regardless of expiration.
	//
	// - Expired: Enabled and expired.
	//
	// If you do not specify this parameter, all consumers are queried. This condition is intersected with other filter conditions.
	//
	// example:
	//
	// Enabled
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ListConsumersRequest) String() string {
	return dara.Prettify(s)
}

func (s ListConsumersRequest) GoString() string {
	return s.String()
}

func (s *ListConsumersRequest) GetDescriptionLike() *string {
	return s.DescriptionLike
}

func (s *ListConsumersRequest) GetExpireStatus() *string {
	return s.ExpireStatus
}

func (s *ListConsumersRequest) GetGatewayType() *string {
	return s.GatewayType
}

func (s *ListConsumersRequest) GetIncludeExpirationSummary() *bool {
	return s.IncludeExpirationSummary
}

func (s *ListConsumersRequest) GetNameLike() *string {
	return s.NameLike
}

func (s *ListConsumersRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListConsumersRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListConsumersRequest) GetStatus() *string {
	return s.Status
}

func (s *ListConsumersRequest) SetDescriptionLike(v string) *ListConsumersRequest {
	s.DescriptionLike = &v
	return s
}

func (s *ListConsumersRequest) SetExpireStatus(v string) *ListConsumersRequest {
	s.ExpireStatus = &v
	return s
}

func (s *ListConsumersRequest) SetGatewayType(v string) *ListConsumersRequest {
	s.GatewayType = &v
	return s
}

func (s *ListConsumersRequest) SetIncludeExpirationSummary(v bool) *ListConsumersRequest {
	s.IncludeExpirationSummary = &v
	return s
}

func (s *ListConsumersRequest) SetNameLike(v string) *ListConsumersRequest {
	s.NameLike = &v
	return s
}

func (s *ListConsumersRequest) SetPageNumber(v int32) *ListConsumersRequest {
	s.PageNumber = &v
	return s
}

func (s *ListConsumersRequest) SetPageSize(v int32) *ListConsumersRequest {
	s.PageSize = &v
	return s
}

func (s *ListConsumersRequest) SetStatus(v string) *ListConsumersRequest {
	s.Status = &v
	return s
}

func (s *ListConsumersRequest) Validate() error {
	return dara.Validate(s)
}
