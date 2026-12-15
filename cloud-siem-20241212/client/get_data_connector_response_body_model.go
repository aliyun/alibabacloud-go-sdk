// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDataConnectorResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDataConnector(v *GetDataConnectorResponseBodyDataConnector) *GetDataConnectorResponseBody
	GetDataConnector() *GetDataConnectorResponseBodyDataConnector
	SetRequestId(v string) *GetDataConnectorResponseBody
	GetRequestId() *string
}

type GetDataConnectorResponseBody struct {
	// The data connector.
	DataConnector *GetDataConnectorResponseBodyDataConnector `json:"DataConnector,omitempty" xml:"DataConnector,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 6276D891-*****-55B2-87B9-74D413F7****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetDataConnectorResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetDataConnectorResponseBody) GoString() string {
	return s.String()
}

func (s *GetDataConnectorResponseBody) GetDataConnector() *GetDataConnectorResponseBodyDataConnector {
	return s.DataConnector
}

func (s *GetDataConnectorResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetDataConnectorResponseBody) SetDataConnector(v *GetDataConnectorResponseBodyDataConnector) *GetDataConnectorResponseBody {
	s.DataConnector = v
	return s
}

func (s *GetDataConnectorResponseBody) SetRequestId(v string) *GetDataConnectorResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetDataConnectorResponseBody) Validate() error {
	if s.DataConnector != nil {
		if err := s.DataConnector.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetDataConnectorResponseBodyDataConnector struct {
	// The ID of the configuration item for the data connector access object in the multi-cloud configuration.
	//
	// example:
	//
	// cn-smbc-prod-cloudtrail.s3.cn-north-1.amazonaws.com.cn_AKIAX4AUG6AYSJO7FAG4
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
	// The creation time.
	//
	// example:
	//
	// 1792515606000
	CreationTime *int64 `json:"CreationTime,omitempty" xml:"CreationTime,omitempty"`
	// The configuration information of the data connector.
	//
	// example:
	//
	// {\"endpoint\":\"csrm-sentinel.s3.cn-north-1.amazonaws.com.cn_AKIARGUYUGSX6A6VUXQJ\",\"bucket\":\"csrm-sentinel\",\"prefix\":\"AliTest/\",\"format\":{\"type\":\"JSON\"},\"encoding\":\"UTF-8\"}
	DataConnectorConfig *string `json:"DataConnectorConfig,omitempty" xml:"DataConnectorConfig,omitempty"`
	// The ID of the data connector.
	//
	// example:
	//
	// dc-07423146117d77db266f78bc41f4fd80
	DataConnectorId *string `json:"DataConnectorId,omitempty" xml:"DataConnectorId,omitempty"`
	// The name of the data connector.
	//
	// example:
	//
	// dc-***
	DataConnectorName *string `json:"DataConnectorName,omitempty" xml:"DataConnectorName,omitempty"`
	// The enabling status of the data connector.
	//
	// example:
	//
	// enable
	DataConnectorStatus *string `json:"DataConnectorStatus,omitempty" xml:"DataConnectorStatus,omitempty"`
	// The type of the data connector.
	//
	// example:
	//
	// oss
	DataConnectorType *string `json:"DataConnectorType,omitempty" xml:"DataConnectorType,omitempty"`
	// The ID of the destination data source. This parameter is required only for synchronization.
	//
	// example:
	//
	// ds-t3ywipile7gctobaunx0
	DestDataSourceId *string `json:"DestDataSourceId,omitempty" xml:"DestDataSourceId,omitempty"`
	// The name of the Simple Log Service project.
	//
	// example:
	//
	// aliyun-cloudsiem-channel-1371069058301795-cn-shanghai
	LogProjectName *string `json:"LogProjectName,omitempty" xml:"LogProjectName,omitempty"`
	// The log storage region ID.
	//
	// example:
	//
	// cn-hangzhou
	LogRegionId *string `json:"LogRegionId,omitempty" xml:"LogRegionId,omitempty"`
	// The name of the Simple Log Service Logstore.
	//
	// example:
	//
	// ls-wecom-crontasklog-prod
	LogStoreName *string `json:"LogStoreName,omitempty" xml:"LogStoreName,omitempty"`
	// The name of the Simple Log Service data import job corresponding to the data connector.
	//
	// example:
	//
	// 1a2b3c4d5e6f7a8b9c0d1e2f3a4b****
	SlsIngestionJobName *string `json:"SlsIngestionJobName,omitempty" xml:"SlsIngestionJobName,omitempty"`
	// The status of the Simple Log Service data import job corresponding to the data connector.
	//
	// example:
	//
	// running
	SlsIngestionJobState *string `json:"SlsIngestionJobState,omitempty" xml:"SlsIngestionJobState,omitempty"`
	// The type of the source data source.
	//
	// example:
	//
	// s3
	SrcDataType *string `json:"SrcDataType,omitempty" xml:"SrcDataType,omitempty"`
	// The update time.
	//
	// example:
	//
	// 1792515606000
	UpdateTime *int64 `json:"UpdateTime,omitempty" xml:"UpdateTime,omitempty"`
}

func (s GetDataConnectorResponseBodyDataConnector) String() string {
	return dara.Prettify(s)
}

func (s GetDataConnectorResponseBodyDataConnector) GoString() string {
	return s.String()
}

func (s *GetDataConnectorResponseBodyDataConnector) GetAuthConfigId() *string {
	return s.AuthConfigId
}

func (s *GetDataConnectorResponseBodyDataConnector) GetAuthConfigProduct() *string {
	return s.AuthConfigProduct
}

func (s *GetDataConnectorResponseBodyDataConnector) GetAuthConfigVendor() *string {
	return s.AuthConfigVendor
}

func (s *GetDataConnectorResponseBodyDataConnector) GetCreationTime() *int64 {
	return s.CreationTime
}

func (s *GetDataConnectorResponseBodyDataConnector) GetDataConnectorConfig() *string {
	return s.DataConnectorConfig
}

func (s *GetDataConnectorResponseBodyDataConnector) GetDataConnectorId() *string {
	return s.DataConnectorId
}

func (s *GetDataConnectorResponseBodyDataConnector) GetDataConnectorName() *string {
	return s.DataConnectorName
}

func (s *GetDataConnectorResponseBodyDataConnector) GetDataConnectorStatus() *string {
	return s.DataConnectorStatus
}

func (s *GetDataConnectorResponseBodyDataConnector) GetDataConnectorType() *string {
	return s.DataConnectorType
}

func (s *GetDataConnectorResponseBodyDataConnector) GetDestDataSourceId() *string {
	return s.DestDataSourceId
}

func (s *GetDataConnectorResponseBodyDataConnector) GetLogProjectName() *string {
	return s.LogProjectName
}

func (s *GetDataConnectorResponseBodyDataConnector) GetLogRegionId() *string {
	return s.LogRegionId
}

func (s *GetDataConnectorResponseBodyDataConnector) GetLogStoreName() *string {
	return s.LogStoreName
}

func (s *GetDataConnectorResponseBodyDataConnector) GetSlsIngestionJobName() *string {
	return s.SlsIngestionJobName
}

func (s *GetDataConnectorResponseBodyDataConnector) GetSlsIngestionJobState() *string {
	return s.SlsIngestionJobState
}

func (s *GetDataConnectorResponseBodyDataConnector) GetSrcDataType() *string {
	return s.SrcDataType
}

func (s *GetDataConnectorResponseBodyDataConnector) GetUpdateTime() *int64 {
	return s.UpdateTime
}

func (s *GetDataConnectorResponseBodyDataConnector) SetAuthConfigId(v string) *GetDataConnectorResponseBodyDataConnector {
	s.AuthConfigId = &v
	return s
}

func (s *GetDataConnectorResponseBodyDataConnector) SetAuthConfigProduct(v string) *GetDataConnectorResponseBodyDataConnector {
	s.AuthConfigProduct = &v
	return s
}

func (s *GetDataConnectorResponseBodyDataConnector) SetAuthConfigVendor(v string) *GetDataConnectorResponseBodyDataConnector {
	s.AuthConfigVendor = &v
	return s
}

func (s *GetDataConnectorResponseBodyDataConnector) SetCreationTime(v int64) *GetDataConnectorResponseBodyDataConnector {
	s.CreationTime = &v
	return s
}

func (s *GetDataConnectorResponseBodyDataConnector) SetDataConnectorConfig(v string) *GetDataConnectorResponseBodyDataConnector {
	s.DataConnectorConfig = &v
	return s
}

func (s *GetDataConnectorResponseBodyDataConnector) SetDataConnectorId(v string) *GetDataConnectorResponseBodyDataConnector {
	s.DataConnectorId = &v
	return s
}

func (s *GetDataConnectorResponseBodyDataConnector) SetDataConnectorName(v string) *GetDataConnectorResponseBodyDataConnector {
	s.DataConnectorName = &v
	return s
}

func (s *GetDataConnectorResponseBodyDataConnector) SetDataConnectorStatus(v string) *GetDataConnectorResponseBodyDataConnector {
	s.DataConnectorStatus = &v
	return s
}

func (s *GetDataConnectorResponseBodyDataConnector) SetDataConnectorType(v string) *GetDataConnectorResponseBodyDataConnector {
	s.DataConnectorType = &v
	return s
}

func (s *GetDataConnectorResponseBodyDataConnector) SetDestDataSourceId(v string) *GetDataConnectorResponseBodyDataConnector {
	s.DestDataSourceId = &v
	return s
}

func (s *GetDataConnectorResponseBodyDataConnector) SetLogProjectName(v string) *GetDataConnectorResponseBodyDataConnector {
	s.LogProjectName = &v
	return s
}

func (s *GetDataConnectorResponseBodyDataConnector) SetLogRegionId(v string) *GetDataConnectorResponseBodyDataConnector {
	s.LogRegionId = &v
	return s
}

func (s *GetDataConnectorResponseBodyDataConnector) SetLogStoreName(v string) *GetDataConnectorResponseBodyDataConnector {
	s.LogStoreName = &v
	return s
}

func (s *GetDataConnectorResponseBodyDataConnector) SetSlsIngestionJobName(v string) *GetDataConnectorResponseBodyDataConnector {
	s.SlsIngestionJobName = &v
	return s
}

func (s *GetDataConnectorResponseBodyDataConnector) SetSlsIngestionJobState(v string) *GetDataConnectorResponseBodyDataConnector {
	s.SlsIngestionJobState = &v
	return s
}

func (s *GetDataConnectorResponseBodyDataConnector) SetSrcDataType(v string) *GetDataConnectorResponseBodyDataConnector {
	s.SrcDataType = &v
	return s
}

func (s *GetDataConnectorResponseBodyDataConnector) SetUpdateTime(v int64) *GetDataConnectorResponseBodyDataConnector {
	s.UpdateTime = &v
	return s
}

func (s *GetDataConnectorResponseBodyDataConnector) Validate() error {
	return dara.Validate(s)
}
