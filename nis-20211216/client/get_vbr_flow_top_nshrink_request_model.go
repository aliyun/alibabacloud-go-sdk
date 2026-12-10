// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetVbrFlowTopNShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccountIdsShrink(v string) *GetVbrFlowTopNShrinkRequest
	GetAccountIdsShrink() *string
	SetAttachmentId(v string) *GetVbrFlowTopNShrinkRequest
	GetAttachmentId() *string
	SetBeginTime(v int64) *GetVbrFlowTopNShrinkRequest
	GetBeginTime() *int64
	SetCenId(v string) *GetVbrFlowTopNShrinkRequest
	GetCenId() *string
	SetCloudIp(v string) *GetVbrFlowTopNShrinkRequest
	GetCloudIp() *string
	SetCloudPort(v string) *GetVbrFlowTopNShrinkRequest
	GetCloudPort() *string
	SetDirection(v string) *GetVbrFlowTopNShrinkRequest
	GetDirection() *string
	SetEndTime(v int64) *GetVbrFlowTopNShrinkRequest
	GetEndTime() *int64
	SetGroupBy(v string) *GetVbrFlowTopNShrinkRequest
	GetGroupBy() *string
	SetOrderBy(v string) *GetVbrFlowTopNShrinkRequest
	GetOrderBy() *string
	SetOtherIp(v string) *GetVbrFlowTopNShrinkRequest
	GetOtherIp() *string
	SetOtherPort(v string) *GetVbrFlowTopNShrinkRequest
	GetOtherPort() *string
	SetProtocol(v string) *GetVbrFlowTopNShrinkRequest
	GetProtocol() *string
	SetRegionId(v string) *GetVbrFlowTopNShrinkRequest
	GetRegionId() *string
	SetSort(v string) *GetVbrFlowTopNShrinkRequest
	GetSort() *string
	SetTopN(v int32) *GetVbrFlowTopNShrinkRequest
	GetTopN() *int32
	SetUseMultiAccount(v bool) *GetVbrFlowTopNShrinkRequest
	GetUseMultiAccount() *bool
	SetVirtualBorderRouterId(v string) *GetVbrFlowTopNShrinkRequest
	GetVirtualBorderRouterId() *string
}

type GetVbrFlowTopNShrinkRequest struct {
	// The IDs of the member accounts.
	AccountIdsShrink *string `json:"AccountIds,omitempty" xml:"AccountIds,omitempty"`
	// The ID of the CEN connection.
	//
	// example:
	//
	// tr-attach-dnv870gmqzmb5u****
	AttachmentId *string `json:"AttachmentId,omitempty" xml:"AttachmentId,omitempty"`
	// The start time of the query. The value is a UNIX timestamp in milliseconds. You can query data within a maximum time span of 24 hours.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1638239092000
	BeginTime *int64 `json:"BeginTime,omitempty" xml:"BeginTime,omitempty"`
	// The CEN instance ID.
	//
	// example:
	//
	// cen-ia8kw1zjv4hyal****
	CenId *string `json:"CenId,omitempty" xml:"CenId,omitempty"`
	// The cloud IP address.
	//
	// example:
	//
	// 112.74.XX.XX
	CloudIp *string `json:"CloudIp,omitempty" xml:"CloudIp,omitempty"`
	// The cloud port number.
	//
	// > You only need to configure this parameter when **GroupBy*	- is set to **CloudPort**.
	//
	// example:
	//
	// 443
	CloudPort *string `json:"CloudPort,omitempty" xml:"CloudPort,omitempty"`
	// The traffic direction for the current region or IP address. Valid values:
	//
	// - **in**: Traffic from the data center to Alibaba Cloud.
	//
	// - **out**: Traffic from Alibaba Cloud to the data center.
	//
	// This parameter is required.
	//
	// example:
	//
	// in
	Direction *string `json:"Direction,omitempty" xml:"Direction,omitempty"`
	// The end time of the query. The value is a UNIX timestamp in milliseconds. You can query data within a maximum time span of 24 hours.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1638239093000
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The dimension for ranking hybrid cloud traffic. This parameter is case-sensitive. Valid values:
	//
	// - **1Tuple**: Queries the ranking by Cloud Enterprise Network (CEN), connection, Virtual Border Router (VBR), and IP address dimensions in hybrid cloud traffic.
	//
	// - **2Tuple**: Queries the ranking by the source and destination IP address dimensions in hybrid cloud traffic.
	//
	// - **5Tuple**: Queries the ranking by the source and destination IP addresses, source and destination ports, and protocol dimensions in hybrid cloud traffic.
	//
	// - **CloudPort**: Queries the ranking by the cloud port dimension in hybrid cloud traffic.
	//
	// - **OtherPort**: Queries the ranking by the data center port dimension in hybrid cloud traffic.
	//
	// - **Protocol**: Queries the ranking by the protocol dimension in hybrid cloud traffic.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1Tuple
	GroupBy *string `json:"GroupBy,omitempty" xml:"GroupBy,omitempty"`
	// The metric used to sort the data. Default value: **Bytes**, which indicates that the data is sorted by traffic volume.
	//
	// example:
	//
	// Bytes
	OrderBy *string `json:"OrderBy,omitempty" xml:"OrderBy,omitempty"`
	// The data center IP address.
	//
	// example:
	//
	// 122.112.XX.XX
	OtherIp *string `json:"OtherIp,omitempty" xml:"OtherIp,omitempty"`
	// The data center port number.
	//
	// > You only need to configure this parameter when **GroupBy*	- is set to **OtherPort**.
	//
	// example:
	//
	// 40002
	OtherPort *string `json:"OtherPort,omitempty" xml:"OtherPort,omitempty"`
	// The protocol number. Common protocol numbers include: 1 (ICMP), 4 (IP), 6 (TCP), 17 (UDP), and 41 (IPv6).
	//
	// > All protocols are supported. You only need to configure this parameter when **GroupBy*	- is set to **5Tuple*	- or **Protocol**.
	//
	// example:
	//
	// 6
	Protocol *string `json:"Protocol,omitempty" xml:"Protocol,omitempty"`
	// The cloud region.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-shanghai
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The sort order. Valid values:
	//
	// - **desc**: Descending order.
	//
	// - **asc**: Ascending order.
	//
	// example:
	//
	// desc
	Sort *string `json:"Sort,omitempty" xml:"Sort,omitempty"`
	// The number of top-ranked entries to display. Default value: **10**, which indicates that the top 10 entries are displayed. Maximum value: **100**.
	//
	// example:
	//
	// 10
	TopN *int32 `json:"TopN,omitempty" xml:"TopN,omitempty"`
	// Specifies whether to use the multi-account management feature. Default value: **false**, which indicates that the feature is not used.
	//
	// > The multi-account management feature is disabled by default. To use this feature, contact your account manager to apply for permissions.
	//
	// example:
	//
	// false
	UseMultiAccount *bool `json:"UseMultiAccount,omitempty" xml:"UseMultiAccount,omitempty"`
	// The VBR instance ID.
	//
	// example:
	//
	// vbr-k1atj46citwuek42j****
	VirtualBorderRouterId *string `json:"VirtualBorderRouterId,omitempty" xml:"VirtualBorderRouterId,omitempty"`
}

func (s GetVbrFlowTopNShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GetVbrFlowTopNShrinkRequest) GoString() string {
	return s.String()
}

func (s *GetVbrFlowTopNShrinkRequest) GetAccountIdsShrink() *string {
	return s.AccountIdsShrink
}

func (s *GetVbrFlowTopNShrinkRequest) GetAttachmentId() *string {
	return s.AttachmentId
}

func (s *GetVbrFlowTopNShrinkRequest) GetBeginTime() *int64 {
	return s.BeginTime
}

func (s *GetVbrFlowTopNShrinkRequest) GetCenId() *string {
	return s.CenId
}

func (s *GetVbrFlowTopNShrinkRequest) GetCloudIp() *string {
	return s.CloudIp
}

func (s *GetVbrFlowTopNShrinkRequest) GetCloudPort() *string {
	return s.CloudPort
}

func (s *GetVbrFlowTopNShrinkRequest) GetDirection() *string {
	return s.Direction
}

func (s *GetVbrFlowTopNShrinkRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *GetVbrFlowTopNShrinkRequest) GetGroupBy() *string {
	return s.GroupBy
}

func (s *GetVbrFlowTopNShrinkRequest) GetOrderBy() *string {
	return s.OrderBy
}

func (s *GetVbrFlowTopNShrinkRequest) GetOtherIp() *string {
	return s.OtherIp
}

func (s *GetVbrFlowTopNShrinkRequest) GetOtherPort() *string {
	return s.OtherPort
}

func (s *GetVbrFlowTopNShrinkRequest) GetProtocol() *string {
	return s.Protocol
}

func (s *GetVbrFlowTopNShrinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *GetVbrFlowTopNShrinkRequest) GetSort() *string {
	return s.Sort
}

func (s *GetVbrFlowTopNShrinkRequest) GetTopN() *int32 {
	return s.TopN
}

func (s *GetVbrFlowTopNShrinkRequest) GetUseMultiAccount() *bool {
	return s.UseMultiAccount
}

func (s *GetVbrFlowTopNShrinkRequest) GetVirtualBorderRouterId() *string {
	return s.VirtualBorderRouterId
}

func (s *GetVbrFlowTopNShrinkRequest) SetAccountIdsShrink(v string) *GetVbrFlowTopNShrinkRequest {
	s.AccountIdsShrink = &v
	return s
}

func (s *GetVbrFlowTopNShrinkRequest) SetAttachmentId(v string) *GetVbrFlowTopNShrinkRequest {
	s.AttachmentId = &v
	return s
}

func (s *GetVbrFlowTopNShrinkRequest) SetBeginTime(v int64) *GetVbrFlowTopNShrinkRequest {
	s.BeginTime = &v
	return s
}

func (s *GetVbrFlowTopNShrinkRequest) SetCenId(v string) *GetVbrFlowTopNShrinkRequest {
	s.CenId = &v
	return s
}

func (s *GetVbrFlowTopNShrinkRequest) SetCloudIp(v string) *GetVbrFlowTopNShrinkRequest {
	s.CloudIp = &v
	return s
}

func (s *GetVbrFlowTopNShrinkRequest) SetCloudPort(v string) *GetVbrFlowTopNShrinkRequest {
	s.CloudPort = &v
	return s
}

func (s *GetVbrFlowTopNShrinkRequest) SetDirection(v string) *GetVbrFlowTopNShrinkRequest {
	s.Direction = &v
	return s
}

func (s *GetVbrFlowTopNShrinkRequest) SetEndTime(v int64) *GetVbrFlowTopNShrinkRequest {
	s.EndTime = &v
	return s
}

func (s *GetVbrFlowTopNShrinkRequest) SetGroupBy(v string) *GetVbrFlowTopNShrinkRequest {
	s.GroupBy = &v
	return s
}

func (s *GetVbrFlowTopNShrinkRequest) SetOrderBy(v string) *GetVbrFlowTopNShrinkRequest {
	s.OrderBy = &v
	return s
}

func (s *GetVbrFlowTopNShrinkRequest) SetOtherIp(v string) *GetVbrFlowTopNShrinkRequest {
	s.OtherIp = &v
	return s
}

func (s *GetVbrFlowTopNShrinkRequest) SetOtherPort(v string) *GetVbrFlowTopNShrinkRequest {
	s.OtherPort = &v
	return s
}

func (s *GetVbrFlowTopNShrinkRequest) SetProtocol(v string) *GetVbrFlowTopNShrinkRequest {
	s.Protocol = &v
	return s
}

func (s *GetVbrFlowTopNShrinkRequest) SetRegionId(v string) *GetVbrFlowTopNShrinkRequest {
	s.RegionId = &v
	return s
}

func (s *GetVbrFlowTopNShrinkRequest) SetSort(v string) *GetVbrFlowTopNShrinkRequest {
	s.Sort = &v
	return s
}

func (s *GetVbrFlowTopNShrinkRequest) SetTopN(v int32) *GetVbrFlowTopNShrinkRequest {
	s.TopN = &v
	return s
}

func (s *GetVbrFlowTopNShrinkRequest) SetUseMultiAccount(v bool) *GetVbrFlowTopNShrinkRequest {
	s.UseMultiAccount = &v
	return s
}

func (s *GetVbrFlowTopNShrinkRequest) SetVirtualBorderRouterId(v string) *GetVbrFlowTopNShrinkRequest {
	s.VirtualBorderRouterId = &v
	return s
}

func (s *GetVbrFlowTopNShrinkRequest) Validate() error {
	return dara.Validate(s)
}
