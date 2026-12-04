// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDataIngestionsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDataIngestionIdsShrink(v string) *ListDataIngestionsShrinkRequest
	GetDataIngestionIdsShrink() *string
	SetDataIngestionStatus(v string) *ListDataIngestionsShrinkRequest
	GetDataIngestionStatus() *string
	SetDataIngestionTemplateIdsShrink(v string) *ListDataIngestionsShrinkRequest
	GetDataIngestionTemplateIdsShrink() *string
	SetLang(v string) *ListDataIngestionsShrinkRequest
	GetLang() *string
	SetNormalizationSchemaIdsShrink(v string) *ListDataIngestionsShrinkRequest
	GetNormalizationSchemaIdsShrink() *string
	SetProductId(v string) *ListDataIngestionsShrinkRequest
	GetProductId() *string
	SetRegionId(v string) *ListDataIngestionsShrinkRequest
	GetRegionId() *string
	SetRoleFor(v int64) *ListDataIngestionsShrinkRequest
	GetRoleFor() *int64
}

type ListDataIngestionsShrinkRequest struct {
	// The list of data ingestion policy IDs.
	DataIngestionIdsShrink *string `json:"DataIngestionIds,omitempty" xml:"DataIngestionIds,omitempty"`
	// The data accessed state. Valid values:
	//
	// - enabled: Enabled.
	//
	// - disabled: Disabled.
	//
	// example:
	//
	// enabled
	DataIngestionStatus *string `json:"DataIngestionStatus,omitempty" xml:"DataIngestionStatus,omitempty"`
	// The list of data ingestion template IDs.
	DataIngestionTemplateIdsShrink *string `json:"DataIngestionTemplateIds,omitempty" xml:"DataIngestionTemplateIds,omitempty"`
	// The language of the response message. Valid values:
	//
	// - **zh*	- (default): Chinese.
	//
	// - **en**: English.
	//
	// Note: This parameter is actually required. If it is not provided, the API returns a 400 error: "The specified Lang can not be empty.".
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The list of normalization schema IDs.
	NormalizationSchemaIdsShrink *string `json:"NormalizationSchemaIds,omitempty" xml:"NormalizationSchemaIds,omitempty"`
	// The product ID.
	//
	// example:
	//
	// alibaba_cloud_sas
	ProductId *string `json:"ProductId,omitempty" xml:"ProductId,omitempty"`
	// The region where the data management center for threat analysis is located. You must select the region of the management center based on the region where your assets are located. Valid values:
	//
	// - cn-hangzhou: The assets are located in the Chinese mainland.
	//
	// - ap-southeast-1: The assets are located outside the Chinese mainland.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the user whose perspective the administrator switches to.
	//
	// example:
	//
	// 173326*******
	RoleFor *int64 `json:"RoleFor,omitempty" xml:"RoleFor,omitempty"`
}

func (s ListDataIngestionsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListDataIngestionsShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListDataIngestionsShrinkRequest) GetDataIngestionIdsShrink() *string {
	return s.DataIngestionIdsShrink
}

func (s *ListDataIngestionsShrinkRequest) GetDataIngestionStatus() *string {
	return s.DataIngestionStatus
}

func (s *ListDataIngestionsShrinkRequest) GetDataIngestionTemplateIdsShrink() *string {
	return s.DataIngestionTemplateIdsShrink
}

func (s *ListDataIngestionsShrinkRequest) GetLang() *string {
	return s.Lang
}

func (s *ListDataIngestionsShrinkRequest) GetNormalizationSchemaIdsShrink() *string {
	return s.NormalizationSchemaIdsShrink
}

func (s *ListDataIngestionsShrinkRequest) GetProductId() *string {
	return s.ProductId
}

func (s *ListDataIngestionsShrinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ListDataIngestionsShrinkRequest) GetRoleFor() *int64 {
	return s.RoleFor
}

func (s *ListDataIngestionsShrinkRequest) SetDataIngestionIdsShrink(v string) *ListDataIngestionsShrinkRequest {
	s.DataIngestionIdsShrink = &v
	return s
}

func (s *ListDataIngestionsShrinkRequest) SetDataIngestionStatus(v string) *ListDataIngestionsShrinkRequest {
	s.DataIngestionStatus = &v
	return s
}

func (s *ListDataIngestionsShrinkRequest) SetDataIngestionTemplateIdsShrink(v string) *ListDataIngestionsShrinkRequest {
	s.DataIngestionTemplateIdsShrink = &v
	return s
}

func (s *ListDataIngestionsShrinkRequest) SetLang(v string) *ListDataIngestionsShrinkRequest {
	s.Lang = &v
	return s
}

func (s *ListDataIngestionsShrinkRequest) SetNormalizationSchemaIdsShrink(v string) *ListDataIngestionsShrinkRequest {
	s.NormalizationSchemaIdsShrink = &v
	return s
}

func (s *ListDataIngestionsShrinkRequest) SetProductId(v string) *ListDataIngestionsShrinkRequest {
	s.ProductId = &v
	return s
}

func (s *ListDataIngestionsShrinkRequest) SetRegionId(v string) *ListDataIngestionsShrinkRequest {
	s.RegionId = &v
	return s
}

func (s *ListDataIngestionsShrinkRequest) SetRoleFor(v int64) *ListDataIngestionsShrinkRequest {
	s.RoleFor = &v
	return s
}

func (s *ListDataIngestionsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
