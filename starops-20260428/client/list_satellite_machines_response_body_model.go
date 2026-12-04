// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSatelliteMachinesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMachines(v []*ListSatelliteMachinesResponseBodyMachines) *ListSatelliteMachinesResponseBody
	GetMachines() []*ListSatelliteMachinesResponseBodyMachines
	SetMaxResults(v int32) *ListSatelliteMachinesResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListSatelliteMachinesResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListSatelliteMachinesResponseBody
	GetRequestId() *string
	SetTotal(v int64) *ListSatelliteMachinesResponseBody
	GetTotal() *int64
}

type ListSatelliteMachinesResponseBody struct {
	// The list of machines bound to the environment agent. Currently, an environment agent can be bound to at most one machine.
	Machines []*ListSatelliteMachinesResponseBodyMachines `json:"machines,omitempty" xml:"machines,omitempty" type:"Repeated"`
	// The maximum number of entries per page used for this query.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token for the next page. An empty string indicates that no more results are available.
	//
	// example:
	//
	// example-next-token
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 0E5B3C2A-1D4F-4A6B-8C9D-7E1F2A3B4C5D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The total number of bound machines.
	//
	// example:
	//
	// 1
	Total *int64 `json:"total,omitempty" xml:"total,omitempty"`
}

func (s ListSatelliteMachinesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListSatelliteMachinesResponseBody) GoString() string {
	return s.String()
}

func (s *ListSatelliteMachinesResponseBody) GetMachines() []*ListSatelliteMachinesResponseBodyMachines {
	return s.Machines
}

func (s *ListSatelliteMachinesResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListSatelliteMachinesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListSatelliteMachinesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListSatelliteMachinesResponseBody) GetTotal() *int64 {
	return s.Total
}

func (s *ListSatelliteMachinesResponseBody) SetMachines(v []*ListSatelliteMachinesResponseBodyMachines) *ListSatelliteMachinesResponseBody {
	s.Machines = v
	return s
}

func (s *ListSatelliteMachinesResponseBody) SetMaxResults(v int32) *ListSatelliteMachinesResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListSatelliteMachinesResponseBody) SetNextToken(v string) *ListSatelliteMachinesResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListSatelliteMachinesResponseBody) SetRequestId(v string) *ListSatelliteMachinesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListSatelliteMachinesResponseBody) SetTotal(v int64) *ListSatelliteMachinesResponseBody {
	s.Total = &v
	return s
}

func (s *ListSatelliteMachinesResponseBody) Validate() error {
	if s.Machines != nil {
		for _, item := range s.Machines {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListSatelliteMachinesResponseBodyMachines struct {
	// The time when the machine was bound to the environment agent. The time is in ISO 8601 format (UTC) and accurate to seconds.
	//
	// example:
	//
	// 2026-10-13T08:00:00Z
	BoundAt *string `json:"boundAt,omitempty" xml:"boundAt,omitempty"`
	// The list of capabilities reported by the machine. This is an empty array if no capabilities are reported.
	Capabilities []map[string]interface{} `json:"capabilities,omitempty" xml:"capabilities,omitempty" type:"Repeated"`
	// The time when the machine was last online. The time is in ISO 8601 format (UTC) and accurate to seconds. This is an empty string if the machine has never reported status.
	//
	// example:
	//
	// 2026-10-13T08:05:00Z
	LastSeenTime *string `json:"lastSeenTime,omitempty" xml:"lastSeenTime,omitempty"`
	// The machine ID.
	//
	// example:
	//
	// c-0123456789abcdef
	MachineId *string `json:"machineId,omitempty" xml:"machineId,omitempty"`
	// The basic information reported by the machine, such as the hostname, IP address, and operating system. This is an empty object if the machine has not reported any information.
	//
	// example:
	//
	// {"hostname":"prod-host-01","os":"linux","arch":"amd64"}
	MachineInfo map[string]*string `json:"machineInfo,omitempty" xml:"machineInfo,omitempty"`
	// The reason why the machine is offline. Valid values: NEVER_REPORTED (the machine has never reported status), DISCONNECTED (the connection is disconnected), and HEARTBEAT_TIMEOUT (the heartbeat timed out). This is an empty string when the machine is online.
	//
	// example:
	//
	// HEARTBEAT_TIMEOUT
	OfflineReason *string `json:"offlineReason,omitempty" xml:"offlineReason,omitempty"`
	// Indicates whether the machine is currently online.
	//
	// example:
	//
	// true
	Online *bool `json:"online,omitempty" xml:"online,omitempty"`
}

func (s ListSatelliteMachinesResponseBodyMachines) String() string {
	return dara.Prettify(s)
}

func (s ListSatelliteMachinesResponseBodyMachines) GoString() string {
	return s.String()
}

func (s *ListSatelliteMachinesResponseBodyMachines) GetBoundAt() *string {
	return s.BoundAt
}

func (s *ListSatelliteMachinesResponseBodyMachines) GetCapabilities() []map[string]interface{} {
	return s.Capabilities
}

func (s *ListSatelliteMachinesResponseBodyMachines) GetLastSeenTime() *string {
	return s.LastSeenTime
}

func (s *ListSatelliteMachinesResponseBodyMachines) GetMachineId() *string {
	return s.MachineId
}

func (s *ListSatelliteMachinesResponseBodyMachines) GetMachineInfo() map[string]*string {
	return s.MachineInfo
}

func (s *ListSatelliteMachinesResponseBodyMachines) GetOfflineReason() *string {
	return s.OfflineReason
}

func (s *ListSatelliteMachinesResponseBodyMachines) GetOnline() *bool {
	return s.Online
}

func (s *ListSatelliteMachinesResponseBodyMachines) SetBoundAt(v string) *ListSatelliteMachinesResponseBodyMachines {
	s.BoundAt = &v
	return s
}

func (s *ListSatelliteMachinesResponseBodyMachines) SetCapabilities(v []map[string]interface{}) *ListSatelliteMachinesResponseBodyMachines {
	s.Capabilities = v
	return s
}

func (s *ListSatelliteMachinesResponseBodyMachines) SetLastSeenTime(v string) *ListSatelliteMachinesResponseBodyMachines {
	s.LastSeenTime = &v
	return s
}

func (s *ListSatelliteMachinesResponseBodyMachines) SetMachineId(v string) *ListSatelliteMachinesResponseBodyMachines {
	s.MachineId = &v
	return s
}

func (s *ListSatelliteMachinesResponseBodyMachines) SetMachineInfo(v map[string]*string) *ListSatelliteMachinesResponseBodyMachines {
	s.MachineInfo = v
	return s
}

func (s *ListSatelliteMachinesResponseBodyMachines) SetOfflineReason(v string) *ListSatelliteMachinesResponseBodyMachines {
	s.OfflineReason = &v
	return s
}

func (s *ListSatelliteMachinesResponseBodyMachines) SetOnline(v bool) *ListSatelliteMachinesResponseBodyMachines {
	s.Online = &v
	return s
}

func (s *ListSatelliteMachinesResponseBodyMachines) Validate() error {
	return dara.Validate(s)
}
