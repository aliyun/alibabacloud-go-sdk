// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeHistoryEventsStatRequest interface {
	dara.Model
	String() string
	GoString() string
	SetArchiveStatus(v string) *DescribeHistoryEventsStatRequest
	GetArchiveStatus() *string
	SetFromStartTime(v string) *DescribeHistoryEventsStatRequest
	GetFromStartTime() *string
	SetOwnerAccount(v string) *DescribeHistoryEventsStatRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *DescribeHistoryEventsStatRequest
	GetOwnerId() *int64
	SetProductId(v string) *DescribeHistoryEventsStatRequest
	GetProductId() *string
	SetRegionId(v string) *DescribeHistoryEventsStatRequest
	GetRegionId() *string
	SetResourceOwnerAccount(v string) *DescribeHistoryEventsStatRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *DescribeHistoryEventsStatRequest
	GetResourceOwnerId() *int64
	SetSecurityToken(v string) *DescribeHistoryEventsStatRequest
	GetSecurityToken() *string
	SetToStartTime(v string) *DescribeHistoryEventsStatRequest
	GetToStartTime() *string
}

type DescribeHistoryEventsStatRequest struct {
	// The event status. Valid values:
	//
	// - Archived: Archived.
	//
	// - UnArchived: Unarchived.
	//
	// - All: All.
	//
	// example:
	//
	// All
	ArchiveStatus *string `json:"ArchiveStatus,omitempty" xml:"ArchiveStatus,omitempty"`
	// The start time of the time range for task start times. This parameter specifies that only tasks that started after this time are queried. Specify the time in the ISO 8601 standard in the yyyy-MM-ddTHH:mm:ssZ format. The time must be in UTC. The earliest supported time is 30 days ago. If the specified time is more than 30 days before the current time, it is automatically adjusted to 30 days ago.
	//
	// example:
	//
	// 2022-01-02T11:31:03Z
	FromStartTime *string `json:"FromStartTime,omitempty" xml:"FromStartTime,omitempty"`
	OwnerAccount  *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId       *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The product ID.
	//
	// example:
	//
	// adb
	ProductId *string `json:"ProductId,omitempty" xml:"ProductId,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId             *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	SecurityToken        *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The end time of the time range for task start times. This parameter specifies that only tasks that started before this time are queried. Specify the time in the ISO 8601 standard in the yyyy-MM-ddTHH:mm:ssZ format. The time must be in UTC.
	//
	// > This parameter is required. If this parameter is not specified, the API returns the Param.Invalid (400) error.
	//
	// example:
	//
	// 2022-03-02T11:31:03Z
	ToStartTime *string `json:"ToStartTime,omitempty" xml:"ToStartTime,omitempty"`
}

func (s DescribeHistoryEventsStatRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeHistoryEventsStatRequest) GoString() string {
	return s.String()
}

func (s *DescribeHistoryEventsStatRequest) GetArchiveStatus() *string {
	return s.ArchiveStatus
}

func (s *DescribeHistoryEventsStatRequest) GetFromStartTime() *string {
	return s.FromStartTime
}

func (s *DescribeHistoryEventsStatRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *DescribeHistoryEventsStatRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *DescribeHistoryEventsStatRequest) GetProductId() *string {
	return s.ProductId
}

func (s *DescribeHistoryEventsStatRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeHistoryEventsStatRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *DescribeHistoryEventsStatRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *DescribeHistoryEventsStatRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeHistoryEventsStatRequest) GetToStartTime() *string {
	return s.ToStartTime
}

func (s *DescribeHistoryEventsStatRequest) SetArchiveStatus(v string) *DescribeHistoryEventsStatRequest {
	s.ArchiveStatus = &v
	return s
}

func (s *DescribeHistoryEventsStatRequest) SetFromStartTime(v string) *DescribeHistoryEventsStatRequest {
	s.FromStartTime = &v
	return s
}

func (s *DescribeHistoryEventsStatRequest) SetOwnerAccount(v string) *DescribeHistoryEventsStatRequest {
	s.OwnerAccount = &v
	return s
}

func (s *DescribeHistoryEventsStatRequest) SetOwnerId(v int64) *DescribeHistoryEventsStatRequest {
	s.OwnerId = &v
	return s
}

func (s *DescribeHistoryEventsStatRequest) SetProductId(v string) *DescribeHistoryEventsStatRequest {
	s.ProductId = &v
	return s
}

func (s *DescribeHistoryEventsStatRequest) SetRegionId(v string) *DescribeHistoryEventsStatRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeHistoryEventsStatRequest) SetResourceOwnerAccount(v string) *DescribeHistoryEventsStatRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *DescribeHistoryEventsStatRequest) SetResourceOwnerId(v int64) *DescribeHistoryEventsStatRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *DescribeHistoryEventsStatRequest) SetSecurityToken(v string) *DescribeHistoryEventsStatRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeHistoryEventsStatRequest) SetToStartTime(v string) *DescribeHistoryEventsStatRequest {
	s.ToStartTime = &v
	return s
}

func (s *DescribeHistoryEventsStatRequest) Validate() error {
	return dara.Validate(s)
}
