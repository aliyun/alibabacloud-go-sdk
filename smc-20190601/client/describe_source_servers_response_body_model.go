// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSourceServersResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *DescribeSourceServersResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeSourceServersResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *DescribeSourceServersResponseBody
	GetRequestId() *string
	SetSourceServers(v *DescribeSourceServersResponseBodySourceServers) *DescribeSourceServersResponseBody
	GetSourceServers() *DescribeSourceServersResponseBodySourceServers
	SetTotalCount(v int32) *DescribeSourceServersResponseBody
	GetTotalCount() *int32
}

type DescribeSourceServersResponseBody struct {
	// The page number of the migration source list.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 410E6073-66D0-45D3-AB3E-4DC3F5E4****
	RequestId     *string                                         `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	SourceServers *DescribeSourceServersResponseBodySourceServers `json:"SourceServers,omitempty" xml:"SourceServers,omitempty" type:"Struct"`
	// The total number of migration sources.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeSourceServersResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeSourceServersResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeSourceServersResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeSourceServersResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeSourceServersResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeSourceServersResponseBody) GetSourceServers() *DescribeSourceServersResponseBodySourceServers {
	return s.SourceServers
}

func (s *DescribeSourceServersResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeSourceServersResponseBody) SetPageNumber(v int32) *DescribeSourceServersResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribeSourceServersResponseBody) SetPageSize(v int32) *DescribeSourceServersResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeSourceServersResponseBody) SetRequestId(v string) *DescribeSourceServersResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeSourceServersResponseBody) SetSourceServers(v *DescribeSourceServersResponseBodySourceServers) *DescribeSourceServersResponseBody {
	s.SourceServers = v
	return s
}

func (s *DescribeSourceServersResponseBody) SetTotalCount(v int32) *DescribeSourceServersResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeSourceServersResponseBody) Validate() error {
	if s.SourceServers != nil {
		if err := s.SourceServers.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeSourceServersResponseBodySourceServers struct {
	SourceServer []*DescribeSourceServersResponseBodySourceServersSourceServer `json:"SourceServer,omitempty" xml:"SourceServer,omitempty" type:"Repeated"`
}

func (s DescribeSourceServersResponseBodySourceServers) String() string {
	return dara.Prettify(s)
}

func (s DescribeSourceServersResponseBodySourceServers) GoString() string {
	return s.String()
}

func (s *DescribeSourceServersResponseBodySourceServers) GetSourceServer() []*DescribeSourceServersResponseBodySourceServersSourceServer {
	return s.SourceServer
}

func (s *DescribeSourceServersResponseBodySourceServers) SetSourceServer(v []*DescribeSourceServersResponseBodySourceServersSourceServer) *DescribeSourceServersResponseBodySourceServers {
	s.SourceServer = v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServers) Validate() error {
	if s.SourceServer != nil {
		for _, item := range s.SourceServer {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSourceServersResponseBodySourceServersSourceServer struct {
	AgentVersion *string                                                              `json:"AgentVersion,omitempty" xml:"AgentVersion,omitempty"`
	Architecture *string                                                              `json:"Architecture,omitempty" xml:"Architecture,omitempty"`
	CreationTime *string                                                              `json:"CreationTime,omitempty" xml:"CreationTime,omitempty"`
	DataDisks    *DescribeSourceServersResponseBodySourceServersSourceServerDataDisks `json:"DataDisks,omitempty" xml:"DataDisks,omitempty" type:"Struct"`
	Description  *string                                                              `json:"Description,omitempty" xml:"Description,omitempty"`
	// if can be null:
	// false
	Disks             *DescribeSourceServersResponseBodySourceServersSourceServerDisks           `json:"Disks,omitempty" xml:"Disks,omitempty" type:"Struct"`
	ErrorCode         *string                                                                    `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	HeartbeatRate     *int32                                                                     `json:"HeartbeatRate,omitempty" xml:"HeartbeatRate,omitempty"`
	JobId             *string                                                                    `json:"JobId,omitempty" xml:"JobId,omitempty"`
	KernelLevel       *int32                                                                     `json:"KernelLevel,omitempty" xml:"KernelLevel,omitempty"`
	Name              *string                                                                    `json:"Name,omitempty" xml:"Name,omitempty"`
	Platform          *string                                                                    `json:"Platform,omitempty" xml:"Platform,omitempty"`
	ReplicationDriver *string                                                                    `json:"ReplicationDriver,omitempty" xml:"ReplicationDriver,omitempty"`
	ResourceGroupId   *string                                                                    `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	SourceId          *string                                                                    `json:"SourceId,omitempty" xml:"SourceId,omitempty"`
	State             *string                                                                    `json:"State,omitempty" xml:"State,omitempty"`
	StatusInfo        *string                                                                    `json:"StatusInfo,omitempty" xml:"StatusInfo,omitempty"`
	SystemDiskParts   *DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskParts `json:"SystemDiskParts,omitempty" xml:"SystemDiskParts,omitempty" type:"Struct"`
	SystemDiskSize    *int32                                                                     `json:"SystemDiskSize,omitempty" xml:"SystemDiskSize,omitempty"`
	SystemInfo        *string                                                                    `json:"SystemInfo,omitempty" xml:"SystemInfo,omitempty"`
	Tags              *DescribeSourceServersResponseBodySourceServersSourceServerTags            `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Struct"`
	WorkgroupId       *string                                                                    `json:"WorkgroupId,omitempty" xml:"WorkgroupId,omitempty"`
}

func (s DescribeSourceServersResponseBodySourceServersSourceServer) String() string {
	return dara.Prettify(s)
}

func (s DescribeSourceServersResponseBodySourceServersSourceServer) GoString() string {
	return s.String()
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) GetAgentVersion() *string {
	return s.AgentVersion
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) GetArchitecture() *string {
	return s.Architecture
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) GetCreationTime() *string {
	return s.CreationTime
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) GetDataDisks() *DescribeSourceServersResponseBodySourceServersSourceServerDataDisks {
	return s.DataDisks
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) GetDescription() *string {
	return s.Description
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) GetDisks() *DescribeSourceServersResponseBodySourceServersSourceServerDisks {
	return s.Disks
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) GetHeartbeatRate() *int32 {
	return s.HeartbeatRate
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) GetJobId() *string {
	return s.JobId
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) GetKernelLevel() *int32 {
	return s.KernelLevel
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) GetName() *string {
	return s.Name
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) GetPlatform() *string {
	return s.Platform
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) GetReplicationDriver() *string {
	return s.ReplicationDriver
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) GetSourceId() *string {
	return s.SourceId
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) GetState() *string {
	return s.State
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) GetStatusInfo() *string {
	return s.StatusInfo
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) GetSystemDiskParts() *DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskParts {
	return s.SystemDiskParts
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) GetSystemDiskSize() *int32 {
	return s.SystemDiskSize
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) GetSystemInfo() *string {
	return s.SystemInfo
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) GetTags() *DescribeSourceServersResponseBodySourceServersSourceServerTags {
	return s.Tags
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) GetWorkgroupId() *string {
	return s.WorkgroupId
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) SetAgentVersion(v string) *DescribeSourceServersResponseBodySourceServersSourceServer {
	s.AgentVersion = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) SetArchitecture(v string) *DescribeSourceServersResponseBodySourceServersSourceServer {
	s.Architecture = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) SetCreationTime(v string) *DescribeSourceServersResponseBodySourceServersSourceServer {
	s.CreationTime = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) SetDataDisks(v *DescribeSourceServersResponseBodySourceServersSourceServerDataDisks) *DescribeSourceServersResponseBodySourceServersSourceServer {
	s.DataDisks = v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) SetDescription(v string) *DescribeSourceServersResponseBodySourceServersSourceServer {
	s.Description = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) SetDisks(v *DescribeSourceServersResponseBodySourceServersSourceServerDisks) *DescribeSourceServersResponseBodySourceServersSourceServer {
	s.Disks = v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) SetErrorCode(v string) *DescribeSourceServersResponseBodySourceServersSourceServer {
	s.ErrorCode = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) SetHeartbeatRate(v int32) *DescribeSourceServersResponseBodySourceServersSourceServer {
	s.HeartbeatRate = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) SetJobId(v string) *DescribeSourceServersResponseBodySourceServersSourceServer {
	s.JobId = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) SetKernelLevel(v int32) *DescribeSourceServersResponseBodySourceServersSourceServer {
	s.KernelLevel = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) SetName(v string) *DescribeSourceServersResponseBodySourceServersSourceServer {
	s.Name = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) SetPlatform(v string) *DescribeSourceServersResponseBodySourceServersSourceServer {
	s.Platform = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) SetReplicationDriver(v string) *DescribeSourceServersResponseBodySourceServersSourceServer {
	s.ReplicationDriver = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) SetResourceGroupId(v string) *DescribeSourceServersResponseBodySourceServersSourceServer {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) SetSourceId(v string) *DescribeSourceServersResponseBodySourceServersSourceServer {
	s.SourceId = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) SetState(v string) *DescribeSourceServersResponseBodySourceServersSourceServer {
	s.State = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) SetStatusInfo(v string) *DescribeSourceServersResponseBodySourceServersSourceServer {
	s.StatusInfo = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) SetSystemDiskParts(v *DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskParts) *DescribeSourceServersResponseBodySourceServersSourceServer {
	s.SystemDiskParts = v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) SetSystemDiskSize(v int32) *DescribeSourceServersResponseBodySourceServersSourceServer {
	s.SystemDiskSize = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) SetSystemInfo(v string) *DescribeSourceServersResponseBodySourceServersSourceServer {
	s.SystemInfo = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) SetTags(v *DescribeSourceServersResponseBodySourceServersSourceServerTags) *DescribeSourceServersResponseBodySourceServersSourceServer {
	s.Tags = v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) SetWorkgroupId(v string) *DescribeSourceServersResponseBodySourceServersSourceServer {
	s.WorkgroupId = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServer) Validate() error {
	if s.DataDisks != nil {
		if err := s.DataDisks.Validate(); err != nil {
			return err
		}
	}
	if s.Disks != nil {
		if err := s.Disks.Validate(); err != nil {
			return err
		}
	}
	if s.SystemDiskParts != nil {
		if err := s.SystemDiskParts.Validate(); err != nil {
			return err
		}
	}
	if s.Tags != nil {
		if err := s.Tags.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeSourceServersResponseBodySourceServersSourceServerDataDisks struct {
	DataDisk []*DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDisk `json:"DataDisk,omitempty" xml:"DataDisk,omitempty" type:"Repeated"`
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerDataDisks) String() string {
	return dara.Prettify(s)
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerDataDisks) GoString() string {
	return s.String()
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDataDisks) GetDataDisk() []*DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDisk {
	return s.DataDisk
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDataDisks) SetDataDisk(v []*DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDisk) *DescribeSourceServersResponseBodySourceServersSourceServerDataDisks {
	s.DataDisk = v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDataDisks) Validate() error {
	if s.DataDisk != nil {
		for _, item := range s.DataDisk {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDisk struct {
	Index *int32                                                                            `json:"Index,omitempty" xml:"Index,omitempty"`
	Parts *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskParts `json:"Parts,omitempty" xml:"Parts,omitempty" type:"Struct"`
	Path  *string                                                                           `json:"Path,omitempty" xml:"Path,omitempty"`
	Size  *int32                                                                            `json:"Size,omitempty" xml:"Size,omitempty"`
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDisk) String() string {
	return dara.Prettify(s)
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDisk) GoString() string {
	return s.String()
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDisk) GetIndex() *int32 {
	return s.Index
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDisk) GetParts() *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskParts {
	return s.Parts
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDisk) GetPath() *string {
	return s.Path
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDisk) GetSize() *int32 {
	return s.Size
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDisk) SetIndex(v int32) *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDisk {
	s.Index = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDisk) SetParts(v *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskParts) *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDisk {
	s.Parts = v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDisk) SetPath(v string) *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDisk {
	s.Path = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDisk) SetSize(v int32) *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDisk {
	s.Size = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDisk) Validate() error {
	if s.Parts != nil {
		if err := s.Parts.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskParts struct {
	Part []*DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskPartsPart `json:"Part,omitempty" xml:"Part,omitempty" type:"Repeated"`
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskParts) String() string {
	return dara.Prettify(s)
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskParts) GoString() string {
	return s.String()
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskParts) GetPart() []*DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskPartsPart {
	return s.Part
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskParts) SetPart(v []*DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskPartsPart) *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskParts {
	s.Part = v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskParts) Validate() error {
	if s.Part != nil {
		for _, item := range s.Part {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskPartsPart struct {
	CanBlock  *bool   `json:"CanBlock,omitempty" xml:"CanBlock,omitempty"`
	Device    *string `json:"Device,omitempty" xml:"Device,omitempty"`
	Need      *bool   `json:"Need,omitempty" xml:"Need,omitempty"`
	Path      *string `json:"Path,omitempty" xml:"Path,omitempty"`
	SizeBytes *int64  `json:"SizeBytes,omitempty" xml:"SizeBytes,omitempty"`
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskPartsPart) String() string {
	return dara.Prettify(s)
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskPartsPart) GoString() string {
	return s.String()
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskPartsPart) GetCanBlock() *bool {
	return s.CanBlock
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskPartsPart) GetDevice() *string {
	return s.Device
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskPartsPart) GetNeed() *bool {
	return s.Need
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskPartsPart) GetPath() *string {
	return s.Path
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskPartsPart) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskPartsPart) SetCanBlock(v bool) *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskPartsPart {
	s.CanBlock = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskPartsPart) SetDevice(v string) *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskPartsPart {
	s.Device = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskPartsPart) SetNeed(v bool) *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskPartsPart {
	s.Need = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskPartsPart) SetPath(v string) *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskPartsPart {
	s.Path = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskPartsPart) SetSizeBytes(v int64) *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskPartsPart {
	s.SizeBytes = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDataDisksDataDiskPartsPart) Validate() error {
	return dara.Validate(s)
}

type DescribeSourceServersResponseBodySourceServersSourceServerDisks struct {
	Data *DescribeSourceServersResponseBodySourceServersSourceServerDisksData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// if can be null:
	// false
	System *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystem `json:"System,omitempty" xml:"System,omitempty" type:"Struct"`
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerDisks) String() string {
	return dara.Prettify(s)
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerDisks) GoString() string {
	return s.String()
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisks) GetData() *DescribeSourceServersResponseBodySourceServersSourceServerDisksData {
	return s.Data
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisks) GetSystem() *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystem {
	return s.System
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisks) SetData(v *DescribeSourceServersResponseBodySourceServersSourceServerDisksData) *DescribeSourceServersResponseBodySourceServersSourceServerDisks {
	s.Data = v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisks) SetSystem(v *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystem) *DescribeSourceServersResponseBodySourceServersSourceServerDisks {
	s.System = v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisks) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	if s.System != nil {
		if err := s.System.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeSourceServersResponseBodySourceServersSourceServerDisksData struct {
	Data []*DescribeSourceServersResponseBodySourceServersSourceServerDisksDataData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerDisksData) String() string {
	return dara.Prettify(s)
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerDisksData) GoString() string {
	return s.String()
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksData) GetData() []*DescribeSourceServersResponseBodySourceServersSourceServerDisksDataData {
	return s.Data
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksData) SetData(v []*DescribeSourceServersResponseBodySourceServersSourceServerDisksDataData) *DescribeSourceServersResponseBodySourceServersSourceServerDisksData {
	s.Data = v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksData) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSourceServersResponseBodySourceServersSourceServerDisksDataData struct {
	Offset *int64                                                                        `json:"Offset,omitempty" xml:"Offset,omitempty"`
	Parts  *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataDataParts `json:"Parts,omitempty" xml:"Parts,omitempty" type:"Struct"`
	Size   *int32                                                                        `json:"Size,omitempty" xml:"Size,omitempty"`
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerDisksDataData) String() string {
	return dara.Prettify(s)
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerDisksDataData) GoString() string {
	return s.String()
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataData) GetOffset() *int64 {
	return s.Offset
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataData) GetParts() *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataDataParts {
	return s.Parts
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataData) GetSize() *int32 {
	return s.Size
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataData) SetOffset(v int64) *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataData {
	s.Offset = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataData) SetParts(v *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataDataParts) *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataData {
	s.Parts = v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataData) SetSize(v int32) *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataData {
	s.Size = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataData) Validate() error {
	if s.Parts != nil {
		if err := s.Parts.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeSourceServersResponseBodySourceServersSourceServerDisksDataDataParts struct {
	Part []*DescribeSourceServersResponseBodySourceServersSourceServerDisksDataDataPartsPart `json:"Part,omitempty" xml:"Part,omitempty" type:"Repeated"`
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerDisksDataDataParts) String() string {
	return dara.Prettify(s)
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerDisksDataDataParts) GoString() string {
	return s.String()
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataDataParts) GetPart() []*DescribeSourceServersResponseBodySourceServersSourceServerDisksDataDataPartsPart {
	return s.Part
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataDataParts) SetPart(v []*DescribeSourceServersResponseBodySourceServersSourceServerDisksDataDataPartsPart) *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataDataParts {
	s.Part = v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataDataParts) Validate() error {
	if s.Part != nil {
		for _, item := range s.Part {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSourceServersResponseBodySourceServersSourceServerDisksDataDataPartsPart struct {
	CanBlock  *bool   `json:"CanBlock,omitempty" xml:"CanBlock,omitempty"`
	Path      *string `json:"Path,omitempty" xml:"Path,omitempty"`
	SizeBytes *int64  `json:"SizeBytes,omitempty" xml:"SizeBytes,omitempty"`
	Type      *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerDisksDataDataPartsPart) String() string {
	return dara.Prettify(s)
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerDisksDataDataPartsPart) GoString() string {
	return s.String()
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataDataPartsPart) GetCanBlock() *bool {
	return s.CanBlock
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataDataPartsPart) GetPath() *string {
	return s.Path
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataDataPartsPart) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataDataPartsPart) GetType() *string {
	return s.Type
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataDataPartsPart) SetCanBlock(v bool) *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataDataPartsPart {
	s.CanBlock = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataDataPartsPart) SetPath(v string) *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataDataPartsPart {
	s.Path = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataDataPartsPart) SetSizeBytes(v int64) *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataDataPartsPart {
	s.SizeBytes = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataDataPartsPart) SetType(v string) *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataDataPartsPart {
	s.Type = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksDataDataPartsPart) Validate() error {
	return dara.Validate(s)
}

type DescribeSourceServersResponseBodySourceServersSourceServerDisksSystem struct {
	Offset *int64                                                                      `json:"Offset,omitempty" xml:"Offset,omitempty"`
	Parts  *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystemParts `json:"Parts,omitempty" xml:"Parts,omitempty" type:"Struct"`
	Size   *int32                                                                      `json:"Size,omitempty" xml:"Size,omitempty"`
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerDisksSystem) String() string {
	return dara.Prettify(s)
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerDisksSystem) GoString() string {
	return s.String()
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystem) GetOffset() *int64 {
	return s.Offset
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystem) GetParts() *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystemParts {
	return s.Parts
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystem) GetSize() *int32 {
	return s.Size
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystem) SetOffset(v int64) *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystem {
	s.Offset = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystem) SetParts(v *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystemParts) *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystem {
	s.Parts = v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystem) SetSize(v int32) *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystem {
	s.Size = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystem) Validate() error {
	if s.Parts != nil {
		if err := s.Parts.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeSourceServersResponseBodySourceServersSourceServerDisksSystemParts struct {
	Part []*DescribeSourceServersResponseBodySourceServersSourceServerDisksSystemPartsPart `json:"Part,omitempty" xml:"Part,omitempty" type:"Repeated"`
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerDisksSystemParts) String() string {
	return dara.Prettify(s)
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerDisksSystemParts) GoString() string {
	return s.String()
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystemParts) GetPart() []*DescribeSourceServersResponseBodySourceServersSourceServerDisksSystemPartsPart {
	return s.Part
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystemParts) SetPart(v []*DescribeSourceServersResponseBodySourceServersSourceServerDisksSystemPartsPart) *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystemParts {
	s.Part = v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystemParts) Validate() error {
	if s.Part != nil {
		for _, item := range s.Part {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSourceServersResponseBodySourceServersSourceServerDisksSystemPartsPart struct {
	CanBlock  *bool   `json:"CanBlock,omitempty" xml:"CanBlock,omitempty"`
	Path      *string `json:"Path,omitempty" xml:"Path,omitempty"`
	SizeBytes *int64  `json:"SizeBytes,omitempty" xml:"SizeBytes,omitempty"`
	Type      *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerDisksSystemPartsPart) String() string {
	return dara.Prettify(s)
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerDisksSystemPartsPart) GoString() string {
	return s.String()
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystemPartsPart) GetCanBlock() *bool {
	return s.CanBlock
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystemPartsPart) GetPath() *string {
	return s.Path
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystemPartsPart) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystemPartsPart) GetType() *string {
	return s.Type
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystemPartsPart) SetCanBlock(v bool) *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystemPartsPart {
	s.CanBlock = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystemPartsPart) SetPath(v string) *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystemPartsPart {
	s.Path = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystemPartsPart) SetSizeBytes(v int64) *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystemPartsPart {
	s.SizeBytes = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystemPartsPart) SetType(v string) *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystemPartsPart {
	s.Type = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerDisksSystemPartsPart) Validate() error {
	return dara.Validate(s)
}

type DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskParts struct {
	SystemDiskPart []*DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskPartsSystemDiskPart `json:"SystemDiskPart,omitempty" xml:"SystemDiskPart,omitempty" type:"Repeated"`
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskParts) String() string {
	return dara.Prettify(s)
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskParts) GoString() string {
	return s.String()
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskParts) GetSystemDiskPart() []*DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskPartsSystemDiskPart {
	return s.SystemDiskPart
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskParts) SetSystemDiskPart(v []*DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskPartsSystemDiskPart) *DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskParts {
	s.SystemDiskPart = v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskParts) Validate() error {
	if s.SystemDiskPart != nil {
		for _, item := range s.SystemDiskPart {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskPartsSystemDiskPart struct {
	CanBlock  *bool   `json:"CanBlock,omitempty" xml:"CanBlock,omitempty"`
	Device    *string `json:"Device,omitempty" xml:"Device,omitempty"`
	Need      *bool   `json:"Need,omitempty" xml:"Need,omitempty"`
	Path      *string `json:"Path,omitempty" xml:"Path,omitempty"`
	SizeBytes *int64  `json:"SizeBytes,omitempty" xml:"SizeBytes,omitempty"`
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskPartsSystemDiskPart) String() string {
	return dara.Prettify(s)
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskPartsSystemDiskPart) GoString() string {
	return s.String()
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskPartsSystemDiskPart) GetCanBlock() *bool {
	return s.CanBlock
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskPartsSystemDiskPart) GetDevice() *string {
	return s.Device
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskPartsSystemDiskPart) GetNeed() *bool {
	return s.Need
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskPartsSystemDiskPart) GetPath() *string {
	return s.Path
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskPartsSystemDiskPart) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskPartsSystemDiskPart) SetCanBlock(v bool) *DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskPartsSystemDiskPart {
	s.CanBlock = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskPartsSystemDiskPart) SetDevice(v string) *DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskPartsSystemDiskPart {
	s.Device = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskPartsSystemDiskPart) SetNeed(v bool) *DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskPartsSystemDiskPart {
	s.Need = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskPartsSystemDiskPart) SetPath(v string) *DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskPartsSystemDiskPart {
	s.Path = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskPartsSystemDiskPart) SetSizeBytes(v int64) *DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskPartsSystemDiskPart {
	s.SizeBytes = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerSystemDiskPartsSystemDiskPart) Validate() error {
	return dara.Validate(s)
}

type DescribeSourceServersResponseBodySourceServersSourceServerTags struct {
	Tag []*DescribeSourceServersResponseBodySourceServersSourceServerTagsTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerTags) String() string {
	return dara.Prettify(s)
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerTags) GoString() string {
	return s.String()
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerTags) GetTag() []*DescribeSourceServersResponseBodySourceServersSourceServerTagsTag {
	return s.Tag
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerTags) SetTag(v []*DescribeSourceServersResponseBodySourceServersSourceServerTagsTag) *DescribeSourceServersResponseBodySourceServersSourceServerTags {
	s.Tag = v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerTags) Validate() error {
	if s.Tag != nil {
		for _, item := range s.Tag {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSourceServersResponseBodySourceServersSourceServerTagsTag struct {
	Key   *string `json:"Key,omitempty" xml:"Key,omitempty"`
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerTagsTag) String() string {
	return dara.Prettify(s)
}

func (s DescribeSourceServersResponseBodySourceServersSourceServerTagsTag) GoString() string {
	return s.String()
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerTagsTag) GetKey() *string {
	return s.Key
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerTagsTag) GetValue() *string {
	return s.Value
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerTagsTag) SetKey(v string) *DescribeSourceServersResponseBodySourceServersSourceServerTagsTag {
	s.Key = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerTagsTag) SetValue(v string) *DescribeSourceServersResponseBodySourceServersSourceServerTagsTag {
	s.Value = &v
	return s
}

func (s *DescribeSourceServersResponseBodySourceServersSourceServerTagsTag) Validate() error {
	return dara.Validate(s)
}
