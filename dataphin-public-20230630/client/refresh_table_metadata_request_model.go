// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRefreshTableMetadataRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOpTenantId(v int64) *RefreshTableMetadataRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *RefreshTableMetadataRequest
	GetOpUserId() *string
	SetRefreshCommand(v *RefreshTableMetadataRequestRefreshCommand) *RefreshTableMetadataRequest
	GetRefreshCommand() *RefreshTableMetadataRequestRefreshCommand
}

type RefreshTableMetadataRequest struct {
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The ID of the operator user.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Refreshes a single table at a time, which can be used for source tables that are not yet recorded. Specify only one of ProjectName, CatalogName, or BizUnitName based on the table type. If the source table has been deleted, residual records in the asset inventory may be cleared and a response indicating that the table does not exist may be returned.
	//
	// This parameter is required.
	RefreshCommand *RefreshTableMetadataRequestRefreshCommand `json:"RefreshCommand,omitempty" xml:"RefreshCommand,omitempty" type:"Struct"`
}

func (s RefreshTableMetadataRequest) String() string {
	return dara.Prettify(s)
}

func (s RefreshTableMetadataRequest) GoString() string {
	return s.String()
}

func (s *RefreshTableMetadataRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *RefreshTableMetadataRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *RefreshTableMetadataRequest) GetRefreshCommand() *RefreshTableMetadataRequestRefreshCommand {
	return s.RefreshCommand
}

func (s *RefreshTableMetadataRequest) SetOpTenantId(v int64) *RefreshTableMetadataRequest {
	s.OpTenantId = &v
	return s
}

func (s *RefreshTableMetadataRequest) SetOpUserId(v string) *RefreshTableMetadataRequest {
	s.OpUserId = &v
	return s
}

func (s *RefreshTableMetadataRequest) SetRefreshCommand(v *RefreshTableMetadataRequestRefreshCommand) *RefreshTableMetadataRequest {
	s.RefreshCommand = v
	return s
}

func (s *RefreshTableMetadataRequest) Validate() error {
	if s.RefreshCommand != nil {
		if err := s.RefreshCommand.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type RefreshTableMetadataRequestRefreshCommand struct {
	// Required only for the three types of logical tables. Specify the business unit name.
	//
	// example:
	//
	// sales
	BizUnitName *string `json:"BizUnitName,omitempty" xml:"BizUnitName,omitempty"`
	// Required only for CATALOG_TABLE. Specify the catalog name.
	//
	// example:
	//
	// demo_catalog
	CatalogName *string `json:"CatalogName,omitempty" xml:"CatalogName,omitempty"`
	// Required only for PHYSICAL_TABLE. Specify the project name.
	//
	// example:
	//
	// demo_dev
	ProjectName *string `json:"ProjectName,omitempty" xml:"ProjectName,omitempty"`
	// The table name. For Catalog tables, specify the value in the schema.table format.
	//
	// This parameter is required.
	//
	// example:
	//
	// orders
	TableName *string `json:"TableName,omitempty" xml:"TableName,omitempty"`
	// The table type is case-sensitive. Use PHYSICAL_TABLE for physical tables and views in regular projects, and CATALOG_TABLE for OneCatalog tables. If logical table synchronization is supported, you can select DIM_NORMAL, FACT_PROCESS, or SUM_BIZ_UNIT.
	//
	// This parameter is required.
	//
	// example:
	//
	// PHYSICAL_TABLE
	TableType *string `json:"TableType,omitempty" xml:"TableType,omitempty"`
}

func (s RefreshTableMetadataRequestRefreshCommand) String() string {
	return dara.Prettify(s)
}

func (s RefreshTableMetadataRequestRefreshCommand) GoString() string {
	return s.String()
}

func (s *RefreshTableMetadataRequestRefreshCommand) GetBizUnitName() *string {
	return s.BizUnitName
}

func (s *RefreshTableMetadataRequestRefreshCommand) GetCatalogName() *string {
	return s.CatalogName
}

func (s *RefreshTableMetadataRequestRefreshCommand) GetProjectName() *string {
	return s.ProjectName
}

func (s *RefreshTableMetadataRequestRefreshCommand) GetTableName() *string {
	return s.TableName
}

func (s *RefreshTableMetadataRequestRefreshCommand) GetTableType() *string {
	return s.TableType
}

func (s *RefreshTableMetadataRequestRefreshCommand) SetBizUnitName(v string) *RefreshTableMetadataRequestRefreshCommand {
	s.BizUnitName = &v
	return s
}

func (s *RefreshTableMetadataRequestRefreshCommand) SetCatalogName(v string) *RefreshTableMetadataRequestRefreshCommand {
	s.CatalogName = &v
	return s
}

func (s *RefreshTableMetadataRequestRefreshCommand) SetProjectName(v string) *RefreshTableMetadataRequestRefreshCommand {
	s.ProjectName = &v
	return s
}

func (s *RefreshTableMetadataRequestRefreshCommand) SetTableName(v string) *RefreshTableMetadataRequestRefreshCommand {
	s.TableName = &v
	return s
}

func (s *RefreshTableMetadataRequestRefreshCommand) SetTableType(v string) *RefreshTableMetadataRequestRefreshCommand {
	s.TableType = &v
	return s
}

func (s *RefreshTableMetadataRequestRefreshCommand) Validate() error {
	return dara.Validate(s)
}
