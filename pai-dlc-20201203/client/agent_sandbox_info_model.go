// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAgentSandboxInfo interface {
	dara.Model
	String() string
	GoString() string
	SetCPUCount(v int64) *AgentSandboxInfo
	GetCPUCount() *int64
	SetCollectedAt(v string) *AgentSandboxInfo
	GetCollectedAt() *string
	SetDiskTotal(v int64) *AgentSandboxInfo
	GetDiskTotal() *int64
	SetMemoryMB(v int64) *AgentSandboxInfo
	GetMemoryMB() *int64
}

type AgentSandboxInfo struct {
	// The number of CPU cores. This value is null if not collected.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 2
	CPUCount *int64 `json:"CPUCount,omitempty" xml:"CPUCount,omitempty"`
	// The collection time in UTC RFC3339 format.
	//
	// example:
	//
	// 2026-10-30T06:00:00.500Z
	CollectedAt *string `json:"CollectedAt,omitempty" xml:"CollectedAt,omitempty"`
	// The total disk capacity in bytes. This value is null if not collected.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 21474836480
	DiskTotal *int64 `json:"DiskTotal,omitempty" xml:"DiskTotal,omitempty"`
	// The memory size in MB. This value is null if not collected.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 4096
	MemoryMB *int64 `json:"MemoryMB,omitempty" xml:"MemoryMB,omitempty"`
}

func (s AgentSandboxInfo) String() string {
	return dara.Prettify(s)
}

func (s AgentSandboxInfo) GoString() string {
	return s.String()
}

func (s *AgentSandboxInfo) GetCPUCount() *int64 {
	return s.CPUCount
}

func (s *AgentSandboxInfo) GetCollectedAt() *string {
	return s.CollectedAt
}

func (s *AgentSandboxInfo) GetDiskTotal() *int64 {
	return s.DiskTotal
}

func (s *AgentSandboxInfo) GetMemoryMB() *int64 {
	return s.MemoryMB
}

func (s *AgentSandboxInfo) SetCPUCount(v int64) *AgentSandboxInfo {
	s.CPUCount = &v
	return s
}

func (s *AgentSandboxInfo) SetCollectedAt(v string) *AgentSandboxInfo {
	s.CollectedAt = &v
	return s
}

func (s *AgentSandboxInfo) SetDiskTotal(v int64) *AgentSandboxInfo {
	s.DiskTotal = &v
	return s
}

func (s *AgentSandboxInfo) SetMemoryMB(v int64) *AgentSandboxInfo {
	s.MemoryMB = &v
	return s
}

func (s *AgentSandboxInfo) Validate() error {
	return dara.Validate(s)
}
