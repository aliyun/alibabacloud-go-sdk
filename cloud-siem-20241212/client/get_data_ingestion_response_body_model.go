// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDataIngestionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDataIngestion(v *GetDataIngestionResponseBodyDataIngestion) *GetDataIngestionResponseBody
	GetDataIngestion() *GetDataIngestionResponseBodyDataIngestion
	SetRequestId(v string) *GetDataIngestionResponseBody
	GetRequestId() *string
}

type GetDataIngestionResponseBody struct {
	// The data ingestion details.
	DataIngestion *GetDataIngestionResponseBodyDataIngestion `json:"DataIngestion,omitempty" xml:"DataIngestion,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 9AAA9ED9-78F4-5021-86DC-D51C7511****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetDataIngestionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetDataIngestionResponseBody) GoString() string {
	return s.String()
}

func (s *GetDataIngestionResponseBody) GetDataIngestion() *GetDataIngestionResponseBodyDataIngestion {
	return s.DataIngestion
}

func (s *GetDataIngestionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetDataIngestionResponseBody) SetDataIngestion(v *GetDataIngestionResponseBodyDataIngestion) *GetDataIngestionResponseBody {
	s.DataIngestion = v
	return s
}

func (s *GetDataIngestionResponseBody) SetRequestId(v string) *GetDataIngestionResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetDataIngestionResponseBody) Validate() error {
	if s.DataIngestion != nil {
		if err := s.DataIngestion.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetDataIngestionResponseBodyDataIngestion struct {
	// The activation time. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1733269771123
	ActiveTime *int64 `json:"ActiveTime,omitempty" xml:"ActiveTime,omitempty"`
	// The number of associated security capabilities.
	//
	// example:
	//
	// 3
	CapacityCount *int32 `json:"CapacityCount,omitempty" xml:"CapacityCount,omitempty"`
	// The creation time. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1733269771123
	CreateTime *int64 `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The data ingestion ID.
	//
	// example:
	//
	// alibaba_cloud_sas_netstat_ingestion_173326****
	DataIngestionId *string `json:"DataIngestionId,omitempty" xml:"DataIngestionId,omitempty"`
	// The data ingestion mode. Valid values:
	//
	// - realtime
	//
	// - scan.
	//
	// example:
	//
	// realtime
	DataIngestionMode *string `json:"DataIngestionMode,omitempty" xml:"DataIngestionMode,omitempty"`
	// Specifies whether the data ingestion mode can be edited.
	//
	// example:
	//
	// true
	DataIngestionModeEditable *bool `json:"DataIngestionModeEditable,omitempty" xml:"DataIngestionModeEditable,omitempty"`
	// The data ingestion state. Valid values:
	//
	// - ingested
	//
	// - uningested
	//
	// - abnormal.
	//
	// example:
	//
	// ingested
	DataIngestionState *string `json:"DataIngestionState,omitempty" xml:"DataIngestionState,omitempty"`
	// The status code for the abnormal data ingestion state.
	//
	// example:
	//
	// UserUnauthorized
	DataIngestionStateCode *string `json:"DataIngestionStateCode,omitempty" xml:"DataIngestionStateCode,omitempty"`
	// The accessed state of the data ingestion. Valid values:
	//
	// - enabled: Enabled.
	//
	// - disabled: Disabled.
	//
	// example:
	//
	// enabled
	DataIngestionStatus *string `json:"DataIngestionStatus,omitempty" xml:"DataIngestionStatus,omitempty"`
	// The data ingestion template ID.
	//
	// example:
	//
	// alibaba_cloud_sas_netstat_ingestion
	DataIngestionTemplateId *string `json:"DataIngestionTemplateId,omitempty" xml:"DataIngestionTemplateId,omitempty"`
	// The data ingestion type. Valid values:
	//
	// - preset
	//
	// - custom.
	//
	// example:
	//
	// preset
	DataIngestionType *string `json:"DataIngestionType,omitempty" xml:"DataIngestionType,omitempty"`
	// Specifies whether the data source can be edited.
	//
	// example:
	//
	// true
	DataSourceEditable *bool `json:"DataSourceEditable,omitempty" xml:"DataSourceEditable,omitempty"`
	// The data source ID.
	//
	// example:
	//
	// ds-scpfegri73oyoknbc90c
	DataSourceId *string `json:"DataSourceId,omitempty" xml:"DataSourceId,omitempty"`
	// Specifies whether the normalization rule can be edited.
	//
	// example:
	//
	// true
	NormalizationRuleEditable *bool `json:"NormalizationRuleEditable,omitempty" xml:"NormalizationRuleEditable,omitempty"`
	// The normalization rule ID.
	//
	// example:
	//
	// nr-0aywiqdtaqdvwac7xkbjsf3a
	NormalizationRuleId *string `json:"NormalizationRuleId,omitempty" xml:"NormalizationRuleId,omitempty"`
	// The product ID.
	//
	// example:
	//
	// alibaba_cloud_sas
	ProductId *string `json:"ProductId,omitempty" xml:"ProductId,omitempty"`
	// The data source ID for the real-time mode.
	//
	// example:
	//
	// ds-scpfegri73oyoknbc90c
	RealtimeDataSourceId *string `json:"RealtimeDataSourceId,omitempty" xml:"RealtimeDataSourceId,omitempty"`
	// The data source ID for the scan mode.
	//
	// example:
	//
	// ds-scpfegri73oyoknbc90c
	ScanDataSourceId *string `json:"ScanDataSourceId,omitempty" xml:"ScanDataSourceId,omitempty"`
	// The stream job ID.
	//
	// example:
	//
	// 73a78aa245e3b1299d6ceed093de7bd8
	StreamJobId *string `json:"StreamJobId,omitempty" xml:"StreamJobId,omitempty"`
	// The update time. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1733269771123
	UpdateTime *int64 `json:"UpdateTime,omitempty" xml:"UpdateTime,omitempty"`
}

func (s GetDataIngestionResponseBodyDataIngestion) String() string {
	return dara.Prettify(s)
}

func (s GetDataIngestionResponseBodyDataIngestion) GoString() string {
	return s.String()
}

func (s *GetDataIngestionResponseBodyDataIngestion) GetActiveTime() *int64 {
	return s.ActiveTime
}

func (s *GetDataIngestionResponseBodyDataIngestion) GetCapacityCount() *int32 {
	return s.CapacityCount
}

func (s *GetDataIngestionResponseBodyDataIngestion) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *GetDataIngestionResponseBodyDataIngestion) GetDataIngestionId() *string {
	return s.DataIngestionId
}

func (s *GetDataIngestionResponseBodyDataIngestion) GetDataIngestionMode() *string {
	return s.DataIngestionMode
}

func (s *GetDataIngestionResponseBodyDataIngestion) GetDataIngestionModeEditable() *bool {
	return s.DataIngestionModeEditable
}

func (s *GetDataIngestionResponseBodyDataIngestion) GetDataIngestionState() *string {
	return s.DataIngestionState
}

func (s *GetDataIngestionResponseBodyDataIngestion) GetDataIngestionStateCode() *string {
	return s.DataIngestionStateCode
}

func (s *GetDataIngestionResponseBodyDataIngestion) GetDataIngestionStatus() *string {
	return s.DataIngestionStatus
}

func (s *GetDataIngestionResponseBodyDataIngestion) GetDataIngestionTemplateId() *string {
	return s.DataIngestionTemplateId
}

func (s *GetDataIngestionResponseBodyDataIngestion) GetDataIngestionType() *string {
	return s.DataIngestionType
}

func (s *GetDataIngestionResponseBodyDataIngestion) GetDataSourceEditable() *bool {
	return s.DataSourceEditable
}

func (s *GetDataIngestionResponseBodyDataIngestion) GetDataSourceId() *string {
	return s.DataSourceId
}

func (s *GetDataIngestionResponseBodyDataIngestion) GetNormalizationRuleEditable() *bool {
	return s.NormalizationRuleEditable
}

func (s *GetDataIngestionResponseBodyDataIngestion) GetNormalizationRuleId() *string {
	return s.NormalizationRuleId
}

func (s *GetDataIngestionResponseBodyDataIngestion) GetProductId() *string {
	return s.ProductId
}

func (s *GetDataIngestionResponseBodyDataIngestion) GetRealtimeDataSourceId() *string {
	return s.RealtimeDataSourceId
}

func (s *GetDataIngestionResponseBodyDataIngestion) GetScanDataSourceId() *string {
	return s.ScanDataSourceId
}

func (s *GetDataIngestionResponseBodyDataIngestion) GetStreamJobId() *string {
	return s.StreamJobId
}

func (s *GetDataIngestionResponseBodyDataIngestion) GetUpdateTime() *int64 {
	return s.UpdateTime
}

func (s *GetDataIngestionResponseBodyDataIngestion) SetActiveTime(v int64) *GetDataIngestionResponseBodyDataIngestion {
	s.ActiveTime = &v
	return s
}

func (s *GetDataIngestionResponseBodyDataIngestion) SetCapacityCount(v int32) *GetDataIngestionResponseBodyDataIngestion {
	s.CapacityCount = &v
	return s
}

func (s *GetDataIngestionResponseBodyDataIngestion) SetCreateTime(v int64) *GetDataIngestionResponseBodyDataIngestion {
	s.CreateTime = &v
	return s
}

func (s *GetDataIngestionResponseBodyDataIngestion) SetDataIngestionId(v string) *GetDataIngestionResponseBodyDataIngestion {
	s.DataIngestionId = &v
	return s
}

func (s *GetDataIngestionResponseBodyDataIngestion) SetDataIngestionMode(v string) *GetDataIngestionResponseBodyDataIngestion {
	s.DataIngestionMode = &v
	return s
}

func (s *GetDataIngestionResponseBodyDataIngestion) SetDataIngestionModeEditable(v bool) *GetDataIngestionResponseBodyDataIngestion {
	s.DataIngestionModeEditable = &v
	return s
}

func (s *GetDataIngestionResponseBodyDataIngestion) SetDataIngestionState(v string) *GetDataIngestionResponseBodyDataIngestion {
	s.DataIngestionState = &v
	return s
}

func (s *GetDataIngestionResponseBodyDataIngestion) SetDataIngestionStateCode(v string) *GetDataIngestionResponseBodyDataIngestion {
	s.DataIngestionStateCode = &v
	return s
}

func (s *GetDataIngestionResponseBodyDataIngestion) SetDataIngestionStatus(v string) *GetDataIngestionResponseBodyDataIngestion {
	s.DataIngestionStatus = &v
	return s
}

func (s *GetDataIngestionResponseBodyDataIngestion) SetDataIngestionTemplateId(v string) *GetDataIngestionResponseBodyDataIngestion {
	s.DataIngestionTemplateId = &v
	return s
}

func (s *GetDataIngestionResponseBodyDataIngestion) SetDataIngestionType(v string) *GetDataIngestionResponseBodyDataIngestion {
	s.DataIngestionType = &v
	return s
}

func (s *GetDataIngestionResponseBodyDataIngestion) SetDataSourceEditable(v bool) *GetDataIngestionResponseBodyDataIngestion {
	s.DataSourceEditable = &v
	return s
}

func (s *GetDataIngestionResponseBodyDataIngestion) SetDataSourceId(v string) *GetDataIngestionResponseBodyDataIngestion {
	s.DataSourceId = &v
	return s
}

func (s *GetDataIngestionResponseBodyDataIngestion) SetNormalizationRuleEditable(v bool) *GetDataIngestionResponseBodyDataIngestion {
	s.NormalizationRuleEditable = &v
	return s
}

func (s *GetDataIngestionResponseBodyDataIngestion) SetNormalizationRuleId(v string) *GetDataIngestionResponseBodyDataIngestion {
	s.NormalizationRuleId = &v
	return s
}

func (s *GetDataIngestionResponseBodyDataIngestion) SetProductId(v string) *GetDataIngestionResponseBodyDataIngestion {
	s.ProductId = &v
	return s
}

func (s *GetDataIngestionResponseBodyDataIngestion) SetRealtimeDataSourceId(v string) *GetDataIngestionResponseBodyDataIngestion {
	s.RealtimeDataSourceId = &v
	return s
}

func (s *GetDataIngestionResponseBodyDataIngestion) SetScanDataSourceId(v string) *GetDataIngestionResponseBodyDataIngestion {
	s.ScanDataSourceId = &v
	return s
}

func (s *GetDataIngestionResponseBodyDataIngestion) SetStreamJobId(v string) *GetDataIngestionResponseBodyDataIngestion {
	s.StreamJobId = &v
	return s
}

func (s *GetDataIngestionResponseBodyDataIngestion) SetUpdateTime(v int64) *GetDataIngestionResponseBodyDataIngestion {
	s.UpdateTime = &v
	return s
}

func (s *GetDataIngestionResponseBodyDataIngestion) Validate() error {
	return dara.Validate(s)
}
