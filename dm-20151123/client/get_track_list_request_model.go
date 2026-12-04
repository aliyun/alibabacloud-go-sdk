// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTrackListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccountName(v string) *GetTrackListRequest
	GetAccountName() *string
	SetConfigSetId(v string) *GetTrackListRequest
	GetConfigSetId() *string
	SetDedicatedIp(v string) *GetTrackListRequest
	GetDedicatedIp() *string
	SetDedicatedIpPoolId(v string) *GetTrackListRequest
	GetDedicatedIpPoolId() *string
	SetDomain(v string) *GetTrackListRequest
	GetDomain() *string
	SetEndTime(v string) *GetTrackListRequest
	GetEndTime() *string
	SetEsp(v string) *GetTrackListRequest
	GetEsp() *string
	SetOffset(v string) *GetTrackListRequest
	GetOffset() *string
	SetOffsetCreateTime(v string) *GetTrackListRequest
	GetOffsetCreateTime() *string
	SetOffsetCreateTimeDesc(v string) *GetTrackListRequest
	GetOffsetCreateTimeDesc() *string
	SetOwnerId(v int64) *GetTrackListRequest
	GetOwnerId() *int64
	SetPageNumber(v string) *GetTrackListRequest
	GetPageNumber() *string
	SetPageSize(v string) *GetTrackListRequest
	GetPageSize() *string
	SetResourceOwnerAccount(v string) *GetTrackListRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *GetTrackListRequest
	GetResourceOwnerId() *int64
	SetStartTime(v string) *GetTrackListRequest
	GetStartTime() *string
	SetTagName(v string) *GetTrackListRequest
	GetTagName() *string
	SetTotal(v string) *GetTrackListRequest
	GetTotal() *string
}

type GetTrackListRequest struct {
	// The sender address.
	//
	// > If you do not specify this parameter, all addresses are queried. If TagName is specified, this parameter cannot be empty.
	//
	// example:
	//
	// test@example.com
	AccountName *string `json:"AccountName,omitempty" xml:"AccountName,omitempty"`
	// The configuration set ID.
	//
	// example:
	//
	// a3xxxfee-f95e-459c-a15e-fd5xxxxxx1ba
	ConfigSetId *string `json:"ConfigSetId,omitempty" xml:"ConfigSetId,omitempty"`
	// The dedicated IP address. This parameter is applicable to users with dedicated IP addresses. If you do not specify this parameter, data of all dedicated IP addresses is queried by default.
	//
	// example:
	//
	// 115.124.21.89
	DedicatedIp *string `json:"DedicatedIp,omitempty" xml:"DedicatedIp,omitempty"`
	// The ID of the dedicated IP address pool. This parameter is applicable to users with dedicated IP addresses. If you do not specify this parameter, data of all dedicated IP address pools is queried by default.
	//
	// example:
	//
	// 55xxxcff-ff22-4c00-854b-8997xxxxxx3a
	DedicatedIpPoolId *string `json:"DedicatedIpPoolId,omitempty" xml:"DedicatedIpPoolId,omitempty"`
	// The sender domain name.
	//
	// example:
	//
	// dmdomain.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// The end time. The time span between the start time and the end time cannot exceed 7 days. Format: yyyy-MM-dd.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2019-09-29
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The Email Service Provider (ESP). This parameter is applicable to users with dedicated IP addresses. Valid values:
	//
	// - gmail.com
	//
	// - yahoo.com
	//
	// - outlook.com
	//
	// - icloud.com
	//
	// - others: other ESPs not listed above.
	//
	// If you do not specify this parameter, data of all ESPs is queried by default.
	//
	// example:
	//
	// gmail.com
	Esp *string `json:"Esp,omitempty" xml:"Esp,omitempty"`
	// **[Deprecated]*	- Set to 0 for the first query and 1 for subsequent queries. A value of 1 indicates paging in chronological order.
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
	// The page number.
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
	// The tag name.
	//
	// example:
	//
	// tagname
	TagName *string `json:"TagName,omitempty" xml:"TagName,omitempty"`
	// **[Deprecated]**
	//
	// example:
	//
	// **[Deprecated]**
	Total *string `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s GetTrackListRequest) String() string {
	return dara.Prettify(s)
}

func (s GetTrackListRequest) GoString() string {
	return s.String()
}

func (s *GetTrackListRequest) GetAccountName() *string {
	return s.AccountName
}

func (s *GetTrackListRequest) GetConfigSetId() *string {
	return s.ConfigSetId
}

func (s *GetTrackListRequest) GetDedicatedIp() *string {
	return s.DedicatedIp
}

func (s *GetTrackListRequest) GetDedicatedIpPoolId() *string {
	return s.DedicatedIpPoolId
}

func (s *GetTrackListRequest) GetDomain() *string {
	return s.Domain
}

func (s *GetTrackListRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *GetTrackListRequest) GetEsp() *string {
	return s.Esp
}

func (s *GetTrackListRequest) GetOffset() *string {
	return s.Offset
}

func (s *GetTrackListRequest) GetOffsetCreateTime() *string {
	return s.OffsetCreateTime
}

func (s *GetTrackListRequest) GetOffsetCreateTimeDesc() *string {
	return s.OffsetCreateTimeDesc
}

func (s *GetTrackListRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *GetTrackListRequest) GetPageNumber() *string {
	return s.PageNumber
}

func (s *GetTrackListRequest) GetPageSize() *string {
	return s.PageSize
}

func (s *GetTrackListRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *GetTrackListRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *GetTrackListRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *GetTrackListRequest) GetTagName() *string {
	return s.TagName
}

func (s *GetTrackListRequest) GetTotal() *string {
	return s.Total
}

func (s *GetTrackListRequest) SetAccountName(v string) *GetTrackListRequest {
	s.AccountName = &v
	return s
}

func (s *GetTrackListRequest) SetConfigSetId(v string) *GetTrackListRequest {
	s.ConfigSetId = &v
	return s
}

func (s *GetTrackListRequest) SetDedicatedIp(v string) *GetTrackListRequest {
	s.DedicatedIp = &v
	return s
}

func (s *GetTrackListRequest) SetDedicatedIpPoolId(v string) *GetTrackListRequest {
	s.DedicatedIpPoolId = &v
	return s
}

func (s *GetTrackListRequest) SetDomain(v string) *GetTrackListRequest {
	s.Domain = &v
	return s
}

func (s *GetTrackListRequest) SetEndTime(v string) *GetTrackListRequest {
	s.EndTime = &v
	return s
}

func (s *GetTrackListRequest) SetEsp(v string) *GetTrackListRequest {
	s.Esp = &v
	return s
}

func (s *GetTrackListRequest) SetOffset(v string) *GetTrackListRequest {
	s.Offset = &v
	return s
}

func (s *GetTrackListRequest) SetOffsetCreateTime(v string) *GetTrackListRequest {
	s.OffsetCreateTime = &v
	return s
}

func (s *GetTrackListRequest) SetOffsetCreateTimeDesc(v string) *GetTrackListRequest {
	s.OffsetCreateTimeDesc = &v
	return s
}

func (s *GetTrackListRequest) SetOwnerId(v int64) *GetTrackListRequest {
	s.OwnerId = &v
	return s
}

func (s *GetTrackListRequest) SetPageNumber(v string) *GetTrackListRequest {
	s.PageNumber = &v
	return s
}

func (s *GetTrackListRequest) SetPageSize(v string) *GetTrackListRequest {
	s.PageSize = &v
	return s
}

func (s *GetTrackListRequest) SetResourceOwnerAccount(v string) *GetTrackListRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *GetTrackListRequest) SetResourceOwnerId(v int64) *GetTrackListRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *GetTrackListRequest) SetStartTime(v string) *GetTrackListRequest {
	s.StartTime = &v
	return s
}

func (s *GetTrackListRequest) SetTagName(v string) *GetTrackListRequest {
	s.TagName = &v
	return s
}

func (s *GetTrackListRequest) SetTotal(v string) *GetTrackListRequest {
	s.Total = &v
	return s
}

func (s *GetTrackListRequest) Validate() error {
	return dara.Validate(s)
}
