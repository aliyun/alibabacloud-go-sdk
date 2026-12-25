// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewaysResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeGatewaysResponseBody
	GetCode() *string
	SetGateways(v *DescribeGatewaysResponseBodyGateways) *DescribeGatewaysResponseBody
	GetGateways() *DescribeGatewaysResponseBodyGateways
	SetMessage(v string) *DescribeGatewaysResponseBody
	GetMessage() *string
	SetPageNumber(v int32) *DescribeGatewaysResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeGatewaysResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *DescribeGatewaysResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeGatewaysResponseBody
	GetSuccess() *bool
	SetTotalCount(v int32) *DescribeGatewaysResponseBody
	GetTotalCount() *int32
}

type DescribeGatewaysResponseBody struct {
	// The HTTP status code. A status code of 200 indicates that the request was successful.
	//
	// example:
	//
	// 200
	Code     *string                               `json:"Code,omitempty" xml:"Code,omitempty"`
	Gateways *DescribeGatewaysResponseBodyGateways `json:"Gateways,omitempty" xml:"Gateways,omitempty" type:"Struct"`
	// The description of the request result.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The page number of the gateway list.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries returned per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 2C4A8287-66F4-45F9-84E3-866E4232C763
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of gateways in the specified gateway cluster.
	//
	// example:
	//
	// 2
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeGatewaysResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewaysResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeGatewaysResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeGatewaysResponseBody) GetGateways() *DescribeGatewaysResponseBodyGateways {
	return s.Gateways
}

func (s *DescribeGatewaysResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeGatewaysResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeGatewaysResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeGatewaysResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeGatewaysResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeGatewaysResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeGatewaysResponseBody) SetCode(v string) *DescribeGatewaysResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeGatewaysResponseBody) SetGateways(v *DescribeGatewaysResponseBodyGateways) *DescribeGatewaysResponseBody {
	s.Gateways = v
	return s
}

func (s *DescribeGatewaysResponseBody) SetMessage(v string) *DescribeGatewaysResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeGatewaysResponseBody) SetPageNumber(v int32) *DescribeGatewaysResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribeGatewaysResponseBody) SetPageSize(v int32) *DescribeGatewaysResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeGatewaysResponseBody) SetRequestId(v string) *DescribeGatewaysResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeGatewaysResponseBody) SetSuccess(v bool) *DescribeGatewaysResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeGatewaysResponseBody) SetTotalCount(v int32) *DescribeGatewaysResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeGatewaysResponseBody) Validate() error {
	if s.Gateways != nil {
		if err := s.Gateways.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeGatewaysResponseBodyGateways struct {
	Gateway []*DescribeGatewaysResponseBodyGatewaysGateway `json:"Gateway,omitempty" xml:"Gateway,omitempty" type:"Repeated"`
}

func (s DescribeGatewaysResponseBodyGateways) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewaysResponseBodyGateways) GoString() string {
	return s.String()
}

func (s *DescribeGatewaysResponseBodyGateways) GetGateway() []*DescribeGatewaysResponseBodyGatewaysGateway {
	return s.Gateway
}

func (s *DescribeGatewaysResponseBodyGateways) SetGateway(v []*DescribeGatewaysResponseBodyGatewaysGateway) *DescribeGatewaysResponseBodyGateways {
	s.Gateway = v
	return s
}

func (s *DescribeGatewaysResponseBodyGateways) Validate() error {
	if s.Gateway != nil {
		for _, item := range s.Gateway {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeGatewaysResponseBodyGatewaysGateway struct {
	ActivatedTime            *int64                                                   `json:"ActivatedTime,omitempty" xml:"ActivatedTime,omitempty"`
	BuyURL                   *string                                                  `json:"BuyURL,omitempty" xml:"BuyURL,omitempty"`
	Capacity                 *int32                                                   `json:"Capacity,omitempty" xml:"Capacity,omitempty"`
	Category                 *string                                                  `json:"Category,omitempty" xml:"Category,omitempty"`
	CommonBuyInstanceId      *string                                                  `json:"CommonBuyInstanceId,omitempty" xml:"CommonBuyInstanceId,omitempty"`
	CreatedTime              *int64                                                   `json:"CreatedTime,omitempty" xml:"CreatedTime,omitempty"`
	DataLoadInterval         *int32                                                   `json:"DataLoadInterval,omitempty" xml:"DataLoadInterval,omitempty"`
	DataLoadType             *string                                                  `json:"DataLoadType,omitempty" xml:"DataLoadType,omitempty"`
	Description              *string                                                  `json:"Description,omitempty" xml:"Description,omitempty"`
	EcsInstanceId            *string                                                  `json:"EcsInstanceId,omitempty" xml:"EcsInstanceId,omitempty"`
	ElasticGateway           *bool                                                    `json:"ElasticGateway,omitempty" xml:"ElasticGateway,omitempty"`
	ElasticNodes             *DescribeGatewaysResponseBodyGatewaysGatewayElasticNodes `json:"ElasticNodes,omitempty" xml:"ElasticNodes,omitempty" type:"Struct"`
	ExpireStatus             *int32                                                   `json:"ExpireStatus,omitempty" xml:"ExpireStatus,omitempty"`
	ExpiredTime              *int64                                                   `json:"ExpiredTime,omitempty" xml:"ExpiredTime,omitempty"`
	GatewayClass             *string                                                  `json:"GatewayClass,omitempty" xml:"GatewayClass,omitempty"`
	GatewayId                *string                                                  `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	GatewayRegionId          *string                                                  `json:"GatewayRegionId,omitempty" xml:"GatewayRegionId,omitempty"`
	GatewayType              *string                                                  `json:"GatewayType,omitempty" xml:"GatewayType,omitempty"`
	GatewayVersion           *string                                                  `json:"GatewayVersion,omitempty" xml:"GatewayVersion,omitempty"`
	HighAvailability         *bool                                                    `json:"HighAvailability,omitempty" xml:"HighAvailability,omitempty"`
	InnerIp                  *string                                                  `json:"InnerIp,omitempty" xml:"InnerIp,omitempty"`
	InnerIpv6Ip              *string                                                  `json:"InnerIpv6Ip,omitempty" xml:"InnerIpv6Ip,omitempty"`
	Ip                       *string                                                  `json:"Ip,omitempty" xml:"Ip,omitempty"`
	IsPostPaid               *bool                                                    `json:"IsPostPaid,omitempty" xml:"IsPostPaid,omitempty"`
	IsReleaseAfterExpiration *bool                                                    `json:"IsReleaseAfterExpiration,omitempty" xml:"IsReleaseAfterExpiration,omitempty"`
	LastErrorKey             *string                                                  `json:"LastErrorKey,omitempty" xml:"LastErrorKey,omitempty"`
	Location                 *string                                                  `json:"Location,omitempty" xml:"Location,omitempty"`
	MaxThroughput            *int32                                                   `json:"MaxThroughput,omitempty" xml:"MaxThroughput,omitempty"`
	Name                     *string                                                  `json:"Name,omitempty" xml:"Name,omitempty"`
	PublicNetworkBandwidth   *int32                                                   `json:"PublicNetworkBandwidth,omitempty" xml:"PublicNetworkBandwidth,omitempty"`
	RenewURL                 *string                                                  `json:"RenewURL,omitempty" xml:"RenewURL,omitempty"`
	SecondaryVSwitchId       *string                                                  `json:"SecondaryVSwitchId,omitempty" xml:"SecondaryVSwitchId,omitempty"`
	Status                   *string                                                  `json:"Status,omitempty" xml:"Status,omitempty"`
	StorageBundleId          *string                                                  `json:"StorageBundleId,omitempty" xml:"StorageBundleId,omitempty"`
	TaskId                   *string                                                  `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	Type                     *string                                                  `json:"Type,omitempty" xml:"Type,omitempty"`
	UntrustedEnvInstanceType *string                                                  `json:"UntrustedEnvInstanceType,omitempty" xml:"UntrustedEnvInstanceType,omitempty"`
	VSwitchId                *string                                                  `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
	VpcId                    *string                                                  `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s DescribeGatewaysResponseBodyGatewaysGateway) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewaysResponseBodyGatewaysGateway) GoString() string {
	return s.String()
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetActivatedTime() *int64 {
	return s.ActivatedTime
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetBuyURL() *string {
	return s.BuyURL
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetCapacity() *int32 {
	return s.Capacity
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetCategory() *string {
	return s.Category
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetCommonBuyInstanceId() *string {
	return s.CommonBuyInstanceId
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetCreatedTime() *int64 {
	return s.CreatedTime
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetDataLoadInterval() *int32 {
	return s.DataLoadInterval
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetDataLoadType() *string {
	return s.DataLoadType
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetDescription() *string {
	return s.Description
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetEcsInstanceId() *string {
	return s.EcsInstanceId
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetElasticGateway() *bool {
	return s.ElasticGateway
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetElasticNodes() *DescribeGatewaysResponseBodyGatewaysGatewayElasticNodes {
	return s.ElasticNodes
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetExpireStatus() *int32 {
	return s.ExpireStatus
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetExpiredTime() *int64 {
	return s.ExpiredTime
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetGatewayClass() *string {
	return s.GatewayClass
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetGatewayRegionId() *string {
	return s.GatewayRegionId
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetGatewayType() *string {
	return s.GatewayType
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetGatewayVersion() *string {
	return s.GatewayVersion
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetHighAvailability() *bool {
	return s.HighAvailability
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetInnerIp() *string {
	return s.InnerIp
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetInnerIpv6Ip() *string {
	return s.InnerIpv6Ip
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetIp() *string {
	return s.Ip
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetIsPostPaid() *bool {
	return s.IsPostPaid
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetIsReleaseAfterExpiration() *bool {
	return s.IsReleaseAfterExpiration
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetLastErrorKey() *string {
	return s.LastErrorKey
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetLocation() *string {
	return s.Location
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetMaxThroughput() *int32 {
	return s.MaxThroughput
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetName() *string {
	return s.Name
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetPublicNetworkBandwidth() *int32 {
	return s.PublicNetworkBandwidth
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetRenewURL() *string {
	return s.RenewURL
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetSecondaryVSwitchId() *string {
	return s.SecondaryVSwitchId
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetStatus() *string {
	return s.Status
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetStorageBundleId() *string {
	return s.StorageBundleId
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetTaskId() *string {
	return s.TaskId
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetType() *string {
	return s.Type
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetUntrustedEnvInstanceType() *string {
	return s.UntrustedEnvInstanceType
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) GetVpcId() *string {
	return s.VpcId
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetActivatedTime(v int64) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.ActivatedTime = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetBuyURL(v string) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.BuyURL = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetCapacity(v int32) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.Capacity = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetCategory(v string) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.Category = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetCommonBuyInstanceId(v string) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.CommonBuyInstanceId = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetCreatedTime(v int64) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.CreatedTime = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetDataLoadInterval(v int32) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.DataLoadInterval = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetDataLoadType(v string) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.DataLoadType = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetDescription(v string) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.Description = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetEcsInstanceId(v string) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.EcsInstanceId = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetElasticGateway(v bool) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.ElasticGateway = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetElasticNodes(v *DescribeGatewaysResponseBodyGatewaysGatewayElasticNodes) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.ElasticNodes = v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetExpireStatus(v int32) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.ExpireStatus = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetExpiredTime(v int64) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.ExpiredTime = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetGatewayClass(v string) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.GatewayClass = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetGatewayId(v string) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.GatewayId = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetGatewayRegionId(v string) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.GatewayRegionId = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetGatewayType(v string) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.GatewayType = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetGatewayVersion(v string) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.GatewayVersion = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetHighAvailability(v bool) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.HighAvailability = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetInnerIp(v string) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.InnerIp = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetInnerIpv6Ip(v string) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.InnerIpv6Ip = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetIp(v string) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.Ip = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetIsPostPaid(v bool) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.IsPostPaid = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetIsReleaseAfterExpiration(v bool) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.IsReleaseAfterExpiration = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetLastErrorKey(v string) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.LastErrorKey = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetLocation(v string) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.Location = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetMaxThroughput(v int32) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.MaxThroughput = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetName(v string) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.Name = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetPublicNetworkBandwidth(v int32) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.PublicNetworkBandwidth = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetRenewURL(v string) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.RenewURL = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetSecondaryVSwitchId(v string) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.SecondaryVSwitchId = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetStatus(v string) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.Status = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetStorageBundleId(v string) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.StorageBundleId = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetTaskId(v string) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.TaskId = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetType(v string) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.Type = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetUntrustedEnvInstanceType(v string) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.UntrustedEnvInstanceType = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetVSwitchId(v string) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.VSwitchId = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) SetVpcId(v string) *DescribeGatewaysResponseBodyGatewaysGateway {
	s.VpcId = &v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGateway) Validate() error {
	if s.ElasticNodes != nil {
		if err := s.ElasticNodes.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeGatewaysResponseBodyGatewaysGatewayElasticNodes struct {
	ElasticNode []*string `json:"ElasticNode,omitempty" xml:"ElasticNode,omitempty" type:"Repeated"`
}

func (s DescribeGatewaysResponseBodyGatewaysGatewayElasticNodes) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewaysResponseBodyGatewaysGatewayElasticNodes) GoString() string {
	return s.String()
}

func (s *DescribeGatewaysResponseBodyGatewaysGatewayElasticNodes) GetElasticNode() []*string {
	return s.ElasticNode
}

func (s *DescribeGatewaysResponseBodyGatewaysGatewayElasticNodes) SetElasticNode(v []*string) *DescribeGatewaysResponseBodyGatewaysGatewayElasticNodes {
	s.ElasticNode = v
	return s
}

func (s *DescribeGatewaysResponseBodyGatewaysGatewayElasticNodes) Validate() error {
	return dara.Validate(s)
}
