// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetInternetTupleShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccountIds(v []*int64) *GetInternetTupleShrinkRequest
	GetAccountIds() []*int64
	SetBeginTime(v int64) *GetInternetTupleShrinkRequest
	GetBeginTime() *int64
	SetCloudIp(v string) *GetInternetTupleShrinkRequest
	GetCloudIp() *string
	SetCloudIpListShrink(v string) *GetInternetTupleShrinkRequest
	GetCloudIpListShrink() *string
	SetCloudIsp(v string) *GetInternetTupleShrinkRequest
	GetCloudIsp() *string
	SetCloudPort(v string) *GetInternetTupleShrinkRequest
	GetCloudPort() *string
	SetDirection(v string) *GetInternetTupleShrinkRequest
	GetDirection() *string
	SetEndTime(v int64) *GetInternetTupleShrinkRequest
	GetEndTime() *int64
	SetInstanceId(v string) *GetInternetTupleShrinkRequest
	GetInstanceId() *string
	SetInstanceListShrink(v string) *GetInternetTupleShrinkRequest
	GetInstanceListShrink() *string
	SetOrderBy(v string) *GetInternetTupleShrinkRequest
	GetOrderBy() *string
	SetOtherCity(v string) *GetInternetTupleShrinkRequest
	GetOtherCity() *string
	SetOtherCountry(v string) *GetInternetTupleShrinkRequest
	GetOtherCountry() *string
	SetOtherIp(v string) *GetInternetTupleShrinkRequest
	GetOtherIp() *string
	SetOtherIsp(v string) *GetInternetTupleShrinkRequest
	GetOtherIsp() *string
	SetOtherPort(v string) *GetInternetTupleShrinkRequest
	GetOtherPort() *string
	SetProtocol(v string) *GetInternetTupleShrinkRequest
	GetProtocol() *string
	SetRegionId(v string) *GetInternetTupleShrinkRequest
	GetRegionId() *string
	SetSort(v string) *GetInternetTupleShrinkRequest
	GetSort() *string
	SetTopN(v int32) *GetInternetTupleShrinkRequest
	GetTopN() *int32
	SetTupleType(v int32) *GetInternetTupleShrinkRequest
	GetTupleType() *int32
	SetUseMultiAccount(v bool) *GetInternetTupleShrinkRequest
	GetUseMultiAccount() *bool
}

type GetInternetTupleShrinkRequest struct {
	// The list of IDs of the member accounts.
	AccountIds []*int64 `json:"AccountIds,omitempty" xml:"AccountIds,omitempty" type:"Repeated"`
	// The start time of the query. The value is a UNIX timestamp in milliseconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1684373600099
	BeginTime *int64 `json:"BeginTime,omitempty" xml:"BeginTime,omitempty"`
	// The IP address on the Alibaba Cloud side.
	//
	// example:
	//
	// 112.74.XX.XX
	CloudIp *string `json:"CloudIp,omitempty" xml:"CloudIp,omitempty"`
	// The list of cloud IP addresses for batch filtering.
	CloudIpListShrink *string `json:"CloudIpList,omitempty" xml:"CloudIpList,omitempty"`
	// The ISP on the Alibaba Cloud side.
	//
	// > Typically, the value is Alibaba or Alibaba Cloud.
	//
	// example:
	//
	// Alibaba
	CloudIsp *string `json:"CloudIsp,omitempty" xml:"CloudIsp,omitempty"`
	// The port on the Alibaba Cloud side.
	//
	// > This parameter is required only when **TupleType*	- is set to **5**.
	//
	// example:
	//
	// 443
	CloudPort *string `json:"CloudPort,omitempty" xml:"CloudPort,omitempty"`
	// The traffic direction to query. Valid values:
	//
	// - **in**: inbound traffic to Alibaba Cloud.
	//
	// - **out**: outbound traffic from Alibaba Cloud.
	//
	// This parameter is required.
	//
	// example:
	//
	// in
	Direction *string `json:"Direction,omitempty" xml:"Direction,omitempty"`
	// The end time of the query. The value is a UNIX timestamp in milliseconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1684373700099
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The instance ID on the Alibaba Cloud side.
	//
	// example:
	//
	// eip-sample*
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The list of instance IDs for batch filtering.
	InstanceListShrink *string `json:"InstanceList,omitempty" xml:"InstanceList,omitempty"`
	// The metric by which to sort the data. Default value: **ByteCount**, which indicates sorting by traffic volume.
	//
	// example:
	//
	// ByteCount
	OrderBy *string `json:"OrderBy,omitempty" xml:"OrderBy,omitempty"`
	// The city of the peer.
	//
	// > This parameter is required only when **TupleType*	- is set to **2*	- or **5**.
	//
	// example:
	//
	// Hangzhou
	OtherCity *string `json:"OtherCity,omitempty" xml:"OtherCity,omitempty"`
	// The country of the peer.
	//
	// > This parameter is required only when **TupleType*	- is set to **2*	- or **5**.
	//
	// example:
	//
	// China
	OtherCountry *string `json:"OtherCountry,omitempty" xml:"OtherCountry,omitempty"`
	// The IP address of the peer.
	//
	//  > This parameter is required only when **TupleType*	- is set to **2*	- or **5**.
	//
	// example:
	//
	// 122.112.XX.XX
	OtherIp *string `json:"OtherIp,omitempty" xml:"OtherIp,omitempty"`
	// The ISP of the peer.
	//
	// > Specify this parameter when you want to view ISP information.
	//
	// example:
	//
	// China Mobile
	OtherIsp *string `json:"OtherIsp,omitempty" xml:"OtherIsp,omitempty"`
	// The port of the peer.
	//
	//  > This parameter is required only when **TupleType*	- is set to **5**.
	//
	// example:
	//
	// 40002
	OtherPort *string `json:"OtherPort,omitempty" xml:"OtherPort,omitempty"`
	// The protocol number. All protocols are supported.
	//
	// > This parameter is required only when **TupleType*	- is set to **5**.
	//
	// example:
	//
	// 6
	Protocol *string `json:"Protocol,omitempty" xml:"Protocol,omitempty"`
	// The region ID of the public network traffic to query.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-shanghai
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The sort order of the traffic data. Valid values:
	//
	// - **desc**: descending order.
	//
	// - **asc**: ascending order.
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
	// The tuple type to query. Valid values:
	//
	// - **1**: 1-tuple.
	//
	// - **2**: 2-tuple.
	//
	// - **5**: 5-tuple.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	TupleType *int32 `json:"TupleType,omitempty" xml:"TupleType,omitempty"`
	// Specifies whether to use the multi-account management feature. Default value: **false**, which indicates that the feature is not used.
	//
	// > The multi-account management feature is disabled by default. To use this feature, contact your account manager to apply for permissions.
	//
	// example:
	//
	// false
	UseMultiAccount *bool `json:"UseMultiAccount,omitempty" xml:"UseMultiAccount,omitempty"`
}

func (s GetInternetTupleShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GetInternetTupleShrinkRequest) GoString() string {
	return s.String()
}

func (s *GetInternetTupleShrinkRequest) GetAccountIds() []*int64 {
	return s.AccountIds
}

func (s *GetInternetTupleShrinkRequest) GetBeginTime() *int64 {
	return s.BeginTime
}

func (s *GetInternetTupleShrinkRequest) GetCloudIp() *string {
	return s.CloudIp
}

func (s *GetInternetTupleShrinkRequest) GetCloudIpListShrink() *string {
	return s.CloudIpListShrink
}

func (s *GetInternetTupleShrinkRequest) GetCloudIsp() *string {
	return s.CloudIsp
}

func (s *GetInternetTupleShrinkRequest) GetCloudPort() *string {
	return s.CloudPort
}

func (s *GetInternetTupleShrinkRequest) GetDirection() *string {
	return s.Direction
}

func (s *GetInternetTupleShrinkRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *GetInternetTupleShrinkRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetInternetTupleShrinkRequest) GetInstanceListShrink() *string {
	return s.InstanceListShrink
}

func (s *GetInternetTupleShrinkRequest) GetOrderBy() *string {
	return s.OrderBy
}

func (s *GetInternetTupleShrinkRequest) GetOtherCity() *string {
	return s.OtherCity
}

func (s *GetInternetTupleShrinkRequest) GetOtherCountry() *string {
	return s.OtherCountry
}

func (s *GetInternetTupleShrinkRequest) GetOtherIp() *string {
	return s.OtherIp
}

func (s *GetInternetTupleShrinkRequest) GetOtherIsp() *string {
	return s.OtherIsp
}

func (s *GetInternetTupleShrinkRequest) GetOtherPort() *string {
	return s.OtherPort
}

func (s *GetInternetTupleShrinkRequest) GetProtocol() *string {
	return s.Protocol
}

func (s *GetInternetTupleShrinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *GetInternetTupleShrinkRequest) GetSort() *string {
	return s.Sort
}

func (s *GetInternetTupleShrinkRequest) GetTopN() *int32 {
	return s.TopN
}

func (s *GetInternetTupleShrinkRequest) GetTupleType() *int32 {
	return s.TupleType
}

func (s *GetInternetTupleShrinkRequest) GetUseMultiAccount() *bool {
	return s.UseMultiAccount
}

func (s *GetInternetTupleShrinkRequest) SetAccountIds(v []*int64) *GetInternetTupleShrinkRequest {
	s.AccountIds = v
	return s
}

func (s *GetInternetTupleShrinkRequest) SetBeginTime(v int64) *GetInternetTupleShrinkRequest {
	s.BeginTime = &v
	return s
}

func (s *GetInternetTupleShrinkRequest) SetCloudIp(v string) *GetInternetTupleShrinkRequest {
	s.CloudIp = &v
	return s
}

func (s *GetInternetTupleShrinkRequest) SetCloudIpListShrink(v string) *GetInternetTupleShrinkRequest {
	s.CloudIpListShrink = &v
	return s
}

func (s *GetInternetTupleShrinkRequest) SetCloudIsp(v string) *GetInternetTupleShrinkRequest {
	s.CloudIsp = &v
	return s
}

func (s *GetInternetTupleShrinkRequest) SetCloudPort(v string) *GetInternetTupleShrinkRequest {
	s.CloudPort = &v
	return s
}

func (s *GetInternetTupleShrinkRequest) SetDirection(v string) *GetInternetTupleShrinkRequest {
	s.Direction = &v
	return s
}

func (s *GetInternetTupleShrinkRequest) SetEndTime(v int64) *GetInternetTupleShrinkRequest {
	s.EndTime = &v
	return s
}

func (s *GetInternetTupleShrinkRequest) SetInstanceId(v string) *GetInternetTupleShrinkRequest {
	s.InstanceId = &v
	return s
}

func (s *GetInternetTupleShrinkRequest) SetInstanceListShrink(v string) *GetInternetTupleShrinkRequest {
	s.InstanceListShrink = &v
	return s
}

func (s *GetInternetTupleShrinkRequest) SetOrderBy(v string) *GetInternetTupleShrinkRequest {
	s.OrderBy = &v
	return s
}

func (s *GetInternetTupleShrinkRequest) SetOtherCity(v string) *GetInternetTupleShrinkRequest {
	s.OtherCity = &v
	return s
}

func (s *GetInternetTupleShrinkRequest) SetOtherCountry(v string) *GetInternetTupleShrinkRequest {
	s.OtherCountry = &v
	return s
}

func (s *GetInternetTupleShrinkRequest) SetOtherIp(v string) *GetInternetTupleShrinkRequest {
	s.OtherIp = &v
	return s
}

func (s *GetInternetTupleShrinkRequest) SetOtherIsp(v string) *GetInternetTupleShrinkRequest {
	s.OtherIsp = &v
	return s
}

func (s *GetInternetTupleShrinkRequest) SetOtherPort(v string) *GetInternetTupleShrinkRequest {
	s.OtherPort = &v
	return s
}

func (s *GetInternetTupleShrinkRequest) SetProtocol(v string) *GetInternetTupleShrinkRequest {
	s.Protocol = &v
	return s
}

func (s *GetInternetTupleShrinkRequest) SetRegionId(v string) *GetInternetTupleShrinkRequest {
	s.RegionId = &v
	return s
}

func (s *GetInternetTupleShrinkRequest) SetSort(v string) *GetInternetTupleShrinkRequest {
	s.Sort = &v
	return s
}

func (s *GetInternetTupleShrinkRequest) SetTopN(v int32) *GetInternetTupleShrinkRequest {
	s.TopN = &v
	return s
}

func (s *GetInternetTupleShrinkRequest) SetTupleType(v int32) *GetInternetTupleShrinkRequest {
	s.TupleType = &v
	return s
}

func (s *GetInternetTupleShrinkRequest) SetUseMultiAccount(v bool) *GetInternetTupleShrinkRequest {
	s.UseMultiAccount = &v
	return s
}

func (s *GetInternetTupleShrinkRequest) Validate() error {
	return dara.Validate(s)
}
