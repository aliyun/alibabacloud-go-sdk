// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iValidateNormalizationRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *ValidateNormalizationRuleRequest
	GetData() *string
	SetExtendFieldStoreMode(v string) *ValidateNormalizationRuleRequest
	GetExtendFieldStoreMode() *string
	SetLang(v string) *ValidateNormalizationRuleRequest
	GetLang() *string
	SetLogSample(v string) *ValidateNormalizationRuleRequest
	GetLogSample() *string
	SetNormalizationCategoryId(v string) *ValidateNormalizationRuleRequest
	GetNormalizationCategoryId() *string
	SetNormalizationRuleExpression(v string) *ValidateNormalizationRuleRequest
	GetNormalizationRuleExpression() *string
	SetNormalizationRuleMode(v string) *ValidateNormalizationRuleRequest
	GetNormalizationRuleMode() *string
	SetNormalizationSchemaId(v string) *ValidateNormalizationRuleRequest
	GetNormalizationSchemaId() *string
	SetProductId(v string) *ValidateNormalizationRuleRequest
	GetProductId() *string
	SetRegionId(v string) *ValidateNormalizationRuleRequest
	GetRegionId() *string
	SetRoleFor(v int64) *ValidateNormalizationRuleRequest
	GetRoleFor() *int64
	SetVendorId(v string) *ValidateNormalizationRuleRequest
	GetVendorId() *string
}

type ValidateNormalizationRuleRequest struct {
	// The ID of the rule.
	//
	// example:
	//
	// 123456
	Data *string `json:"Data,omitempty" xml:"Data,omitempty"`
	// The storage mode of extended fields. Valid values: flat, pack, and reject.
	//
	// example:
	//
	// flat
	ExtendFieldStoreMode *string `json:"ExtendFieldStoreMode,omitempty" xml:"ExtendFieldStoreMode,omitempty"`
	// The language of the response message. Valid values:
	//
	// - **zh*	- (default): Chinese.
	//
	// - **en**: English.
	//
	// Note: This parameter is required in actual API calls. If this parameter is not provided, the service returns a 400 error with the message "The specified Lang can not be empty.". Explicitly specify the language code.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The log sample in JSON format.
	//
	// example:
	//
	// {"aaa":"bbb","xxx":"yyy"}
	LogSample *string `json:"LogSample,omitempty" xml:"LogSample,omitempty"`
	// The normalization category to which the rule belongs.
	//
	// example:
	//
	// NETWORK_CATEGORY
	NormalizationCategoryId *string `json:"NormalizationCategoryId,omitempty" xml:"NormalizationCategoryId,omitempty"`
	// The expression of the normalization rule.
	//
	// example:
	//
	// 	- | pack-fields -include=\"[\s\S]+\" as extend_content
	NormalizationRuleExpression *string `json:"NormalizationRuleExpression,omitempty" xml:"NormalizationRuleExpression,omitempty"`
	// The mode of the normalization rule. Valid values: both and realtime.
	//
	// example:
	//
	// realtime
	NormalizationRuleMode *string `json:"NormalizationRuleMode,omitempty" xml:"NormalizationRuleMode,omitempty"`
	// The ID of the normalization schema to which the rule belongs. This parameter is required in actual API calls. If it is not provided, the service returns a 400 error.
	//
	// example:
	//
	// HTTP_ACTIVITY
	NormalizationSchemaId *string `json:"NormalizationSchemaId,omitempty" xml:"NormalizationSchemaId,omitempty"`
	// The ID of the product.
	//
	// example:
	//
	// alibaba_cloud_sas
	ProductId *string `json:"ProductId,omitempty" xml:"ProductId,omitempty"`
	// The region where the data management center of Threat Analysis is located. You must select the region of the management center based on the region where your assets are located. Valid values:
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
	// The ID of the vendor.
	//
	// example:
	//
	// alibaba_cloud
	VendorId *string `json:"VendorId,omitempty" xml:"VendorId,omitempty"`
}

func (s ValidateNormalizationRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s ValidateNormalizationRuleRequest) GoString() string {
	return s.String()
}

func (s *ValidateNormalizationRuleRequest) GetData() *string {
	return s.Data
}

func (s *ValidateNormalizationRuleRequest) GetExtendFieldStoreMode() *string {
	return s.ExtendFieldStoreMode
}

func (s *ValidateNormalizationRuleRequest) GetLang() *string {
	return s.Lang
}

func (s *ValidateNormalizationRuleRequest) GetLogSample() *string {
	return s.LogSample
}

func (s *ValidateNormalizationRuleRequest) GetNormalizationCategoryId() *string {
	return s.NormalizationCategoryId
}

func (s *ValidateNormalizationRuleRequest) GetNormalizationRuleExpression() *string {
	return s.NormalizationRuleExpression
}

func (s *ValidateNormalizationRuleRequest) GetNormalizationRuleMode() *string {
	return s.NormalizationRuleMode
}

func (s *ValidateNormalizationRuleRequest) GetNormalizationSchemaId() *string {
	return s.NormalizationSchemaId
}

func (s *ValidateNormalizationRuleRequest) GetProductId() *string {
	return s.ProductId
}

func (s *ValidateNormalizationRuleRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ValidateNormalizationRuleRequest) GetRoleFor() *int64 {
	return s.RoleFor
}

func (s *ValidateNormalizationRuleRequest) GetVendorId() *string {
	return s.VendorId
}

func (s *ValidateNormalizationRuleRequest) SetData(v string) *ValidateNormalizationRuleRequest {
	s.Data = &v
	return s
}

func (s *ValidateNormalizationRuleRequest) SetExtendFieldStoreMode(v string) *ValidateNormalizationRuleRequest {
	s.ExtendFieldStoreMode = &v
	return s
}

func (s *ValidateNormalizationRuleRequest) SetLang(v string) *ValidateNormalizationRuleRequest {
	s.Lang = &v
	return s
}

func (s *ValidateNormalizationRuleRequest) SetLogSample(v string) *ValidateNormalizationRuleRequest {
	s.LogSample = &v
	return s
}

func (s *ValidateNormalizationRuleRequest) SetNormalizationCategoryId(v string) *ValidateNormalizationRuleRequest {
	s.NormalizationCategoryId = &v
	return s
}

func (s *ValidateNormalizationRuleRequest) SetNormalizationRuleExpression(v string) *ValidateNormalizationRuleRequest {
	s.NormalizationRuleExpression = &v
	return s
}

func (s *ValidateNormalizationRuleRequest) SetNormalizationRuleMode(v string) *ValidateNormalizationRuleRequest {
	s.NormalizationRuleMode = &v
	return s
}

func (s *ValidateNormalizationRuleRequest) SetNormalizationSchemaId(v string) *ValidateNormalizationRuleRequest {
	s.NormalizationSchemaId = &v
	return s
}

func (s *ValidateNormalizationRuleRequest) SetProductId(v string) *ValidateNormalizationRuleRequest {
	s.ProductId = &v
	return s
}

func (s *ValidateNormalizationRuleRequest) SetRegionId(v string) *ValidateNormalizationRuleRequest {
	s.RegionId = &v
	return s
}

func (s *ValidateNormalizationRuleRequest) SetRoleFor(v int64) *ValidateNormalizationRuleRequest {
	s.RoleFor = &v
	return s
}

func (s *ValidateNormalizationRuleRequest) SetVendorId(v string) *ValidateNormalizationRuleRequest {
	s.VendorId = &v
	return s
}

func (s *ValidateNormalizationRuleRequest) Validate() error {
	return dara.Validate(s)
}
