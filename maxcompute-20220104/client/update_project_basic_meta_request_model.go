// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateProjectBasicMetaRequest interface {
	dara.Model
	String() string
	GoString() string
	SetComment(v string) *UpdateProjectBasicMetaRequest
	GetComment() *string
	SetProperties(v *UpdateProjectBasicMetaRequestProperties) *UpdateProjectBasicMetaRequest
	GetProperties() *UpdateProjectBasicMetaRequestProperties
}

type UpdateProjectBasicMetaRequest struct {
	// The description of the project.
	//
	// example:
	//
	// BI_Analysis
	Comment *string `json:"comment,omitempty" xml:"comment,omitempty"`
	// The basic properties of the project.
	Properties *UpdateProjectBasicMetaRequestProperties `json:"properties,omitempty" xml:"properties,omitempty" type:"Struct"`
}

func (s UpdateProjectBasicMetaRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateProjectBasicMetaRequest) GoString() string {
	return s.String()
}

func (s *UpdateProjectBasicMetaRequest) GetComment() *string {
	return s.Comment
}

func (s *UpdateProjectBasicMetaRequest) GetProperties() *UpdateProjectBasicMetaRequestProperties {
	return s.Properties
}

func (s *UpdateProjectBasicMetaRequest) SetComment(v string) *UpdateProjectBasicMetaRequest {
	s.Comment = &v
	return s
}

func (s *UpdateProjectBasicMetaRequest) SetProperties(v *UpdateProjectBasicMetaRequestProperties) *UpdateProjectBasicMetaRequest {
	s.Properties = v
	return s
}

func (s *UpdateProjectBasicMetaRequest) Validate() error {
	if s.Properties != nil {
		if err := s.Properties.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateProjectBasicMetaRequestProperties struct {
	// Specifies whether full table scans are allowed in the project workspace. Full table scans consume a large amount of resources. To improve processing efficiency, this feature is disabled by default.
	//
	// example:
	//
	// false
	AllowFullScan *bool `json:"allowFullScan,omitempty" xml:"allowFullScan,omitempty"`
	// Specifies whether data masking is enabled.
	EnableDataMasking *bool `json:"enableDataMasking,omitempty" xml:"enableDataMasking,omitempty"`
	// Specifies whether the DECIMAL data type of MaxCompute 2.0 is enabled for the project.
	//
	// example:
	//
	// true
	EnableDecimal2 *bool `json:"enableDecimal2,omitempty" xml:"enableDecimal2,omitempty"`
	// Specifies whether disaster recovery is enabled.
	EnableDr *bool `json:"enableDr,omitempty" xml:"enableDr,omitempty"`
	// Specifies whether EPS resource group routing for the data transfer service is enabled.
	//
	// - true: Data transfer nodes committed by default for this project use the attached EPS resource group of the data transfer service.
	//
	// - false: Data transfer nodes committed by default for this project use the shared EPS resource group of the data transfer service.
	//
	// example:
	//
	// true
	EnableTunnelQuotaRoute *bool `json:"enableTunnelQuotaRoute,omitempty" xml:"enableTunnelQuotaRoute,omitempty"`
	// The storage encryption properties.
	Encryption *UpdateProjectBasicMetaRequestPropertiesEncryption `json:"encryption,omitempty" xml:"encryption,omitempty" type:"Struct"`
	// The number of days to retain backup data. During this period, you can restore the current version to any backed-up data version. Valid values: 0 to 30. Default value: 1. A value of 0 indicates that the backup feature is disabled.
	//
	// example:
	//
	// 1
	RetentionDays *int64 `json:"retentionDays,omitempty" xml:"retentionDays,omitempty"`
	// The maximum threshold for single SQL consumption. Unit: scanned data volume (GB) × complexity.
	//
	// example:
	//
	// 1500
	SqlMeteringMax *string `json:"sqlMeteringMax,omitempty" xml:"sqlMeteringMax,omitempty"`
	// The lifecycle properties of the table.
	TableLifecycle *UpdateProjectBasicMetaRequestPropertiesTableLifecycle `json:"tableLifecycle,omitempty" xml:"tableLifecycle,omitempty" type:"Struct"`
	// The time zone of the project, which is the odps.sql.timezone property.
	//
	// example:
	//
	// Asia/Shanghai
	Timezone *string `json:"timezone,omitempty" xml:"timezone,omitempty"`
	// The <props="china">[data transfer service](https://www.alibabacloud.com/help/en/maxcompute/user-guide/overview-of-dts)
	//
	// <props="intl">[data transfer service](https://www.alibabacloud.com/help/zh/maxcompute/user-guide/overview-of-dts) EPS resource group attached to the project.
	//
	// - Default (shared EPS resource group of the data transfer service): The project is not allowed to use a data transfer service (subscription) EPS resource group. Regardless of the default data transfer service EPS resource group setting, data transfer nodes committed by default for this project automatically use the Default EPS resource group.
	//
	// - Data transfer service (subscription) EPS resource group: The project is allowed to use a data transfer service (subscription) EPS resource group.
	//
	// example:
	//
	// Default
	TunnelQuota *string `json:"tunnelQuota,omitempty" xml:"tunnelQuota,omitempty"`
	// The data type version. Valid values:
	//
	// - **1**: Version 1.0.
	//
	// - **2**: Version 2.0.
	//
	// - **hive**: Hive-compatible type.
	//
	// For more information about the differences among the three data type versions, see <props="china">[Data type editions](https://www.alibabacloud.com/help/en/maxcompute/user-guide/data-type-editions)
	//
	// <props="intl">[Data type editions](https://www.alibabacloud.com/help/zh/maxcompute/user-guide/data-type-editions).
	//
	// example:
	//
	// 2.0
	TypeSystem *string `json:"typeSystem,omitempty" xml:"typeSystem,omitempty"`
}

func (s UpdateProjectBasicMetaRequestProperties) String() string {
	return dara.Prettify(s)
}

func (s UpdateProjectBasicMetaRequestProperties) GoString() string {
	return s.String()
}

func (s *UpdateProjectBasicMetaRequestProperties) GetAllowFullScan() *bool {
	return s.AllowFullScan
}

func (s *UpdateProjectBasicMetaRequestProperties) GetEnableDataMasking() *bool {
	return s.EnableDataMasking
}

func (s *UpdateProjectBasicMetaRequestProperties) GetEnableDecimal2() *bool {
	return s.EnableDecimal2
}

func (s *UpdateProjectBasicMetaRequestProperties) GetEnableDr() *bool {
	return s.EnableDr
}

func (s *UpdateProjectBasicMetaRequestProperties) GetEnableTunnelQuotaRoute() *bool {
	return s.EnableTunnelQuotaRoute
}

func (s *UpdateProjectBasicMetaRequestProperties) GetEncryption() *UpdateProjectBasicMetaRequestPropertiesEncryption {
	return s.Encryption
}

func (s *UpdateProjectBasicMetaRequestProperties) GetRetentionDays() *int64 {
	return s.RetentionDays
}

func (s *UpdateProjectBasicMetaRequestProperties) GetSqlMeteringMax() *string {
	return s.SqlMeteringMax
}

func (s *UpdateProjectBasicMetaRequestProperties) GetTableLifecycle() *UpdateProjectBasicMetaRequestPropertiesTableLifecycle {
	return s.TableLifecycle
}

func (s *UpdateProjectBasicMetaRequestProperties) GetTimezone() *string {
	return s.Timezone
}

func (s *UpdateProjectBasicMetaRequestProperties) GetTunnelQuota() *string {
	return s.TunnelQuota
}

func (s *UpdateProjectBasicMetaRequestProperties) GetTypeSystem() *string {
	return s.TypeSystem
}

func (s *UpdateProjectBasicMetaRequestProperties) SetAllowFullScan(v bool) *UpdateProjectBasicMetaRequestProperties {
	s.AllowFullScan = &v
	return s
}

func (s *UpdateProjectBasicMetaRequestProperties) SetEnableDataMasking(v bool) *UpdateProjectBasicMetaRequestProperties {
	s.EnableDataMasking = &v
	return s
}

func (s *UpdateProjectBasicMetaRequestProperties) SetEnableDecimal2(v bool) *UpdateProjectBasicMetaRequestProperties {
	s.EnableDecimal2 = &v
	return s
}

func (s *UpdateProjectBasicMetaRequestProperties) SetEnableDr(v bool) *UpdateProjectBasicMetaRequestProperties {
	s.EnableDr = &v
	return s
}

func (s *UpdateProjectBasicMetaRequestProperties) SetEnableTunnelQuotaRoute(v bool) *UpdateProjectBasicMetaRequestProperties {
	s.EnableTunnelQuotaRoute = &v
	return s
}

func (s *UpdateProjectBasicMetaRequestProperties) SetEncryption(v *UpdateProjectBasicMetaRequestPropertiesEncryption) *UpdateProjectBasicMetaRequestProperties {
	s.Encryption = v
	return s
}

func (s *UpdateProjectBasicMetaRequestProperties) SetRetentionDays(v int64) *UpdateProjectBasicMetaRequestProperties {
	s.RetentionDays = &v
	return s
}

func (s *UpdateProjectBasicMetaRequestProperties) SetSqlMeteringMax(v string) *UpdateProjectBasicMetaRequestProperties {
	s.SqlMeteringMax = &v
	return s
}

func (s *UpdateProjectBasicMetaRequestProperties) SetTableLifecycle(v *UpdateProjectBasicMetaRequestPropertiesTableLifecycle) *UpdateProjectBasicMetaRequestProperties {
	s.TableLifecycle = v
	return s
}

func (s *UpdateProjectBasicMetaRequestProperties) SetTimezone(v string) *UpdateProjectBasicMetaRequestProperties {
	s.Timezone = &v
	return s
}

func (s *UpdateProjectBasicMetaRequestProperties) SetTunnelQuota(v string) *UpdateProjectBasicMetaRequestProperties {
	s.TunnelQuota = &v
	return s
}

func (s *UpdateProjectBasicMetaRequestProperties) SetTypeSystem(v string) *UpdateProjectBasicMetaRequestProperties {
	s.TypeSystem = &v
	return s
}

func (s *UpdateProjectBasicMetaRequestProperties) Validate() error {
	if s.Encryption != nil {
		if err := s.Encryption.Validate(); err != nil {
			return err
		}
	}
	if s.TableLifecycle != nil {
		if err := s.TableLifecycle.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateProjectBasicMetaRequestPropertiesEncryption struct {
	// The data encryption algorithm. The encryption algorithms supported by the key include AES256, AESCTR, and RC4.
	//
	// example:
	//
	// AES256
	Algorithm *string `json:"algorithm,omitempty" xml:"algorithm,omitempty"`
	// Specifies whether data encryption is enabled for the project. For more information about data encryption, see
	//
	// <props="china">[Storage encryption](https://www.alibabacloud.com/help/en/maxcompute/security-and-compliance/storage-encryption)
	//
	// <props="intl">[Storage encryption](https://www.alibabacloud.com/help/zh/maxcompute/security-and-compliance/storage-encryption).
	//
	// example:
	//
	// true
	Enable *bool `json:"enable,omitempty" xml:"enable,omitempty"`
	// The type of key used for data encryption, including the default key (MaxCompute Default Key) and bring your own key (BYOK). A MaxCompute Default Key is a default key created internally by MaxCompute.
	//
	// example:
	//
	// default
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
}

func (s UpdateProjectBasicMetaRequestPropertiesEncryption) String() string {
	return dara.Prettify(s)
}

func (s UpdateProjectBasicMetaRequestPropertiesEncryption) GoString() string {
	return s.String()
}

func (s *UpdateProjectBasicMetaRequestPropertiesEncryption) GetAlgorithm() *string {
	return s.Algorithm
}

func (s *UpdateProjectBasicMetaRequestPropertiesEncryption) GetEnable() *bool {
	return s.Enable
}

func (s *UpdateProjectBasicMetaRequestPropertiesEncryption) GetKey() *string {
	return s.Key
}

func (s *UpdateProjectBasicMetaRequestPropertiesEncryption) SetAlgorithm(v string) *UpdateProjectBasicMetaRequestPropertiesEncryption {
	s.Algorithm = &v
	return s
}

func (s *UpdateProjectBasicMetaRequestPropertiesEncryption) SetEnable(v bool) *UpdateProjectBasicMetaRequestPropertiesEncryption {
	s.Enable = &v
	return s
}

func (s *UpdateProjectBasicMetaRequestPropertiesEncryption) SetKey(v string) *UpdateProjectBasicMetaRequestPropertiesEncryption {
	s.Key = &v
	return s
}

func (s *UpdateProjectBasicMetaRequestPropertiesEncryption) Validate() error {
	return dara.Validate(s)
}

type UpdateProjectBasicMetaRequestPropertiesTableLifecycle struct {
	// The lifecycle type. Valid values:
	//
	// - **mandatory**: The Lifecycle clause is required. You must specify a lifecycle for the table.
	//
	// - **optional**: The Lifecycle clause is optional when you create a table. If you do not specify a lifecycle for the table, the table remains valid permanently.
	//
	// - **inherit**: If you do not specify a lifecycle for the table when you create it, the lifecycle of the table is set to the value of odps.table.lifecycle.value.
	//
	// example:
	//
	// optional
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The lifecycle of the table. Unit: days. Valid values: 1 to 37231. Default value: 37231.
	//
	// example:
	//
	// 37231
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s UpdateProjectBasicMetaRequestPropertiesTableLifecycle) String() string {
	return dara.Prettify(s)
}

func (s UpdateProjectBasicMetaRequestPropertiesTableLifecycle) GoString() string {
	return s.String()
}

func (s *UpdateProjectBasicMetaRequestPropertiesTableLifecycle) GetType() *string {
	return s.Type
}

func (s *UpdateProjectBasicMetaRequestPropertiesTableLifecycle) GetValue() *string {
	return s.Value
}

func (s *UpdateProjectBasicMetaRequestPropertiesTableLifecycle) SetType(v string) *UpdateProjectBasicMetaRequestPropertiesTableLifecycle {
	s.Type = &v
	return s
}

func (s *UpdateProjectBasicMetaRequestPropertiesTableLifecycle) SetValue(v string) *UpdateProjectBasicMetaRequestPropertiesTableLifecycle {
	s.Value = &v
	return s
}

func (s *UpdateProjectBasicMetaRequestPropertiesTableLifecycle) Validate() error {
	return dara.Validate(s)
}
