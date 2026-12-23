// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSearchCloudGtmInstanceConfigsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAcceptLanguage(v string) *SearchCloudGtmInstanceConfigsRequest
	GetAcceptLanguage() *string
	SetAvailableStatus(v string) *SearchCloudGtmInstanceConfigsRequest
	GetAvailableStatus() *string
	SetClientToken(v string) *SearchCloudGtmInstanceConfigsRequest
	GetClientToken() *string
	SetEnableStatus(v string) *SearchCloudGtmInstanceConfigsRequest
	GetEnableStatus() *string
	SetHealthStatus(v string) *SearchCloudGtmInstanceConfigsRequest
	GetHealthStatus() *string
	SetInstanceId(v string) *SearchCloudGtmInstanceConfigsRequest
	GetInstanceId() *string
	SetPageNumber(v int32) *SearchCloudGtmInstanceConfigsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *SearchCloudGtmInstanceConfigsRequest
	GetPageSize() *int32
	SetRemark(v string) *SearchCloudGtmInstanceConfigsRequest
	GetRemark() *string
	SetScheduleDomainName(v string) *SearchCloudGtmInstanceConfigsRequest
	GetScheduleDomainName() *string
	SetScheduleZoneName(v string) *SearchCloudGtmInstanceConfigsRequest
	GetScheduleZoneName() *string
}

type SearchCloudGtmInstanceConfigsRequest struct {
	// The language of the returned results. Valid values:
	//
	// - zh-CN: Chinese.
	//
	// - en-US: English. This is the default value.
	//
	// example:
	//
	// zh-CN
	AcceptLanguage *string `json:"AcceptLanguage,omitempty" xml:"AcceptLanguage,omitempty"`
	// The service availability status of the domain name instance. Valid values:
	//
	// - available: Available. The domain name is **enabled*	- and its health status is **normal**. The service availability status of the access domain name is **available**.
	//
	// - unavailable: Unavailable. The domain name is **disabled*	- or its health status is **exceptional**. The service availability status of the access domain name is **unavailable**.
	//
	// example:
	//
	// available
	AvailableStatus *string `json:"AvailableStatus,omitempty" xml:"AvailableStatus,omitempty"`
	// The client token that is used to ensure the idempotence of the request. You can customize the token value, but you must ensure that it is unique across different requests. The token can be up to 64 ASCII characters in length.
	//
	// example:
	//
	// 1ae05db4-10e7-11ef-b126-00163e24****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The enablement status of the domain name instance. Valid values:
	//
	// - enable: The instance is enabled, and the intelligent scheduling policy of the GTM instance takes effect.
	//
	// - disable: The instance is disabled, and the intelligent scheduling policy of the GTM instance is unavailable.
	//
	// example:
	//
	// enable
	EnableStatus *string `json:"EnableStatus,omitempty" xml:"EnableStatus,omitempty"`
	// The health status of the domain name instance. Valid values:
	//
	// - ok: Normal. All address pools referenced by the access domain name are available.
	//
	// - ok_alert: Warning. Some address pools referenced by the access domain name are unavailable. In this state, available address pools are resolved normally, and unavailable address pools stop being resolved.
	//
	// - exceptional: Exceptional. All address pools referenced by the access domain name are unavailable. In this case, addresses from the non-empty address pool with the smallest sequence number referenced by the instance are used for fallback resolution to help clients obtain resolution results as much as possible.
	//
	// example:
	//
	// ok
	HealthStatus *string `json:"HealthStatus,omitempty" xml:"HealthStatus,omitempty"`
	// The instance ID of the Global Traffic Manager (GTM) 3.0.
	//
	// example:
	//
	// gtm-cn-wwo3a3h****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The paging Settings for the number of entries to return on each page in a paged query. Maximum value: **100**. Default value: **20**.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The remark of the domain name instance.
	//
	// example:
	//
	// test
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The GTM access domain name. The format is the host record of the access domain name (the value of the ScheduleHostname parameter) plus the root domain or subdomain (the value of the ScheduleZoneName parameter).
	//
	// example:
	//
	// www.example.com
	ScheduleDomainName *string `json:"ScheduleDomainName,omitempty" xml:"ScheduleDomainName,omitempty"`
	// The root domain (such as example.com) or subdomain (such as a.example.com) of the GTM access domain name. In most cases, this is a domain name hosted in the authoritative resolution of the Alibaba Cloud DNS parse console under the account to which the GTM instance belongs.
	//
	// example:
	//
	// example.com
	ScheduleZoneName *string `json:"ScheduleZoneName,omitempty" xml:"ScheduleZoneName,omitempty"`
}

func (s SearchCloudGtmInstanceConfigsRequest) String() string {
	return dara.Prettify(s)
}

func (s SearchCloudGtmInstanceConfigsRequest) GoString() string {
	return s.String()
}

func (s *SearchCloudGtmInstanceConfigsRequest) GetAcceptLanguage() *string {
	return s.AcceptLanguage
}

func (s *SearchCloudGtmInstanceConfigsRequest) GetAvailableStatus() *string {
	return s.AvailableStatus
}

func (s *SearchCloudGtmInstanceConfigsRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *SearchCloudGtmInstanceConfigsRequest) GetEnableStatus() *string {
	return s.EnableStatus
}

func (s *SearchCloudGtmInstanceConfigsRequest) GetHealthStatus() *string {
	return s.HealthStatus
}

func (s *SearchCloudGtmInstanceConfigsRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *SearchCloudGtmInstanceConfigsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *SearchCloudGtmInstanceConfigsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *SearchCloudGtmInstanceConfigsRequest) GetRemark() *string {
	return s.Remark
}

func (s *SearchCloudGtmInstanceConfigsRequest) GetScheduleDomainName() *string {
	return s.ScheduleDomainName
}

func (s *SearchCloudGtmInstanceConfigsRequest) GetScheduleZoneName() *string {
	return s.ScheduleZoneName
}

func (s *SearchCloudGtmInstanceConfigsRequest) SetAcceptLanguage(v string) *SearchCloudGtmInstanceConfigsRequest {
	s.AcceptLanguage = &v
	return s
}

func (s *SearchCloudGtmInstanceConfigsRequest) SetAvailableStatus(v string) *SearchCloudGtmInstanceConfigsRequest {
	s.AvailableStatus = &v
	return s
}

func (s *SearchCloudGtmInstanceConfigsRequest) SetClientToken(v string) *SearchCloudGtmInstanceConfigsRequest {
	s.ClientToken = &v
	return s
}

func (s *SearchCloudGtmInstanceConfigsRequest) SetEnableStatus(v string) *SearchCloudGtmInstanceConfigsRequest {
	s.EnableStatus = &v
	return s
}

func (s *SearchCloudGtmInstanceConfigsRequest) SetHealthStatus(v string) *SearchCloudGtmInstanceConfigsRequest {
	s.HealthStatus = &v
	return s
}

func (s *SearchCloudGtmInstanceConfigsRequest) SetInstanceId(v string) *SearchCloudGtmInstanceConfigsRequest {
	s.InstanceId = &v
	return s
}

func (s *SearchCloudGtmInstanceConfigsRequest) SetPageNumber(v int32) *SearchCloudGtmInstanceConfigsRequest {
	s.PageNumber = &v
	return s
}

func (s *SearchCloudGtmInstanceConfigsRequest) SetPageSize(v int32) *SearchCloudGtmInstanceConfigsRequest {
	s.PageSize = &v
	return s
}

func (s *SearchCloudGtmInstanceConfigsRequest) SetRemark(v string) *SearchCloudGtmInstanceConfigsRequest {
	s.Remark = &v
	return s
}

func (s *SearchCloudGtmInstanceConfigsRequest) SetScheduleDomainName(v string) *SearchCloudGtmInstanceConfigsRequest {
	s.ScheduleDomainName = &v
	return s
}

func (s *SearchCloudGtmInstanceConfigsRequest) SetScheduleZoneName(v string) *SearchCloudGtmInstanceConfigsRequest {
	s.ScheduleZoneName = &v
	return s
}

func (s *SearchCloudGtmInstanceConfigsRequest) Validate() error {
	return dara.Validate(s)
}
