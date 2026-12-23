// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddNisTrafficAnalyzerDataMappingRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDataSourceId(v string) *AddNisTrafficAnalyzerDataMappingRequest
	GetDataSourceId() *string
	SetDataSourceOwnerId(v string) *AddNisTrafficAnalyzerDataMappingRequest
	GetDataSourceOwnerId() *string
	SetDataSourceRegionId(v string) *AddNisTrafficAnalyzerDataMappingRequest
	GetDataSourceRegionId() *string
	SetDataSourceType(v string) *AddNisTrafficAnalyzerDataMappingRequest
	GetDataSourceType() *string
	SetDryRun(v bool) *AddNisTrafficAnalyzerDataMappingRequest
	GetDryRun() *bool
	SetMappingName(v string) *AddNisTrafficAnalyzerDataMappingRequest
	GetMappingName() *string
	SetTrafficAnalyzerId(v string) *AddNisTrafficAnalyzerDataMappingRequest
	GetTrafficAnalyzerId() *string
}

type AddNisTrafficAnalyzerDataMappingRequest struct {
	// 待关联的数据源 ID。业务必填。TrFlowlog 和 VpcFlowlog 填写流日志 ID，不能填写转发路由器、VPC 或交换机 ID；CbwpMetric 填写共享带宽实例 ID。
	//
	// example:
	//
	// fl-bp1example****
	DataSourceId *string `json:"DataSourceId,omitempty" xml:"DataSourceId,omitempty"`
	// 数据源所属账号 ID，使用数字字符串。当前账号接入可不传；该参数不提供跨账号访问授权。
	//
	// example:
	//
	// 190681413861****
	DataSourceOwnerId *string `json:"DataSourceOwnerId,omitempty" xml:"DataSourceOwnerId,omitempty"`
	// 数据源所在的地域 ID。业务必填。请填写数据源的实际地域，且该地域需支持所选类型的数据源接入。
	//
	// example:
	//
	// cn-hangzhou
	DataSourceRegionId *string `json:"DataSourceRegionId,omitempty" xml:"DataSourceRegionId,omitempty"`
	// 业务必填。数据源类型，区分大小写。
	//
	// - `TrFlowlog`：转发路由器流日志。
	//
	// - `VpcFlowlog`：VPC 流日志。
	//
	// - `CbwpMetric`：共享带宽指标数据。
	//
	// example:
	//
	// VpcFlowlog
	DataSourceType *string `json:"DataSourceType,omitempty" xml:"DataSourceType,omitempty"`
	// 是否只校验请求。
	//
	// - `true`：校验参数、资源归属和接入条件，不创建映射；校验通过返回错误码 `DryRunOperation`。
	//
	// - `false` 或不传：执行添加。
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// 数据源映射的名称，用于识别该关联。
	//
	// example:
	//
	// vpc-flowlog-main
	MappingName *string `json:"MappingName,omitempty" xml:"MappingName,omitempty"`
	// 流量分析器 ID。业务必填，不能省略。分析器需属于当前调用账号且处于允许添加数据源的状态。
	//
	// example:
	//
	// nta-e821ed6cdb504a4e****
	TrafficAnalyzerId *string `json:"TrafficAnalyzerId,omitempty" xml:"TrafficAnalyzerId,omitempty"`
}

func (s AddNisTrafficAnalyzerDataMappingRequest) String() string {
	return dara.Prettify(s)
}

func (s AddNisTrafficAnalyzerDataMappingRequest) GoString() string {
	return s.String()
}

func (s *AddNisTrafficAnalyzerDataMappingRequest) GetDataSourceId() *string {
	return s.DataSourceId
}

func (s *AddNisTrafficAnalyzerDataMappingRequest) GetDataSourceOwnerId() *string {
	return s.DataSourceOwnerId
}

func (s *AddNisTrafficAnalyzerDataMappingRequest) GetDataSourceRegionId() *string {
	return s.DataSourceRegionId
}

func (s *AddNisTrafficAnalyzerDataMappingRequest) GetDataSourceType() *string {
	return s.DataSourceType
}

func (s *AddNisTrafficAnalyzerDataMappingRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *AddNisTrafficAnalyzerDataMappingRequest) GetMappingName() *string {
	return s.MappingName
}

func (s *AddNisTrafficAnalyzerDataMappingRequest) GetTrafficAnalyzerId() *string {
	return s.TrafficAnalyzerId
}

func (s *AddNisTrafficAnalyzerDataMappingRequest) SetDataSourceId(v string) *AddNisTrafficAnalyzerDataMappingRequest {
	s.DataSourceId = &v
	return s
}

func (s *AddNisTrafficAnalyzerDataMappingRequest) SetDataSourceOwnerId(v string) *AddNisTrafficAnalyzerDataMappingRequest {
	s.DataSourceOwnerId = &v
	return s
}

func (s *AddNisTrafficAnalyzerDataMappingRequest) SetDataSourceRegionId(v string) *AddNisTrafficAnalyzerDataMappingRequest {
	s.DataSourceRegionId = &v
	return s
}

func (s *AddNisTrafficAnalyzerDataMappingRequest) SetDataSourceType(v string) *AddNisTrafficAnalyzerDataMappingRequest {
	s.DataSourceType = &v
	return s
}

func (s *AddNisTrafficAnalyzerDataMappingRequest) SetDryRun(v bool) *AddNisTrafficAnalyzerDataMappingRequest {
	s.DryRun = &v
	return s
}

func (s *AddNisTrafficAnalyzerDataMappingRequest) SetMappingName(v string) *AddNisTrafficAnalyzerDataMappingRequest {
	s.MappingName = &v
	return s
}

func (s *AddNisTrafficAnalyzerDataMappingRequest) SetTrafficAnalyzerId(v string) *AddNisTrafficAnalyzerDataMappingRequest {
	s.TrafficAnalyzerId = &v
	return s
}

func (s *AddNisTrafficAnalyzerDataMappingRequest) Validate() error {
	return dara.Validate(s)
}
