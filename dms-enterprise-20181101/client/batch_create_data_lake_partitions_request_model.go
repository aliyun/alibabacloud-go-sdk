// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchCreateDataLakePartitionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCatalogName(v string) *BatchCreateDataLakePartitionsRequest
	GetCatalogName() *string
	SetDataRegion(v string) *BatchCreateDataLakePartitionsRequest
	GetDataRegion() *string
	SetDbName(v string) *BatchCreateDataLakePartitionsRequest
	GetDbName() *string
	SetIfNotExists(v bool) *BatchCreateDataLakePartitionsRequest
	GetIfNotExists() *bool
	SetNeedResult(v bool) *BatchCreateDataLakePartitionsRequest
	GetNeedResult() *bool
	SetPartitionInputs(v []*DLPartitionInput) *BatchCreateDataLakePartitionsRequest
	GetPartitionInputs() []*DLPartitionInput
	SetTableName(v string) *BatchCreateDataLakePartitionsRequest
	GetTableName() *string
	SetTid(v int64) *BatchCreateDataLakePartitionsRequest
	GetTid() *int64
	SetWorkspaceId(v int64) *BatchCreateDataLakePartitionsRequest
	GetWorkspaceId() *int64
}

type BatchCreateDataLakePartitionsRequest struct {
	// The name of the data catalog.
	//
	// This parameter is required.
	//
	// example:
	//
	// hive
	CatalogName *string `json:"CatalogName,omitempty" xml:"CatalogName,omitempty"`
	// The region where the data lake resides.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	DataRegion *string `json:"DataRegion,omitempty" xml:"DataRegion,omitempty"`
	// The name of the database.
	//
	// This parameter is required.
	//
	// example:
	//
	// default
	DbName *string `json:"DbName,omitempty" xml:"DbName,omitempty"`
	// Specifies whether to ignore the exception if the name of a partition to be added duplicates an existing partition name. Valid values:
	//
	// - true: The exception is ignored.
	//
	// - false: The exception is not ignored.
	//
	// example:
	//
	// true
	IfNotExists *bool `json:"IfNotExists,omitempty" xml:"IfNotExists,omitempty"`
	// Specifies whether to return partition information. If this parameter is set to true, the Partitions field is returned.
	//
	// example:
	//
	// true
	NeedResult *bool `json:"NeedResult,omitempty" xml:"NeedResult,omitempty"`
	// The information about the partitions to be added.
	//
	// This parameter is required.
	PartitionInputs []*DLPartitionInput `json:"PartitionInputs,omitempty" xml:"PartitionInputs,omitempty" type:"Repeated"`
	// The name of the table.
	//
	// This parameter is required.
	//
	// example:
	//
	// test_table
	TableName *string `json:"TableName,omitempty" xml:"TableName,omitempty"`
	// The tenant ID.
	//
	// > Move the pointer over the profile picture in the upper-right corner of the console to view the tenant ID. For more information, see [View tenant information](https://help.aliyun.com/document_detail/181330.html).
	//
	// example:
	//
	// 3***
	Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
	// The workspace ID.
	//
	// example:
	//
	// 12****
	WorkspaceId *int64 `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s BatchCreateDataLakePartitionsRequest) String() string {
	return dara.Prettify(s)
}

func (s BatchCreateDataLakePartitionsRequest) GoString() string {
	return s.String()
}

func (s *BatchCreateDataLakePartitionsRequest) GetCatalogName() *string {
	return s.CatalogName
}

func (s *BatchCreateDataLakePartitionsRequest) GetDataRegion() *string {
	return s.DataRegion
}

func (s *BatchCreateDataLakePartitionsRequest) GetDbName() *string {
	return s.DbName
}

func (s *BatchCreateDataLakePartitionsRequest) GetIfNotExists() *bool {
	return s.IfNotExists
}

func (s *BatchCreateDataLakePartitionsRequest) GetNeedResult() *bool {
	return s.NeedResult
}

func (s *BatchCreateDataLakePartitionsRequest) GetPartitionInputs() []*DLPartitionInput {
	return s.PartitionInputs
}

func (s *BatchCreateDataLakePartitionsRequest) GetTableName() *string {
	return s.TableName
}

func (s *BatchCreateDataLakePartitionsRequest) GetTid() *int64 {
	return s.Tid
}

func (s *BatchCreateDataLakePartitionsRequest) GetWorkspaceId() *int64 {
	return s.WorkspaceId
}

func (s *BatchCreateDataLakePartitionsRequest) SetCatalogName(v string) *BatchCreateDataLakePartitionsRequest {
	s.CatalogName = &v
	return s
}

func (s *BatchCreateDataLakePartitionsRequest) SetDataRegion(v string) *BatchCreateDataLakePartitionsRequest {
	s.DataRegion = &v
	return s
}

func (s *BatchCreateDataLakePartitionsRequest) SetDbName(v string) *BatchCreateDataLakePartitionsRequest {
	s.DbName = &v
	return s
}

func (s *BatchCreateDataLakePartitionsRequest) SetIfNotExists(v bool) *BatchCreateDataLakePartitionsRequest {
	s.IfNotExists = &v
	return s
}

func (s *BatchCreateDataLakePartitionsRequest) SetNeedResult(v bool) *BatchCreateDataLakePartitionsRequest {
	s.NeedResult = &v
	return s
}

func (s *BatchCreateDataLakePartitionsRequest) SetPartitionInputs(v []*DLPartitionInput) *BatchCreateDataLakePartitionsRequest {
	s.PartitionInputs = v
	return s
}

func (s *BatchCreateDataLakePartitionsRequest) SetTableName(v string) *BatchCreateDataLakePartitionsRequest {
	s.TableName = &v
	return s
}

func (s *BatchCreateDataLakePartitionsRequest) SetTid(v int64) *BatchCreateDataLakePartitionsRequest {
	s.Tid = &v
	return s
}

func (s *BatchCreateDataLakePartitionsRequest) SetWorkspaceId(v int64) *BatchCreateDataLakePartitionsRequest {
	s.WorkspaceId = &v
	return s
}

func (s *BatchCreateDataLakePartitionsRequest) Validate() error {
	if s.PartitionInputs != nil {
		for _, item := range s.PartitionInputs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
