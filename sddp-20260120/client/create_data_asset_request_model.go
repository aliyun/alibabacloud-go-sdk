// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDataAssetRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDataAssetList(v []*CreateDataAssetRequestDataAssetList) *CreateDataAssetRequest
	GetDataAssetList() []*CreateDataAssetRequestDataAssetList
	SetLang(v string) *CreateDataAssetRequest
	GetLang() *string
}

type CreateDataAssetRequest struct {
	// The list of data assets to be authorized. The list must contain at least one item. Each item must provide `InstanceId` and specify the asset type by using `ProductCode` or `ProductId`.
	DataAssetList []*CreateDataAssetRequestDataAssetList `json:"DataAssetList,omitempty" xml:"DataAssetList,omitempty" type:"Repeated"`
	// The language code used in the request. Example for Simplified Chinese: `zh_cn`.
	//
	// example:
	//
	// zh_cn
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
}

func (s CreateDataAssetRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDataAssetRequest) GoString() string {
	return s.String()
}

func (s *CreateDataAssetRequest) GetDataAssetList() []*CreateDataAssetRequestDataAssetList {
	return s.DataAssetList
}

func (s *CreateDataAssetRequest) GetLang() *string {
	return s.Lang
}

func (s *CreateDataAssetRequest) SetDataAssetList(v []*CreateDataAssetRequestDataAssetList) *CreateDataAssetRequest {
	s.DataAssetList = v
	return s
}

func (s *CreateDataAssetRequest) SetLang(v string) *CreateDataAssetRequest {
	s.Lang = &v
	return s
}

func (s *CreateDataAssetRequest) Validate() error {
	if s.DataAssetList != nil {
		for _, item := range s.DataAssetList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateDataAssetRequestDataAssetList struct {
	// Specifies whether to enable data auditing. This parameter applies only to assets that support data auditing. Valid values:
	//
	// - `Enable`: enables data auditing.
	//
	// - `Disable`: disables data auditing.
	//
	// Omit this field if you do not need to configure this feature.
	//
	// example:
	//
	// Enable
	AuditStatus *string `json:"AuditStatus,omitempty" xml:"AuditStatus,omitempty"`
	// Specifies whether to enable configuration risk detection. This parameter applies only to assets that support configuration risk detection. Valid values:
	//
	// - `Enable`: enables configuration risk detection.
	//
	// - `Disable`: disables configuration risk detection.
	//
	// Omit this field if you do not need to configure this feature.
	//
	// example:
	//
	// Enable
	ConfigRiskStatus *string `json:"ConfigRiskStatus,omitempty" xml:"ConfigRiskStatus,omitempty"`
	// The names of the databases involved in this authorization. Separate multiple names with commas (,). This parameter is required when you enable sensitive data detection for assets that require manual database specification.
	//
	// example:
	//
	// sales,inventory
	DbNames *string `json:"DbNames,omitempty" xml:"DbNames,omitempty"`
	// Specifies whether to enable data detection and response (DDR). This parameter applies only to assets that support DDR. Valid values:
	//
	// - `Enable`: enables data detection and response.
	//
	// - `Disable`: disables data detection and response.
	//
	// Omit this field if you do not need to configure this feature.
	//
	// example:
	//
	// Enable
	DdrStatus *string `json:"DdrStatus,omitempty" xml:"DdrStatus,omitempty"`
	// The engine type of the destination database.
	//
	// - For a self-managed database on ECS (`ProductCode=SelfDB` or `ProductId=6`), specify both `EngineType` and `Port` when you grant authorization for the database. For self-managed database detection, you can specify `MySQL`, `SQLServer`, `PostgreSQL`, or `Oracle` based on the actual engine.
	//
	// - For an ApsaraDB instance, this parameter can be omitted if the engine type is included in the synchronized instance metadata. If you manually enable sensitive data detection and the engine type cannot be obtained from the asset metadata, specify the actual engine, such as `MongoDB`.
	//
	// - For assets such as OSS that do not require database connections, this parameter is not required.
	//
	// example:
	//
	// MySQL
	EngineType *string `json:"EngineType,omitempty" xml:"EngineType,omitempty"`
	// Specifies whether to enable sensitive data detection. Valid values:
	//
	// - `Enable`: enables sensitive data detection.
	//
	// - `Disable`: disables sensitive data detection.
	//
	// Omit this field if you do not need to configure this feature.
	//
	// example:
	//
	// Enable
	IdentifyStatus *string `json:"IdentifyStatus,omitempty" xml:"IdentifyStatus,omitempty"`
	// Specifies whether to automatically enable sensitive data detection for databases that are subsequently added to the instance. This parameter applies only to database instances that support automatic authorization. Valid values:
	//
	// - `true`: automatically authorizes newly added databases.
	//
	// - `false`: disables automatic authorization for newly added databases.
	IncrementDbAutoAuth *bool `json:"IncrementDbAutoAuth,omitempty" xml:"IncrementDbAutoAuth,omitempty"`
	// The identifier of the asset in the source product. This parameter is required. For example, specify the bucket name for OSS, the project name for MaxCompute, and the instance ID for RDS.
	//
	// example:
	//
	// example-dsc-bucket
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// Specifies whether to initiate a scan immediately after sensitive data detection is enabled. Valid values:
	//
	// - `true`: initiates a scan immediately.
	//
	// - `false`: does not initiate an immediate scan for this authorization.
	InstantlyScan *bool `json:"InstantlyScan,omitempty" xml:"InstantlyScan,omitempty"`
	// The password of the database account used when you manually authorize sensitive data detection. This parameter is usually specified together with `UserName`. This parameter can be omitted if existing authorization credentials meet the reuse conditions. The example value is fictitious.
	//
	// example:
	//
	// Example-DbPassword-2026!
	Password *string `json:"Password,omitempty" xml:"Password,omitempty"`
	// The actual listening port of the destination database.
	//
	// - For a self-managed database on ECS (`ProductCode=SelfDB` or `ProductId=6`), specify both `Port` and `EngineType` to locate the destination database under the instance when you grant authorization for the database. For example, if MySQL listens on port `3306`, specify `3306`.
	//
	// - For an ApsaraDB instance, this parameter can be omitted if the port is included in the synchronized instance metadata. If you manually enable sensitive data detection and synchronization has not been performed for the specified database or the service cannot obtain the port, you must specify the actual port. For OceanBase, the connection port is obtained by tenant and can be omitted.
	//
	// - For assets such as OSS that do not require database connections, this parameter is not required.
	//
	// example:
	//
	// 3306
	Port *int32 `json:"Port,omitempty" xml:"Port,omitempty"`
	// The code of the product to which the data asset belongs. This parameter is required if `ProductId` is not specified. Common valid values include `ODPS` (MaxCompute), `OSS`, `ADS` (AnalyticDB for MySQL), `OTS` (Tablestore), `RDS`, `SelfDB` (self-managed database on ECS), `DRDS` (PolarDB-X), `POLARDB`, `GPDB` (AnalyticDB for PostgreSQL), `OB` (OceanBase), `MongoDB`, `Redis`, `PolarDBX2` (PolarDB-X 2.0), `SLS`, `CPFS`, `Lindorm`, and `NAS`. The features that can be enabled depend on the asset type.
	//
	// example:
	//
	// OSS
	ProductCode *string `json:"ProductCode,omitempty" xml:"ProductCode,omitempty"`
	// The numeric ID of the product to which the data asset belongs. If both `ProductCode` and `ProductId` are specified, `ProductId` takes precedence. Common valid values and their mappings are as follows:
	//
	// - `1` (`ODPS`), `2` (`OSS`), `3` (`ADS`), `4` (`OTS`), `5` (`RDS`), and `6` (`SelfDB`).
	//
	// - `7` (`DRDS`), `8` (`POLARDB`), `9` (`GPDB`), `10` (`OB`), and `11` (`MongoDB`).
	//
	// - `25` (`Redis`), `27` (`PolarDBX2`), `28` (`SLS`), `29` (`CPFS`), `30` (`Lindorm`), and `32` (`NAS`).
	//
	// example:
	//
	// 2
	ProductId *int64 `json:"ProductId,omitempty" xml:"ProductId,omitempty"`
	// The database account used when you manually authorize sensitive data detection. This parameter is usually specified together with `Password`. This parameter can be omitted for assets that support one-click authorization and use automatic connections.
	//
	// example:
	//
	// dsc_reader
	UserName *string `json:"UserName,omitempty" xml:"UserName,omitempty"`
}

func (s CreateDataAssetRequestDataAssetList) String() string {
	return dara.Prettify(s)
}

func (s CreateDataAssetRequestDataAssetList) GoString() string {
	return s.String()
}

func (s *CreateDataAssetRequestDataAssetList) GetAuditStatus() *string {
	return s.AuditStatus
}

func (s *CreateDataAssetRequestDataAssetList) GetConfigRiskStatus() *string {
	return s.ConfigRiskStatus
}

func (s *CreateDataAssetRequestDataAssetList) GetDbNames() *string {
	return s.DbNames
}

func (s *CreateDataAssetRequestDataAssetList) GetDdrStatus() *string {
	return s.DdrStatus
}

func (s *CreateDataAssetRequestDataAssetList) GetEngineType() *string {
	return s.EngineType
}

func (s *CreateDataAssetRequestDataAssetList) GetIdentifyStatus() *string {
	return s.IdentifyStatus
}

func (s *CreateDataAssetRequestDataAssetList) GetIncrementDbAutoAuth() *bool {
	return s.IncrementDbAutoAuth
}

func (s *CreateDataAssetRequestDataAssetList) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CreateDataAssetRequestDataAssetList) GetInstantlyScan() *bool {
	return s.InstantlyScan
}

func (s *CreateDataAssetRequestDataAssetList) GetPassword() *string {
	return s.Password
}

func (s *CreateDataAssetRequestDataAssetList) GetPort() *int32 {
	return s.Port
}

func (s *CreateDataAssetRequestDataAssetList) GetProductCode() *string {
	return s.ProductCode
}

func (s *CreateDataAssetRequestDataAssetList) GetProductId() *int64 {
	return s.ProductId
}

func (s *CreateDataAssetRequestDataAssetList) GetUserName() *string {
	return s.UserName
}

func (s *CreateDataAssetRequestDataAssetList) SetAuditStatus(v string) *CreateDataAssetRequestDataAssetList {
	s.AuditStatus = &v
	return s
}

func (s *CreateDataAssetRequestDataAssetList) SetConfigRiskStatus(v string) *CreateDataAssetRequestDataAssetList {
	s.ConfigRiskStatus = &v
	return s
}

func (s *CreateDataAssetRequestDataAssetList) SetDbNames(v string) *CreateDataAssetRequestDataAssetList {
	s.DbNames = &v
	return s
}

func (s *CreateDataAssetRequestDataAssetList) SetDdrStatus(v string) *CreateDataAssetRequestDataAssetList {
	s.DdrStatus = &v
	return s
}

func (s *CreateDataAssetRequestDataAssetList) SetEngineType(v string) *CreateDataAssetRequestDataAssetList {
	s.EngineType = &v
	return s
}

func (s *CreateDataAssetRequestDataAssetList) SetIdentifyStatus(v string) *CreateDataAssetRequestDataAssetList {
	s.IdentifyStatus = &v
	return s
}

func (s *CreateDataAssetRequestDataAssetList) SetIncrementDbAutoAuth(v bool) *CreateDataAssetRequestDataAssetList {
	s.IncrementDbAutoAuth = &v
	return s
}

func (s *CreateDataAssetRequestDataAssetList) SetInstanceId(v string) *CreateDataAssetRequestDataAssetList {
	s.InstanceId = &v
	return s
}

func (s *CreateDataAssetRequestDataAssetList) SetInstantlyScan(v bool) *CreateDataAssetRequestDataAssetList {
	s.InstantlyScan = &v
	return s
}

func (s *CreateDataAssetRequestDataAssetList) SetPassword(v string) *CreateDataAssetRequestDataAssetList {
	s.Password = &v
	return s
}

func (s *CreateDataAssetRequestDataAssetList) SetPort(v int32) *CreateDataAssetRequestDataAssetList {
	s.Port = &v
	return s
}

func (s *CreateDataAssetRequestDataAssetList) SetProductCode(v string) *CreateDataAssetRequestDataAssetList {
	s.ProductCode = &v
	return s
}

func (s *CreateDataAssetRequestDataAssetList) SetProductId(v int64) *CreateDataAssetRequestDataAssetList {
	s.ProductId = &v
	return s
}

func (s *CreateDataAssetRequestDataAssetList) SetUserName(v string) *CreateDataAssetRequestDataAssetList {
	s.UserName = &v
	return s
}

func (s *CreateDataAssetRequestDataAssetList) Validate() error {
	return dara.Validate(s)
}
