// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetExportTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetExportId(v int64) *GetExportTaskRequest
	GetExportId() *int64
	SetLang(v string) *GetExportTaskRequest
	GetLang() *string
	SetRegionId(v string) *GetExportTaskRequest
	GetRegionId() *string
	SetRoleFor(v int64) *GetExportTaskRequest
	GetRoleFor() *int64
}

type GetExportTaskRequest struct {
	// The ID of the export task.
	//
	// This parameter is the unique identifier for querying the export task. If it is not provided, the API returns a 500 error. The value is obtained from the Id returned by CreateExportTask.
	//
	// example:
	//
	// 200013
	ExportId *int64 `json:"ExportId,omitempty" xml:"ExportId,omitempty"`
	// The language of the response message. Valid values:
	//
	// - **zh*	- (default): Chinese.
	//
	// - **en**: English.
	//
	// Note: This parameter is actually required. If it is not provided, the API returns a 400 error.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The region where the data management center of Threat Analysis is located. Select the region of the management center based on the region where your assets are located. Valid values:
	//
	// - cn-hangzhou: Assets are located in the Chinese mainland.
	//
	// - ap-southeast-1: Assets are located outside the Chinese mainland.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the user whose perspective the administrator switches to.
	//
	// example:
	//
	// 113091674488****
	RoleFor *int64 `json:"RoleFor,omitempty" xml:"RoleFor,omitempty"`
}

func (s GetExportTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s GetExportTaskRequest) GoString() string {
	return s.String()
}

func (s *GetExportTaskRequest) GetExportId() *int64 {
	return s.ExportId
}

func (s *GetExportTaskRequest) GetLang() *string {
	return s.Lang
}

func (s *GetExportTaskRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *GetExportTaskRequest) GetRoleFor() *int64 {
	return s.RoleFor
}

func (s *GetExportTaskRequest) SetExportId(v int64) *GetExportTaskRequest {
	s.ExportId = &v
	return s
}

func (s *GetExportTaskRequest) SetLang(v string) *GetExportTaskRequest {
	s.Lang = &v
	return s
}

func (s *GetExportTaskRequest) SetRegionId(v string) *GetExportTaskRequest {
	s.RegionId = &v
	return s
}

func (s *GetExportTaskRequest) SetRoleFor(v int64) *GetExportTaskRequest {
	s.RoleFor = &v
	return s
}

func (s *GetExportTaskRequest) Validate() error {
	return dara.Validate(s)
}
