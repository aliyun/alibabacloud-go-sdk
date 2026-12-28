// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSnapshotsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetApiVersion(v string) *DescribeSnapshotsRequest
	GetApiVersion() *string
	SetCurrentPage(v int32) *DescribeSnapshotsRequest
	GetCurrentPage() *int32
	SetIsAliYunEcs(v string) *DescribeSnapshotsRequest
	GetIsAliYunEcs() *string
	SetMachineRegion(v string) *DescribeSnapshotsRequest
	GetMachineRegion() *string
	SetMachineRemark(v string) *DescribeSnapshotsRequest
	GetMachineRemark() *string
	SetNextToken(v string) *DescribeSnapshotsRequest
	GetNextToken() *string
	SetPageSize(v int32) *DescribeSnapshotsRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *DescribeSnapshotsRequest
	GetResourceDirectoryAccountId() *int64
	SetStatusList(v string) *DescribeSnapshotsRequest
	GetStatusList() *string
	SetUuid(v string) *DescribeSnapshotsRequest
	GetUuid() *string
}

type DescribeSnapshotsRequest struct {
	// The version of the protection policy. Valid values:
	//
	// - **1.0.0**: Version 1.0.0.
	//
	// - **2.0.0**: Version 2.0.0.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2.0.0
	ApiVersion *string `json:"ApiVersion,omitempty" xml:"ApiVersion,omitempty"`
	// The page number of the page to return. Default value: **1**.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// Specifies whether the server is an Alibaba Cloud ECS instance. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// example:
	//
	// true
	IsAliYunEcs *string `json:"IsAliYunEcs,omitempty" xml:"IsAliYunEcs,omitempty"`
	// The region where the server resides.
	//
	// > This parameter is required if the Uuid parameter is not specified.
	//
	// example:
	//
	// us-east-1
	MachineRegion *string `json:"MachineRegion,omitempty" xml:"MachineRegion,omitempty"`
	// The name or IP address of the server to query.
	//
	// example:
	//
	// 192.168.XX.XX
	MachineRemark *string `json:"MachineRemark,omitempty" xml:"MachineRemark,omitempty"`
	// The token that specifies the starting position of the query. If this parameter is left empty, the query starts from the beginning.
	//
	// > You do not need to specify this parameter for the first call. The response to the first call contains the NextToken for the second call. The response to each subsequent call contains the NextToken for the next call.
	//
	// example:
	//
	// CAESGgoSChAKDGNvbXBsZXRlVGltZRABCgQiAggAGAAiQAoJAB4SwmEAAAAACjMDLgAAADFTNzMyZDMwMzAzMDM0NzY3YTZjNjI3NjZmNmU3MjcxNjk3NDY5MzY3MjY4****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The maximum number of entries to return on each page in a paging query.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The list of recoverable snapshot statuses. Valid values:
	//
	// - **COMPLETE**: Completed.
	//
	// - **PARTIAL_COMPLETE**: Partially successful.
	//
	// example:
	//
	// ["COMPLETE"]
	StatusList *string `json:"StatusList,omitempty" xml:"StatusList,omitempty"`
	// The UUID of the server to query.
	//
	// > You can call the [DescribeBackupPolicy](~~DescribeBackupPolicy~~) operation to obtain this parameter.
	//
	// example:
	//
	// 061d8042-59ff-416e-bc33-294a1cf5****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s DescribeSnapshotsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSnapshotsRequest) GoString() string {
	return s.String()
}

func (s *DescribeSnapshotsRequest) GetApiVersion() *string {
	return s.ApiVersion
}

func (s *DescribeSnapshotsRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeSnapshotsRequest) GetIsAliYunEcs() *string {
	return s.IsAliYunEcs
}

func (s *DescribeSnapshotsRequest) GetMachineRegion() *string {
	return s.MachineRegion
}

func (s *DescribeSnapshotsRequest) GetMachineRemark() *string {
	return s.MachineRemark
}

func (s *DescribeSnapshotsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeSnapshotsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeSnapshotsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeSnapshotsRequest) GetStatusList() *string {
	return s.StatusList
}

func (s *DescribeSnapshotsRequest) GetUuid() *string {
	return s.Uuid
}

func (s *DescribeSnapshotsRequest) SetApiVersion(v string) *DescribeSnapshotsRequest {
	s.ApiVersion = &v
	return s
}

func (s *DescribeSnapshotsRequest) SetCurrentPage(v int32) *DescribeSnapshotsRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeSnapshotsRequest) SetIsAliYunEcs(v string) *DescribeSnapshotsRequest {
	s.IsAliYunEcs = &v
	return s
}

func (s *DescribeSnapshotsRequest) SetMachineRegion(v string) *DescribeSnapshotsRequest {
	s.MachineRegion = &v
	return s
}

func (s *DescribeSnapshotsRequest) SetMachineRemark(v string) *DescribeSnapshotsRequest {
	s.MachineRemark = &v
	return s
}

func (s *DescribeSnapshotsRequest) SetNextToken(v string) *DescribeSnapshotsRequest {
	s.NextToken = &v
	return s
}

func (s *DescribeSnapshotsRequest) SetPageSize(v int32) *DescribeSnapshotsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeSnapshotsRequest) SetResourceDirectoryAccountId(v int64) *DescribeSnapshotsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeSnapshotsRequest) SetStatusList(v string) *DescribeSnapshotsRequest {
	s.StatusList = &v
	return s
}

func (s *DescribeSnapshotsRequest) SetUuid(v string) *DescribeSnapshotsRequest {
	s.Uuid = &v
	return s
}

func (s *DescribeSnapshotsRequest) Validate() error {
	return dara.Validate(s)
}
