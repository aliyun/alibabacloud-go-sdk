// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOperateUnknownThreatDetectMachineRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOperateType(v string) *OperateUnknownThreatDetectMachineRequest
	GetOperateType() *string
	SetResourceDirectoryAccountId(v int64) *OperateUnknownThreatDetectMachineRequest
	GetResourceDirectoryAccountId() *int64
	SetStatus(v string) *OperateUnknownThreatDetectMachineRequest
	GetStatus() *string
	SetUuidList(v []*string) *OperateUnknownThreatDetectMachineRequest
	GetUuidList() []*string
}

type OperateUnknownThreatDetectMachineRequest struct {
	// The operation type. Valid values:
	//
	// - **restart_study**: Restarts learning.
	//
	// - **increment_study**: Performs incremental learning.
	//
	// - **change_status**: Changes the status.
	//
	// This parameter is required. If it is not provided, the service returns an InvalidOperateType fault (HTTP 400) with the error message "operateType must not be null!".
	//
	// example:
	//
	// restart_study
	OperateType *string `json:"OperateType,omitempty" xml:"OperateType,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account). You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The target status. Valid values:
	//
	// - **monitoring**: Monitoring.
	//
	// - **blocking**: Blocking.
	//
	// example:
	//
	// monitoring
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The list of server UUIDs. This parameter is required. If it is not provided, the service returns an InvalidUuid fault (HTTP 400) with the error message "uuid must not be null!". The UUIDs must belong to registered server assets under the current account. You can obtain the UUIDs by invoking the DescribeCloudCenterInstances operation. The assets must be connected to intelligent behavior analytics (unknown threat detection). The server verifies that each UUID has a corresponding server record under the current account. You cannot perform operations on assets that are not connected.
	UuidList []*string `json:"UuidList,omitempty" xml:"UuidList,omitempty" type:"Repeated"`
}

func (s OperateUnknownThreatDetectMachineRequest) String() string {
	return dara.Prettify(s)
}

func (s OperateUnknownThreatDetectMachineRequest) GoString() string {
	return s.String()
}

func (s *OperateUnknownThreatDetectMachineRequest) GetOperateType() *string {
	return s.OperateType
}

func (s *OperateUnknownThreatDetectMachineRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *OperateUnknownThreatDetectMachineRequest) GetStatus() *string {
	return s.Status
}

func (s *OperateUnknownThreatDetectMachineRequest) GetUuidList() []*string {
	return s.UuidList
}

func (s *OperateUnknownThreatDetectMachineRequest) SetOperateType(v string) *OperateUnknownThreatDetectMachineRequest {
	s.OperateType = &v
	return s
}

func (s *OperateUnknownThreatDetectMachineRequest) SetResourceDirectoryAccountId(v int64) *OperateUnknownThreatDetectMachineRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *OperateUnknownThreatDetectMachineRequest) SetStatus(v string) *OperateUnknownThreatDetectMachineRequest {
	s.Status = &v
	return s
}

func (s *OperateUnknownThreatDetectMachineRequest) SetUuidList(v []*string) *OperateUnknownThreatDetectMachineRequest {
	s.UuidList = v
	return s
}

func (s *OperateUnknownThreatDetectMachineRequest) Validate() error {
	return dara.Validate(s)
}
