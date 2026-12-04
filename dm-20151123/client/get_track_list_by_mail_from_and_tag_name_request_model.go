// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTrackListByMailFromAndTagNameRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccountName(v string) *GetTrackListByMailFromAndTagNameRequest
	GetAccountName() *string
	SetConfigSetId(v string) *GetTrackListByMailFromAndTagNameRequest
	GetConfigSetId() *string
	SetDedicatedIp(v string) *GetTrackListByMailFromAndTagNameRequest
	GetDedicatedIp() *string
	SetDedicatedIpPoolId(v string) *GetTrackListByMailFromAndTagNameRequest
	GetDedicatedIpPoolId() *string
	SetEndTime(v string) *GetTrackListByMailFromAndTagNameRequest
	GetEndTime() *string
	SetEsp(v string) *GetTrackListByMailFromAndTagNameRequest
	GetEsp() *string
	SetOffset(v string) *GetTrackListByMailFromAndTagNameRequest
	GetOffset() *string
	SetOffsetCreateTime(v string) *GetTrackListByMailFromAndTagNameRequest
	GetOffsetCreateTime() *string
	SetOffsetCreateTimeDesc(v string) *GetTrackListByMailFromAndTagNameRequest
	GetOffsetCreateTimeDesc() *string
	SetOwnerId(v int64) *GetTrackListByMailFromAndTagNameRequest
	GetOwnerId() *int64
	SetPageNumber(v string) *GetTrackListByMailFromAndTagNameRequest
	GetPageNumber() *string
	SetPageSize(v string) *GetTrackListByMailFromAndTagNameRequest
	GetPageSize() *string
	SetResourceOwnerAccount(v string) *GetTrackListByMailFromAndTagNameRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *GetTrackListByMailFromAndTagNameRequest
	GetResourceOwnerId() *int64
	SetStartTime(v string) *GetTrackListByMailFromAndTagNameRequest
	GetStartTime() *string
	SetTagName(v string) *GetTrackListByMailFromAndTagNameRequest
	GetTagName() *string
	SetTotal(v string) *GetTrackListByMailFromAndTagNameRequest
	GetTotal() *string
}

type GetTrackListByMailFromAndTagNameRequest struct {
	// The sender address.
	//
	// > If you do not specify this parameter, all addresses are queried. If TagName is specified, this parameter cannot be empty.
	//
	// example:
	//
	// e-service@amegroups.cn
	AccountName *string `json:"AccountName,omitempty" xml:"AccountName,omitempty"`
	// The ID of the configuration set.
	//
	// example:
	//
	// a3xxxfee-f95e-459c-a15e-fd5xxxxxx1ba
	ConfigSetId *string `json:"ConfigSetId,omitempty" xml:"ConfigSetId,omitempty"`
	// The dedicated IP address. For users with dedicated IP addresses, this parameter is used to query data for a specific dedicated IP address.
	//
	// If you do not specify this parameter, all data is queried by default.
	//
	// example:
	//
	// 115.124.21.89
	DedicatedIp *string `json:"DedicatedIp,omitempty" xml:"DedicatedIp,omitempty"`
	// The ID of the dedicated IP pool. For users with dedicated IP addresses, this parameter is used to query data for a specific dedicated IP pool.
	//
	// If you do not specify this parameter, all data is queried by default.
	//
	// example:
	//
	// 55xxxcff-ff22-4c00-854b-8997xxxxxx3a
	DedicatedIpPoolId *string `json:"DedicatedIpPoolId,omitempty" xml:"DedicatedIpPoolId,omitempty"`
	// The end time. The time span between the start time and the end time cannot exceed 15 days. Format: yyyy-MM-dd.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2019-09-29
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The Email Service Provider (ESP). For users with dedicated IP addresses, this parameter is used to query data for a specific ESP. Valid values:
	//
	// - gmail.com
	//
	// - yahoo.com
	//
	// - outlook.com
	//
	// - icloud.com
	//
	// - others: Data of ESPs other than the preceding ones.
	//
	// If you do not specify this parameter, all data is queried by default.
	//
	// example:
	//
	// gmail.com
	Esp *string `json:"Esp,omitempty" xml:"Esp,omitempty"`
	// **[Deprecated]*	- The value is 0 for the first query and fixed to 1 for subsequent queries. A value of 1 indicates a paging query in chronological order.
	//
	// example:
	//
	// **[Deprecated]**
	Offset *string `json:"Offset,omitempty" xml:"Offset,omitempty"`
	// **[Deprecated]*	- Used for pagination. Do not set this parameter for the first query. For subsequent queries, set this parameter to the value of OffsetCreateTime in the previous response.
	//
	// example:
	//
	// **[Deprecated]**
	OffsetCreateTime *string `json:"OffsetCreateTime,omitempty" xml:"OffsetCreateTime,omitempty"`
	// **[Deprecated]**
	//
	// example:
	//
	// **[Deprecated]**
	OffsetCreateTimeDesc *string `json:"OffsetCreateTimeDesc,omitempty" xml:"OffsetCreateTimeDesc,omitempty"`
	OwnerId              *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The current page number.
	//
	// example:
	//
	// 1
	PageNumber *string `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize             *string `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The start time. The time cannot be earlier than 30 days ago. Format: yyyy-MM-dd.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2019-09-29
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The email tag. If you do not specify this parameter, all tags are queried.
	//
	// example:
	//
	// Subscription
	TagName *string `json:"TagName,omitempty" xml:"TagName,omitempty"`
	// **[Deprecated]**
	//
	// example:
	//
	// **[Deprecated]**
	Total *string `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s GetTrackListByMailFromAndTagNameRequest) String() string {
	return dara.Prettify(s)
}

func (s GetTrackListByMailFromAndTagNameRequest) GoString() string {
	return s.String()
}

func (s *GetTrackListByMailFromAndTagNameRequest) GetAccountName() *string {
	return s.AccountName
}

func (s *GetTrackListByMailFromAndTagNameRequest) GetConfigSetId() *string {
	return s.ConfigSetId
}

func (s *GetTrackListByMailFromAndTagNameRequest) GetDedicatedIp() *string {
	return s.DedicatedIp
}

func (s *GetTrackListByMailFromAndTagNameRequest) GetDedicatedIpPoolId() *string {
	return s.DedicatedIpPoolId
}

func (s *GetTrackListByMailFromAndTagNameRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *GetTrackListByMailFromAndTagNameRequest) GetEsp() *string {
	return s.Esp
}

func (s *GetTrackListByMailFromAndTagNameRequest) GetOffset() *string {
	return s.Offset
}

func (s *GetTrackListByMailFromAndTagNameRequest) GetOffsetCreateTime() *string {
	return s.OffsetCreateTime
}

func (s *GetTrackListByMailFromAndTagNameRequest) GetOffsetCreateTimeDesc() *string {
	return s.OffsetCreateTimeDesc
}

func (s *GetTrackListByMailFromAndTagNameRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *GetTrackListByMailFromAndTagNameRequest) GetPageNumber() *string {
	return s.PageNumber
}

func (s *GetTrackListByMailFromAndTagNameRequest) GetPageSize() *string {
	return s.PageSize
}

func (s *GetTrackListByMailFromAndTagNameRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *GetTrackListByMailFromAndTagNameRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *GetTrackListByMailFromAndTagNameRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *GetTrackListByMailFromAndTagNameRequest) GetTagName() *string {
	return s.TagName
}

func (s *GetTrackListByMailFromAndTagNameRequest) GetTotal() *string {
	return s.Total
}

func (s *GetTrackListByMailFromAndTagNameRequest) SetAccountName(v string) *GetTrackListByMailFromAndTagNameRequest {
	s.AccountName = &v
	return s
}

func (s *GetTrackListByMailFromAndTagNameRequest) SetConfigSetId(v string) *GetTrackListByMailFromAndTagNameRequest {
	s.ConfigSetId = &v
	return s
}

func (s *GetTrackListByMailFromAndTagNameRequest) SetDedicatedIp(v string) *GetTrackListByMailFromAndTagNameRequest {
	s.DedicatedIp = &v
	return s
}

func (s *GetTrackListByMailFromAndTagNameRequest) SetDedicatedIpPoolId(v string) *GetTrackListByMailFromAndTagNameRequest {
	s.DedicatedIpPoolId = &v
	return s
}

func (s *GetTrackListByMailFromAndTagNameRequest) SetEndTime(v string) *GetTrackListByMailFromAndTagNameRequest {
	s.EndTime = &v
	return s
}

func (s *GetTrackListByMailFromAndTagNameRequest) SetEsp(v string) *GetTrackListByMailFromAndTagNameRequest {
	s.Esp = &v
	return s
}

func (s *GetTrackListByMailFromAndTagNameRequest) SetOffset(v string) *GetTrackListByMailFromAndTagNameRequest {
	s.Offset = &v
	return s
}

func (s *GetTrackListByMailFromAndTagNameRequest) SetOffsetCreateTime(v string) *GetTrackListByMailFromAndTagNameRequest {
	s.OffsetCreateTime = &v
	return s
}

func (s *GetTrackListByMailFromAndTagNameRequest) SetOffsetCreateTimeDesc(v string) *GetTrackListByMailFromAndTagNameRequest {
	s.OffsetCreateTimeDesc = &v
	return s
}

func (s *GetTrackListByMailFromAndTagNameRequest) SetOwnerId(v int64) *GetTrackListByMailFromAndTagNameRequest {
	s.OwnerId = &v
	return s
}

func (s *GetTrackListByMailFromAndTagNameRequest) SetPageNumber(v string) *GetTrackListByMailFromAndTagNameRequest {
	s.PageNumber = &v
	return s
}

func (s *GetTrackListByMailFromAndTagNameRequest) SetPageSize(v string) *GetTrackListByMailFromAndTagNameRequest {
	s.PageSize = &v
	return s
}

func (s *GetTrackListByMailFromAndTagNameRequest) SetResourceOwnerAccount(v string) *GetTrackListByMailFromAndTagNameRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *GetTrackListByMailFromAndTagNameRequest) SetResourceOwnerId(v int64) *GetTrackListByMailFromAndTagNameRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *GetTrackListByMailFromAndTagNameRequest) SetStartTime(v string) *GetTrackListByMailFromAndTagNameRequest {
	s.StartTime = &v
	return s
}

func (s *GetTrackListByMailFromAndTagNameRequest) SetTagName(v string) *GetTrackListByMailFromAndTagNameRequest {
	s.TagName = &v
	return s
}

func (s *GetTrackListByMailFromAndTagNameRequest) SetTotal(v string) *GetTrackListByMailFromAndTagNameRequest {
	s.Total = &v
	return s
}

func (s *GetTrackListByMailFromAndTagNameRequest) Validate() error {
	return dara.Validate(s)
}
