// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPaiDashboardImportMountInput interface {
	dara.Model
	String() string
	GoString() string
	SetDataSourceId(v string) *PaiDashboardImportMountInput
	GetDataSourceId() *string
	SetDataSourceVersion(v string) *PaiDashboardImportMountInput
	GetDataSourceVersion() *string
	SetId(v string) *PaiDashboardImportMountInput
	GetId() *string
	SetSourceSubPath(v string) *PaiDashboardImportMountInput
	GetSourceSubPath() *string
}

type PaiDashboardImportMountInput struct {
	// The dataset ID of the current workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// d-example
	DataSourceId *string `json:"DataSourceId,omitempty" xml:"DataSourceId,omitempty"`
	// The dataset version.
	//
	// example:
	//
	// v2
	DataSourceVersion *string `json:"DataSourceVersion,omitempty" xml:"DataSourceVersion,omitempty"`
	// A 12-character lowercase hexadecimal string. It can be omitted. Use a new identifier when changing the dataset, version, or subdirectory.
	//
	// example:
	//
	// a1b2c3d4e5f6
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// If omitted, the entire dataset directory is mounted.
	//
	// example:
	//
	// experiments/2026
	SourceSubPath *string `json:"SourceSubPath,omitempty" xml:"SourceSubPath,omitempty"`
}

func (s PaiDashboardImportMountInput) String() string {
	return dara.Prettify(s)
}

func (s PaiDashboardImportMountInput) GoString() string {
	return s.String()
}

func (s *PaiDashboardImportMountInput) GetDataSourceId() *string {
	return s.DataSourceId
}

func (s *PaiDashboardImportMountInput) GetDataSourceVersion() *string {
	return s.DataSourceVersion
}

func (s *PaiDashboardImportMountInput) GetId() *string {
	return s.Id
}

func (s *PaiDashboardImportMountInput) GetSourceSubPath() *string {
	return s.SourceSubPath
}

func (s *PaiDashboardImportMountInput) SetDataSourceId(v string) *PaiDashboardImportMountInput {
	s.DataSourceId = &v
	return s
}

func (s *PaiDashboardImportMountInput) SetDataSourceVersion(v string) *PaiDashboardImportMountInput {
	s.DataSourceVersion = &v
	return s
}

func (s *PaiDashboardImportMountInput) SetId(v string) *PaiDashboardImportMountInput {
	s.Id = &v
	return s
}

func (s *PaiDashboardImportMountInput) SetSourceSubPath(v string) *PaiDashboardImportMountInput {
	s.SourceSubPath = &v
	return s
}

func (s *PaiDashboardImportMountInput) Validate() error {
	return dara.Validate(s)
}
