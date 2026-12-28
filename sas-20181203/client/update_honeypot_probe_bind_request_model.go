// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateHoneypotProbeBindRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBindId(v string) *UpdateHoneypotProbeBindRequest
	GetBindId() *string
	SetBindPortList(v []*UpdateHoneypotProbeBindRequestBindPortList) *UpdateHoneypotProbeBindRequest
	GetBindPortList() []*UpdateHoneypotProbeBindRequestBindPortList
	SetBindType(v string) *UpdateHoneypotProbeBindRequest
	GetBindType() *string
	SetCurrentPage(v int32) *UpdateHoneypotProbeBindRequest
	GetCurrentPage() *int32
	SetHoneypotId(v string) *UpdateHoneypotProbeBindRequest
	GetHoneypotId() *string
	SetId(v int64) *UpdateHoneypotProbeBindRequest
	GetId() *int64
	SetLang(v string) *UpdateHoneypotProbeBindRequest
	GetLang() *string
	SetPageSize(v int32) *UpdateHoneypotProbeBindRequest
	GetPageSize() *int32
	SetPorts(v string) *UpdateHoneypotProbeBindRequest
	GetPorts() *string
	SetProbeId(v string) *UpdateHoneypotProbeBindRequest
	GetProbeId() *string
	SetResourceDirectoryAccountId(v int64) *UpdateHoneypotProbeBindRequest
	GetResourceDirectoryAccountId() *int64
	SetServiceIpList(v []*string) *UpdateHoneypotProbeBindRequest
	GetServiceIpList() []*string
	SetSetStatus(v int32) *UpdateHoneypotProbeBindRequest
	GetSetStatus() *int32
}

type UpdateHoneypotProbeBindRequest struct {
	// The unique ID of the bound service.
	//
	// example:
	//
	// f52e8624-e43c-473c-8312-e0fed384****
	BindId *string `json:"BindId,omitempty" xml:"BindId,omitempty"`
	// The list of bound ports.
	BindPortList []*UpdateHoneypotProbeBindRequestBindPortList `json:"BindPortList,omitempty" xml:"BindPortList,omitempty" type:"Repeated"`
	// The service binding type. Valid values:
	//
	// - **forward_honey**: Forward to a honeypot.
	//
	// - **scan_port**: Listen for scans.
	//
	// example:
	//
	// forward_honey
	BindType *string `json:"BindType,omitempty" xml:"BindType,omitempty"`
	// The page number of the returned page. Pages start from page **1**. Default value: **1**.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The ID of the honeypot.
	//
	// > You can call the [ListHoneypot](~~ListHoneypot~~) operation to obtain this value.
	//
	// example:
	//
	// dba7d44775be8e0e5888ee3b1a62554a93d2512247cabc38ddeac17a3b3f****
	HoneypotId *string `json:"HoneypotId,omitempty" xml:"HoneypotId,omitempty"`
	// The ID of the probe service port.
	//
	// example:
	//
	// 1906
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The language of the request and response. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The maximum number of entries to return on each page in a paged query. Default value: 20. If you leave this parameter empty, 20 entries are returned during paging.
	//
	// > Specify a value for PageSize.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The listening port range.
	//
	// example:
	//
	// {\"tcp\":\"1-65535\",\"udp\":\"1-65535\"}
	Ports *string `json:"Ports,omitempty" xml:"Ports,omitempty"`
	// The ID of the probe.
	//
	// > You can call the [ListHoneypotProbe](~~ListHoneypotProbe~~) operation to obtain this parameter.
	//
	// example:
	//
	// 36bad711-d1ac-4419-ac68-c1aa280f****
	ProbeId *string `json:"ProbeId,omitempty" xml:"ProbeId,omitempty"`
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The list of listening IP addresses.
	ServiceIpList []*string `json:"ServiceIpList,omitempty" xml:"ServiceIpList,omitempty" type:"Repeated"`
	// The status setting of the listening port.
	//
	// example:
	//
	// 0
	SetStatus *int32 `json:"SetStatus,omitempty" xml:"SetStatus,omitempty"`
}

func (s UpdateHoneypotProbeBindRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateHoneypotProbeBindRequest) GoString() string {
	return s.String()
}

func (s *UpdateHoneypotProbeBindRequest) GetBindId() *string {
	return s.BindId
}

func (s *UpdateHoneypotProbeBindRequest) GetBindPortList() []*UpdateHoneypotProbeBindRequestBindPortList {
	return s.BindPortList
}

func (s *UpdateHoneypotProbeBindRequest) GetBindType() *string {
	return s.BindType
}

func (s *UpdateHoneypotProbeBindRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *UpdateHoneypotProbeBindRequest) GetHoneypotId() *string {
	return s.HoneypotId
}

func (s *UpdateHoneypotProbeBindRequest) GetId() *int64 {
	return s.Id
}

func (s *UpdateHoneypotProbeBindRequest) GetLang() *string {
	return s.Lang
}

func (s *UpdateHoneypotProbeBindRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *UpdateHoneypotProbeBindRequest) GetPorts() *string {
	return s.Ports
}

func (s *UpdateHoneypotProbeBindRequest) GetProbeId() *string {
	return s.ProbeId
}

func (s *UpdateHoneypotProbeBindRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *UpdateHoneypotProbeBindRequest) GetServiceIpList() []*string {
	return s.ServiceIpList
}

func (s *UpdateHoneypotProbeBindRequest) GetSetStatus() *int32 {
	return s.SetStatus
}

func (s *UpdateHoneypotProbeBindRequest) SetBindId(v string) *UpdateHoneypotProbeBindRequest {
	s.BindId = &v
	return s
}

func (s *UpdateHoneypotProbeBindRequest) SetBindPortList(v []*UpdateHoneypotProbeBindRequestBindPortList) *UpdateHoneypotProbeBindRequest {
	s.BindPortList = v
	return s
}

func (s *UpdateHoneypotProbeBindRequest) SetBindType(v string) *UpdateHoneypotProbeBindRequest {
	s.BindType = &v
	return s
}

func (s *UpdateHoneypotProbeBindRequest) SetCurrentPage(v int32) *UpdateHoneypotProbeBindRequest {
	s.CurrentPage = &v
	return s
}

func (s *UpdateHoneypotProbeBindRequest) SetHoneypotId(v string) *UpdateHoneypotProbeBindRequest {
	s.HoneypotId = &v
	return s
}

func (s *UpdateHoneypotProbeBindRequest) SetId(v int64) *UpdateHoneypotProbeBindRequest {
	s.Id = &v
	return s
}

func (s *UpdateHoneypotProbeBindRequest) SetLang(v string) *UpdateHoneypotProbeBindRequest {
	s.Lang = &v
	return s
}

func (s *UpdateHoneypotProbeBindRequest) SetPageSize(v int32) *UpdateHoneypotProbeBindRequest {
	s.PageSize = &v
	return s
}

func (s *UpdateHoneypotProbeBindRequest) SetPorts(v string) *UpdateHoneypotProbeBindRequest {
	s.Ports = &v
	return s
}

func (s *UpdateHoneypotProbeBindRequest) SetProbeId(v string) *UpdateHoneypotProbeBindRequest {
	s.ProbeId = &v
	return s
}

func (s *UpdateHoneypotProbeBindRequest) SetResourceDirectoryAccountId(v int64) *UpdateHoneypotProbeBindRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *UpdateHoneypotProbeBindRequest) SetServiceIpList(v []*string) *UpdateHoneypotProbeBindRequest {
	s.ServiceIpList = v
	return s
}

func (s *UpdateHoneypotProbeBindRequest) SetSetStatus(v int32) *UpdateHoneypotProbeBindRequest {
	s.SetStatus = &v
	return s
}

func (s *UpdateHoneypotProbeBindRequest) Validate() error {
	if s.BindPortList != nil {
		for _, item := range s.BindPortList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateHoneypotProbeBindRequestBindPortList struct {
	// Specifies whether the port is bound. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// example:
	//
	// false
	BindPort *bool `json:"BindPort,omitempty" xml:"BindPort,omitempty"`
	// The end listening port of the probe.
	//
	// example:
	//
	// 81
	EndPort *int32 `json:"EndPort,omitempty" xml:"EndPort,omitempty"`
	// Specifies whether the port is fixed. Valid values:
	//
	// - **0**: No.
	//
	// - **1**: Yes.
	//
	// example:
	//
	// false
	Fixed *bool `json:"Fixed,omitempty" xml:"Fixed,omitempty"`
	// The unique identifier of the bound port.
	//
	// example:
	//
	// 3183
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The protocol type. Valid values:
	//
	// - **tcp**
	//
	// - **udp**
	//
	// example:
	//
	// tcp
	Proto *string `json:"Proto,omitempty" xml:"Proto,omitempty"`
	// The start listening port of the probe.
	//
	// example:
	//
	// 81
	StartPort *int32 `json:"StartPort,omitempty" xml:"StartPort,omitempty"`
	// The destination port.
	//
	// example:
	//
	// 80
	TargetPort *int32 `json:"TargetPort,omitempty" xml:"TargetPort,omitempty"`
}

func (s UpdateHoneypotProbeBindRequestBindPortList) String() string {
	return dara.Prettify(s)
}

func (s UpdateHoneypotProbeBindRequestBindPortList) GoString() string {
	return s.String()
}

func (s *UpdateHoneypotProbeBindRequestBindPortList) GetBindPort() *bool {
	return s.BindPort
}

func (s *UpdateHoneypotProbeBindRequestBindPortList) GetEndPort() *int32 {
	return s.EndPort
}

func (s *UpdateHoneypotProbeBindRequestBindPortList) GetFixed() *bool {
	return s.Fixed
}

func (s *UpdateHoneypotProbeBindRequestBindPortList) GetId() *int64 {
	return s.Id
}

func (s *UpdateHoneypotProbeBindRequestBindPortList) GetProto() *string {
	return s.Proto
}

func (s *UpdateHoneypotProbeBindRequestBindPortList) GetStartPort() *int32 {
	return s.StartPort
}

func (s *UpdateHoneypotProbeBindRequestBindPortList) GetTargetPort() *int32 {
	return s.TargetPort
}

func (s *UpdateHoneypotProbeBindRequestBindPortList) SetBindPort(v bool) *UpdateHoneypotProbeBindRequestBindPortList {
	s.BindPort = &v
	return s
}

func (s *UpdateHoneypotProbeBindRequestBindPortList) SetEndPort(v int32) *UpdateHoneypotProbeBindRequestBindPortList {
	s.EndPort = &v
	return s
}

func (s *UpdateHoneypotProbeBindRequestBindPortList) SetFixed(v bool) *UpdateHoneypotProbeBindRequestBindPortList {
	s.Fixed = &v
	return s
}

func (s *UpdateHoneypotProbeBindRequestBindPortList) SetId(v int64) *UpdateHoneypotProbeBindRequestBindPortList {
	s.Id = &v
	return s
}

func (s *UpdateHoneypotProbeBindRequestBindPortList) SetProto(v string) *UpdateHoneypotProbeBindRequestBindPortList {
	s.Proto = &v
	return s
}

func (s *UpdateHoneypotProbeBindRequestBindPortList) SetStartPort(v int32) *UpdateHoneypotProbeBindRequestBindPortList {
	s.StartPort = &v
	return s
}

func (s *UpdateHoneypotProbeBindRequestBindPortList) SetTargetPort(v int32) *UpdateHoneypotProbeBindRequestBindPortList {
	s.TargetPort = &v
	return s
}

func (s *UpdateHoneypotProbeBindRequestBindPortList) Validate() error {
	return dara.Validate(s)
}
