// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateRevisionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateRevisionsRequest
	GetClientToken() *string
	SetIsSyncReadOnlyResult(v bool) *CreateRevisionsRequest
	GetIsSyncReadOnlyResult() *bool
	SetRevisionList(v []*CreateRevisionsRequestRevisionList) *CreateRevisionsRequest
	GetRevisionList() []*CreateRevisionsRequestRevisionList
}

type CreateRevisionsRequest struct {
	// **[Deprecated]**
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to synchronize the changes to associated read-only instances. Default value: false.
	IsSyncReadOnlyResult *bool `json:"IsSyncReadOnlyResult,omitempty" xml:"IsSyncReadOnlyResult,omitempty"`
	// The list of detection results to be corrected. Each item corresponds to a column to be corrected. If the list is empty, no correction records are created.
	RevisionList []*CreateRevisionsRequestRevisionList `json:"RevisionList,omitempty" xml:"RevisionList,omitempty" type:"Repeated"`
}

func (s CreateRevisionsRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateRevisionsRequest) GoString() string {
	return s.String()
}

func (s *CreateRevisionsRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateRevisionsRequest) GetIsSyncReadOnlyResult() *bool {
	return s.IsSyncReadOnlyResult
}

func (s *CreateRevisionsRequest) GetRevisionList() []*CreateRevisionsRequestRevisionList {
	return s.RevisionList
}

func (s *CreateRevisionsRequest) SetClientToken(v string) *CreateRevisionsRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateRevisionsRequest) SetIsSyncReadOnlyResult(v bool) *CreateRevisionsRequest {
	s.IsSyncReadOnlyResult = &v
	return s
}

func (s *CreateRevisionsRequest) SetRevisionList(v []*CreateRevisionsRequestRevisionList) *CreateRevisionsRequest {
	s.RevisionList = v
	return s
}

func (s *CreateRevisionsRequest) Validate() error {
	if s.RevisionList != nil {
		for _, item := range s.RevisionList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateRevisionsRequestRevisionList struct {
	// The name of the column.
	//
	// example:
	//
	// example_column
	ColumnName *string `json:"ColumnName,omitempty" xml:"ColumnName,omitempty"`
	// The data source ID of the asset to be corrected. Specify the DataAssetSourceId from the detection results.
	//
	// example:
	//
	// 1
	DataAssetSourceId *string `json:"DataAssetSourceId,omitempty" xml:"DataAssetSourceId,omitempty"`
	// The name of the database.
	//
	// example:
	//
	// SampleName
	DataSourceName *string `json:"DataSourceName,omitempty" xml:"DataSourceName,omitempty"`
	// The ID of the data asset instance.
	//
	// example:
	//
	// rm-example001
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The product name.
	//
	// example:
	//
	// RDS
	ProductCode *string `json:"ProductCode,omitempty" xml:"ProductCode,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-zhangjiakou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the risk level after correction. If not specified, the system determines the risk level based on the correction rule.
	//
	// example:
	//
	// 1
	RevisionRiskLevelId *int64 `json:"RevisionRiskLevelId,omitempty" xml:"RevisionRiskLevelId,omitempty"`
	// The ID of the detection rule to be used after correction.
	//
	// example:
	//
	// 1
	RevisionRuleId *int64 `json:"RevisionRuleId,omitempty" xml:"RevisionRuleId,omitempty"`
	// The name of the table.
	//
	// example:
	//
	// example_table
	TableName *string `json:"TableName,omitempty" xml:"TableName,omitempty"`
	// The ID of the task that generated the detection results to be corrected.
	//
	// example:
	//
	// 1
	TaskId *int64 `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The ID of the detection template used for correction. If not specified, the primary detection template of the current account is used.
	//
	// example:
	//
	// 1
	TemplateId *int64 `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
}

func (s CreateRevisionsRequestRevisionList) String() string {
	return dara.Prettify(s)
}

func (s CreateRevisionsRequestRevisionList) GoString() string {
	return s.String()
}

func (s *CreateRevisionsRequestRevisionList) GetColumnName() *string {
	return s.ColumnName
}

func (s *CreateRevisionsRequestRevisionList) GetDataAssetSourceId() *string {
	return s.DataAssetSourceId
}

func (s *CreateRevisionsRequestRevisionList) GetDataSourceName() *string {
	return s.DataSourceName
}

func (s *CreateRevisionsRequestRevisionList) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CreateRevisionsRequestRevisionList) GetProductCode() *string {
	return s.ProductCode
}

func (s *CreateRevisionsRequestRevisionList) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateRevisionsRequestRevisionList) GetRevisionRiskLevelId() *int64 {
	return s.RevisionRiskLevelId
}

func (s *CreateRevisionsRequestRevisionList) GetRevisionRuleId() *int64 {
	return s.RevisionRuleId
}

func (s *CreateRevisionsRequestRevisionList) GetTableName() *string {
	return s.TableName
}

func (s *CreateRevisionsRequestRevisionList) GetTaskId() *int64 {
	return s.TaskId
}

func (s *CreateRevisionsRequestRevisionList) GetTemplateId() *int64 {
	return s.TemplateId
}

func (s *CreateRevisionsRequestRevisionList) SetColumnName(v string) *CreateRevisionsRequestRevisionList {
	s.ColumnName = &v
	return s
}

func (s *CreateRevisionsRequestRevisionList) SetDataAssetSourceId(v string) *CreateRevisionsRequestRevisionList {
	s.DataAssetSourceId = &v
	return s
}

func (s *CreateRevisionsRequestRevisionList) SetDataSourceName(v string) *CreateRevisionsRequestRevisionList {
	s.DataSourceName = &v
	return s
}

func (s *CreateRevisionsRequestRevisionList) SetInstanceId(v string) *CreateRevisionsRequestRevisionList {
	s.InstanceId = &v
	return s
}

func (s *CreateRevisionsRequestRevisionList) SetProductCode(v string) *CreateRevisionsRequestRevisionList {
	s.ProductCode = &v
	return s
}

func (s *CreateRevisionsRequestRevisionList) SetRegionId(v string) *CreateRevisionsRequestRevisionList {
	s.RegionId = &v
	return s
}

func (s *CreateRevisionsRequestRevisionList) SetRevisionRiskLevelId(v int64) *CreateRevisionsRequestRevisionList {
	s.RevisionRiskLevelId = &v
	return s
}

func (s *CreateRevisionsRequestRevisionList) SetRevisionRuleId(v int64) *CreateRevisionsRequestRevisionList {
	s.RevisionRuleId = &v
	return s
}

func (s *CreateRevisionsRequestRevisionList) SetTableName(v string) *CreateRevisionsRequestRevisionList {
	s.TableName = &v
	return s
}

func (s *CreateRevisionsRequestRevisionList) SetTaskId(v int64) *CreateRevisionsRequestRevisionList {
	s.TaskId = &v
	return s
}

func (s *CreateRevisionsRequestRevisionList) SetTemplateId(v int64) *CreateRevisionsRequestRevisionList {
	s.TemplateId = &v
	return s
}

func (s *CreateRevisionsRequestRevisionList) Validate() error {
	return dara.Validate(s)
}
