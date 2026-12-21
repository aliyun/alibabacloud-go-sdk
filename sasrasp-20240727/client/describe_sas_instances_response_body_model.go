// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSasInstancesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetInstances(v []*DescribeSasInstancesResponseBodyInstances) *DescribeSasInstancesResponseBody
	GetInstances() []*DescribeSasInstancesResponseBodyInstances
	SetRequestId(v string) *DescribeSasInstancesResponseBody
	GetRequestId() *string
	SetTotalCount(v int64) *DescribeSasInstancesResponseBody
	GetTotalCount() *int64
}

type DescribeSasInstancesResponseBody struct {
	// The list of application protection instances.
	Instances []*DescribeSasInstancesResponseBodyInstances `json:"Instances,omitempty" xml:"Instances,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// 43E763AE-E620-50FC-9859-055886036D1A
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of instances that meet the query conditions.
	//
	// example:
	//
	// 2
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeSasInstancesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeSasInstancesResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeSasInstancesResponseBody) GetInstances() []*DescribeSasInstancesResponseBodyInstances {
	return s.Instances
}

func (s *DescribeSasInstancesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeSasInstancesResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *DescribeSasInstancesResponseBody) SetInstances(v []*DescribeSasInstancesResponseBodyInstances) *DescribeSasInstancesResponseBody {
	s.Instances = v
	return s
}

func (s *DescribeSasInstancesResponseBody) SetRequestId(v string) *DescribeSasInstancesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeSasInstancesResponseBody) SetTotalCount(v int64) *DescribeSasInstancesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeSasInstancesResponseBody) Validate() error {
	if s.Instances != nil {
		for _, item := range s.Instances {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSasInstancesResponseBodyInstances struct {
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
	// ATTACH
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
	// 67c7bf86301e0b331dda69fb
	ApplicationId *string `json:"ApplicationId,omitempty" xml:"ApplicationId,omitempty"`
	// The application name.
	//
	// example:
	//
	// Multi-template application verification
	ApplicationName *string `json:"ApplicationName,omitempty" xml:"ApplicationName,omitempty"`
	// Specifies whether protection circuit breaking is triggered. Valid values:
	//
	// - true: Circuit breaking is triggered.
	//
	// - false: Circuit breaking is not triggered.
	//
	// example:
	//
	// false
	CircuitSwitch *bool `json:"CircuitSwitch,omitempty" xml:"CircuitSwitch,omitempty"`
	// The host ID.
	//
	// example:
	//
	// 100.120.160.154
	HostId *string `json:"HostId,omitempty" xml:"HostId,omitempty"`
	// The hostname of the host where the instance resides.
	//
	// example:
	//
	// myhost
	Hostname *string `json:"Hostname,omitempty" xml:"Hostname,omitempty"`
	// The IP address.
	//
	// example:
	//
	// 113.77.105.73
	Ip *string `json:"Ip,omitempty" xml:"Ip,omitempty"`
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
	Language *string `json:"Language,omitempty" xml:"Language,omitempty"`
	// The version of the programming language used by the application.
	//
	// example:
	//
	// 1.8
	LanguageVersion *string `json:"LanguageVersion,omitempty" xml:"LanguageVersion,omitempty"`
	// The name of the operating system.
	//
	// example:
	//
	// linux
	OsName *string `json:"OsName,omitempty" xml:"OsName,omitempty"`
	// The version of the operating system. This value is not returned currently.
	//
	// example:
	//
	// 7.9
	OsVersion *string `json:"OsVersion,omitempty" xml:"OsVersion,omitempty"`
	// The process ID of the instance.
	//
	// example:
	//
	// 12345
	Pid *string `json:"Pid,omitempty" xml:"Pid,omitempty"`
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
	// java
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

func (s DescribeSasInstancesResponseBodyInstances) String() string {
	return dara.Prettify(s)
}

func (s DescribeSasInstancesResponseBodyInstances) GoString() string {
	return s.String()
}

func (s *DescribeSasInstancesResponseBodyInstances) GetAccessMethod() *string {
	return s.AccessMethod
}

func (s *DescribeSasInstancesResponseBodyInstances) GetAgentVersion() *string {
	return s.AgentVersion
}

func (s *DescribeSasInstancesResponseBodyInstances) GetApplicationId() *string {
	return s.ApplicationId
}

func (s *DescribeSasInstancesResponseBodyInstances) GetApplicationName() *string {
	return s.ApplicationName
}

func (s *DescribeSasInstancesResponseBodyInstances) GetCircuitSwitch() *bool {
	return s.CircuitSwitch
}

func (s *DescribeSasInstancesResponseBodyInstances) GetHostId() *string {
	return s.HostId
}

func (s *DescribeSasInstancesResponseBodyInstances) GetHostname() *string {
	return s.Hostname
}

func (s *DescribeSasInstancesResponseBodyInstances) GetIp() *string {
	return s.Ip
}

func (s *DescribeSasInstancesResponseBodyInstances) GetLanguage() *string {
	return s.Language
}

func (s *DescribeSasInstancesResponseBodyInstances) GetLanguageVersion() *string {
	return s.LanguageVersion
}

func (s *DescribeSasInstancesResponseBodyInstances) GetOsName() *string {
	return s.OsName
}

func (s *DescribeSasInstancesResponseBodyInstances) GetOsVersion() *string {
	return s.OsVersion
}

func (s *DescribeSasInstancesResponseBodyInstances) GetPid() *string {
	return s.Pid
}

func (s *DescribeSasInstancesResponseBodyInstances) GetRaspType() *string {
	return s.RaspType
}

func (s *DescribeSasInstancesResponseBodyInstances) GetSaleValidity() *int32 {
	return s.SaleValidity
}

func (s *DescribeSasInstancesResponseBodyInstances) GetState() *string {
	return s.State
}

func (s *DescribeSasInstancesResponseBodyInstances) SetAccessMethod(v string) *DescribeSasInstancesResponseBodyInstances {
	s.AccessMethod = &v
	return s
}

func (s *DescribeSasInstancesResponseBodyInstances) SetAgentVersion(v string) *DescribeSasInstancesResponseBodyInstances {
	s.AgentVersion = &v
	return s
}

func (s *DescribeSasInstancesResponseBodyInstances) SetApplicationId(v string) *DescribeSasInstancesResponseBodyInstances {
	s.ApplicationId = &v
	return s
}

func (s *DescribeSasInstancesResponseBodyInstances) SetApplicationName(v string) *DescribeSasInstancesResponseBodyInstances {
	s.ApplicationName = &v
	return s
}

func (s *DescribeSasInstancesResponseBodyInstances) SetCircuitSwitch(v bool) *DescribeSasInstancesResponseBodyInstances {
	s.CircuitSwitch = &v
	return s
}

func (s *DescribeSasInstancesResponseBodyInstances) SetHostId(v string) *DescribeSasInstancesResponseBodyInstances {
	s.HostId = &v
	return s
}

func (s *DescribeSasInstancesResponseBodyInstances) SetHostname(v string) *DescribeSasInstancesResponseBodyInstances {
	s.Hostname = &v
	return s
}

func (s *DescribeSasInstancesResponseBodyInstances) SetIp(v string) *DescribeSasInstancesResponseBodyInstances {
	s.Ip = &v
	return s
}

func (s *DescribeSasInstancesResponseBodyInstances) SetLanguage(v string) *DescribeSasInstancesResponseBodyInstances {
	s.Language = &v
	return s
}

func (s *DescribeSasInstancesResponseBodyInstances) SetLanguageVersion(v string) *DescribeSasInstancesResponseBodyInstances {
	s.LanguageVersion = &v
	return s
}

func (s *DescribeSasInstancesResponseBodyInstances) SetOsName(v string) *DescribeSasInstancesResponseBodyInstances {
	s.OsName = &v
	return s
}

func (s *DescribeSasInstancesResponseBodyInstances) SetOsVersion(v string) *DescribeSasInstancesResponseBodyInstances {
	s.OsVersion = &v
	return s
}

func (s *DescribeSasInstancesResponseBodyInstances) SetPid(v string) *DescribeSasInstancesResponseBodyInstances {
	s.Pid = &v
	return s
}

func (s *DescribeSasInstancesResponseBodyInstances) SetRaspType(v string) *DescribeSasInstancesResponseBodyInstances {
	s.RaspType = &v
	return s
}

func (s *DescribeSasInstancesResponseBodyInstances) SetSaleValidity(v int32) *DescribeSasInstancesResponseBodyInstances {
	s.SaleValidity = &v
	return s
}

func (s *DescribeSasInstancesResponseBodyInstances) SetState(v string) *DescribeSasInstancesResponseBodyInstances {
	s.State = &v
	return s
}

func (s *DescribeSasInstancesResponseBodyInstances) Validate() error {
	return dara.Validate(s)
}
