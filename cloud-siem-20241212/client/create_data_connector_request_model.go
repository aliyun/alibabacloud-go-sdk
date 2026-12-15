// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDataConnectorRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAuthConfigId(v string) *CreateDataConnectorRequest
	GetAuthConfigId() *string
	SetAuthConfigProduct(v string) *CreateDataConnectorRequest
	GetAuthConfigProduct() *string
	SetAuthConfigVendor(v string) *CreateDataConnectorRequest
	GetAuthConfigVendor() *string
	SetDataConnectorConfig(v string) *CreateDataConnectorRequest
	GetDataConnectorConfig() *string
	SetDataConnectorStatus(v string) *CreateDataConnectorRequest
	GetDataConnectorStatus() *string
	SetDataConnectorType(v string) *CreateDataConnectorRequest
	GetDataConnectorType() *string
	SetDestDataSourceId(v string) *CreateDataConnectorRequest
	GetDestDataSourceId() *string
	SetLang(v string) *CreateDataConnectorRequest
	GetLang() *string
	SetLogProjectName(v string) *CreateDataConnectorRequest
	GetLogProjectName() *string
	SetLogRegionId(v string) *CreateDataConnectorRequest
	GetLogRegionId() *string
	SetLogStoreName(v string) *CreateDataConnectorRequest
	GetLogStoreName() *string
	SetRegionId(v string) *CreateDataConnectorRequest
	GetRegionId() *string
	SetRoleFor(v int64) *CreateDataConnectorRequest
	GetRoleFor() *int64
	SetSrcDataType(v string) *CreateDataConnectorRequest
	GetSrcDataType() *string
}

type CreateDataConnectorRequest struct {
	// The ID of the configuration item for the Kafka or S3 instance connected to the data connector in the multi-cloud configuration.
	//
	// example:
	//
	// kafkaconsumer-ap-guangzhou.cls.tencentyun.com:9095_xxxxx
	AuthConfigId *string `json:"AuthConfigId,omitempty" xml:"AuthConfigId,omitempty"`
	// The cloud service to which the authentication configuration belongs.
	//
	// example:
	//
	// salesForceRestAPI
	AuthConfigProduct *string `json:"AuthConfigProduct,omitempty" xml:"AuthConfigProduct,omitempty"`
	// The name of the authentication vendor.
	//
	// example:
	//
	// SALESFORCE
	AuthConfigVendor *string `json:"AuthConfigVendor,omitempty" xml:"AuthConfigVendor,omitempty"`
	// The configuration information of the data connector.
	//
	// This parameter is required.
	//
	// example:
	//
	// "{\"endpoint\":\"kafkaconsumer-ap-guangzhou.cls.tencentyun.com:9095\",\"topics\":\"topic1\",\"valueType\":\"json\"}"
	DataConnectorConfig *string `json:"DataConnectorConfig,omitempty" xml:"DataConnectorConfig,omitempty"`
	// The enabling status. Valid values:
	//
	// - "enabled"
	//
	// - "disabled"
	//
	// Default value: "enabled".
	//
	// example:
	//
	// enabled
	DataConnectorStatus *string `json:"DataConnectorStatus,omitempty" xml:"DataConnectorStatus,omitempty"`
	// The type of the data connector. Valid values:
	//
	// ● "oss"
	//
	// ● "s3"
	//
	// ● "kafka"
	//
	// This parameter is required.
	//
	// example:
	//
	// kafka
	DataConnectorType *string `json:"DataConnectorType,omitempty" xml:"DataConnectorType,omitempty"`
	// The ID of the destination data source.
	//
	// This parameter is required.
	//
	// example:
	//
	// ds-0007ct2j06dmp3e87y2p
	DestDataSourceId *string `json:"DestDataSourceId,omitempty" xml:"DestDataSourceId,omitempty"`
	// The language of the response message. Valid values:
	//
	// - **zh*	- (default): Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The project of the destination data source.
	//
	// This parameter is required.
	//
	// example:
	//
	// aliyun-cloudsiem-data-173326*******-cn-hangzhou
	LogProjectName *string `json:"LogProjectName,omitempty" xml:"LogProjectName,omitempty"`
	// The region of the destination data source.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	LogRegionId *string `json:"LogRegionId,omitempty" xml:"LogRegionId,omitempty"`
	// The Logstore of the destination data source.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-rds-sqlaudit
	LogStoreName *string `json:"LogStoreName,omitempty" xml:"LogStoreName,omitempty"`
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
	// 113091674488****
	RoleFor *int64 `json:"RoleFor,omitempty" xml:"RoleFor,omitempty"`
	// The type of the source data source. Examples:
	//
	// - "oss"
	//
	// - "kafka"
	//
	// - "s3"
	//
	// This parameter is required.
	//
	// example:
	//
	// oss
	SrcDataType *string `json:"SrcDataType,omitempty" xml:"SrcDataType,omitempty"`
}

func (s CreateDataConnectorRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDataConnectorRequest) GoString() string {
	return s.String()
}

func (s *CreateDataConnectorRequest) GetAuthConfigId() *string {
	return s.AuthConfigId
}

func (s *CreateDataConnectorRequest) GetAuthConfigProduct() *string {
	return s.AuthConfigProduct
}

func (s *CreateDataConnectorRequest) GetAuthConfigVendor() *string {
	return s.AuthConfigVendor
}

func (s *CreateDataConnectorRequest) GetDataConnectorConfig() *string {
	return s.DataConnectorConfig
}

func (s *CreateDataConnectorRequest) GetDataConnectorStatus() *string {
	return s.DataConnectorStatus
}

func (s *CreateDataConnectorRequest) GetDataConnectorType() *string {
	return s.DataConnectorType
}

func (s *CreateDataConnectorRequest) GetDestDataSourceId() *string {
	return s.DestDataSourceId
}

func (s *CreateDataConnectorRequest) GetLang() *string {
	return s.Lang
}

func (s *CreateDataConnectorRequest) GetLogProjectName() *string {
	return s.LogProjectName
}

func (s *CreateDataConnectorRequest) GetLogRegionId() *string {
	return s.LogRegionId
}

func (s *CreateDataConnectorRequest) GetLogStoreName() *string {
	return s.LogStoreName
}

func (s *CreateDataConnectorRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateDataConnectorRequest) GetRoleFor() *int64 {
	return s.RoleFor
}

func (s *CreateDataConnectorRequest) GetSrcDataType() *string {
	return s.SrcDataType
}

func (s *CreateDataConnectorRequest) SetAuthConfigId(v string) *CreateDataConnectorRequest {
	s.AuthConfigId = &v
	return s
}

func (s *CreateDataConnectorRequest) SetAuthConfigProduct(v string) *CreateDataConnectorRequest {
	s.AuthConfigProduct = &v
	return s
}

func (s *CreateDataConnectorRequest) SetAuthConfigVendor(v string) *CreateDataConnectorRequest {
	s.AuthConfigVendor = &v
	return s
}

func (s *CreateDataConnectorRequest) SetDataConnectorConfig(v string) *CreateDataConnectorRequest {
	s.DataConnectorConfig = &v
	return s
}

func (s *CreateDataConnectorRequest) SetDataConnectorStatus(v string) *CreateDataConnectorRequest {
	s.DataConnectorStatus = &v
	return s
}

func (s *CreateDataConnectorRequest) SetDataConnectorType(v string) *CreateDataConnectorRequest {
	s.DataConnectorType = &v
	return s
}

func (s *CreateDataConnectorRequest) SetDestDataSourceId(v string) *CreateDataConnectorRequest {
	s.DestDataSourceId = &v
	return s
}

func (s *CreateDataConnectorRequest) SetLang(v string) *CreateDataConnectorRequest {
	s.Lang = &v
	return s
}

func (s *CreateDataConnectorRequest) SetLogProjectName(v string) *CreateDataConnectorRequest {
	s.LogProjectName = &v
	return s
}

func (s *CreateDataConnectorRequest) SetLogRegionId(v string) *CreateDataConnectorRequest {
	s.LogRegionId = &v
	return s
}

func (s *CreateDataConnectorRequest) SetLogStoreName(v string) *CreateDataConnectorRequest {
	s.LogStoreName = &v
	return s
}

func (s *CreateDataConnectorRequest) SetRegionId(v string) *CreateDataConnectorRequest {
	s.RegionId = &v
	return s
}

func (s *CreateDataConnectorRequest) SetRoleFor(v int64) *CreateDataConnectorRequest {
	s.RoleFor = &v
	return s
}

func (s *CreateDataConnectorRequest) SetSrcDataType(v string) *CreateDataConnectorRequest {
	s.SrcDataType = &v
	return s
}

func (s *CreateDataConnectorRequest) Validate() error {
	return dara.Validate(s)
}
