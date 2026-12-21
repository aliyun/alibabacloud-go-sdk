// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDataIngestionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDataIngestionId(v string) *GetDataIngestionRequest
	GetDataIngestionId() *string
	SetLang(v string) *GetDataIngestionRequest
	GetLang() *string
	SetRegionId(v string) *GetDataIngestionRequest
	GetRegionId() *string
	SetRoleFor(v int64) *GetDataIngestionRequest
	GetRoleFor() *int64
}

type GetDataIngestionRequest struct {
	// The ID of the data ingestion that you want to query.
	//
	// This parameter is required.
	//
	// example:
	//
	// alibaba_cloud_sas_netstat_ingestion_173326****
	DataIngestionId *string `json:"DataIngestionId,omitempty" xml:"DataIngestionId,omitempty"`
	// The display language of the returned content. Valid values:
	//
	// - zh: Chinese.
	//
	// - en: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The user ID for the member perspective.
	//
	// example:
	//
	// 173326****
	RoleFor *int64 `json:"RoleFor,omitempty" xml:"RoleFor,omitempty"`
}

func (s GetDataIngestionRequest) String() string {
	return dara.Prettify(s)
}

func (s GetDataIngestionRequest) GoString() string {
	return s.String()
}

func (s *GetDataIngestionRequest) GetDataIngestionId() *string {
	return s.DataIngestionId
}

func (s *GetDataIngestionRequest) GetLang() *string {
	return s.Lang
}

func (s *GetDataIngestionRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *GetDataIngestionRequest) GetRoleFor() *int64 {
	return s.RoleFor
}

func (s *GetDataIngestionRequest) SetDataIngestionId(v string) *GetDataIngestionRequest {
	s.DataIngestionId = &v
	return s
}

func (s *GetDataIngestionRequest) SetLang(v string) *GetDataIngestionRequest {
	s.Lang = &v
	return s
}

func (s *GetDataIngestionRequest) SetRegionId(v string) *GetDataIngestionRequest {
	s.RegionId = &v
	return s
}

func (s *GetDataIngestionRequest) SetRoleFor(v int64) *GetDataIngestionRequest {
	s.RoleFor = &v
	return s
}

func (s *GetDataIngestionRequest) Validate() error {
	return dara.Validate(s)
}
