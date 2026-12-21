// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSasInstancesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessMethod(v string) *DescribeSasInstancesRequest
	GetAccessMethod() *string
	SetAgentVersion(v string) *DescribeSasInstancesRequest
	GetAgentVersion() *string
	SetApplicationId(v string) *DescribeSasInstancesRequest
	GetApplicationId() *string
	SetCircuitSwitch(v bool) *DescribeSasInstancesRequest
	GetCircuitSwitch() *bool
	SetHostIdList(v []*string) *DescribeSasInstancesRequest
	GetHostIdList() []*string
	SetHostName(v string) *DescribeSasInstancesRequest
	GetHostName() *string
	SetHostname(v string) *DescribeSasInstancesRequest
	GetHostname() *string
	SetIp(v string) *DescribeSasInstancesRequest
	GetIp() *string
	SetPageNumber(v int64) *DescribeSasInstancesRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *DescribeSasInstancesRequest
	GetPageSize() *int64
	SetRaspType(v string) *DescribeSasInstancesRequest
	GetRaspType() *string
	SetSaleValidity(v int32) *DescribeSasInstancesRequest
	GetSaleValidity() *int32
	SetState(v string) *DescribeSasInstancesRequest
	GetState() *string
}

type DescribeSasInstancesRequest struct {
	// The access method of the instance. Valid values:
	//
	// - ATTACH: Automatic access.
	//
	// - MANUAL: Manual access.
	//
	// - ACK: ACK access.
	//
	// - SAE: SAE access.
	//
	// example:
	//
	// MANUAL
	AccessMethod *string `json:"AccessMethod,omitempty" xml:"AccessMethod,omitempty"`
	// The version of the RASP agent.
	//
	// example:
	//
	// 1.0.1
	AgentVersion *string `json:"AgentVersion,omitempty" xml:"AgentVersion,omitempty"`
	// The application ID.
	//
	// example:
	//
	// 67e283ee866f097cf07d07bf
	ApplicationId *string `json:"ApplicationId,omitempty" xml:"ApplicationId,omitempty"`
	// Specifies whether to query only instances for which protection circuit breaking is triggered. If you set this parameter to true, only instances for which circuit breaking is triggered are returned. If you set this parameter to false or leave it empty, instances are not filtered by circuit breaking status.
	//
	// example:
	//
	// false
	CircuitSwitch *bool `json:"CircuitSwitch,omitempty" xml:"CircuitSwitch,omitempty"`
	// The list of host IDs.
	HostIdList []*string `json:"HostIdList,omitempty" xml:"HostIdList,omitempty" type:"Repeated"`
	// The hostname.
	//
	// example:
	//
	// myhost
	HostName *string `json:"HostName,omitempty" xml:"HostName,omitempty"`
	// A compatibility parameter that does not take effect. Use HostName instead.
	//
	// example:
	//
	// myhost
	Hostname *string `json:"Hostname,omitempty" xml:"Hostname,omitempty"`
	// The IP address.
	//
	// example:
	//
	// 172.20.80.18
	Ip *string `json:"Ip,omitempty" xml:"Ip,omitempty"`
	// The page number. Pages start from 1.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries to return on each page. Valid values: 1 to 100.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The programming language used by the application. Valid values:
	//
	// - java: Java.
	//
	// - nodejs: Node.js.
	//
	// - php: PHP.
	//
	// - python: Python.
	//
	// example:
	//
	// php
	RaspType *string `json:"RaspType,omitempty" xml:"RaspType,omitempty"`
	// The authorization status of the instance. Valid values:
	//
	// - 0: Authorized.
	//
	// - 1: Unauthorized.
	//
	// example:
	//
	// 0
	SaleValidity *int32 `json:"SaleValidity,omitempty" xml:"SaleValidity,omitempty"`
	// The instance status. Valid values:
	//
	// - online: Online.
	//
	// - offline: Offline.
	//
	// example:
	//
	// online
	State *string `json:"State,omitempty" xml:"State,omitempty"`
}

func (s DescribeSasInstancesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSasInstancesRequest) GoString() string {
	return s.String()
}

func (s *DescribeSasInstancesRequest) GetAccessMethod() *string {
	return s.AccessMethod
}

func (s *DescribeSasInstancesRequest) GetAgentVersion() *string {
	return s.AgentVersion
}

func (s *DescribeSasInstancesRequest) GetApplicationId() *string {
	return s.ApplicationId
}

func (s *DescribeSasInstancesRequest) GetCircuitSwitch() *bool {
	return s.CircuitSwitch
}

func (s *DescribeSasInstancesRequest) GetHostIdList() []*string {
	return s.HostIdList
}

func (s *DescribeSasInstancesRequest) GetHostName() *string {
	return s.HostName
}

func (s *DescribeSasInstancesRequest) GetHostname() *string {
	return s.Hostname
}

func (s *DescribeSasInstancesRequest) GetIp() *string {
	return s.Ip
}

func (s *DescribeSasInstancesRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *DescribeSasInstancesRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *DescribeSasInstancesRequest) GetRaspType() *string {
	return s.RaspType
}

func (s *DescribeSasInstancesRequest) GetSaleValidity() *int32 {
	return s.SaleValidity
}

func (s *DescribeSasInstancesRequest) GetState() *string {
	return s.State
}

func (s *DescribeSasInstancesRequest) SetAccessMethod(v string) *DescribeSasInstancesRequest {
	s.AccessMethod = &v
	return s
}

func (s *DescribeSasInstancesRequest) SetAgentVersion(v string) *DescribeSasInstancesRequest {
	s.AgentVersion = &v
	return s
}

func (s *DescribeSasInstancesRequest) SetApplicationId(v string) *DescribeSasInstancesRequest {
	s.ApplicationId = &v
	return s
}

func (s *DescribeSasInstancesRequest) SetCircuitSwitch(v bool) *DescribeSasInstancesRequest {
	s.CircuitSwitch = &v
	return s
}

func (s *DescribeSasInstancesRequest) SetHostIdList(v []*string) *DescribeSasInstancesRequest {
	s.HostIdList = v
	return s
}

func (s *DescribeSasInstancesRequest) SetHostName(v string) *DescribeSasInstancesRequest {
	s.HostName = &v
	return s
}

func (s *DescribeSasInstancesRequest) SetHostname(v string) *DescribeSasInstancesRequest {
	s.Hostname = &v
	return s
}

func (s *DescribeSasInstancesRequest) SetIp(v string) *DescribeSasInstancesRequest {
	s.Ip = &v
	return s
}

func (s *DescribeSasInstancesRequest) SetPageNumber(v int64) *DescribeSasInstancesRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeSasInstancesRequest) SetPageSize(v int64) *DescribeSasInstancesRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeSasInstancesRequest) SetRaspType(v string) *DescribeSasInstancesRequest {
	s.RaspType = &v
	return s
}

func (s *DescribeSasInstancesRequest) SetSaleValidity(v int32) *DescribeSasInstancesRequest {
	s.SaleValidity = &v
	return s
}

func (s *DescribeSasInstancesRequest) SetState(v string) *DescribeSasInstancesRequest {
	s.State = &v
	return s
}

func (s *DescribeSasInstancesRequest) Validate() error {
	return dara.Validate(s)
}
